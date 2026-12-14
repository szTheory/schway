package main

import (
	"os"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// The byte-defined wc profile must never read as a POSIX, Unicode or locale
// compatibility claim (41-04-PLAN prohibition, 41-UAT test 4).
func TestPhase41WCCompatibilityDisclaimer(t *testing.T) {
	const disclaimer = "These examples do not claim POSIX, Unicode, or locale `wc` behavior."
	content, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "README.md"))
	if err != nil {
		t.Fatalf("tracked wc guide is required: %v", err)
	}
	disclaims := func(guide string) bool {
		return strings.Contains(strings.Join(strings.Fields(guide), " "), disclaimer)
	}
	if !disclaims(string(content)) {
		t.Fatalf("wc guide omits the compatibility disclaimer %q", disclaimer)
	}
}
