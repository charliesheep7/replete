package cmdline_test

import (
	"encoding/json"
	"os"
	"testing"

	"gopkg.in/yaml.v3"

	"replete/internal/complete"
)

type cmdlineCase struct {
	Line     string `yaml:"line"`
	Cursor   *int   `yaml:"cursor"`
	Comments string `yaml:"comments"`
}

func TestCmdline(t *testing.T) {
	data, err := os.ReadFile("cmdline.yaml")
	if err != nil {
		t.Fatalf("reading cmdline.yaml: %v", err)
	}

	var cases map[string]cmdlineCase
	if err := yaml.Unmarshal(data, &cases); err != nil {
		t.Fatalf("parsing cmdline.yaml: %v", err)
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cursor := -1
			if tc.Cursor != nil {
				cursor = *tc.Cursor
			}

			actual := complete.ParseCmdline(tc.Line, cursor)

			// Load expected result file.
			expBytes, err := os.ReadFile(name + ".json")
			if err != nil {
				t.Fatalf("reading %s.json: %v", name, err)
			}

			var expected map[string]any
			if err := json.Unmarshal(expBytes, &expected); err != nil {
				t.Fatalf("parsing %s.json: %v", name, err)
			}

			// Marshal actual to map for partial matching.
			actualBytes, _ := json.Marshal(actual)
			var actualMap map[string]any
			if err := json.Unmarshal(actualBytes, &actualMap); err != nil {
				t.Fatalf("marshalling actual result: %v", err)
			}

			// Partial match: every key in expected must match actual.
			for key, expVal := range expected {
				actVal, ok := actualMap[key]
				if !ok {
					t.Errorf("field %q missing in actual result", key)
					continue
				}
				expJSON, _ := json.Marshal(expVal)
				actJSON, _ := json.Marshal(actVal)
				if string(expJSON) != string(actJSON) {
					t.Errorf("field %q\n  want: %s\n   got: %s", key, expJSON, actJSON)
				}
			}
		})
	}
}
