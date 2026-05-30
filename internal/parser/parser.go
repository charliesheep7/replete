package parser

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	anyllm "github.com/mozilla-ai/any-llm-go"
)

// manAnsiRE matches ANSI SGR escape sequences produced by some man implementations.
var manAnsiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

// manBackspaceRE matches overstrike sequences used for bold/underline in man output
// (e.g. "A\x08A" for bold A, "_\x08A" for underlined A).
var manBackspaceRE = regexp.MustCompile(".\x08")

// cleanManText strips the control sequences that man pages embed for formatting.
func cleanManText(s string) string {
	s = manAnsiRE.ReplaceAllString(s, "")
	s = manBackspaceRE.ReplaceAllString(s, "")
	return s
}

// SystemPrompt is the LLM system prompt for extracting structured tokens from
// CLI help text. It is embedded at build time from system_prompt.md.
//
//go:embed system_prompt.md
var SystemPrompt string

// LLMClient is the interface for making LLM completion calls.
// The any-llm-go provider types satisfy this interface.
type LLMClient interface {
	Completion(ctx context.Context, params anyllm.CompletionParams) (*anyllm.ChatCompletion, error)
}

// ParseResult holds the output of a ParseHelp call.
type ParseResult struct {
	Tokens []Token
	Usage  string // first usage synopsis line, if present in the help text
	Model  string // actual model name from the API response
}

// helpStrategy is one way to retrieve help text for a command.
type helpStrategy struct {
	args     []string // executable + arguments
	language string   // bat language hint: "help" or "man"
}

// privilegeEscalators is the set of commands that prefix another command with
// elevated privileges. When one leads the command path we strip it and build
// help strategies for the underlying command instead, so we never invoke e.g.
// "sudo pip install --help" (which would prompt for a password).
var privilegeEscalators = map[string]bool{
	"sudo": true, "doas": true, "pkexec": true,
}

// strategyForForm builds the help strategy for one configured help form given
// the command path parts. It returns ok=false when the form is unknown or does
// not apply at this command level (e.g. "man" for a subcommand).
func strategyForForm(form string, parts []string) (helpStrategy, bool) {
	switch form {
	case "--help", "-h":
		return helpStrategy{args: append(append([]string{}, parts...), form), language: "help"}, true
	case "help":
		// "<cmd> help <sub...>" — only meaningful when there is a subcommand to
		// ask about; without one, "<cmd> help" is often interpreted as running a
		// command named "help" (e.g. sudo would try to execute help as root).
		if len(parts) < 2 {
			return helpStrategy{}, false
		}
		helpArgs := []string{parts[0], "help"}
		helpArgs = append(helpArgs, parts[1:]...)
		return helpStrategy{args: helpArgs, language: "help"}, true
	case "man":
		// Man page only for root-level commands; subcommand man pages are rarely
		// well-formed and add noise.
		if len(parts) != 1 {
			return helpStrategy{}, false
		}
		return helpStrategy{args: []string{"man", parts[0]}, language: "man"}, true
	default:
		fmt.Fprintf(os.Stderr, "replete: unknown help form %q (skipping)\n", form)
		return helpStrategy{}, false
	}
}

// DefaultHelpForms is the help-form precedence used when a caller passes no
// forms. It mirrors the built-in config default.
var DefaultHelpForms = []string{"--help", "help", "man"}

// helpStrategies returns the ordered set of strategies to try for command,
// following the user-configured precedence in forms. Forms that don't apply at
// this command level (man for subcommands, help for root commands) are dropped,
// so a single precedence list works for both root and subcommand invocations.
func helpStrategies(command string, forms []string) []helpStrategy {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return nil
	}
	if len(forms) == 0 {
		forms = DefaultHelpForms
	}

	// Strip a leading privilege escalator when there is an underlying command,
	// so we fetch help directly from the real binary. Independent of config.
	if privilegeEscalators[parts[0]] && len(parts) > 1 {
		parts = parts[1:]
	}

	var strats []helpStrategy
	for _, form := range forms {
		if s, ok := strategyForForm(form, parts); ok {
			strats = append(strats, s)
		}
	}
	return strats
}

// runStrategy executes one help strategy and returns the combined output and
// whether the process exited with code 0. For man strategies it suppresses the
// pager and cleans up the overstrike/ANSI formatting man embeds.
func runStrategy(ctx context.Context, strat helpStrategy) (text string, exitZero bool) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, strat.args[0], strat.args[1:]...)
	if strat.language == "man" {
		// Prevent man from invoking a pager; keep lines to a sane width.
		cmd.Env = append(os.Environ(), "MANPAGER=cat", "PAGER=cat", "MANWIDTH=80")
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	text = buf.String()
	if strat.language == "man" {
		text = cleanManText(text)
	}
	return text, err == nil
}

// candidate is the captured result of running one help strategy.
type candidate struct {
	text     string
	language string
	lines    int
	exitZero bool
}

// selectHelp applies the precedence-with-quality-gate rule to results listed in
// configured-precedence order. The first form that exits zero with non-empty
// output wins; if none exit cleanly, it falls back to the richest non-empty
// result. Returns the winning index, or -1 if every result is empty.
func selectHelp(results []candidate) int {
	for i, c := range results {
		if c.exitZero && strings.TrimSpace(c.text) != "" {
			return i
		}
	}
	best := -1
	for i, c := range results {
		if strings.TrimSpace(c.text) == "" {
			continue
		}
		if best == -1 || c.lines > results[best].lines {
			best = i
		}
	}
	return best
}

// bestHelp tries the configured strategies for command and returns the text and
// bat language hint for the selected result (see selectHelp).
//
// When sequential is true the strategies are run in precedence order and the
// first clean success short-circuits the rest — used by the latency-sensitive
// instant flow. When false they run concurrently and selection is applied after
// all complete — used by the crawl flow, which already saturates the machine.
func bestHelp(ctx context.Context, command string, forms []string, sequential bool) (text, language string, err error) {
	strats := helpStrategies(command, forms)
	if len(strats) == 0 {
		return "", "", fmt.Errorf("no help strategies for %q", command)
	}

	results := make([]candidate, len(strats))

	if sequential {
		for i, s := range strats {
			t, z := runStrategy(ctx, s)
			results[i] = candidate{text: t, language: s.language, lines: strings.Count(t, "\n"), exitZero: z}
			// Short-circuit on the first clean success in precedence order.
			if z && strings.TrimSpace(t) != "" {
				return t, s.language, nil
			}
		}
	} else {
		var wg sync.WaitGroup
		for i, s := range strats {
			wg.Add(1)
			go func(i int, s helpStrategy) {
				defer wg.Done()
				t, z := runStrategy(ctx, s)
				results[i] = candidate{text: t, language: s.language, lines: strings.Count(t, "\n"), exitZero: z}
			}(i, s)
		}
		wg.Wait()
	}

	best := selectHelp(results)
	if best == -1 {
		return "", "", fmt.Errorf("no help found for %q", command)
	}
	return results[best].text, results[best].language, nil
}

// GetHelp returns the best available help text for command, trying the help
// forms in forms in precedence order and selecting per selectHelp. Strategies
// run concurrently. A non-zero exit code is not treated as an error if output
// was produced.
func GetHelp(ctx context.Context, command string, forms []string) (string, error) {
	text, _, err := bestHelp(ctx, command, forms, false)
	return text, err
}

// GetHelpWithLanguage is like GetHelp but runs the forms sequentially (stopping
// at the first clean success) and also returns the bat language hint ("help" or
// "man") so callers can syntax-highlight the output appropriately.
func GetHelpWithLanguage(ctx context.Context, command string, forms []string) (text, language string, err error) {
	return bestHelp(ctx, command, forms, true)
}

// ParseHelp sends help text to the LLM and returns the parsed tokens.
// command is the full invocation used to produce the help text (e.g. "git clone");
// it is included in the user message so the LLM can apply the rule about not
// re-emitting tokens whose names match path components of that command.
// The caller is responsible for capturing the help text via GetHelp first.
func ParseHelp(ctx context.Context, client LLMClient, model, command, helpText string) (*ParseResult, error) {
	if strings.TrimSpace(helpText) == "" {
		return nil, fmt.Errorf("empty help text")
	}

	userMsg := "Command: " + command + "\n\n" + helpText

	resp, err := client.Completion(ctx, anyllm.CompletionParams{
		Model: model,
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: SystemPrompt},
			{Role: anyllm.RoleUser, Content: userMsg},
		},
	})
	if err != nil {
		return nil, err
	}

	content, ok := resp.Choices[0].Message.Content.(string)
	if !ok {
		return nil, fmt.Errorf("unexpected LLM response type: %T", resp.Choices[0].Message.Content)
	}

	raw := ExtractJSON(content)

	// The LLM now returns {"usage": "...", "tokens": [...]}. Accept both the
	// new envelope format and a bare array for robustness.
	var envelope struct {
		Usage  string  `json:"usage"`
		Tokens []Token `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil || envelope.Tokens == nil {
		// Fall back to bare array (no usage).
		var tokens []Token
		if err2 := json.Unmarshal([]byte(raw), &tokens); err2 != nil {
			return nil, fmt.Errorf("invalid JSON: %w\n%s", err2, raw)
		}
		envelope.Tokens = tokens
	}

	return &ParseResult{Tokens: envelope.Tokens, Usage: envelope.Usage, Model: resp.Model}, nil
}

// ExtractJSON strips markdown code fences if the LLM wraps its JSON output in them.
func ExtractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.Index(s, "\n"); i >= 0 {
			s = s[i+1:]
		}
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
	}
	return strings.TrimSpace(s)
}
