# Work to Do

## Make the width of manpages configurable (enhancement)

manpages are being piped to bat at 80 chars wide. Most users won't want that. We can control it in the shell with `MANWIDTH=$(tput cols)`, but can we do the equivalent in replete?

## Sometimes an extra space is inserted at the end of an accumulated token string (bug)

Sometimes you'll pick a token or two or three and an extra space will wind up at the end: `bat <replete>` -> pick the `-p, --plain` item -> `bat -p  `. Not a big deal, but a bit annoying.

## Make the dynamic fallback behaviors even more robust (enhancement)

In 'fallback' mode (i.e., sending full unparsed help text to fzf), it would be great if we could parse more cases dynamically and insert them correctly to the command line. We should be able to handle at least these correctly, with the same "select placeholder after insertion" behavior as full mode:

--literal                Do not normalize latin script letters
--tail=NUM 
-d, --delimiter=STR      Field delimiter regex (default: AWK-style)
+s, --no-sort            Do not sort the result
--accept-nth=N[,..]      Define which fields to print on accept

This might be hard though. Lots of regex, most likely.

## Add a second key binding to use fallback or "manpage" mode even if help is in the database (enhancement)

It would be useful to give users a way to view and pick help from the full man page even if they have added more compact help to the database. Maybe add another key binding (configurable, default alt+shift+h) for that. The priority there would be `man <cmd>`, then `<app or subcommand> --help`, then `<app> help <subcommand>`. Use first one that doesn't error.

## Test in Windows: bash and pwsh and PowerShell (enhancement)

I'm not sure it will work with old Windows PowerShell, but will test.

## Do a design and code review (design)

Review everything, consider improvements to design and implementation.

## Support 'runner'-style commands like 'uvx ruff' or 'npx prettier' (enhancement)

Some commands are "runners" where the first part of the command string cannot be considered a "root" of the second part in the typical sense. This is a challenging pattern for this tool, and will take some design work to support.

Take 'uvx', 'npx', 'uv run', etc. Those can't be treated the same way as "uv add" or "npm install": what comes after them produces a completely different help tree. How can we solve this, so that a user can type `uvx ruff<alt-h>`, and get help for ruff if they've added ruff? Maybe make this configurable, with a default set of "special prefixes" in the config file like "uvx", "uv run", "npx", etc., and allow users to add more if they see fit?

## Semantic understanding of the command line so that replete can be activated in more places (enhancement)

Currently, it's very easy to type something that disables replete for the rest of the command line: take `uv --directory .. ` or `git -C src `, for example. If replete is activated at the end of these strings, it *should* bring up all the root-level help, but it doesn't bring up anything because the argument values `..` and `src` screw up the logic.

This would probably require integrating an AST of some kind, which might be further than we want to go. But let's examine our options. 

## Add `replete update` to update its help database (enhancement)

The help text for apps and commands often changes as apps are updated. When the user runs `replete update`, repeat will run through its database of saved help and check the version of each app against the one currently installed. For each one finds where the version of the database is older than the current version, it will reparse the help and update the entry.

If the user runs `replete update uv`, then it will update only uv. And so on with `replete update 'uv add'`.

## Make `replete update` more intelligent and aware of whether help text has chnaged or not (enhancement)

It's a waste of money to make LLM calls to update the replete's help entries for help text that has not changed since the last time it was parsed. It's easy to avoid doing this if we just store the raw help text that we parsed, so we can compare it against the new help text when `replete update` is run. But we can't store that help text in our db.json file. What could we do instead? Is this the point at which we might want to switch to a SQLite database?

## Broaden the scope of tested apps and create more unit tests based on findings (enhancement)

We'll surely find cases that our current prompting strategy isn't good at handling as we test with more apps. Add focused unit tests for those cases as we find them.

## Add `replete self update` to update replete (enhancement)

There is not currently a way to do this, of course, but in time we'll support in-place updates.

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
