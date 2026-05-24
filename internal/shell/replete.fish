# replete shell integration for fish
#
# To activate, add to your config.fish:
#   replete init | source

function _replete_widget
    set -l line (commandline)
    set -l cursor (commandline -C)

    if test -z "$line"
        return
    end

    # 'replete pick' drives the whole interactive fzf picker itself and prints
    # the resulting command line on stdout. When the accepted token takes a
    # required argument, a second output line of the form SELECT:start:end is
    # appended so the widget can position the cursor at the placeholder.
    set -l result (replete pick $line --cursor-position $cursor --no-placeholder </dev/tty)
    set -l ret $status

    # Exit code 2 means replete could not find any help text. Open the man
    # page for the command.
    if test $ret -eq 2
        set -l cmd (string split ' ' -- $line)[1]
        man $cmd
        commandline -f repaint
        return
    end

    if test -n "$result"
        set -l buf_line $result[1]
        set -l meta_line ""
        if test (count $result) -gt 1
            set meta_line $result[2]
        end

        commandline -r -- $buf_line

        if string match -qr '^SELECT:([0-9]+):([0-9]+)$' -- $meta_line
            set -l start (string replace -r '^SELECT:([0-9]+):([0-9]+)$' '$1' -- $meta_line)
            commandline -C $start
        else
            commandline -C (string length -- $buf_line)
        end
    end

    commandline -f repaint
end

bind {{.Hotkey}} _replete_widget
bind --mode insert {{.Hotkey}} _replete_widget
