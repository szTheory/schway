package session_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase40REDLedger struct {
	Schema  string `json:"schema"`
	Entries []struct {
		Path             string  `json:"path"`
		PredecessorState string  `json:"predecessor_state"`
		PredecessorSHA   *string `json:"predecessor_sha256"`
		SourceSHA        string  `json:"source_sha256"`
		Reason           string  `json:"reason"`
		PhaseOwner       string  `json:"phase_owner"`
	} `json:"entries"`
}

func TestPhase40FixtureLedgerAdmissions(t *testing.T) {
	path := testsupport.ProjectPath("testdata", "phase40", "new-fixture-ledger.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read exact Phase40 source successor ledger: %v", err)
	}
	var ledger phase40REDLedger
	if err := json.Unmarshal(raw, &ledger); err != nil {
		t.Fatalf("decode Phase40 source successor ledger: %v", err)
	}
	if ledger.Schema != "phase40.new-fixture-ledger/1" {
		t.Fatalf("ledger schema = %q, want phase40.new-fixture-ledger/1", ledger.Schema)
	}
	if len(ledger.Entries) != 3 {
		t.Fatalf("ledger rows = %d, want exactly the two source successors and new scan source", len(ledger.Entries))
	}
}
