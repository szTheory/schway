package session_test

import "testing"

const phase41WCSourcePath = "examples/longest_line/wc.schway"

func TestPhase41FixtureLedgerAdmissions(t *testing.T) {
	inputs := phase34Phase40Inputs(t)
	if phase34Contains(inputs.prior, phase41WCSourcePath) {
		t.Fatalf("Phase41 source %q is silently admitted as an unledgered prior source", phase41WCSourcePath)
	}
}
