# replete

**replete** is universal contextual command-line help, powered by AI.

## Overview

`replete` is a CLI tool that crawls the `--help` trees of CLI apps to build local databases of structured help metadata for them, then uses that database to provide context-aware tab completion and searchable help in the user's shell.

For each targeted app, it works by:
1. Running a command's `--help`/`-h`/`man <cmd>` output
2. Using an LLM to parse it into structured JSON
3. Fanning out recursively by spawning subprocesses to crawl the help trees of all subcommands, and their subcommands, etc.
4. Accumulating the results and storing them locally
5. Registering with the shell's completion feature at interactive time, with no additional LLM calls needed

## Behaviors
The tool needs to be aware of the version number of the application or command that it ran to construct its help database entries for that command or application. This should probably be stored at the Root level as a property of the JSON object representing the help tree for the app/command.

The tool should keep a persistent cache of all of the raw help that it used and extracted from every command and subcommand. It will use this to check in the future as the versions of the applications change if the help has changed at all. If it hasn't changed at all, then the replete tool will know that there is no need to reparse the help text to update its database. But if there are changes in the help text for a specific command or subcommand, or if there are new commands, or switches or options, then it would need to reparse that text and potentially update its database. It should update its cached help each time that the user updates the help for a command.

The tool should behave interactively, using FCF and bat. The FCF tool will provide an interactive experience where the user can search through the available commands, switches, options, subcommands, and press the tab key once they find the one they're looking for to add it to the command line. If what they have added is a sub-command, then the tool should dig down into the sub-commands help and instantly replace the help displayed with the help for that sub-command. But if the user has selected an option or a switch, then just add that option or switch to the command line and keep the current display. of help in the FCF view. Once the user presses enter. Commit to the tokens that have been selected so far and exit the FCF help picker.

## Questions to Consider
1. We need to keep track of whether a divergence has occurred between the application version for which help was constructed and the current version of the application that's been run when help is requested. The user might have updated the application since they built the help tree. But how can we do this without making the user wait at any point? Would it be possible to spawn a background process every time help is invoked that calls `--version` on the app or command being used, and compares it to the database entry. If they differ, it would check the help tree command by command, comparing the cached help text to the new help text observed, and where they differ, updating its database of parsed help.

## CLI Interface

```
replete <verb> [noun] [options]
```

### Verbs

| Verb       | Description                                                                                              |
| ---------- | -------------------------------------------------------------------------------------------------------- |
| `add`      | Parse help for a command, store it in the database, and register it with the shell's completion feature. |
| `complete` | Return available completions for a given command-line string                                             |
| `parse`    | Parse help for a command and print results to stdout (does not store)                                    |
| `db`       | Print the path to the database file                                                                      |
| `list`     | List all root-level commands for which help trees exist in the database                                  |

### Common Options

| Option | Default | Description |
|--------|---------|-------------|
| `--model` | `gpt-5.4` | LLM model to use (via litellm) |
| `--throttle-limit` | `5` | Max parallel LLM calls when processing subcommands |
| `--depth` | unlimited | Max depth to traverse the help trees, i.e., number of subcommands to process (0 = do not travel at all) |
| `--verbose` | false | Emit detailed progress information to stderr |
| `--raw` | false | Emit ANSI-colored plain text instead of structured objects (used by `complete`) |
| `--cursor-position` | end of line | Cursor position within the line (used by `complete`) |

## Database

### Location

The database is a JSON file at a platform-appropriate path:

- **Windows**: `%APPDATA%\replete\db.json`
- **macOS/Linux**: `~/.local/share/replete/db.json` (XDG-compliant)

The file and its parent directory are created automatically if they don't exist.

### Schema

The database is a JSON array of **app entries**:

```json
[
  {
    "app": "git",
    "version": "2.47.0",
    "lastUpdated": "2026-05-02T13:01:37",
    "tokens": [ ... ]
  }
]
```

#### Token Object

Each token represents a help item: a subcommand, option, switch, etc.

```json
{
  "name": "--scheme",
  "type": "option",
  "description": "Scoring scheme",
  "aliases": "-s",
  "required": false,
  "argument": {
    "name": "SCHEME",
    "required": true,
    "values": ["default", "path", "history"]
  },
  "tokens": [ ... ]
}
```

| Field | Type | Description | Examples |
|-------|------|-------------|----------|
| `name` | string | The token's full name as it would be typed in the command line | --verbose; --force |
| `type` | string | Token kind | command; option; switch |
| `description` | string | Short description, taken from the help text | - |
| `aliases` | string | Short form of the token | -v; -f |
| `required` | bool | Whether the token is required | true; false |
| `argument` | object | Describes the token's argument, if any | - | 
| `tokens` | Token[] | Nested tokens for subcommands | - |

#### Argument Object

The argument object is a standardized represenation of an argument to a command or option. For example, `<branch>` is the argument to `git checkout`. Enumerated arguments are supported via the `values` property.

```json
{
  "name": "branch",
  "required": true,
  "description": "name of branch to checkout"
}
```

Here's an example of an enumerated argument:

```json
"argument": {
  "name": "layout",
  "required": false,
  "values": [
    "default",
    "reverse",
    "reverse-list"
  ]
}
```

Since `layout` is optional, it would be shown as `[layout]` instead of `<layout>`, following POSIX convention where angle brackets denote required arguments and square brackets denote optional ones.

#### Token Types

- **`command`** — A subcommand (e.g., `clone` in `git clone`, `install` in `pip install`, `ls` in `docker container ls`)
- **`argument`** — A positional argument to a command or option (e.g., `<branch>` in `git checkout`, `<path>` in `--output <path>`). Arguments can be required or optional, and may have enumerated values via the `values` property.
- **`option`** — A flag that takes an argument (e.g., `--output FILE`)
- **`switch`** — A boolean flag with no argument (e.g., `--verbose`)

The `argument` type is used both for:
1. **Command arguments** — positional parameters listed after a subcommand (e.g., `git clone <url> [<directory>]`)
2. **Option arguments** — values passed to an option (e.g., `--scheme <default|path|history>`). When an option has an argument, the option token's `argument` field is populated *and* an `argument`-type child token may also appear to represent the argument position in the help tree.

## Verb Behaviors

### `db`

Prints the absolute path to the database file.

```sh
$ replete db
/home/jdoe/.local/share/replete/db.json
```

### `list`

Prints a list of all apps for which the database contains help, along with their versions and when the help was built.

```sh
$ replete list
app    version   updated
---    -------   -------
git    2.54.0    2026-04-17T13:03
fzf    0.72.0    2026-04-18T09:31
uv     0.11.8    2026-05-02T17:09
```

### `parse <command>`

Runs `<command> --help` (or `<command> -h` for `git` subcommands) to capture the help text, then sends it to an LLM with the structured extraction system prompt to produce an array of Token objects. Prints the tokens as JSON to stdout. Does **not** write to the database.

**Help invocation rules:**

replete tries a configurable, ordered set of *help forms* to capture a command's help text. The forms and their order come from the `help` section of the config file:

```json
"help": {
  "parsed":  ["--help", "help", "man"],
  "instant": ["--help", "help", "man"]
}
```

- `parsed` controls the LLM-fed crawl flow (`add`/`parse`); `instant` controls the live fallback picker.
- Recognized forms: `--help` → `<cmd> --help`; `-h` → `<cmd> -h`; `help` → `<cmd> help <sub>`; `man` → `man <cmd>`.
- `-h` is recognized but excluded from the defaults: it is almost always a `--help` alias (so it adds nothing) and some tools repurpose it (`df -h`, `sort -h`), which would yield non-help output. Add it to a list explicitly if a tool needs it.
- Forms that don't apply at the current level are dropped automatically: `man` is root-only, `help` is subcommand-only. Unknown forms are skipped with a warning.
- A leading privilege escalator (`sudo`/`doas`/`pkexec`) is always stripped so help is fetched from the underlying binary.

**Selection:** the first form (in configured order) that exits zero with non-empty output wins. If none exit cleanly, the richest non-empty result (by line count) is used. The `instant` flow runs forms sequentially and stops at the first clean success (low latency); the `parsed` flow runs them concurrently and selects afterward.

Both stdout and stderr of the help command are captured.

**LLM call:**
- System prompt is loaded from an `extract.md` file located alongside the replete tool at install time
- User message: `The command that was run to produce this help text was \`<command>\`.\n\n<help_text>`
- Response is parsed as JSON; items where `name` equals `<command>` itself or is null are filtered out

```
replete parse git
replete parse "git clone"
```

### `add <appName>`

Adds help for a command to the database. Steps:

1. **Get version**: call LLM with `<appName> --version` output to extract just the version number string (all whitespace stripped)
2. **Parse top-level**: call `parse <appName>` to get top-level tokens
3. **Recursively parse subcommands**: for each token of type `command` at subsequent levels (up to `--depth` levels deep), call `parse <appName> <subcommand> [subcommand] ...` and attach the result as `tokens` on that token object
4. **Update database**: Load the current database, remove any existing entry for `<appName>` with the same version, append the new entry, write back
5. **Register**: call `register <appName>` to update shell config to support completion for the app

Parallelism of steps 3–4 is controlled by `--throttle-limit`.

```
replete add git
```

### `complete <line> [--cursor-position N]`

Returns completions for the given command-line string. Used by shell completion hooks and key bindings.

**Cursor handling:**
- Default cursor position is the end of the line
- If `--cursor-position` is given and is 0, or if the character at that position is not a space, exit with code 1 (cursor is mid-word in a way not suitable for completion — let the caller handle it)
- Trim the line to `line[0:cursor_position]` for lookup

**Token parsing:**
- Tokenize the (trimmed) line using shell-like tokenization
- If there are no tokens, exit with code 1
- `isTokenCompletion` = there are >1 tokens AND the line does not end with a space
- If `isTokenCompletion`, the last token is a `partialToken` being completed

**Database traversal:**
- The primary command is the first token
- Look up all tokens for `primaryCommand` in the database
- Build a list of `searchTokens`: tokens of type `command` or plain argument (not flags — i.e., tokens that don't start with `-`)
- `searchDepth` = `len(searchTokens) - 1` if `isTokenCompletion`, else `len(searchTokens)`
- Traverse the help tree: for each search token from index 1 to `searchDepth - 1`, filter `helpItems` to the one matching that token's name and descend into its `tokens`
- If at any point `helpItems` is empty mid-traversal, exit with code 1

**Filtering:**
- If `isTokenCompletion`, filter `helpItems` to those whose `name` starts with `partialToken` and is not equal to `partialToken`
- If no help items remain after filtering, exit with code 1

**Output (structured mode, default):**
- Emit the matching Token objects as a JSON array (or structured objects), sorted by `type` then `name`

**Output (`--raw` mode):**
- Emit ANSI-colored, column-aligned plain text sorted by `type` then `name`
- Format per line: `[type]  name[/aliases][ <ARG|val1|val2>]  description`
- Type column is left-padded to the length of the longest type, plus 2
- Name column is left-padded to the length of the longest name (including aliases and argument notation)
- Colors:
  - `command` → bright cyan
  - `option` → bright magenta
  - `switch` → bright blue
  - `argument` → bright yellow
- Argument notation (POSIX convention: `<...>` = required, `[...]` = optional):
  - If `argument.values` exists: append `<val1|val2|...>` if `argument.required`, else `[val1|val2|...]`
  - Otherwise: append `<NAME>` if `argument.required`, else `[NAME]` (name uppercased)
- Aliases are appended to the name with `/` separator before the argument notation

```
replete complete "git " 
replete complete "git clone --" --cursor-position 12
```

### `register [appName]`

**With `appName`:** Register replete's tab completion for the named command in the current shell session. This is shell-specific and must be implemented per-shell.

**Without `appName`:** Register replete for all commands in the database. Additionally sets up two interactive key bindings:

#### Key binding 1: Searchable help (`Alt+h`)

Activated when the user presses `Alt+h` with text in the input buffer.

Behavior (loops until cancelled):
1. Get the current buffer content and cursor position
2. Call `replete complete <line> --cursor-position <cursor> --raw`
3. If results: launch `fzf --multi --ansi --reverse --header="<line>" --header-first --info=inline-right`
4. If the user selects items: extract the name portion from each selected line (text after `]` up to two or more consecutive spaces), join with spaces, trim
5. Handle partial token: if the line does not end with a space and contains a space, strip the leading characters of the first partial token from the insertion
6. Handle no-space prefix: if the line contains no space, prepend a space to the insertion
7. Insert the text into the buffer at the cursor
8. If the insertion contains an argument placeholder (`[...]` or `<...>`): position cursor at end of placeholder and select it backwards, then **return** (stop looping so the user can fill in the value)
9. If the insertion ends with `=value`: select the value portion backwards, then **return**
10. Otherwise: append a space and **loop** (allow chaining more completions)
11. If no results from replete: fall back to the shell's built-in parameter help

#### Key binding 2: Ad-hoc LLM completion (`Alt+H`, i.e., `Alt+Shift+h`)

Does not require the command to be registered in the database. Works for any command.

Behavior:
1. Get current buffer content up to cursor position (`subline`)
2. Check a completion cache (CSV file at platform-appropriate path, e.g., `~/.local/share/replete/completion-cache.csv`)
3. If `subline` found in cache, use cached completions
4. If not cached: call LLM with the following system prompt:

```
You are a shell command completer. Return valid completions for the input command: values, verbs, switches, options, etc.

* Return one item (and up to one argument placeholder, where needed) per line, with no other content.
* Return full names instead of aliases whenever possible, e.g., `--verbose`, not `-v`.
* Use angle brackets to indicate required arguments and square brackets to indicate optional ones: e.g., `<branch_name>` is a required argument; `[remote_name]` is an optional one.
* Return more common completions first.
```

   User message is `subline`. The fast/default model is used.
   
5. Save result to cache (append row with `line` and `completions` columns)
6. Pipe completions to `fzf --multi --ansi --reverse --header="<line>" --header-first --info=inline-right`
7. If the user selects a completion:
   - If the cursor was mid-word (line ends with a non-space word fragment matching `[-A-Za-z0-9]+$`): replace that fragment with the selection
   - Otherwise: insert the selection at the cursor
8. If the selection ends with an argument placeholder (`[...]` or `<...>`): select it backwards
9. Otherwise: append a space

---

## LLM Integration

### Models

The `--model` parameter selects the LLM, passed through `litellm`. The default is `gpt-5.4`.

### `extract.md` System Prompt

The system prompt for the `parse` verb is stored in a file named `extract.md` alongside the replete tool. Its job is to instruct the LLM to parse CLI help text and return a JSON array of Token objects matching the schema above.

The Python implementation should ship this prompt as a bundled resource.

---

## External Dependencies

| Dependency | Purpose | Cross-platform? |
|------------|---------|-----------------|
| `fzf` | Interactive fuzzy selection for key bindings | Yes |
| LLM API | Parsing and ad-hoc completion | Yes (via HTTP) |
| Shell readline library | Key bindings and buffer manipulation | Shell-specific |

---

## Shell Integration

Shell integration is the most platform-specific aspect of replete. The following shells should be targeted:

| Shell | Tab completion API | Key bindings |
|-------|--------------------|--------------|
| PowerShell | `Register-ArgumentCompleter` | `PSReadLine` key handlers |
| Bash | `complete -F` | `bind -x` |
| Zsh | `compdef` / `_arguments` | `zle` widgets |
| Fish | `complete` | `bind` |

The `register` verb emits shell-specific code to stdout (or directly mutates the session, depending on implementation design). A common pattern is to have replete emit shell script that is `eval`'d by the shell profile.

---

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | No completions found, invalid cursor position, or other expected non-error condition |
| Non-zero | Unexpected error |

---

## Error Handling

- `ErrorActionPreference = 'Stop'` equivalent: unexpected errors should propagate and exit non-zero
- Database file and parent directory are created automatically on first use
- If the LLM returns unparseable JSON, replete should report the error and exit non-zero

---

## Notes and Known Issues

- Help tree traversal depth is controlled by the `--depth` option (unlimited by default; 0 = top level only)
- Parallel processing of subcommands was scaffolded but disabled in the PowerShell version (commented out); the Python version should implement it properly using `asyncio` or `concurrent.futures`
- The `complete` verb's token search ignores flags (tokens starting with `-`) when traversing the tree — only plain command arguments are used to navigate levels
- The ad-hoc completion cache stores the full completions as a single string in a CSV column; the Python version should use a more robust cache format (e.g., SQLite or JSON)


## Tests
