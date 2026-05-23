# replete shell integration for zsh
#
# To activate, add to your .zshrc:
#   eval "$(replete init)"

_replete_widget() {
  [[ -z "$BUFFER" ]] && return

  # 'replete pick' drives the whole interactive fzf picker itself (drilling
  # into subcommands on Tab) and prints the resulting command line on stdout.
  # When the accepted token takes a required argument, a second output line of
  # the form SELECT:start:end is appended so the widget can highlight the
  # placeholder for immediate replacement.
  local result
  result=$(replete pick "$BUFFER" --cursor-position "$CURSOR" </dev/tty)
  local ret=$?

  # Exit code 2 means replete has no help tree for this command. Fall back to
  # zsh's native help widget (run-help, normally aliased to man) so the hotkey
  # still does something useful for unknown commands.
  if (( ret == 2 )); then
    zle run-help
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

    BUFFER="$buf_line"
    CURSOR=${#BUFFER}

    if [[ -n "$meta_line" && "$meta_line" =~ '^SELECT:([0-9]+):([0-9]+)$' ]]; then
      MARK=$match[1]
      CURSOR=$match[2]
      REGION_ACTIVE=1

      # One-shot override: on the first printable keypress, kill the selected
      # placeholder and replace it with the typed character.
      _replete_replace_placeholder() {
        REGION_ACTIVE=0
        zle kill-region
        zle -A .self-insert self-insert
        if [[ ${#KEYS} -eq 1 ]]; then
          zle .self-insert
        fi
      }
      zle -N self-insert _replete_replace_placeholder
    fi
  fi

  zle reset-prompt
}

zle -N _replete_widget
bindkey '{{.Hotkey}}' _replete_widget
