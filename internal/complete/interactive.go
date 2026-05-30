package complete

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"unicode"

	"replete/internal/db"
	"replete/internal/parser"
)

// PickOptions holds the user-tunable settings for the interactive picker.
//
// Only cosmetic options are exposed here. The load-bearing flags the picker
// depends on — fzf's --ansi/--expect/--prompt and bat's
// --color=always/--paging=never/--wrap=never — are applied unconditionally in
// code and cannot be overridden, so a bad config can't break the picker.
type PickOptions struct {
	// Separator divides the token name from its description in each fzf row.
	Separator string
	// FzfOptions are extra arguments passed to fzf (e.g. --reverse, --header).
	FzfOptions []string
	// BatOptions are extra arguments passed to bat (e.g. --language, --style).
	BatOptions []string
	// HelpForms is the ordered help-form precedence used by the live fallback
	// picker to fetch help text. Empty means use the package default order.
	HelpForms []string
	// NoPlaceholder suppresses argument placeholder insertion and SELECT:
	// metadata. Use this for shells that cannot highlight a region (bash, fish).
	NoPlaceholder bool
}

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
func Pick(line string, cursor int, database *db.Database, opts PickOptions) (string, error) {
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
		usage := LookupUsage(prefix, database)
		key, canonName, ok := pickOne(candidates, prefix, usage, opts)
		if !ok {
			// Esc/cancel: if the user drilled into subcommands via Tab, preserve
			// the accumulated prefix rather than discarding everything.
			if prefix != base {
				return prefix + tail, nil
			}
			return "", nil
		}

		tok := tokenByName(candidates, canonName)

		// Tab on a subcommand drills one level deeper into its help.
		if key == "tab" && tok != nil && tok.Type == "command" {
			drilled := prefix + canonName + " "
			next := Complete(drilled, -1, database)
			if next != nil {
				prefix = drilled
				candidates = next
				continue
			}
			// Subcommand has no deeper entries: accept it as-is.
			return drilled + tail, nil
		}

		// For flags and options, prefer the first (shortest) alias so that
		// e.g. selecting "--allow-insecure-host" inserts "-i" instead.
		insertName := canonName
		if tok != nil && tok.Type != "command" && len(tok.Aliases) > 0 {
			insertName = tok.Aliases[0]
		}

		// If the selected token's first required argument has a constrained
		// set of accepted values, run a second fzf over those values and
		// splice the chosen one in directly — no placeholder needed.
		// Esc/cancel falls through to the normal placeholder path below.
		if arg, sep, ok := enumArg(tok); ok {
			head := prefix + insertName + sep
			if val, picked := pickEnumValue(arg.Values, head+"> ", insertName, opts); picked {
				if tok.Type == "argument" {
					return prefix + val + " " + tail, nil
				}
				return head + val + " " + tail, nil
			}
		}

		// Enter, or Tab on a flag/option/argument: accept and finish.
		// When the token takes a required argument, append a placeholder and
		// return selection offsets so the shell widget can highlight it.
		if !opts.NoPlaceholder {
			suf, selStart, selEnd := placeholderSuffix(prefix, insertName, tok)
			if selEnd > selStart {
				return fmt.Sprintf("%s\nSELECT:%d:%d",
					prefix+insertName+suf+" "+tail, selStart, selEnd), nil
			}
		}
		return prefix + insertName + " " + tail, nil
	}
}

// pickOne shows a single fzf screen for the given tokens and returns the key
// the user pressed ("tab" or "enter") and the selected token's name. ok is
// false if the user cancelled or fzf failed.
//
// usage is the synopsis string for the current command level. When non-empty it
// is injected as the fzf header (overriding any --header in fzf_options, since
// it is appended after). When empty the user's configured header (if any) shows
// as the fallback.
func pickOne(tokens []parser.Token, prefix, usage string, opts PickOptions) (key, name string, ok bool) {
	var list bytes.Buffer
	WriteRaw(&list, tokens, opts.Separator)

	// --ansi (for bat colors), --expect (the key protocol), --delimiter/--with-nth
	// (to hide the canonical name in field 1 while keeping it in the output for
	// extraction), and --prompt are required by the picker; user-tunable extras follow.
	args := []string{
		"--ansi", "--expect=tab,enter",
		"--delimiter=\t", "--with-nth=1",
		"--prompt", prefix + "> ",
	}
	args = append(args, opts.FzfOptions...)
	// Inject the usage string as the fzf header after fzf_options so it takes
	// precedence over any static --header the user has configured.
	if usage != "" {
		args = append(args, "--header-first", "--header", usage)
	}

	cmd := exec.Command("fzf", args...)
	cmd.Stdin = bytes.NewReader(colorize(list.Bytes(), opts.BatOptions))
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

	// The canonical name is the hidden last field (after the tab); fzf returns
	// the full original line even though --with-nth=1 hides it from display.
	name = lines[1]
	if i := strings.LastIndex(name, "\t"); i >= 0 {
		name = name[i+1:]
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
// --color=always, --paging=never and --wrap=never are applied unconditionally:
// without them bat would emit no color when piped, hang on a pager, or wrap
// long descriptions onto extra lines that fzf would show as bogus entries.
// batOptions supplies the user-tunable extras (language, style, ...).
func colorize(list []byte, batOptions []string) []byte {
	args := append([]string{}, batOptions...)
	args = append(args, "--color=always", "--paging=never", "--wrap=never")

	cmd := exec.Command("bat", args...)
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

// ansiRE matches ANSI escape sequences (e.g. color codes from bat output).
var ansiRE = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// FallbackPick is called when the primary command has no entry in the database.
// It fetches the best available help text for the command, displays it via
// bat+fzf, and extracts the first flag, option, or subcommand from the selected
// line to insert into the command buffer.
//
// Tab on a subcommand-like token drills deeper (re-fetches help for the
// expanded command path), mirroring the behaviour of the regular Pick loop.
// Esc preserves any subcommand prefix accumulated via Tab, or cancels entirely
// if no drilling has occurred. An empty return leaves the buffer unchanged.
func FallbackPick(ctx context.Context, line string, cursor int, opts PickOptions) (string, error) {
	if cursor < 0 || cursor > len(line) {
		cursor = len(line)
	}

	spec := ParseCmdline(line, cursor)
	if spec.Exit {
		return "", nil
	}

	// command grows as the user drills; prefix is its command-line counterpart.
	command := spec.PrimaryCommand
	if len(spec.SearchPath) > 0 {
		command += " " + strings.Join(spec.SearchPath, " ")
	}

	head := line[:cursor]
	tail := line[cursor:]
	if spec.IsTokenCompletion {
		head = strings.TrimSuffix(head, spec.PartialToken)
	}
	if !strings.HasSuffix(head, " ") {
		head += " "
	}
	base := head
	prefix := head

	for {
		text, lang, err := parser.GetHelpWithLanguage(ctx, command, opts.HelpForms)
		if err != nil || strings.TrimSpace(text) == "" {
			// Can't get help at this level; return whatever was accumulated.
			if prefix != base {
				return prefix + tail, nil
			}
			return "", err
		}

		// Colorize through bat.
		batArgs := append([]string{"-l", lang}, opts.BatOptions...)
		batArgs = append(batArgs, "--color=always", "--paging=never", "--wrap=never")
		batCmd := exec.Command("bat", batArgs...)
		batCmd.Stdin = strings.NewReader(text)
		colored, err := batCmd.Output()
		if err != nil {
			colored = []byte(text)
		}

		fzfArgs := []string{"--ansi", "--expect=tab,enter", "--prompt", command + " (help)> "}
		fzfArgs = append(fzfArgs, opts.FzfOptions...)
		fzfCmd := exec.Command("fzf", fzfArgs...)
		fzfCmd.Stdin = bytes.NewReader(colored)
		fzfCmd.Stderr = os.Stderr

		out, err := fzfCmd.Output()
		if err != nil {
			// User cancelled; preserve any accumulated subcommand prefix.
			if prefix != base {
				return prefix + tail, nil
			}
			return "", nil
		}

		rawLines := strings.SplitN(strings.TrimRight(string(out), "\n"), "\n", 2)
		if len(rawLines) < 2 {
			return "", nil
		}
		key := strings.TrimSpace(rawLines[0])
		token := extractToken(rawLines[1])
		if token == "" {
			return "", nil
		}

		// Tab on a bare subcommand word: drill one level deeper.
		if key == "tab" && isSubcmdToken(token) {
			command += " " + token
			prefix += token + " "
			continue
		}

		// Enter (or Tab on a flag/option/placeholder): accept and finish.
		return prefix + token + " " + tail, nil
	}
}

// extractToken scans a raw help-text line (possibly containing ANSI codes) and
// returns the first token that looks like a CLI argument: a long flag (--foo),
// a short flag (-v), an angle-bracket placeholder (<FILE>), or a bare lowercase
// subcommand word. Returns "" when nothing recognisable is found.
func extractToken(line string) string {
	line = strings.TrimSpace(ansiRE.ReplaceAllString(line, ""))
	if line == "" {
		return ""
	}

	// Split on whitespace and common punctuation delimiters.
	fields := strings.FieldsFunc(line, func(r rune) bool {
		return r == ' ' || r == '\t' || r == ',' || r == ';' ||
			r == '|' || r == '"' || r == '\''
	})

	for _, f := range fields {
		// Strip surrounding brackets/parens that don't carry meaning here.
		f = strings.Trim(f, "[](){}.")
		if f == "" {
			continue
		}
		// Long flag: --foo or --foo-bar
		if strings.HasPrefix(f, "--") && len(f) > 2 {
			return f
		}
		// Short flag: -v, -1, etc. (dash + single non-dash char)
		if len(f) == 2 && f[0] == '-' && f[1] != '-' {
			return f
		}
		// Angle-bracket placeholder: <FILE>, <COMMAND>, etc.
		if len(f) > 2 && f[0] == '<' && f[len(f)-1] == '>' {
			return f
		}
		// Bare subcommand: lowercase letter start, letters/digits/hyphens/underscores only.
		if isSubcmdToken(f) {
			return f
		}
	}
	return ""
}

// isSubcmdToken returns true for words that look like subcommand names:
// starts with a lowercase letter and contains only letters, digits, hyphens,
// or underscores. Capital-starting words are skipped as they're usually
// description prose.
func isSubcmdToken(s string) bool {
	if s == "" {
		return false
	}
	runes := []rune(s)
	if !unicode.IsLower(runes[0]) {
		return false
	}
	for _, r := range runes[1:] {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// enumArg returns the first argument of tok that has a non-empty enumerated
// Values list, together with the separator string used to attach it to the
// preceding token name. ok is false when no such argument exists.
//
// For options, the separator follows the same rules as placeholderSuffix
// (space / "=" / concat). For positional arguments, the value replaces the
// placeholder entirely, so the separator is empty.
func enumArg(tok *parser.Token) (arg parser.Argument, sep string, ok bool) {
	if tok == nil {
		return parser.Argument{}, "", false
	}
	switch tok.Type {
	case "option":
		for _, a := range tok.Arguments {
			if !a.Required || len(a.Values) == 0 {
				continue
			}
			sep = " "
			if a.Separator == "=" {
				sep = "="
			} else if a.Separator == "concat" {
				sep = ""
			}
			return a, sep, true
		}
	case "argument":
		for _, a := range tok.Arguments {
			if len(a.Values) == 0 {
				continue
			}
			return a, "", true
		}
	}
	return parser.Argument{}, "", false
}

// pickEnumValue runs fzf over a constrained set of argument values and returns
// the user's choice. ok is false on cancel (Esc/Ctrl-C) or fzf failure. The
// list is plain text — no bat colorization. Both Tab and Enter accept the
// highlighted value; the fzf header names the token whose value is being
// chosen, and is rendered below the prompt (fzf's default).
func pickEnumValue(values []string, prompt, tokenName string, opts PickOptions) (value string, ok bool) {
	if len(values) == 0 {
		return "", false
	}
	args := []string{"--ansi", "--expect=tab,enter", "--prompt", prompt}
	args = append(args, opts.FzfOptions...)
	args = append(args, "--header", "Select value for "+tokenName+":")

	cmd := exec.Command("fzf", args...)
	cmd.Stdin = strings.NewReader(strings.Join(values, "\n") + "\n")
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	// With --expect, fzf prints the pressed key on line 1 and the selection
	// on line 2. We accept either tab or enter, so the key is informational.
	lines := strings.SplitN(strings.TrimRight(string(out), "\n"), "\n", 2)
	if len(lines) < 2 {
		return "", false
	}
	value = strings.TrimSpace(lines[1])
	if value == "" {
		return "", false
	}
	return value, true
}

// placeholderSuffix returns the text to append after insertName and the
// absolute byte-offset range [selStart, selEnd) of the first placeholder
// within the line prefix+insertName+suffix. selStart == selEnd means no
// placeholder (flag, command, option with only optional args, or nil token).
func placeholderSuffix(prefix, insertName string, tok *parser.Token) (suffix string, selStart, selEnd int) {
	if tok == nil {
		return "", 0, 0
	}
	base := len(prefix) + len(insertName)
	switch tok.Type {
	case "argument":
		// tok.Name is the placeholder as stored in the DB — bare (e.g. "ALIAS")
		// or pre-bracketed (e.g. "[FILE]..."). insertName == tok.Name for
		// arguments since they never have aliases. Select the whole thing.
		return "", len(prefix), base
	case "option":
		for _, arg := range tok.Arguments {
			if !arg.Required {
				continue
			}
			name := "<" + arg.Name + ">"
			sep := " "
			if arg.Separator == "=" {
				sep = "="
			} else if arg.Separator == "concat" {
				sep = ""
			}
			start := base + len(sep)
			return sep + name, start, start + len(name)
		}
	}
	return "", 0, 0
}
