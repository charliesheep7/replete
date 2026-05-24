# Work to Do

## Fix the test design so they are easier to read

The tests are hard to read because you have to jump from the YAML files to the associated JSON file for each test case inside the YAML. Awkward. Let's consider different ways to structure these tests that are more friendly to a human reader.

## Sometimes an extra space is inserted at the end of an accumulated token string

Sometimes you'll pick a token or two or three and an extra space will wind up at the end: `bat <replete>` -> pick the `-p, --plain` item -> `bat -p  `. Not a big deal, but a bit annoying.

## Make the dynamic fallback behaviors even more robust

In 'fallback' mode (i.e., sending full unparsed help text to fzf), it would be great if we could parse more cases dynamically and insert them correctly to the command line. We should be able to handle at least these correctly, with the same "select placeholder after insertion" behavior as full mode:

--literal                Do not normalize latin script letters
--tail=NUM 
-d, --delimiter=STR      Field delimiter regex (default: AWK-style)
+s, --no-sort            Do not sort the result
--accept-nth=N[,..]      Define which fields to print on accept

This might be hard though. Lots of regex, most likely.

## Add a key binding to use fallback or "manpage" mode even if help is in the database

It would be useful to give users a way to view and pick help from the full man page even if they have added more compact help to the database. Maybe add another key binding (configurable, default alt+shift+h) for that. The priority there would be `man <cmd>`, then `<app or subcommand> --help`, then `<app> help <subcommand>`. Use first one that doesn't error.

## Do a design and code review

Review everything, consider improvements to design and implementation.

## Test in Windows: bash and pwsh and PowerShell

I'm not sure it will work with old Windows PowerShell, but will test.

## Support 'runner'-style commands like 'uvx ruff' or 'npx prettier'

Some commands are "runners" where the first part of the command string cannot be considered a "root" of the second part in the typical sense. This is a challenging pattern for this tool, and will take some design work to support.

Take 'uvx', 'npx', 'uv run', etc. Those can't be treated the same way as "uv add" or "npm install": what comes after them produces a completely different help tree. How can we solve this, so that a user can type `uvx ruff<alt-h>`, and get help for ruff if they've added ruff? Maybe make this configurable, with a default set of "special prefixes" in the config file like "uvx", "uv run", "npx", etc., and allow users to add more if they see fit?

# Done

## Use fzf again to let user pick from a list of enumerated argument values ✓

Implemented: in `Pick`, after the user selects a token whose first required argument has a non-empty `values` list in the DB, a second fzf runs over those values and splices the chosen one in directly (e.g. `fzf --scheme=path`). Esc in the value picker falls through to the normal `<NAME>` placeholder behavior, so the feature never traps the user. Reads `arg.Values` straight off the already-parsed `parser.Token` — no help-text scraping.

## Fix runaway parse/add chains

We get into runaway parser situations with many apps, including "pi". This is often caused by aliases, often caused by the way that subcommands are indicated in the help text. We probably need to update the system prompt to guard against this (look for aliases and don't treat aliases as subcommands), and also have a default maxDepth configured to 5.

This is the problematic help text from e.g. `pi remove --help`:

```
Usage:
  pi remove <source> [-l]

Remove a package and its source from settings.
Alias: pi uninstall <source> [-l]

Options:
  -l, --local    Remove from project settings (.pi/settings.json)

Examples:
  pi remove npm:@foo/bar
  pi uninstall npm:@foo/bar
```

This also happens with uv, and presumably many other tools.

## Interactive token picker and accumulator

The next big feature to implement is an interactive token picker with fzf. Pressing enter will always accept the token and exit the fzf picker. Pressing esc will always cancel without adding anything to the command line.

But pressing Tab should insert the selected token, clear the fzf search, and continue the fzf picker inside the *same help screen.* Unless that option has an argument (required or optional), in which case insert both the option token and the argument placeholder, then exit and select the argument placeholder so the user can immediately type over it to replace. But if the selected token is a subcommand, then tab should accept it and then immediately bring up the next help picker for the new, one-level-deeper set of help options.

## Better choice of which help output to use ✓

Implemented: `GetHelp` now concurrently tries `--help`, `-h`, `<cmd> help [sub]`, and (for root-only commands) `man <cmd>`. Selects the result with a zero exit code and the most lines; falls back to most-lines among non-zero exits when nothing exits cleanly.

## Graceful fallback when no help exists in the database ✓

Implemented: `complete.FallbackPick` is called when `pick` finds no DB entry. It fetches the best help via `GetHelpWithLanguage`, colorizes via bat (`-l help` or `-l man`), and passes to fzf for search. On selection, `extractToken` scans the line for a long flag, short flag, angle-bracket placeholder, or bare lowercase subcommand word, and inserts the first match. Silent no-op when nothing is found.

## Preserve sort order of original help text in the db and the fzf picker ✓

Implemented: added "Emit tokens in the same order they appear in the help text" to the system prompt. JSON arrays already preserve insertion order through the Go parser; the LLM was the only thing that could reorder.

## Make `replete add` additive by default instead of destructive ✓

Implemented: when an entry already exists and the command is multi-part (e.g. `pip install`), `add` now splices only the targeted subcommand token into the existing entry, leaving sibling subcommands intact. Single-word adds still replace the whole root entry. `--replace` flag restores the old destructive behavior.

## Make 'Esc' preserve the tokens accumulated so far ✓

Implemented: in `Pick`, if the user has drilled into subcommands via Tab before pressing Esc, the accumulated subcommand prefix is returned rather than discarding everything. Esc with no prior Tab-drills still cancels (returns empty).
