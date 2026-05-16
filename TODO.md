1. We have a runaway parser situation with 'pi', caused by aliases. We probably need to update the system prompt to guard against this (look for aliases and don't treat aliases as subcommands), and also have a default maxDepth configured to 5.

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

2. The next big feature to implement is an interactive token picker with fzf. Pressing enter will always accept the token and exit the fzf picker. Pressing esc will always cancel without adding anything to the command line. Pressing 'tab' will accept the selected token from fzf and then:
- if the selected token is a subcommand, insert the token to the command line, load the help for that subcommand, and immediately jump back into fzf to pick another token.
- if it's a flag or option, insert it and stop

