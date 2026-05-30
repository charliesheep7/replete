package parser

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Crawler recursively parses CLI help trees using an LLM.
type Crawler struct {
	Client LLMClient
	Model  string
	Sem    chan struct{} // limits concurrent LLM calls

	// HelpForms is the ordered help-form precedence used to fetch help text
	// (e.g. ["--help", "-h", "help", "man"]). Empty means use the package
	// default order.
	HelpForms []string

	// ResolvedModel is the actual model name returned by the API on the
	// first successful parse. It is set once and safe to read after
	// BuildTree/Crawl returns.
	resolvedModel string
	resolvedOnce  sync.Once

	// OnParsing is called just before sending help text to the LLM.
	// helpLines is the line count of the captured help text.
	OnParsing func(command string, helpLines int)

	// OnSaved is called after a successful LLM parse.
	// resultCount is the number of tokens returned.
	OnSaved func(command string, resultCount int)

	// OnFound is called when subcommands are discovered in a parse result.
	OnFound func(command string, subcommands []string)
}

// ResolvedModel returns the actual model name from the API, or "" if not yet set.
func (c *Crawler) ResolvedModel() string {
	return c.resolvedModel
}

// parseOne captures a command's help text, fires the OnParsing callback,
// sends it to the LLM (under the semaphore), and fires OnSaved.
// Returns the parsed tokens, the raw help text, and the usage synopsis.
func (c *Crawler) parseOne(ctx context.Context, command string) ([]Token, string, string, error) {
	helpText, err := GetHelp(ctx, command, c.HelpForms)
	if err != nil {
		return nil, "", "", fmt.Errorf("getting help for %q: %w", command, err)
	}

	helpLines := strings.Count(helpText, "\n")
	if c.OnParsing != nil {
		c.OnParsing(command, helpLines)
	}

	// Acquire semaphore for the LLM call.
	select {
	case c.Sem <- struct{}{}:
	case <-ctx.Done():
		return nil, helpText, "", ctx.Err()
	}

	result, err := ParseHelp(ctx, c.Client, c.Model, command, helpText)
	<-c.Sem

	if err != nil {
		return nil, helpText, "", fmt.Errorf("parsing %q: %w", command, err)
	}

	if result.Model != "" {
		c.resolvedOnce.Do(func() { c.resolvedModel = result.Model })
	}

	if c.OnSaved != nil {
		c.OnSaved(command, len(result.Tokens))
	}

	return result.Tokens, helpText, result.Usage, nil
}

// Crawl parses the help for command and recursively processes any subcommands
// found in the output, up to depth levels deep. A depth of -1 means unlimited;
// 0 means parse this level only without recursing.
//
// Returns the token list, the raw help text, and the usage synopsis for command.
// Each command token in the returned list has its own Usage set from its help page.
//
// The semaphore in Crawler.Sem is shared across all goroutines spawned during
// the entire recursive tree walk, ensuring a global cap on concurrent LLM calls.
func (c *Crawler) Crawl(ctx context.Context, command string, depth int) ([]Token, string, string, error) {
	tokens, rawHelp, usage, err := c.parseOne(ctx, command)
	if err != nil {
		return nil, rawHelp, "", err
	}

	if depth == 0 {
		return tokens, rawHelp, usage, nil
	}

	// Collect subcommands.
	var subs []*Token
	for i := range tokens {
		if tokens[i].Type == "command" {
			subs = append(subs, &tokens[i])
		}
	}
	if len(subs) == 0 {
		return tokens, rawHelp, usage, nil
	}

	// Build a set of all token names already in the command path so we can
	// detect loops before they start. A subcommand whose name already appears
	// in the path (e.g. "pi remove remove", "uv add add") would either produce
	// identical help text or diverge into an unbounded tree — either way it's
	// wrong and we skip it.
	pathNames := make(map[string]bool)
	for _, p := range strings.Fields(command) {
		pathNames[p] = true
	}

	var validSubs []*Token
	for _, tok := range subs {
		if pathNames[tok.Name] {
			fmt.Fprintf(os.Stderr, "  \033[33mSkipping\033[0m %s %s (loop detected)\n", command, tok.Name)
			continue
		}
		validSubs = append(validSubs, tok)
	}

	if c.OnFound != nil {
		names := make([]string, len(validSubs))
		for i, s := range validSubs {
			names[i] = s.Name
		}
		c.OnFound(command, names)
	}

	nextDepth := depth
	if depth > 0 {
		nextDepth = depth - 1
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var warnings []string

	for _, tok := range validSubs {
		wg.Add(1)
		go func(tok *Token) {
			defer wg.Done()
			subCmd := command + " " + tok.Name
			subTokens, _, subUsage, err := c.Crawl(ctx, subCmd, nextDepth)
			if err != nil {
				mu.Lock()
				warnings = append(warnings, fmt.Sprintf("%s: %v", subCmd, err))
				mu.Unlock()
				return
			}
			tok.Usage = subUsage
			tok.Tokens = subTokens
		}(tok)
	}

	wg.Wait()

	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "  \033[31mWarning\033[0m %s\n", w)
	}

	return tokens, rawHelp, usage, nil
}

// BuildTree builds the full token tree for a command. If command contains
// subcommands (e.g. "llm prompt"), the intermediate levels are parsed at depth 0
// and only the deepest level is crawled recursively. The result is the complete
// token tree rooted at the primary command.
//
// Returns the token tree and the usage synopsis for the root command.
func (c *Crawler) BuildTree(ctx context.Context, command string, depth int) ([]Token, string, error) {
	parts := strings.Fields(command)

	// Single command: full recursive crawl.
	if len(parts) == 1 {
		tokens, _, usage, err := c.Crawl(ctx, command, depth)
		return tokens, usage, err
	}

	// Multi-part: parse each intermediate level at depth 0, then crawl the leaf.
	levels := make([][]Token, len(parts)-1)
	var rootUsage string
	for i := 0; i < len(parts)-1; i++ {
		cmd := strings.Join(parts[:i+1], " ")
		tokens, _, usage, err := c.parseOne(ctx, cmd)
		if err != nil {
			return nil, "", err
		}
		levels[i] = tokens
		if i == 0 {
			rootUsage = usage
		}
	}

	// Crawl the full command recursively.
	leafTokens, _, leafUsage, err := c.Crawl(ctx, command, depth)
	if err != nil {
		return nil, "", err
	}

	// Chain from bottom up: attach each level's result to its parent.
	currentTokens := leafTokens
	currentUsage := leafUsage
	for i := len(parts) - 1; i >= 1; i-- {
		subName := parts[i]
		parentTokens := levels[i-1]
		found := false
		for j := range parentTokens {
			if parentTokens[j].Name == subName && parentTokens[j].Type == "command" {
				parentTokens[j].Tokens = currentTokens
				parentTokens[j].Usage = currentUsage
				found = true
				break
			}
		}
		if !found {
			return nil, "", fmt.Errorf("subcommand %q not found in %s help output", subName, strings.Join(parts[:i], " "))
		}
		currentTokens = parentTokens
		currentUsage = ""
	}

	return levels[0], rootUsage, nil
}
