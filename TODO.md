# Work to Do

## Preserve sort order of original help text in the db and the fzf picker

Store tokens in the database in the order in which they originally appeared in the help text, and then show them in the fzf picker in that same order. How can we best do this? System prompt update?

## Make `replete add` additive by default instead of destructive

When running "replete add 'pip install'", replete should not replace any existing entry for pip. Instead, it should add or replace just the "install" entry. Also add a '--replace' flag that will make it behave in the current way, replacing all the help with just the new help.

## Better choice of which help output to use

More intelligent choice between running `<cmd> --help`, `<cmd> help <subcommand>`, `man <cmd>`, etc. Maybe we run all of them at once and check for exit codes and number of lines returned? i.e., use the result with a zero exit code and the max amount of help returned. Some apps just aren't well behaved in that they use their own help syntax and don't reveal everything with `--help`. Often they require `<cmd> help <subcommand>`.

## Graceful fallback when no help exists in the database

If no help exists in the database when replete is activated, fire simultaneous checks (if concurrency is efficient; if not, serial) for which help command will get us the most complete help text: try 'man', '--help', '-h', `<app> help <subcommand>`, etc. Use the same logic to select which output to use as the core parser uses. Then pipe that help text through bat to fzf with basic options: syntax highlighting (use `-l help` or `-l man` depending on which help output is chosen). This basic help display is not interactive and doesn't do any of the fancy tab/enter business or drilling into subcommands. It just makes help easier to search. When the user accepts a line, use a simple matcher to try and extract the first token that looks like a valid one: `-v` or `--concat` or `<COMMAND>` or `install`. Use whitespace, commas, etc. to select only the first eligible token. Then insert that to the command line.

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
