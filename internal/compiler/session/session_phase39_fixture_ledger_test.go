package session

import (
	"bytes"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase36Phase39AdmissionInputs struct {
	corpus  phase36PreChangeCorpus
	phase36 phase36FixtureLedger
	phase37 phase36Phase37FixtureLedger
	phase39 phase36Phase39FixtureLedger
	tracked []string
}

func phase36Phase39Inputs(t *testing.T) phase36Phase39AdmissionInputs {
	t.Helper()
	return phase36Phase39AdmissionInputs{
		corpus:  phase36LoadPreChangeCorpus(t),
		phase36: phase36LoadFixtureLedger(t),
		phase37: phase36LoadPhase37FixtureLedger(t),
		phase39: phase36LoadPhase39FixtureLedger(t),
		tracked: phase36TrackedSources(t),
	}
}

func phase36Phase39Problems(inputs phase36Phase39AdmissionInputs) []string {
	return phase36InventoryProblems(inputs.corpus, inputs.phase36, inputs.phase37, inputs.phase39, inputs.tracked)
}

func phase36Phase39HistoricalSnapshot(t *testing.T) map[string][]byte {
	t.Helper()
	paths := []string{
		testsupport.ProjectPath("testdata", "phase34", "prechange-corpus.json"),
		testsupport.ProjectPath("testdata", "phase36", "prechange-corpus.json"),
		testsupport.ProjectPath("testdata", "phase36", "new-fixture-ledger.json"),
		testsupport.ProjectPath("testdata", "phase37", "new-fixture-ledger.json"),
	}
	snapshot := make(map[string][]byte, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		snapshot[path] = data
	}
	return snapshot
}

func phase36Phase39AssertHistoricalSnapshot(t *testing.T, snapshot map[string][]byte) {
	t.Helper()
	for path, original := range snapshot {
		current, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(current, original) {
			t.Errorf("Phase36 Phase39 control changed historical JSON bytes: %s (read error: %v)", path, err)
		}
	}
}

func TestPhase39FixtureLedgerAdmissions(t *testing.T) {
	snapshot := phase36Phase39HistoricalSnapshot(t)
	inputs := phase36Phase39Inputs(t)
	if problems := phase36Phase39Problems(inputs); len(problems) != 0 {
		t.Fatalf("Phase36 consumer rejected Phase39 ledger admission: %s", strings.Join(problems, "; "))
	}
	paths := make([]string, len(inputs.phase39.Entries))
	for index, row := range inputs.phase39.Entries {
		paths[index] = row.Path
	}
	if !phase36EqualStrings(paths, phase39ExpectedLedgerPaths) {
		t.Fatalf("Phase36 Phase39 ledger paths = %v, want exact sorted allowlist %v", paths, phase39ExpectedLedgerPaths)
	}
	phase36Phase39AssertHistoricalSnapshot(t, snapshot)
}

func TestPhase39FixtureLedgerControls(t *testing.T) {
	snapshot := phase36Phase39HistoricalSnapshot(t)
	inputs := phase36Phase39Inputs(t)
	if clean := phase36Phase39Problems(inputs); len(clean) != 0 {
		t.Fatalf("Phase36 clean Phase39 ledger baseline: %v", clean)
	}
	for _, control := range []struct {
		name   string
		mutate func(*phase36Phase39FixtureLedger, *[]string, phase36PreChangeCorpus)
		want   string
	}{
		{"schema", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Schema = "invalid"
		}, "Phase39 fixture ledger schema is"},
		{"missing-ledger-row", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries = ledger.Entries[:1]
		}, "Phase39 ledger must contain exactly the two declared source paths in order"},
		{"extra-ledger-row", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries = append(ledger.Entries, phase36FixtureLedgerRow{Path: "examples/longest_line/extra.schway", SourceSHA: "sha256:" + strings.Repeat("0", 64), Reason: "control extra path"})
		}, "unsafe Phase39 new-fixture ledger path"},
		{"duplicate-row", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[1] = ledger.Entries[0]
		}, "Phase39 ledger paths must be sorted and unique"},
		{"unsorted-rows", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0], ledger.Entries[1] = ledger.Entries[1], ledger.Entries[0]
		}, "Phase39 ledger paths must be sorted and unique"},
		{"malformed-hash", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0].SourceSHA = "bad"
		}, "Phase39 source hash is malformed"},
		{"wrong-hash", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0].SourceSHA = "sha256:" + strings.Repeat("0", 64)
		}, "Phase39 fixture ledger pinned source hash changed"},
		{"blank-reason", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0].Reason = " \t"
		}, "Phase39 ledger requires a nonblank reason"},
		{"unsafe-path", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0].Path = "../outside.schway"
		}, "unsafe Phase39 new-fixture ledger path"},
		{"old-frozen-path", func(ledger *phase36Phase39FixtureLedger, _ *[]string, corpus phase36PreChangeCorpus) {
			ledger.Entries[0].Path = corpus.Entries[0].Path
		}, "old corpus source cannot be exempted by the Phase39 ledger"},
		{"earlier-ledger-path", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0].Path = "examples/helper_calls/crc_step.schway"
		}, "earlier ledger source cannot be exempted by the Phase39 ledger"},
		{"earlier-phase37-ledger-path", func(ledger *phase36Phase39FixtureLedger, _ *[]string, _ phase36PreChangeCorpus) {
			ledger.Entries[0].Path = "examples/crc32/crc32.schway"
		}, "earlier ledger source cannot be exempted by the Phase39 ledger"},
		{"missing-tracked-source", func(_ *phase36Phase39FixtureLedger, tracked *[]string, _ phase36PreChangeCorpus) {
			for index, path := range *tracked {
				if path == phase39ExpectedLedgerPaths[0] {
					*tracked = append((*tracked)[:index], (*tracked)[index+1:]...)
					return
				}
			}
		}, phase39ExpectedLedgerPaths[0] + ": frozen or ledgered source is missing from tracked inventory"},
		{"unknown-extra-tracked-source", func(_ *phase36Phase39FixtureLedger, tracked *[]string, _ phase36PreChangeCorpus) {
			*tracked = append(*tracked, "examples/longest_line/undeclared.schway")
			sort.Strings(*tracked)
		}, "examples/longest_line/undeclared.schway: tracked source is neither frozen nor explicitly ledgered"},
	} {
		t.Run("phase36/"+control.name, func(t *testing.T) {
			if clean := phase36Phase39Problems(inputs); len(clean) != 0 {
				t.Fatalf("clean Phase36 baseline before %s: %v", control.name, clean)
			}
			mutant := phase36Phase39AdmissionInputs{
				corpus:  inputs.corpus,
				phase36: inputs.phase36,
				phase37: inputs.phase37,
				phase39: phase36Phase39FixtureLedger{Schema: inputs.phase39.Schema, Entries: append([]phase36FixtureLedgerRow(nil), inputs.phase39.Entries...)},
				tracked: append([]string(nil), inputs.tracked...),
			}
			control.mutate(&mutant.phase39, &mutant.tracked, mutant.corpus)
			problems := phase36Phase39Problems(mutant)
			if !strings.Contains(strings.Join(problems, "; "), control.want) {
				t.Fatalf("Phase36 control did not reach %q: %v", control.want, problems)
			}
			if clean := phase36Phase39Problems(inputs); len(clean) != 0 {
				t.Fatalf("restored Phase36 baseline after %s: %v", control.name, clean)
			}
			phase36Phase39AssertHistoricalSnapshot(t, snapshot)
		})
	}
}
