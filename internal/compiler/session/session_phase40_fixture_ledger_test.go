package session_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase40SuccessorLedger struct {
	Schema  string                `json:"schema"`
	Entries []phase40SuccessorRow `json:"entries"`
}

type phase40SuccessorRow struct {
	Path             string  `json:"path"`
	PredecessorState string  `json:"predecessor_state"`
	PredecessorSHA   *string `json:"predecessor_sha256"`
	SourceSHA        string  `json:"source_sha256"`
	Reason           string  `json:"reason"`
	PhaseOwner       string  `json:"phase_owner"`
}

func TestPhase40FixtureLedgerAdmissions(t *testing.T) {
	snapshot := phase34Phase40HistoricalSnapshot(t)
	inputs := phase34Phase40Inputs(t)
	if problems := phase34Phase40AdmissionProblems(inputs.ledger, inputs.frozen, inputs.additions, inputs.prior, inputs.phase41); len(problems) != 0 {
		t.Fatalf("independent Phase34 successor consumer rejected the exact Phase40 ledger: %s", strings.Join(problems, "; "))
	}
	phase34Phase40AssertHistoricalSnapshot(t, snapshot)
}

func TestPhase40FixtureLedgerControls(t *testing.T) {
	snapshot := phase34Phase40HistoricalSnapshot(t)
	inputs := phase34Phase40Inputs(t)
	if clean := phase34Phase40AdmissionProblems(inputs.ledger, inputs.frozen, inputs.additions, inputs.prior, inputs.phase41); len(clean) != 0 {
		t.Fatalf("Phase34 baseline must pass before controls: %v", clean)
	}
	controls := []struct {
		name   string
		mutate func(*phase40SuccessorLedger, *[]string, []string)
		want   string
	}{
		{"missing-row", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) { ledger.Entries = ledger.Entries[:2] }, "exactly the three Phase40 source paths"},
		{"extra-row", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) {
			ledger.Entries = append(ledger.Entries, phase40SuccessorRow{Path: "examples/longest_line/extra.schway", SourceSHA: "sha256:" + strings.Repeat("0", 64), Reason: "control", PhaseOwner: "40-04"})
		}, "unsafe Phase40 successor path"},
		{"duplicate-row", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) { ledger.Entries[1] = ledger.Entries[0] }, "duplicate Phase40 successor path"},
		{"unsorted-row", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) {
			ledger.Entries[0], ledger.Entries[2] = ledger.Entries[2], ledger.Entries[0]
		}, "sorted and unique"},
		{"wrong-predecessor", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) {
			wrong := "sha256:" + strings.Repeat("0", 64)
			ledger.Entries[0].PredecessorSHA = &wrong
		}, "predecessor differs from the pinned Phase39 source"},
		{"wrong-successor", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) {
			ledger.Entries[0].SourceSHA = "sha256:" + strings.Repeat("0", 64)
		}, "successor differs from the pinned Phase40 source"},
		{"malformed-hash", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) { ledger.Entries[0].SourceSHA = "bad" }, "source hash is malformed"},
		{"blank-reason", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) { ledger.Entries[0].Reason = " \t" }, "nonblank reason"},
		{"unsafe-path", func(ledger *phase40SuccessorLedger, _ *[]string, _ []string) {
			ledger.Entries[0].Path = "../../outside.schway"
		}, "unsafe Phase40 successor path"},
		{"old-frozen-path", func(ledger *phase40SuccessorLedger, _ *[]string, frozen []string) { ledger.Entries[0].Path = frozen[0] }, "old frozen source cannot be exempted"},
		{"missing-tracked-source", func(_ *phase40SuccessorLedger, tracked *[]string, _ []string) {
			*tracked = phase34RemoveString(*tracked, phase34Phase40Paths[0])
		}, "frozen or ledgered source is missing from tracked inventory"},
		{"extra-tracked-source", func(_ *phase40SuccessorLedger, tracked *[]string, _ []string) {
			*tracked = append(*tracked, "examples/longest_line/undeclared.schway")
			sort.Strings(*tracked)
		}, "tracked source is neither frozen nor explicitly ledgered"},
	}
	for _, control := range controls {
		control := control
		t.Run("phase34/"+control.name, func(t *testing.T) {
			if clean := phase34Phase40AdmissionProblems(inputs.ledger, inputs.frozen, inputs.additions, inputs.prior, inputs.phase41); len(clean) != 0 {
				t.Fatalf("Phase34 baseline before %s: %v", control.name, clean)
			}
			mutant := phase34CloneSuccessorLedger(inputs.ledger)
			tracked := append([]string(nil), inputs.additions...)
			control.mutate(&mutant, &tracked, inputs.frozen)
			problems := phase34Phase40AdmissionProblems(mutant, inputs.frozen, tracked, inputs.prior, inputs.phase41)
			if !strings.Contains(strings.Join(problems, "; "), control.want) {
				t.Fatalf("Phase34 control %s did not reach %q: %v", control.name, control.want, problems)
			}
			if clean := phase34Phase40AdmissionProblems(inputs.ledger, inputs.frozen, inputs.additions, inputs.prior, inputs.phase41); len(clean) != 0 {
				t.Fatalf("Phase34 baseline after %s: %v", control.name, clean)
			}
			phase34Phase40AssertHistoricalSnapshot(t, snapshot)
		})
	}
}

type phase34Phase40AdmissionInput struct {
	ledger    phase40SuccessorLedger
	phase41   phase34Phase41FixtureLedger
	frozen    []string
	additions []string
	prior     []string
}

var phase34Phase40Paths = []string{
	"examples/longest_line/lib/longest_line.schway",
	"examples/longest_line/lib/scan.schway",
	"examples/longest_line/longest_line.schway",
}

func phase34Phase40Inputs(t *testing.T) phase34Phase40AdmissionInput {
	t.Helper()
	corpus := phase34LoadCorpus(t)
	frozen := phase34EntryPaths(corpus.Entries)
	tracked := phase34CurrentTrackedSchwayPaths(t)
	var additions []string
	for _, path := range tracked {
		if !phase34Contains(frozen, path) {
			additions = append(additions, path)
		}
	}
	ledger := phase34ReadSuccessorLedger(t)
	phase41 := phase34LoadPhase41FixtureLedger(t)
	prior := make([]string, 0, len(additions)-len(phase34Phase40Paths))
	for _, path := range additions {
		if !phase34Contains(phase34Phase40Paths, path) && !phase34Contains(phase34Phase41Paths, path) {
			prior = append(prior, path)
		}
	}
	return phase34Phase40AdmissionInput{ledger: ledger, phase41: phase41, frozen: frozen, additions: additions, prior: prior}
}

func phase34ReadSuccessorLedger(t *testing.T) phase40SuccessorLedger {
	t.Helper()
	raw, err := os.ReadFile(testsupport.ProjectPath("testdata", "phase40", "new-fixture-ledger.json"))
	if err != nil {
		t.Fatalf("read Phase40 successor ledger: %v", err)
	}
	var ledger phase40SuccessorLedger
	if err := json.Unmarshal(raw, &ledger); err != nil {
		t.Fatalf("decode Phase40 successor ledger: %v", err)
	}
	return ledger
}

func phase34CloneSuccessorLedger(source phase40SuccessorLedger) phase40SuccessorLedger {
	clone := phase40SuccessorLedger{Schema: source.Schema, Entries: append([]phase40SuccessorRow(nil), source.Entries...)}
	for i := range clone.Entries {
		if source.Entries[i].PredecessorSHA != nil {
			value := *source.Entries[i].PredecessorSHA
			clone.Entries[i].PredecessorSHA = &value
		}
	}
	return clone
}

func phase34RemoveString(values []string, target string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != target {
			result = append(result, value)
		}
	}
	return result
}

func phase34ValidPhase40Hash(value string) bool {
	if len(value) != len("sha256:")+64 || !strings.HasPrefix(value, "sha256:") {
		return false
	}
	return strings.Trim(value[len("sha256:"):], "0123456789abcdef") == ""
}

func phase34Phase40AdmissionProblems(ledger phase40SuccessorLedger, frozen, tracked, prior []string, phase41 phase34Phase41FixtureLedger) []string {
	type pinned struct{ state, predecessor, successor string }
	want := map[string]pinned{
		"examples/longest_line/lib/longest_line.schway": {"replaced", "sha256:c33a513118059536de381cba200600ff496e4c47c855f67aeab46024e017ebb0", "sha256:524eaf01d8bc2f4e7e0c48c530d5768b727b8d9af4e2f325d97bf3c39e12f0f4"},
		"examples/longest_line/lib/scan.schway":         {"new", "", "sha256:b5efd71d8c5bd7aca4be70c1257cedd7afe192089c030cc5763fd5334040ea4b"},
		"examples/longest_line/longest_line.schway":     {"replaced", "sha256:a21dbbb86de1449f64945ec1a669e5a5e19a62e9bc4ce4ebbce62e4634e9c856", "sha256:445cc4a0c78549543597b0a4f01e302abd8e57be4e9d9abffb2842371480bd3d"},
	}
	var problems []string
	if ledger.Schema != "phase40.new-fixture-ledger/1" {
		problems = append(problems, "Phase40 successor ledger schema changed")
	}
	paths := make([]string, 0, len(ledger.Entries))
	seen := map[string]bool{}
	for _, row := range ledger.Entries {
		paths = append(paths, row.Path)
		pinnedRow, allowed := want[row.Path]
		clean := filepath.Clean(filepath.FromSlash(row.Path))
		if phase34Contains(frozen, row.Path) {
			problems = append(problems, row.Path+": old frozen source cannot be exempted")
		}
		if row.Path == "" || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.ToSlash(clean) != row.Path || !allowed {
			problems = append(problems, row.Path+": unsafe Phase40 successor path")
			continue
		}
		if seen[row.Path] {
			problems = append(problems, row.Path+": duplicate Phase40 successor path")
		}
		seen[row.Path] = true
		if row.PredecessorState != pinnedRow.state {
			problems = append(problems, row.Path+": predecessor state differs from the pinned source history")
		}
		if pinnedRow.predecessor == "" {
			if row.PredecessorSHA != nil {
				problems = append(problems, row.Path+": new source must have a null predecessor hash")
			}
		} else if row.PredecessorSHA == nil || *row.PredecessorSHA != pinnedRow.predecessor {
			problems = append(problems, row.Path+": predecessor differs from the pinned Phase39 source")
		}
		if !phase34ValidPhase40Hash(row.SourceSHA) {
			problems = append(problems, row.Path+": Phase40 source hash is malformed")
		} else if row.SourceSHA != pinnedRow.successor {
			problems = append(problems, row.Path+": successor differs from the pinned Phase40 source")
		}
		if strings.TrimSpace(row.Reason) == "" {
			problems = append(problems, row.Path+": Phase40 successor requires a nonblank reason")
		}
		if row.PhaseOwner != "40-04" {
			problems = append(problems, row.Path+": Phase40 successor owner differs from 40-04")
		}
		source, err := os.ReadFile(testsupport.ProjectPath(filepath.FromSlash(row.Path)))
		if err != nil {
			problems = append(problems, row.Path+": Phase40 current source is missing")
		} else if fmt.Sprintf("sha256:%x", sha256.Sum256(source)) != row.SourceSHA {
			problems = append(problems, row.Path+": Phase40 source hash differs from the working tree")
		}
	}
	if !sort.StringsAreSorted(paths) || phase34DuplicateStrings(paths) {
		problems = append(problems, "Phase40 successor paths must be sorted and unique")
	}
	if !equalStrings(paths, phase34Phase40Paths) {
		problems = append(problems, "Phase40 ledger must contain exactly the three Phase40 source paths")
	}
	allowed := make([]string, 0, len(prior)+len(phase34Phase40Paths))
	allowed = append(allowed, prior...)
	allowed = append(allowed, phase34Phase40Paths...)
	problems = append(problems, phase34Phase41SuccessorProblems(phase41, frozen, allowed, tracked)...)
	allowed = append(allowed, phase34Phase41Paths...)
	for _, path := range tracked {
		if !phase34Contains(allowed, path) {
			problems = append(problems, path+": tracked source is neither frozen nor explicitly ledgered")
		}
	}
	for _, path := range phase34Phase40Paths {
		if !phase34Contains(tracked, path) {
			problems = append(problems, path+": frozen or ledgered source is missing from tracked inventory")
		}
	}
	return problems
}

func phase34Phase40HistoricalSnapshot(t *testing.T) map[string][]byte {
	t.Helper()
	paths := []string{
		testsupport.ProjectPath("testdata", "phase34", "prechange-corpus.json"),
		testsupport.ProjectPath("testdata", "phase36", "prechange-corpus.json"),
		testsupport.ProjectPath("testdata", "phase36", "new-fixture-ledger.json"),
		testsupport.ProjectPath("testdata", "phase37", "new-fixture-ledger.json"),
		testsupport.ProjectPath("testdata", "phase39", "new-fixture-ledger.json"),
		testsupport.ProjectPath("testdata", "phase40", "new-fixture-ledger.json"),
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

func phase34Phase40AssertHistoricalSnapshot(t *testing.T, snapshot map[string][]byte) {
	t.Helper()
	for path, expected := range snapshot {
		actual, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(actual, expected) {
			t.Errorf("Phase40 changed preserved historical bytes at %s (read error: %v)", path, err)
		}
	}
}
