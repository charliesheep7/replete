package parser

// Token represents a parsed help item: a subcommand, flag, option, or positional argument.
// Struct fields are ordered alphabetically by JSON tag for consistent serialisation.
type Token struct {
	Aliases     []string   `json:"aliases,omitempty"`
	Arguments   []Argument `json:"arguments,omitempty"`
	Description string     `json:"description"`
	Env         string     `json:"env,omitempty"`
	Name        string     `json:"name"`
	Negates     string     `json:"negates,omitempty"`
	Repeatable  bool       `json:"repeatable,omitempty"`
	Required    bool       `json:"required,omitempty"`
	Tokens      []Token    `json:"tokens,omitempty"`
	Type        string     `json:"type"`
	Usage       string     `json:"usage,omitempty"`
}

// Argument describes a value slot for an option or positional argument.
type Argument struct {
	Default   string   `json:"default,omitempty"`
	Name      string   `json:"name"`
	Required  bool     `json:"required,omitempty"`
	Separator string   `json:"separator,omitempty"`
	Values    []string `json:"values,omitempty"`
}

// TokenCounts holds recursive counts of tokens by type.
type TokenCounts struct {
	Command  int
	Flag     int
	Option   int
	Argument int
}

// CountByType recursively counts tokens in the tree by their type.
func CountByType(tokens []Token) TokenCounts {
	var counts TokenCounts
	for i := range tokens {
		switch tokens[i].Type {
		case "command":
			counts.Command++
		case "flag":
			counts.Flag++
		case "option":
			counts.Option++
		case "argument":
			counts.Argument++
		}
		if len(tokens[i].Tokens) > 0 {
			sub := CountByType(tokens[i].Tokens)
			counts.Command += sub.Command
			counts.Flag += sub.Flag
			counts.Option += sub.Option
			counts.Argument += sub.Argument
		}
	}
	return counts
}
