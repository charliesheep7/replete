//go:build integration

package parse_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	anyllm "github.com/mozilla-ai/any-llm-go"
	"github.com/mozilla-ai/any-llm-go/providers/openai"
	"gopkg.in/yaml.v3"

	"replete/internal/parser"
	"replete/internal/testrecord"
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

// caseResult carries per-test data back from runCase to the result collector.
type caseResult struct {
	failure   string
	tokensIn  int
	tokensOut int
}

// package-level result collection, written by TestMain after all tests finish.
var (
	results     []testrecord.TestResult
	resultsMu   sync.Mutex
	modelActual string
	modelOnce   sync.Once
)

func TestMain(m *testing.M) {
	start := time.Now()
	code := m.Run()

	// Nothing ran (e.g. API key not set → all tests skipped): don't write a record.
	if len(results) == 0 {
		os.Exit(code)
	}

	passed, failed := 0, 0
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}

	commit, dirty := testrecord.GitInfo()

	run := testrecord.Run{
		Timestamp:   start.UTC(),
		Suite:       "parse",
		Model:       model,
		ModelActual: modelActual,
		Commit:      commit,
		Dirty:       dirty,
		DurationMs:  time.Since(start).Milliseconds(),
		Passed:      passed,
		Failed:      failed,
		Tests:       results,
	}

	if err := testrecord.Append("../../tests/results.jsonl", run); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not write test results: %v\n", err)
	}

	os.Exit(code)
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

	systemPrompt := parser.SystemPrompt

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
				start := time.Now()
				var res caseResult
				defer func() {
					resultsMu.Lock()
					results = append(results, testrecord.TestResult{
						Name:       name,
						Passed:     !t.Failed(),
						Failure:    res.failure,
						DurationMs: time.Since(start).Milliseconds(),
						TokensIn:   res.tokensIn,
						TokensOut:  res.tokensOut,
					})
					resultsMu.Unlock()
				}()
				runCase(t, provider, systemPrompt, tc.Input, name+".json", &res)
			})
		}
	}

	// Large-input tests: each *.txt file paired with a *.json result.
	txtFiles, _ := filepath.Glob("large-inputs/*.txt")
	for _, tf := range txtFiles {
		stem := strings.TrimSuffix(filepath.Base(tf), ".txt")
		t.Run("large/"+stem, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			var res caseResult
			defer func() {
				resultsMu.Lock()
				results = append(results, testrecord.TestResult{
					Name:       "large/" + stem,
					Passed:     !t.Failed(),
					Failure:    res.failure,
					DurationMs: time.Since(start).Milliseconds(),
					TokensIn:   res.tokensIn,
					TokensOut:  res.tokensOut,
				})
				resultsMu.Unlock()
			}()
			input, err := os.ReadFile(tf)
			if err != nil {
				res.failure = fmt.Sprintf("reading %s: %v", tf, err)
				t.Fatal(res.failure)
				return
			}
			runCase(t, provider, systemPrompt, string(input), "large-inputs/"+stem+".json", &res)
		})
	}
}

// envelope is the new LLM output format: {"usage":"...","tokens":[...]}.
// We also accept a bare token array for robustness.
type envelope struct {
	Usage  string           `json:"usage"`
	Tokens []map[string]any `json:"tokens"`
}

// decodeOutput decodes LLM output (or a fixture file) into an envelope.
// It accepts both the new {"usage","tokens"} object format and a bare array
// (treated as tokens-only, no usage).
func decodeOutput(data []byte) (envelope, error) {
	var env envelope
	if err := json.Unmarshal(data, &env); err == nil && env.Tokens != nil {
		return env, nil
	}
	var tokens []map[string]any
	if err := json.Unmarshal(data, &tokens); err != nil {
		return env, err
	}
	env.Tokens = tokens
	return env, nil
}

// runCase calls the LLM and asserts the response against the expected result file.
// It writes into res before any t.Fatal call so the caller's defer can capture it.
func runCase(t *testing.T, c completer, systemPrompt, input, resultFile string, res *caseResult) {
	t.Helper()

	resp, err := c.Completion(context.Background(), anyllm.CompletionParams{
		Model: model,
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: input},
		},
	})
	if err != nil {
		res.failure = fmt.Sprintf("LLM call: %v", err)
		t.Fatal(res.failure)
		return
	}

	modelOnce.Do(func() { modelActual = resp.Model })

	if resp.Usage != nil {
		res.tokensIn = resp.Usage.PromptTokens
		res.tokensOut = resp.Usage.CompletionTokens
	}

	content, ok := resp.Choices[0].Message.Content.(string)
	if !ok {
		res.failure = fmt.Sprintf("unexpected content type: %T", resp.Choices[0].Message.Content)
		t.Fatal(res.failure)
		return
	}

	actual, err := decodeOutput([]byte(extractJSON(content)))
	if err != nil {
		res.failure = fmt.Sprintf("LLM output is not valid JSON: %v\n%s", err, content)
		t.Fatal(res.failure)
		return
	}

	expBytes, err := os.ReadFile(resultFile)
	if err != nil {
		res.failure = fmt.Sprintf("reading result file %s: %v", resultFile, err)
		t.Fatal(res.failure)
		return
	}
	expected, err := decodeOutput(expBytes)
	if err != nil {
		res.failure = fmt.Sprintf("parsing result file %s: %v", resultFile, err)
		t.Fatal(res.failure)
		return
	}

	failures := collectFailures(expected.Tokens, actual.Tokens)

	// Check usage only when the fixture asserts it (non-empty expected usage).
	if expected.Usage != "" && actual.Usage != expected.Usage {
		failures = append(failures, fmt.Sprintf("usage\n  want: %q\n   got: %q", expected.Usage, actual.Usage))
	}

	for _, f := range failures {
		t.Error(f)
	}
	if len(failures) > 0 {
		res.failure = failures[0]
	}
}

// collectFailures returns a list of assertion failure messages by checking that
// every token in expected appears in actual with matching fields.
func collectFailures(expected, actual []map[string]any) []string {
	var failures []string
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
			failures = append(failures, fmt.Sprintf("token %q not found in output", name))
			continue
		}
		failures = append(failures, collectFieldFailures(name, expToken, found)...)
	}
	return failures
}

// collectFieldFailures checks every key in exp against act, recursively and partially.
func collectFieldFailures(tokenName string, exp, act map[string]any) []string {
	var failures []string
	for key, expVal := range exp {
		actVal, ok := act[key]
		if !ok {
			failures = append(failures, fmt.Sprintf("token %q: field %q missing", tokenName, key))
			continue
		}
		if !deepPartialEqual(expVal, actVal) {
			expJSON, _ := json.Marshal(expVal)
			actJSON, _ := json.Marshal(actVal)
			failures = append(failures, fmt.Sprintf("token %q: field %q\n  want: %s\n   got: %s", tokenName, key, expJSON, actJSON))
		}
	}
	return failures
}

// deepPartialEqual reports whether actual satisfies all assertions in expected.
//   - object: every key in expected must be present and recursively match in actual;
//     extra keys in actual are ignored.
//   - array: lengths must match; object elements are partial-matched by position,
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
