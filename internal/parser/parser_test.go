package parser

import (
	"reflect"
	"strings"
	"testing"
)

// argsOf flattens the strategies into their argv slices for easy comparison.
func argsOf(strats []helpStrategy) [][]string {
	out := make([][]string, len(strats))
	for i, s := range strats {
		out[i] = s.args
	}
	return out
}

func TestHelpStrategiesOrderFollowsForms(t *testing.T) {
	// Reversing the precedence list must reverse the strategy order.
	got := argsOf(helpStrategies("git", []string{"man", "-h", "--help"}))
	want := [][]string{
		{"man", "git"},
		{"git", "-h"},
		{"git", "--help"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order not honored:\n got %v\nwant %v", got, want)
	}
}

func TestHelpStrategiesGuards(t *testing.T) {
	// man applies only at root; help only for subcommands.
	root := argsOf(helpStrategies("git", DefaultHelpForms))
	wantRoot := [][]string{
		{"git", "--help"},
		{"man", "git"}, // "help" dropped at root, man kept
	}
	if !reflect.DeepEqual(root, wantRoot) {
		t.Fatalf("root strategies wrong:\n got %v\nwant %v", root, wantRoot)
	}

	sub := argsOf(helpStrategies("git clone", DefaultHelpForms))
	wantSub := [][]string{
		{"git", "clone", "--help"},
		{"git", "help", "clone"}, // help kept for subcommand, man dropped
	}
	if !reflect.DeepEqual(sub, wantSub) {
		t.Fatalf("subcommand strategies wrong:\n got %v\nwant %v", sub, wantSub)
	}
}

func TestHelpStrategiesUnknownFormSkipped(t *testing.T) {
	got := argsOf(helpStrategies("git", []string{"--help", "bogus", "-h"}))
	want := [][]string{
		{"git", "--help"},
		{"git", "-h"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unknown form not skipped:\n got %v\nwant %v", got, want)
	}
}

func TestHelpStrategiesStripsEscalator(t *testing.T) {
	// "sudo pip install" should fetch help for "pip install", not run sudo.
	got := argsOf(helpStrategies("sudo pip install", []string{"--help", "help"}))
	want := [][]string{
		{"pip", "install", "--help"},
		{"pip", "help", "install"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("escalator not stripped:\n got %v\nwant %v", got, want)
	}
}

func TestHelpStrategiesEmptyFormsUsesDefault(t *testing.T) {
	got := argsOf(helpStrategies("git", nil))
	want := argsOf(helpStrategies("git", DefaultHelpForms))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nil forms did not fall back to default:\n got %v\nwant %v", got, want)
	}
}

func TestSelectHelpFirstCleanSuccessWins(t *testing.T) {
	// The first exit-zero, non-empty result wins even if a later one is richer.
	results := []candidate{
		{text: "", exitZero: false},
		{text: "short ok", lines: 1, exitZero: true},
		{text: strings.Repeat("x\n", 50), lines: 50, exitZero: true},
	}
	if got := selectHelp(results); got != 1 {
		t.Fatalf("expected index 1, got %d", got)
	}
}

func TestSelectHelpFallsBackToRichestNonZero(t *testing.T) {
	// No clean success: pick the richest non-empty result regardless of exit.
	results := []candidate{
		{text: "tiny", lines: 0, exitZero: false},
		{text: strings.Repeat("y\n", 10), lines: 10, exitZero: false},
		{text: "", exitZero: false},
	}
	if got := selectHelp(results); got != 1 {
		t.Fatalf("expected index 1, got %d", got)
	}
}

func TestSelectHelpAllEmpty(t *testing.T) {
	results := []candidate{
		{text: "", exitZero: false},
		{text: "   \n", exitZero: true}, // whitespace-only counts as empty
	}
	if got := selectHelp(results); got != -1 {
		t.Fatalf("expected -1, got %d", got)
	}
}
