package shell

import (
	_ "embed"
	"io"
	"strings"
	"text/template"
)

//go:embed replete.ps1
var pwshScript string

type pwshParams struct {
	Hotkey string
}

// WritePwsh writes the PowerShell integration script to w with the given
// hotkey translated to PSReadLine key syntax.
func WritePwsh(w io.Writer, hotkey string) error {
	t := template.Must(template.New("pwsh").Parse(pwshScript))
	return t.Execute(w, pwshParams{Hotkey: TranslateHotkeyPwsh(hotkey)})
}

// TranslateHotkeyPwsh converts a generic hotkey name like "alt-h" to the
// PSReadLine Set-PSReadLineKeyHandler key format like "Alt+h".
func TranslateHotkeyPwsh(hotkey string) string {
	parts := strings.SplitN(strings.ToLower(hotkey), "-", 2)
	if len(parts) == 2 {
		switch parts[0] {
		case "alt", "option", "meta":
			return "Alt+" + parts[1]
		case "ctrl", "control":
			return "Ctrl+" + parts[1]
		}
	}
	return hotkey
}
