package session

import (
	"strings"
	"testing"
)

func phase36RequirePhase39FixtureLedgerAdmission(t *testing.T) {
	t.Helper()
	corpus := phase36LoadPreChangeCorpus(t)
	phase36 := phase36LoadFixtureLedger(t)
	phase37 := phase36LoadPhase37FixtureLedger(t)
	tracked := phase36TrackedSources(t)
	if problems := phase36InventoryProblems(corpus, phase36, phase37, tracked); len(problems) != 0 {
		t.Fatalf("Phase36 consumer rejected the committed Phase39 source additions: %s", strings.Join(problems, "; "))
	}
}

func TestPhase39FixtureLedgerAdmissions(t *testing.T) {
	phase36RequirePhase39FixtureLedgerAdmission(t)
}

func TestPhase39FixtureLedgerControls(t *testing.T) {
	phase36RequirePhase39FixtureLedgerAdmission(t)
}
