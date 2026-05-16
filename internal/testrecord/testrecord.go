package testrecord

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"time"
)

// TestResult holds the outcome of a single test case.
type TestResult struct {
	Name       string `json:"name"`
	Passed     bool   `json:"passed"`
	Failure    string `json:"failure,omitempty"`
	DurationMs int64  `json:"duration_ms"`
	TokensIn   int    `json:"tokens_in,omitempty"`
	TokensOut  int    `json:"tokens_out,omitempty"`
}

// Run holds the outcome of a full test suite invocation.
type Run struct {
	Timestamp   time.Time    `json:"timestamp"`
	Suite       string       `json:"suite"`
	Model       string       `json:"model"`
	ModelActual string       `json:"model_actual,omitempty"`
	Commit      string       `json:"commit"`
	Dirty       bool         `json:"dirty"`
	DurationMs  int64        `json:"duration_ms"`
	Passed      int          `json:"passed"`
	Failed      int          `json:"failed"`
	Tests       []TestResult `json:"tests"`
}

// Append marshals run as a single JSON line and appends it to path,
// creating the file if it does not exist.
func Append(path string, run Run) error {
	line, err := json.Marshal(run)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

// GitInfo returns the short HEAD commit hash and whether the working tree
// has any uncommitted changes (staged or unstaged).
func GitInfo() (commit string, dirty bool) {
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "unknown", false
	}
	commit = strings.TrimSpace(string(out))
	dirty = exec.Command("git", "diff", "HEAD", "--quiet").Run() != nil
	return commit, dirty
}
