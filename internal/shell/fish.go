package shell

import (
	_ "embed"
	"io"
	"strings"
	"text/template"
)

//go:embed replete.fish
var fishScript string

type fishParams struct {
	Hotkey string
}

// WriteFish writes the fish integration script to w with the given hotkey
// translated to fish bind key syntax.
func WriteFish(w io.Writer, hotkey string) error {
	t := template.Must(template.New("fish").Parse(fishScript))
	return t.Execute(w, fishParams{Hotkey: TranslateHotkeyFish(hotkey)})
}

// TranslateHotkeyFish converts a generic hotkey name like "alt-h" to the
// fish bind key sequence like `\eh`. Fish uses the same ESC-prefix notation
// as most terminals send for Alt bindings.
func TranslateHotkeyFish(hotkey string) string {
	parts := strings.SplitN(strings.ToLower(hotkey), "-", 2)
	if len(parts) == 2 {
		switch parts[0] {
		case "alt", "option", "meta":
			return `\e` + parts[1]
		case "ctrl", "control":
			return `\c` + parts[1]
		}
	}
	return hotkey
}
