package complete

import "strings"

// privilegeEscalators are commands that prefix another command with elevated
// privileges. ParseCmdline strips them so that e.g. "sudo pip install" is
// treated identically to "pip install" for help lookup and completion.
var privilegeEscalators = map[string]bool{
	"sudo": true, "doas": true, "pkexec": true,
}

// SearchSpec is the result of parsing a command line for completion.
// Fields are ordered alphabetically by JSON tag.
type SearchSpec struct {
	Exit              bool     `json:"exit"`
	IsTokenCompletion bool     `json:"isTokenCompletion"`
	PartialToken      string   `json:"partialToken,omitempty"`
	PrimaryCommand    string   `json:"primaryCommand,omitempty"`
	SearchPath        []string `json:"searchPath"`
}

// ParseCmdline analyses a command line string at the given cursor position and
// returns a SearchSpec describing what to look up in the help database.
// A cursor of -1 means end of line.
func ParseCmdline(line string, cursor int) SearchSpec {
	if cursor < 0 || cursor > len(line) {
		cursor = len(line)
	}

	// Cursor at position 0 is never valid for completion.
	if cursor == 0 {
		return SearchSpec{Exit: true, SearchPath: []string{}}
	}

	// If the cursor is mid-word (character at cursor is not a space), exit.
	if cursor < len(line) && line[cursor] != ' ' {
		return SearchSpec{Exit: true, SearchPath: []string{}}
	}

	// Trim line to cursor position.
	trimmed := line[:cursor]

	// Handle pipes and command separators: only complete the last command.
	segment := lastCommandSegment(trimmed)

	tokens := strings.Fields(segment)
	if len(tokens) == 0 {
		return SearchSpec{Exit: true, SearchPath: []string{}}
	}

	// Strip a leading privilege escalator so "sudo pip install" is treated
	// the same as "pip install" for DB lookup and help fetching.
	if len(tokens) > 1 && privilegeEscalators[tokens[0]] {
		tokens = tokens[1:]
	}

	primaryCommand := tokens[0]
	endsWithSpace := segment[len(segment)-1] == ' '

	var isTokenCompletion bool
	var partialToken string
	var middleTokens []string

	if len(tokens) > 1 && !endsWithSpace {
		isTokenCompletion = true
		partialToken = tokens[len(tokens)-1]
		middleTokens = tokens[1 : len(tokens)-1]
	} else {
		middleTokens = tokens[1:]
	}

	// Build search path from non-flag middle tokens.
	searchPath := make([]string, 0)
	for _, t := range middleTokens {
		if !strings.HasPrefix(t, "-") {
			searchPath = append(searchPath, t)
		}
	}

	return SearchSpec{
		PrimaryCommand:    primaryCommand,
		SearchPath:        searchPath,
		IsTokenCompletion: isTokenCompletion,
		PartialToken:      partialToken,
	}
}

// lastCommandSegment returns the text after the last shell command separator
// (|, ||, &&, ;) in the line. If no separator is found, returns the full line.
// This ensures "ls | git br" completes for "git", not "ls".
func lastCommandSegment(line string) string {
	for i := len(line) - 1; i >= 0; i-- {
		switch line[i] {
		case '|', ';':
			return line[i+1:]
		case '&':
			if i > 0 && line[i-1] == '&' {
				return line[i+1:]
			}
		}
	}
	return line
}
