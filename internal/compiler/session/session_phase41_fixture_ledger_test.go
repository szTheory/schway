package session_test

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	compilerSession "github.com/szTheory/schway/internal/compiler/session"
)

const phase41WCSourcePath = "examples/longest_line/wc.schway"

type phase41SuccessorLedger struct {
	Schema  string                      `json:"schema"`
	Entries []phase41SuccessorLedgerRow `json:"entries"`
}

type phase41SuccessorLedgerRow struct {
	Path             string  `json:"path"`
	PredecessorState string  `json:"predecessor_state"`
	PredecessorSHA   *string `json:"predecessor_sha256"`
	SourceSHA        string  `json:"source_sha256"`
	Reason           string  `json:"reason"`
	PhaseOwner       string  `json:"phase_owner"`
}

type phase41Phase34Inputs struct {
	frozen    []string
	phase36   phase34NewFixtureLedger
	phase37   phase34Phase37FixtureLedger
	phase39   phase34Phase39FixtureLedger
	phase41   phase34Phase41FixtureLedger
	additions []string
	prior     []string
}

func TestPhase41FixtureLedgerAdmissions(t *testing.T) {
	phase34Snapshot := phase34Phase40HistoricalSnapshot(t)
	phase34 := phase41LoadPhase34Inputs(t)
	if phase34Contains(phase34.prior, phase41WCSourcePath) {
		t.Fatalf("Phase41 source %q is silently admitted as an unledgered prior source", phase41WCSourcePath)
	}
	phase41Ledger := phase41FromPhase34(phase34.phase41)
	phase34Problems := phase41RunPhase34(phase34, phase41Ledger, phase34.additions)
	if len(phase34Problems) != 0 {
		t.Fatalf("independent Phase34 current census rejected exact Phase41 addition: %s", strings.Join(phase34Problems, "; "))
	}
	phase36Tracked := compilerSession.Phase41TrackedSourcesForTest(t)
	phase36Problems := phase41RunPhase36(t, phase41Ledger, phase36Tracked)
	if len(phase36Problems) != 0 {
		t.Fatalf("independent Phase36 current census rejected exact Phase41 addition: %s", strings.Join(phase36Problems, "; "))
	}
	phase34Phase40AssertHistoricalSnapshot(t, phase34Snapshot)
}

func TestPhase41FixtureLedgerControls(t *testing.T) {
	phase34Snapshot := phase34Phase40HistoricalSnapshot(t)
	phase34 := phase41LoadPhase34Inputs(t)
	phase36Tracked := compilerSession.Phase41TrackedSourcesForTest(t)
	controls := phase41LedgerControls(phase34.frozen[0])
	t.Run("phase34", func(t *testing.T) {
		for _, control := range controls {
			control := control
			t.Run(control.name, func(t *testing.T) {
				ledger := phase41Clone(phase41FromPhase34(phase34.phase41))
				tracked := append([]string(nil), phase34.additions...)
				allTracked := append([]string(nil), phase36Tracked...)
				if control.mutate != nil {
					control.mutate(&ledger, &tracked, &allTracked)
				}
				problems := phase41RunPhase34(phase34, ledger, tracked)
				phase41RequireControl(t, "Phase34", control.name, problems, control.want34)
				if clean := phase41RunPhase34(phase34, phase41FromPhase34(phase34.phase41), phase34.additions); len(clean) != 0 {
					t.Fatalf("Phase34 baseline after %s: %s", control.name, strings.Join(clean, "; "))
				}
				phase34Phase40AssertHistoricalSnapshot(t, phase34Snapshot)
			})
		}
	})
	t.Run("phase36", func(t *testing.T) {
		for _, control := range controls {
			control := control
			t.Run(control.name, func(t *testing.T) {
				ledger := phase41Clone(phase41FromPhase34(phase34.phase41))
				tracked := append([]string(nil), phase34.additions...)
				allTracked := append([]string(nil), phase36Tracked...)
				if control.mutate != nil {
					control.mutate(&ledger, &tracked, &allTracked)
				}
				problems := phase41RunPhase36(t, ledger, allTracked)
				phase41RequireControl(t, "Phase36", control.name, problems, control.want36)
				if clean := phase41RunPhase36(t, phase41FromPhase34(phase34.phase41), phase36Tracked); len(clean) != 0 {
					t.Fatalf("Phase36 baseline after %s: %s", control.name, strings.Join(clean, "; "))
				}
				phase34Phase40AssertHistoricalSnapshot(t, phase34Snapshot)
			})
		}
	})
}

type phase41LedgerControl struct {
	name   string
	mutate func(*phase41SuccessorLedger, *[]string, *[]string)
	want34 string
	want36 string
}

func phase41LedgerControls(frozenPath string) []phase41LedgerControl {
	return []phase41LedgerControl{
		{name: "clean", want34: "", want36: ""},
		{name: "missing-row", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) { ledger.Entries = nil }, want34: "Phase41 ledger must contain exactly the wc source path", want36: "Phase41 ledger must contain exactly the wc source path"},
		{name: "extra-row", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) {
			ledger.Entries = append(ledger.Entries, phase41SuccessorLedgerRow{Path: "examples/longest_line/extra.schway", SourceSHA: "sha256:" + strings.Repeat("0", 64), Reason: "control", PhaseOwner: "41-01"})
		}, want34: "unsafe Phase41 successor path", want36: "unsafe Phase41 successor path"},
		{name: "duplicate-row", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) {
			ledger.Entries = append(ledger.Entries, phase41SuccessorLedgerRow{Path: ledger.Entries[0].Path, PredecessorState: ledger.Entries[0].PredecessorState, PredecessorSHA: ledger.Entries[0].PredecessorSHA, SourceSHA: ledger.Entries[0].SourceSHA, Reason: ledger.Entries[0].Reason, PhaseOwner: ledger.Entries[0].PhaseOwner})
		}, want34: "duplicate Phase41 successor path", want36: "duplicate Phase41 successor row"},
		{name: "unsorted-row", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) {
			ledger.Entries = append(ledger.Entries, phase41SuccessorLedgerRow{Path: "examples/longest_line/a.schway", SourceSHA: "sha256:" + strings.Repeat("0", 64), Reason: "control", PhaseOwner: "41-01"})
		}, want34: "Phase41 successor paths must be sorted and unique", want36: "Phase41 source paths must be sorted and unique"},
		{name: "unsafe-path", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) { ledger.Entries[0].Path = "../../outside.schway" }, want34: "unsafe Phase41 successor path", want36: "unsafe Phase41 successor path"},
		{name: "malformed-hash", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) { ledger.Entries[0].SourceSHA = "bad" }, want34: "Phase41 source hash is malformed", want36: "Phase41 source hash is malformed"},
		{name: "wrong-source-hash", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) {
			ledger.Entries[0].SourceSHA = "sha256:" + strings.Repeat("0", 64)
		}, want34: "Phase41 source hash differs from its pinned addition", want36: "Phase41 source hash does not match the pinned source"},
		{name: "wrong-predecessor", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) {
			wrong := "sha256:" + strings.Repeat("0", 64)
			ledger.Entries[0].PredecessorState = "replaced"
			ledger.Entries[0].PredecessorSHA = &wrong
		}, want34: "Phase41 predecessor state must be new", want36: "Phase41 predecessor state must be new"},
		{name: "blank-reason", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) { ledger.Entries[0].Reason = " \t" }, want34: "Phase41 ledger requires a nonblank reason", want36: "Phase41 source row needs a nonblank reason"},
		{name: "frozen-exemption", mutate: func(ledger *phase41SuccessorLedger, _, _ *[]string) {
			ledger.Entries[0].Path = frozenPath
		}, want34: "old frozen source cannot be exempted by Phase41", want36: "old frozen source cannot be exempted by Phase41"},
		{name: "missing-tracked-source", mutate: func(_ *phase41SuccessorLedger, phase34Tracked, phase36Tracked *[]string) {
			*phase34Tracked = phase34RemoveString(*phase34Tracked, phase41WCSourcePath)
			*phase36Tracked = phase41RemoveString(*phase36Tracked, phase41WCSourcePath)
		}, want34: "Phase41 ledgered source is missing from tracked inventory", want36: "Phase41 ledgered source is missing from tracked inventory"},
		{name: "extra-tracked-source", mutate: func(_ *phase41SuccessorLedger, phase34Tracked, phase36Tracked *[]string) {
			*phase34Tracked = append(*phase34Tracked, "examples/longest_line/undeclared.schway")
			*phase36Tracked = append(*phase36Tracked, "examples/longest_line/undeclared.schway")
			sort.Strings(*phase34Tracked)
			sort.Strings(*phase36Tracked)
		}, want34: "tracked source is neither frozen nor explicitly ledgered", want36: "source is not frozen or an exact declared successor"},
	}
}

func phase41RequireControl(t *testing.T, consumer, name string, problems []string, expected string) {
	t.Helper()
	joined := strings.Join(problems, "; ")
	if expected == "" {
		if len(problems) != 0 {
			t.Fatalf("%s clean baseline: %s", consumer, joined)
		}
		return
	}
	if !strings.Contains(joined, expected) {
		t.Fatalf("%s control %s did not reach %q: %s", consumer, name, expected, joined)
	}
}

func phase41LoadPhase34Inputs(t *testing.T) phase41Phase34Inputs {
	t.Helper()
	corpus := phase34LoadCorpus(t)
	frozen := phase34EntryPaths(corpus.Entries)
	tracked := phase34CurrentTrackedSchwayPaths(t)
	var additions, prior []string
	for _, path := range tracked {
		if phase34Contains(frozen, path) {
			continue
		}
		additions = append(additions, path)
		if !phase34Contains(phase34Phase40Paths, path) && !phase34Contains(phase34Phase41Paths, path) {
			prior = append(prior, path)
		}
	}
	return phase41Phase34Inputs{
		frozen: frozen, phase36: phase34LoadNewFixtureLedger(t),
		phase37: phase34LoadPhase37FixtureLedger(t), phase39: phase34LoadPhase39FixtureLedger(t),
		phase41: phase34LoadPhase41FixtureLedger(t), additions: additions, prior: prior,
	}
}

func phase41RunPhase34(inputs phase41Phase34Inputs, ledger phase41SuccessorLedger, additions []string) []string {
	return phase34AdditionProblemsWithPhase41(inputs.frozen, inputs.phase36, inputs.phase37, inputs.phase39, additions, phase41ToPhase34(ledger))
}

func phase41RunPhase36(t *testing.T, ledger phase41SuccessorLedger, tracked []string) []string {
	t.Helper()
	raw, err := json.Marshal(ledger)
	if err != nil {
		t.Fatalf("marshal Phase41 control ledger: %v", err)
	}
	return compilerSession.Phase41InventoryProblemsForTest(t, raw, tracked)
}

func phase41FromPhase34(source phase34Phase41FixtureLedger) phase41SuccessorLedger {
	ledger := phase41SuccessorLedger{Schema: source.Schema, Entries: make([]phase41SuccessorLedgerRow, len(source.Entries))}
	for index, row := range source.Entries {
		ledger.Entries[index] = phase41SuccessorLedgerRow{Path: row.Path, PredecessorState: row.PredecessorState, PredecessorSHA: phase41CloneHash(row.PredecessorSHA), SourceSHA: row.SourceSHA, Reason: row.Reason, PhaseOwner: row.PhaseOwner}
	}
	return ledger
}

func phase41ToPhase34(source phase41SuccessorLedger) phase34Phase41FixtureLedger {
	ledger := phase34Phase41FixtureLedger{Schema: source.Schema, Entries: make([]phase34Phase41FixtureRow, len(source.Entries))}
	for index, row := range source.Entries {
		ledger.Entries[index] = phase34Phase41FixtureRow{Path: row.Path, PredecessorState: row.PredecessorState, PredecessorSHA: phase41CloneHash(row.PredecessorSHA), SourceSHA: row.SourceSHA, Reason: row.Reason, PhaseOwner: row.PhaseOwner}
	}
	return ledger
}

func phase41Clone(source phase41SuccessorLedger) phase41SuccessorLedger {
	clone := phase41SuccessorLedger{Schema: source.Schema, Entries: append([]phase41SuccessorLedgerRow(nil), source.Entries...)}
	for index := range clone.Entries {
		clone.Entries[index].PredecessorSHA = phase41CloneHash(source.Entries[index].PredecessorSHA)
	}
	return clone
}

func phase41CloneHash(source *string) *string {
	if source == nil {
		return nil
	}
	value := *source
	return &value
}

func phase41RemoveString(values []string, target string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != target {
			result = append(result, value)
		}
	}
	return result
}
