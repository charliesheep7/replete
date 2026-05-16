package parser

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var versionRe = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?(?:[-+]\S+)?`)

// GetVersion runs "<command> --version" and extracts a version string.
// Returns an empty string if the version cannot be determined.
func GetVersion(ctx context.Context, command string) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, command, "--version").CombinedOutput()
	if err != nil {
		return ""
	}
	if m := versionRe.FindString(string(out)); m != "" {
		return m
	}
	return strings.TrimSpace(string(out))
}
