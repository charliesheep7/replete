package shell

import (
	_ "embed"
	"io"
	"strings"
	"text/template"
)

//go:embed replete.zsh
var zshScript string

type zshParams struct {
	Hotkey string
}

// WriteZsh writes the zsh integration script to w with the given hotkey
// translated to zsh bindkey syntax.
func WriteZsh(w io.Writer, hotkey string) error {
	t := template.Must(template.New("zsh").Parse(zshScript))
	return t.Execute(w, zshParams{Hotkey: TranslateHotkeyZsh(hotkey)})
}

// TranslateHotkeyZsh converts a generic hotkey name like "alt-h" to the
// zsh bindkey escape sequence like "\eh".
func TranslateHotkeyZsh(hotkey string) string {
	parts := strings.SplitN(strings.ToLower(hotkey), "-", 2)
	if len(parts) == 2 {
		switch parts[0] {
		case "alt", "option", "meta":
			return `\e` + parts[1]
		case "ctrl", "control":
			return `^` + strings.ToUpper(parts[1])
		}
	}
	return hotkey
}
