package filter_test

import (
	"os"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"

	"replete/internal/complete"
)

type filterCase struct {
	Partial  string   `yaml:"partial"`
	Matches  []string `yaml:"matches"`
	Result   []string `yaml:"result"`
	Comments string   `yaml:"comments"`
}

func TestFilter(t *testing.T) {
	data, err := os.ReadFile("filter.yaml")
	if err != nil {
		t.Fatalf("reading filter.yaml: %v", err)
	}

	var cases map[string]filterCase
	if err := yaml.Unmarshal(data, &cases); err != nil {
		t.Fatalf("parsing filter.yaml: %v", err)
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			actual := complete.Filter(tc.Matches, tc.Partial)
			if !reflect.DeepEqual(actual, tc.Result) {
				t.Errorf("Filter(%v, %q)\n  want: %v\n   got: %v", tc.Matches, tc.Partial, tc.Result, actual)
			}
		})
	}
}
