package complete

import (
	"bytes"
	"os"
	"os/exec"
	"strings"

	"replete/internal/db"
	"replete/internal/parser"
)

// Pick runs an interactive fzf-driven completion loop over the command line in
// `line` (cursor at `cursor`, -1 meaning end of line) and returns the resulting
// command-line string.
//
// Unlike a plain `complete` call, Pick owns the whole interaction: it spawns
// fzf itself, reads the key the user pressed, and drills into subcommands when
// they press Tab — all in Go. This keeps the shell integration trivial: the
// widget only has to capture stdout and swap it into the buffer.
//
// An empty return value means "leave the buffer unchanged": the user cancelled
// (Esc/Ctrl-C), or there was nothing to complete.
func Pick(line string, cursor int, database *db.Database, separator string) (string, error) {
	if cursor < 0 || cursor > len(line) {
		cursor = len(line)
	}

	spec := ParseCmdline(line, cursor)
	if spec.Exit {
		return "", nil
	}

	candidates := Complete(line, cursor, database)
	if candidates == nil {
		return "", nil
	}

	head := line[:cursor]
	tail := line[cursor:]

	// base is the command line with any partial trailing token stripped and a
	// single trailing space — the insertion point for selected tokens.
	base := head
	if spec.IsTokenCompletion {
		base = strings.TrimSuffix(base, spec.PartialToken)
	}
	if !strings.HasSuffix(base, " ") {
		base += " "
	}

	// prefix grows as the user drills into subcommands; it always ends with a
	// space.
	prefix := base
	for {
		key, name, ok := pickOne(candidates, prefix, separator)
		if !ok {
			return "", nil // cancelled
		}

		tok := tokenByName(candidates, name)

		// Tab on a subcommand drills one level deeper into its help.
		if key == "tab" && tok != nil && tok.Type == "command" {
			drilled := prefix + name + " "
			next := Complete(drilled, -1, database)
			if next != nil {
				prefix = drilled
				candidates = next
				continue
			}
			// Subcommand has no deeper entries: accept it as-is.
			return drilled + tail, nil
		}

		// Enter, or Tab on a flag/option/argument: accept and finish.
		return prefix + name + " " + tail, nil
	}
}

// pickOne shows a single fzf screen for the given tokens and returns the key
// the user pressed ("tab" or "enter") and the selected token's name. ok is
// false if the user cancelled or fzf failed.
func pickOne(tokens []parser.Token, prefix, separator string) (key, name string, ok bool) {
	var list bytes.Buffer
	WriteRaw(&list, tokens, separator)

	cmd := exec.Command("fzf",
		"--ansi", "--reverse", "--no-sort",
		"--prompt", prefix+"> ",
		"--header", "Enter: accept   Tab: drill into subcommand   Esc: cancel",
		"--header-first", "--info=inline-right",
		"--expect=tab,enter",
	)
	cmd.Stdin = bytes.NewReader(colorize(list.Bytes()))
	cmd.Stderr = os.Stderr // fzf renders its UI here

	out, err := cmd.Output()
	if err != nil {
		return "", "", false
	}

	// With --expect, fzf prints the pressed key on the first line and the
	// selected item on the second.
	lines := strings.SplitN(strings.TrimRight(string(out), "\n"), "\n", 2)
	if len(lines) < 2 {
		return "", "", false
	}
	key = strings.TrimSpace(lines[0])

	name = lines[1]
	if i := strings.Index(name, separator); i >= 0 {
		name = name[:i]
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", false
	}
	return key, name, true
}

// colorize syntax-highlights the fzf list by piping it through bat. fzf is run
// with --ansi, so the resulting escape codes render as colors and are stripped
// back out of the selection it reports. If bat is missing or fails, the input
// is returned unchanged so the picker still works (just uncolored).
//
// --wrap=never is essential: bat otherwise wraps long descriptions onto extra
// lines, which fzf would then present as separate, bogus entries.
func colorize(list []byte) []byte {
	cmd := exec.Command("bat", "-l", "help",
		"--color=always", "--paging=never", "--style=plain", "--wrap=never")
	cmd.Stdin = bytes.NewReader(list)
	out, err := cmd.Output()
	if err != nil {
		return list
	}
	return out
}

// tokenByName returns the token with the given canonical name, or nil.
func tokenByName(tokens []parser.Token, name string) *parser.Token {
	for i := range tokens {
		if tokens[i].Name == name {
			return &tokens[i]
		}
	}
	return nil
}
