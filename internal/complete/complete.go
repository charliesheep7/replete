package complete

import (
	"replete/internal/db"
	"replete/internal/parser"
)

// Complete returns the matching tokens for the given command line and cursor
// position, looked up in the provided database. Returns nil if no completions
// are available (exit condition, unknown command, or empty result).
func Complete(line string, cursor int, database *db.Database) []parser.Token {
	spec := ParseCmdline(line, cursor)
	if spec.Exit {
		return nil
	}

	entry, ok := database.Apps[spec.PrimaryCommand]
	if !ok {
		return nil
	}

	candidates := entry.Tokens

	// Walk the token tree following the search path.
	for _, step := range spec.SearchPath {
		descended := false
		for _, tok := range candidates {
			if tok.Type == "command" && matchesNameOrAlias(tok, step) {
				candidates = tok.Tokens
				descended = true
				break
			}
		}
		if !descended {
			return nil // search path element not found
		}
	}

	// If completing a partial token, filter by prefix.
	if spec.IsTokenCompletion {
		candidates = FilterTokens(candidates, spec.PartialToken)
	}

	if len(candidates) == 0 {
		return nil
	}

	return candidates
}

// matchesNameOrAlias checks if a token's name or any of its aliases matches
// the given name. Used during search path traversal so that alias-based
// navigation works (e.g. "ls" matching a command whose canonical name is "list").
func matchesNameOrAlias(tok parser.Token, name string) bool {
	if tok.Name == name {
		return true
	}
	for _, alias := range tok.Aliases {
		if alias == name {
			return true
		}
	}
	return false
}
