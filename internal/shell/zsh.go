package shell

import (
	"io"
	"strings"
	"text/template"
)

const zshScript = `# replete shell integration for zsh
#
# To activate, add to your .zshrc:
#   eval "$(replete init)"

_replete_widget() {
  [[ -z "$BUFFER" ]] && return 1

  local output
  output=$(replete complete "$BUFFER" --cursor-position "$CURSOR" --raw 2>/dev/null)
  [[ $? -ne 0 || -z "$output" ]] && return 1

  local selected
  selected=$(printf '%s\n' "$output" | \
    fzf --ansi --reverse \
        --header="$BUFFER" --header-first --info=inline-right)
  [[ -z "$selected" ]] && return 0

  # Extract token name (everything before the separator).
  local name="${selected%%{{.Separator}}*}"

  # Insert the selection, replacing any partial token.
  if [[ "$BUFFER" == *" " ]]; then
    # Buffer ends with space: append directly.
    BUFFER="${BUFFER}${name} "
  elif [[ "$BUFFER" == *" "* ]]; then
    # Buffer has a space: replace the partial (last word).
    BUFFER="${BUFFER% *} ${name} "
  else
    # Single word (just the command): append with space.
    BUFFER="${BUFFER} ${name} "
  fi
  CURSOR=${#BUFFER}
  zle redisplay
}

zle -N _replete_widget
bindkey '{{.Hotkey}}' _replete_widget
`

type zshParams struct {
	Hotkey    string
	Separator string
}

// WriteZsh writes the zsh integration script to w with the given hotkey
// translated to zsh bindkey syntax.
func WriteZsh(w io.Writer, hotkey, separator string) error {
	t := template.Must(template.New("zsh").Parse(zshScript))
	return t.Execute(w, zshParams{Hotkey: TranslateHotkeyZsh(hotkey), Separator: separator})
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
