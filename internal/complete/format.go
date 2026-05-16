package complete

import (
	"fmt"
	"io"

	"replete/internal/parser"
)

// WriteRaw writes tokens as tab-separated lines suitable for piping to fzf.
// Format: name\tcolored_type\tdescription
func WriteRaw(w io.Writer, tokens []parser.Token) {
	for _, tok := range tokens {
		fmt.Fprintf(w, "%s\t%s\t%s\n", tok.Name, colorType(tok.Type), tok.Description)
	}
}

func colorType(typ string) string {
	switch typ {
	case "command":
		return "\033[36m" + typ + "\033[0m" // cyan
	case "flag":
		return "\033[34m" + typ + "\033[0m" // blue
	case "option":
		return "\033[35m" + typ + "\033[0m" // magenta
	case "argument":
		return "\033[33m" + typ + "\033[0m" // yellow
	default:
		return typ
	}
}
