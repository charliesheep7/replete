package complete

import (
	"strings"

	"replete/internal/parser"
)

// Filter returns elements of matches whose value starts with partial,
// excluding exact matches. If partial is empty, all matches are returned.
func Filter(matches []string, partial string) []string {
	if partial == "" {
		result := make([]string, len(matches))
		copy(result, matches)
		return result
	}
	result := make([]string, 0)
	for _, m := range matches {
		if strings.HasPrefix(m, partial) && m != partial {
			result = append(result, m)
		}
	}
	return result
}

// FilterTokens returns tokens whose Name starts with partial,
// excluding exact matches. If partial is empty, all tokens are returned.
func FilterTokens(tokens []parser.Token, partial string) []parser.Token {
	if partial == "" {
		return tokens
	}
	var result []parser.Token
	for _, t := range tokens {
		if strings.HasPrefix(t.Name, partial) && t.Name != partial {
			result = append(result, t)
		}
	}
	return result
}
