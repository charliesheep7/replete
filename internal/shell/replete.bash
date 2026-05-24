# replete shell integration for bash
#
# To activate, add to your .bashrc:
#   eval "$(replete init)"

# bind only works in interactive shells; bail out silently otherwise.
[[ $- == *i* ]] || return

# bind -x requires bash 4+; macOS ships bash 3.2 which lacks it.
if (( BASH_VERSINFO[0] < 4 )); then
  echo "replete: bash integration requires bash 4+ (you have ${BASH_VERSION})" >&2
  echo "replete: install a newer bash with: brew install bash" >&2
  return 1
fi

_replete_widget() {
  [[ -z "$READLINE_LINE" ]] && return

  # 'replete pick' drives the whole interactive fzf picker itself (drilling
  # into subcommands on Tab) and prints the resulting command line on stdout.
  # When the accepted token takes a required argument, a second output line of
  # the form SELECT:start:end is appended so the widget can position the cursor
  # at the placeholder for immediate replacement.
  local result
  result=$(replete pick "$READLINE_LINE" --cursor-position "$READLINE_POINT" --no-placeholder </dev/tty)
  local ret=$?

  # Exit code 2 means replete could not find any help text. Queue a man
  # invocation in the buffer so the user can confirm it with Enter.
  if (( ret == 2 )); then
    local cmd="${READLINE_LINE%% *}"
    READLINE_LINE="man $cmd"
    READLINE_POINT=${#READLINE_LINE}
    return
  fi

  if [[ -n "$result" ]]; then
    local buf_line meta_line
    if [[ "$result" == *$'\n'* ]]; then
      buf_line="${result%%$'\n'*}"
      meta_line="${result#*$'\n'}"
    else
      buf_line="$result"
      meta_line=""
    fi

    READLINE_LINE="$buf_line"

    if [[ -n "$meta_line" && "$meta_line" =~ ^SELECT:([0-9]+):([0-9]+)$ ]]; then
      # Bash readline has no region-highlight API; position the cursor at the
      # start of the placeholder so the user can type over it immediately.
      READLINE_POINT="${BASH_REMATCH[1]}"
    else
      READLINE_POINT=${#READLINE_LINE}
    fi
  fi
}

# Bind explicitly into the emacs and vi-insert keymaps so the binding works
# regardless of which readline editing mode the user has set.
bind -m emacs -x '"{{.Hotkey}}": _replete_widget'
bind -m vi-insert -x '"{{.Hotkey}}": _replete_widget'

