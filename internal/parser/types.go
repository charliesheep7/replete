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
}

// Argument describes a value slot for an option or positional argument.
type Argument struct {
	Default   string   `json:"default,omitempty"`
	Name      string   `json:"name"`
	Required  bool     `json:"required,omitempty"`
	Separator string   `json:"separator,omitempty"`
	Values    []string `json:"values,omitempty"`
}
