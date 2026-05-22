package complete

import (
	"fmt"
	"io"
	"strings"

	"replete/internal/parser"
)

// displayLabel builds the label portion of the fzf line (before the separator).
//
// Commands and positional arguments show only their name. Flags and options
// additionally show comma-separated short aliases before the full name and
// POSIX argument notation after it (<NAME> required, [NAME] optional).
func displayLabel(tok parser.Token) string {
	switch tok.Type {
	case "command", "argument":
		return tok.Name
	default:
		var b strings.Builder
		for _, a := range tok.Aliases {
			b.WriteString(a)
			b.WriteString(", ")
		}
		b.WriteString(tok.Name)
		for _, a := range tok.Arguments {
			if a.Required {
				b.WriteString(" <")
				b.WriteString(a.Name)
				b.WriteString(">")
			} else if a.Separator == "=" {
				b.WriteString("[=")
				b.WriteString(a.Name)
				b.WriteString("]")
			} else {
				b.WriteString(" [")
				b.WriteString(a.Name)
				b.WriteString("]")
			}
		}
		return b.String()
	}
}

// WriteRaw writes tokens as lines for piping to fzf. Each line has two
// tab-separated fields:
//
//  1. label + separator + description [+ " [env: VAR=]" if present]
//  2. The canonical token name (hidden via fzf's --with-nth=1)
//
// Keeping the canonical name at the end means bat sees natural help-text
// content in field 1 and colorizes it correctly.
func WriteRaw(w io.Writer, tokens []parser.Token, separator string) {
	for _, tok := range tokens {
		env := ""
		if tok.Env != "" {
			env = " [env: " + tok.Env + "=]"
		}
		fmt.Fprintf(w, "%s%s%s%s\t%s\n", displayLabel(tok), separator, tok.Description, env, tok.Name)
	}
}
