# Work to Do

1. We get into runaway parser situations with many apps, including "pi". This is often caused by aliases, often caused by the way that subcommands are indicated in the help text. We probably need to update the system prompt to guard against this (look for aliases and don't treat aliases as subcommands), and also have a default maxDepth configured to 5.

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

2. The next big feature to implement is an interactive token picker with fzf. Pressing enter will always accept the token and exit the fzf picker. Pressing esc will always cancel without adding anything to the command line.

But pressing Tab should insert the selected token, clear the fzf search, and continue the fzf picker inside the *same help screen.* Unless that option has an argument (required or optional), in which case insert both the option token and the argument placeholder, then exit and select the argument placeholder so the user can immediately type over it to replace. But if the selected token is a subcommand, then tab should accept it and then immediately bring up the next help picker for the new, one-level-deeper set of help options.

# Experiments to Consider

1. More intelligent choice between running `man <cmd>`, `<cmd> --help`, `<cmd> help <subcommand>`, etc.