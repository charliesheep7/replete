package shell

import (
	_ "embed"
	"io"
	"strings"
	"text/template"
)

//go:embed replete.bash
var bashScript string

type bashParams struct {
	Hotkey string
}

// WriteBash writes the bash integration script to w with the given hotkey
// translated to bash bind key syntax.
func WriteBash(w io.Writer, hotkey string) error {
	t := template.Must(template.New("bash").Parse(bashScript))
	return t.Execute(w, bashParams{Hotkey: TranslateHotkeyBash(hotkey)})
}

// TranslateHotkeyBash converts a generic hotkey name like "alt-h" to the
// bash bind key sequence like `\eh`. Alt/Meta bindings use the ESC-prefix
// form (\e) rather than readline's \M- notation, because \M- requires
// meta-flag to be on in inputrc and many setups don't have that configured;
// terminals universally send ESC+key for Alt regardless.
func TranslateHotkeyBash(hotkey string) string {
	parts := strings.SplitN(strings.ToLower(hotkey), "-", 2)
	if len(parts) == 2 {
		switch parts[0] {
		case "alt", "option", "meta":
			return `\e` + parts[1]
		case "ctrl", "control":
			return `\C-` + parts[1]
		}
	}
	return hotkey
}
