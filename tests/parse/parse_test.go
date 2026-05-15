//go:build integration

package parse_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	anyllm "github.com/mozilla-ai/any-llm-go"
	"github.com/mozilla-ai/any-llm-go/providers/openai"
	"gopkg.in/yaml.v3"
)

const (
	model   = "~openai/gpt-mini-latest"
	baseURL = "https://openrouter.ai/api/v1"
)

// completer is the subset of the any-llm-go provider interface we need.
type completer interface {
	Completion(ctx context.Context, params anyllm.CompletionParams) (*anyllm.ChatCompletion, error)
}

// yamlCase is a single entry from a YAML fixture file.
type yamlCase struct {
	Input    string `yaml:"input"`
	Comments string `yaml:"comments"`
}

func TestParse(t *testing.T) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		t.Skip("OPENROUTER_API_KEY not set")
	}

	provider, err := openai.New(
		anyllm.WithAPIKey(apiKey),
		anyllm.WithBaseURL(baseURL),
	)
	if err != nil {
		t.Fatalf("creating provider: %v", err)
	}

	promptBytes, err := os.ReadFile("../../src/parser/system_prompt.md")
	if err != nil {
		t.Fatalf("reading system prompt: %v", err)
	}
	systemPrompt := string(promptBytes)

	// YAML-indexed unit tests.
	for _, yamlFile := range []string{"flags.yaml", "options.yaml", "arguments.yaml", "commands.yaml"} {
		data, err := os.ReadFile(yamlFile)
		if err != nil {
			t.Fatalf("reading %s: %v", yamlFile, err)
		}
		var cases map[string]yamlCase
		if err := yaml.Unmarshal(data, &cases); err != nil {
			t.Fatalf("parsing %s: %v", yamlFile, err)
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				runCase(t, provider, systemPrompt, tc.Input, name+".json")
			})
		}
	}

	// Large-input tests: each *.txt file paired with a *.json result.
	txtFiles, _ := filepath.Glob("large-inputs/*.txt")
	for _, tf := range txtFiles {
		stem := strings.TrimSuffix(filepath.Base(tf), ".txt")
		t.Run("large/"+stem, func(t *testing.T) {
			t.Parallel()
			input, err := os.ReadFile(tf)
			if err != nil {
				t.Fatalf("reading %s: %v", tf, err)
			}
			runCase(t, provider, systemPrompt, string(input), "large-inputs/"+stem+".json")
		})
	}
}

// runCase calls the LLM and asserts the response against the expected result file.
func runCase(t *testing.T, c completer, systemPrompt, input, resultFile string) {
	t.Helper()

	resp, err := c.Completion(context.Background(), anyllm.CompletionParams{
		Model: model,
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: input},
		},
	})
	if err != nil {
		t.Fatalf("LLM call: %v", err)
	}

	content, ok := resp.Choices[0].Message.Content.(string)
	if !ok {
		t.Fatalf("unexpected content type in LLM response: %T", resp.Choices[0].Message.Content)
	}
	raw := extractJSON(content)

	var actual []map[string]any
	if err := json.Unmarshal([]byte(raw), &actual); err != nil {
		t.Fatalf("LLM output is not valid JSON:\n%s\nerror: %v", raw, err)
	}

	expBytes, err := os.ReadFile(resultFile)
	if err != nil {
		t.Fatalf("reading result file %s: %v", resultFile, err)
	}
	var expected []map[string]any
	if err := json.Unmarshal(expBytes, &expected); err != nil {
		t.Fatalf("parsing result file %s: %v", resultFile, err)
	}

	assertPartialMatch(t, expected, actual)
}

// assertPartialMatch verifies every token in expected appears in actual with matching fields.
// Tokens in actual beyond those in expected are ignored (partial match convention).
func assertPartialMatch(t *testing.T, expected, actual []map[string]any) {
	t.Helper()
	for _, expToken := range expected {
		name, _ := expToken["name"].(string)
		var found map[string]any
		for _, actToken := range actual {
			if actToken["name"] == name {
				found = actToken
				break
			}
		}
		if found == nil {
			t.Errorf("token %q not found in output", name)
			continue
		}
		assertFields(t, name, expToken, found)
	}
}

// assertFields checks every key in exp matches the corresponding value in act.
// Object values are partial-matched recursively; scalar arrays are exact.
func assertFields(t *testing.T, tokenName string, exp, act map[string]any) {
	t.Helper()
	for key, expVal := range exp {
		actVal, ok := act[key]
		if !ok {
			t.Errorf("token %q: field %q missing", tokenName, key)
			continue
		}
		if !deepPartialEqual(expVal, actVal) {
			expJSON, _ := json.Marshal(expVal)
			actJSON, _ := json.Marshal(actVal)
			t.Errorf("token %q: field %q\n  want: %s\n   got: %s", tokenName, key, expJSON, actJSON)
		}
	}
}

// deepPartialEqual reports whether actual satisfies all assertions in expected.
//   - object (map): every key in expected must be present and recursively match in actual;
//     extra keys in actual are ignored.
//   - array: lengths must be equal; object elements are partial-matched by position,
//     scalar elements are compared exactly.
//   - scalar: exact equality via JSON serialisation.
func deepPartialEqual(expected, actual any) bool {
	switch exp := expected.(type) {
	case map[string]any:
		act, ok := actual.(map[string]any)
		if !ok {
			return false
		}
		for k, ev := range exp {
			av, ok := act[k]
			if !ok {
				return false
			}
			if !deepPartialEqual(ev, av) {
				return false
			}
		}
		return true
	case []any:
		act, ok := actual.([]any)
		if !ok {
			return false
		}
		if len(exp) != len(act) {
			return false
		}
		for i, ev := range exp {
			if !deepPartialEqual(ev, act[i]) {
				return false
			}
		}
		return true
	default:
		expJSON, _ := json.Marshal(expected)
		actJSON, _ := json.Marshal(actual)
		return string(expJSON) == string(actJSON)
	}
}

// extractJSON strips markdown code fences if the LLM wraps its output in them.
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.Index(s, "\n"); i >= 0 {
			s = s[i+1:]
		}
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
	}
	return strings.TrimSpace(s)
}
