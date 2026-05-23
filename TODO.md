# Work to Do

## Preserve sort order of original help text in the db and the fzf picker

Store tokens in the database in the order in which they originally appeared in the help text, and then show them in the fzf picker in that same order. How can we best do this? System prompt update?

## Make `replete add` additive by default instead of destructive

When running "replete add 'pip install'", replete should not replace any existing entry for pip. Instead, it should add or replace just the "install" entry. Also add a '--replace' flag that will make it behave in the current way, replacing all the help with just the new help.

## Better choice of which help output to use ✓

Implemented: `GetHelp` now concurrently tries `--help`, `-h`, `<cmd> help [sub]`, and (for root-only commands) `man <cmd>`. Selects the result with a zero exit code and the most lines; falls back to most-lines among non-zero exits when nothing exits cleanly.

## Graceful fallback when no help exists in the database ✓

Implemented: `complete.FallbackPick` is called when `pick` finds no DB entry. It fetches the best help via `GetHelpWithLanguage`, colorizes via bat (`-l help` or `-l man`), and passes to fzf for search. On selection, `extractToken` scans the line for a long flag, short flag, angle-bracket placeholder, or bare lowercase subcommand word, and inserts the first match. Silent no-op when nothing is found.

## Make 'Esc' preserve the tokens accumulated so far

Modify Esc key behavior so that it inserts all tokens accumulated so far, but just doesn't take any new one from the current picker display.

## Support 'runner'-style commands like 'uvx ruff' or 'npx prettier'

Some commands are "runners" where the first part of the command string cannot be considered a "root" of the second part in the typical sense. This is a challenging pattern for this tool, and will take some design work to support.

Take 'uvx', 'npx', 'uv run', etc. Those can't be treated the same way as "uv add" or "npm install": what comes after them produces a completely different help tree. How can we solve this, so that a user can type `uvx ruff<alt-h>`, and get help for ruff if they've added ruff? Maybe make this configurable, with a default set of "special prefixes" in the config file like "uvx", "uv run", "npx", etc., and allow users to add more if they see fit?

# Known Issues



# Done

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
