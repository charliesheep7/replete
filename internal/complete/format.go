package complete

import (
	"fmt"
	"io"

	"replete/internal/parser"
)

// WriteRaw writes tokens as lines suitable for piping to fzf.
// Each line is: name + separator + description
func WriteRaw(w io.Writer, tokens []parser.Token, separator string) {
	for _, tok := range tokens {
		fmt.Fprintf(w, "%s%s%s\n", tok.Name, separator, tok.Description)
	}
}
