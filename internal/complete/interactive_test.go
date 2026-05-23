package complete

import (
	"testing"

	"replete/internal/parser"
)

func TestPlaceholderSuffix(t *testing.T) {
	arg := func(name string, required bool, sep string) parser.Argument {
		if sep == "" {
			sep = "either"
		}
		return parser.Argument{Name: name, Required: required, Separator: sep}
	}

	cases := []struct {
		name      string
		prefix    string
		insert    string
		tok       *parser.Token
		wantSuf   string
		wantStart int
		wantEnd   int
	}{
		{
			name:   "nil token",
			prefix: "git ", insert: "--flag", tok: nil,
		},
		{
			name:   "flag — no placeholder",
			prefix: "git ", insert: "--verbose",
			tok:    &parser.Token{Type: "flag", Name: "--verbose"},
		},
		{
			name:   "command — no placeholder",
			prefix: "git ", insert: "clone",
			tok:    &parser.Token{Type: "command", Name: "clone"},
		},
		{
			name:   "option with only optional args — no placeholder",
			prefix: "fzf ", insert: "--multi",
			tok: &parser.Token{Type: "option", Name: "--multi",
				Arguments: []parser.Argument{arg("MAX", false, "=")}},
		},
		{
			name:   "argument token bare name",
			prefix: "git clone ", insert: "repository",
			tok:      &parser.Token{Type: "argument", Name: "repository", Required: true},
			wantSuf:  "",
			wantStart: len("git clone "),
			wantEnd:   len("git clone ") + len("repository"),
		},
		{
			name:   "argument token pre-bracketed name",
			prefix: "llm logs ", insert: "[ID]",
			tok:      &parser.Token{Type: "argument", Name: "[ID]", Required: false},
			wantSuf:  "",
			wantStart: len("llm logs "),
			wantEnd:   len("llm logs ") + len("[ID]"),
		},
		{
			name:   "argument token with ellipsis",
			prefix: "bat ", insert: "[FILE]...",
			tok:      &parser.Token{Type: "argument", Name: "[FILE]..."},
			wantSuf:  "",
			wantStart: len("bat "),
			wantEnd:   len("bat ") + len("[FILE]..."),
		},
		{
			name:   "option required arg space/either separator",
			prefix: "ruff ", insert: "--output-format",
			tok: &parser.Token{Type: "option", Name: "--output-format",
				Arguments: []parser.Argument{arg("FORMAT", true, "either")}},
			wantSuf:   " <FORMAT>",
			wantStart: len("ruff ") + len("--output-format") + 1,
			wantEnd:   len("ruff ") + len("--output-format") + 1 + len("<FORMAT>"),
		},
		{
			name:   "option required arg space separator",
			prefix: "just ", insert: "--set",
			tok: &parser.Token{Type: "option", Name: "--set",
				Arguments: []parser.Argument{arg("VARIABLE", true, "space"), arg("VALUE", true, "space")}},
			wantSuf:   " <VARIABLE>",
			wantStart: len("just ") + len("--set") + 1,
			wantEnd:   len("just ") + len("--set") + 1 + len("<VARIABLE>"),
		},
		{
			name:   "option required arg equals separator",
			prefix: "fzf ", insert: "--scheme",
			tok: &parser.Token{Type: "option", Name: "--scheme",
				Arguments: []parser.Argument{arg("SCHEME", true, "=")}},
			wantSuf:   "=<SCHEME>",
			wantStart: len("fzf ") + len("--scheme") + 1,
			wantEnd:   len("fzf ") + len("--scheme") + 1 + len("<SCHEME>"),
		},
		{
			name:   "option required arg concat separator",
			prefix: "vim ", insert: "-p",
			tok: &parser.Token{Type: "option", Name: "-p",
				Arguments: []parser.Argument{arg("N", true, "concat")}},
			wantSuf:   "<N>",
			wantStart: len("vim ") + len("-p"),
			wantEnd:   len("vim ") + len("-p") + len("<N>"),
		},
		{
			name:   "option required arg via alias",
			prefix: "ruff ", insert: "-o", // alias for --output-format
			tok: &parser.Token{Type: "option", Name: "--output-format", Aliases: []string{"-o"},
				Arguments: []parser.Argument{arg("FORMAT", true, "either")}},
			wantSuf:   " <FORMAT>",
			wantStart: len("ruff ") + len("-o") + 1,
			wantEnd:   len("ruff ") + len("-o") + 1 + len("<FORMAT>"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			suf, start, end := placeholderSuffix(tc.prefix, tc.insert, tc.tok)
			if suf != tc.wantSuf || start != tc.wantStart || end != tc.wantEnd {
				t.Errorf("placeholderSuffix(%q, %q, tok):\n  got  suffix=%q start=%d end=%d\n  want suffix=%q start=%d end=%d",
					tc.prefix, tc.insert, suf, start, end, tc.wantSuf, tc.wantStart, tc.wantEnd)
			}
		})
	}
}
