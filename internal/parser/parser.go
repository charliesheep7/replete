package parser

import (
	"bytes"
	"context"
	"encoding/json"
	_ "embed"
	"fmt"
	"os/exec"
	"strings"
	"time"

	anyllm "github.com/mozilla-ai/any-llm-go"
)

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

// GetHelp runs "<command> --help" and returns the combined stdout+stderr output.
// A non-zero exit code is not treated as an error if output was produced, since
// many CLI tools exit non-zero when invoked with --help.
func GetHelp(ctx context.Context, command string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	parts := strings.Fields(command)
	args := append(parts[1:], "--help")
	cmd := exec.CommandContext(ctx, parts[0], args...)

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	if buf.Len() > 0 {
		return buf.String(), nil
	}
	if err != nil {
		return "", fmt.Errorf("running %s --help: %w", command, err)
	}
	return "", nil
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
