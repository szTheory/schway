package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/exitcode"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase40DiagnosticEvidence struct {
	Schema          string                          `json:"schema"`
	CapturedAt      string                          `json:"captured_at"`
	TemporaryPrefix string                          `json:"temporary_prefix"`
	GlowPath        string                          `json:"glow_path"`
	GlowVersion     string                          `json:"glow_version"`
	Cases           []phase40DiagnosticEvidenceCase `json:"cases"`
}

type phase40DiagnosticEvidenceCase struct {
	Name     string            `json:"name"`
	MainFile string            `json:"main_file"`
	Source   string            `json:"source"`
	Files    map[string]string `json:"files"`
	Exit     int               `json:"exit"`
	Stdout   string            `json:"stdout"`
	Stderr   string            `json:"stderr"`
}

type phase40DiagnosticFact struct {
	Code  string
	Start int
	End   int
}

func TestPhase40ProductDiagnosticGuidance(t *testing.T) {
	children := []string{"unknown-projection", "unicode-field-context", "unsupported-constructor", "bound-local-correction", "unbound-local-control"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate diagnostic sample %q", child)
			}
			seen[child] = true
			var source string
			switch child {
			case "unicode-field-context":
				source = `module phase40.unicode_diagnostic_cli
export {}
record Count { 一: U64 二: U64 三: U64 四: U64 五: U64 }
fn main(input: U64) -> U64 {
  let count = Count {
    一: input 二: input 三: input 四: input 五: input
  }
  let result = count.typo
  result
}
`
			case "unknown-projection":
				source = `module phase40.diagnostic_cli
export {}
record Count { value: U64 }
fn main(input: U64) -> U64 {
  let count = Count { value: input }
  let result = count.typo
  result
}
`
			case "unsupported-constructor":
				source = `module phase40.literal_diagnostic
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let count = Count { value: 7 }
  count
}
`
			case "bound-local-correction":
				source = `module phase40.bound_correction
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let value = 7
  let count = Count { value: value }
  count
}
`
			case "unbound-local-control":
				source = `module phase40.unbound_control
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let count = Count { value: absent }
  count
}
`
			default:
				t.Fatalf("unregistered diagnostic sample %q", child)
			}
			path := filepath.Join(t.TempDir(), "main.schway")
			if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := captureLangRun(t, []string{"check", path})
			if child == "bound-local-correction" {
				if code != exitcode.Success || stderr != "" || !strings.Contains(stdout, "check pass") {
					t.Fatalf("bound-local correction = (%d,%q,%q), want a passing check", code, stdout, stderr)
				}
				return
			}
			if code != exitcode.Invalid || stdout != "" || stderr == "" {
				t.Fatalf("CLI check = (%d,%q,%q), want invalid source on stderr", code, stdout, stderr)
			}
			var wants []string
			var markerLine, markerToken string
			switch child {
			case "unicode-field-context":
				wants = []string{"check.product_projection", `fields: \u{4E00}, \u{4E8C}, \u{4E09} ...`}
				if strings.Contains(stderr, `\u{56DB}`) {
					t.Fatalf("Unicode field suggestions exceed the escaped column budget: %q", stderr)
				}
				markerLine, markerToken = "  let result = count.typo", "typo"
			case "unknown-projection":
				wants = []string{"check.product_projection", `record "Count"`, `field "typo"`, "select a declared field"}
				markerLine, markerToken = "  let result = count.typo", "typo"
			case "unsupported-constructor":
				wants = []string{"surface.unsupported_product_form", "bound U64 locals", "Example:", "record Count { value: U64 }", "let value = 7", "let count = Count { value: value }"}
				markerLine, markerToken = "  let count = Count { value: 7 }", "7"
			case "unbound-local-control":
				wants = []string{"name.unknown", "constructor value must name an already-bound local"}
				markerLine, markerToken = "  let count = Count { value: absent }", "absent"
			}
			for _, want := range wants {
				if !strings.Contains(stderr, want) {
					t.Errorf("real CLI diagnostic omitted %q:\n%s", want, stderr)
				}
			}
			if child != "unbound-local-control" {
				phase40AssertHumanMarker(t, stderr, markerLine, markerToken)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("diagnostic samples executed=%d, want exact inventory %v (seen=%v)", len(seen), children, seen)
	}
}

func phase40AssertHumanMarker(t *testing.T, output, sourceLine, token string) {
	t.Helper()
	lines := strings.Split(output, "\n")
	for index, line := range lines {
		if line != sourceLine {
			continue
		}
		if index+1 >= len(lines) {
			t.Fatalf("human output ended after source line %q: %q", sourceLine, output)
		}
		want := strings.Index(sourceLine, token)
		got := strings.Index(lines[index+1], "^")
		if want < 0 || got != want {
			t.Fatalf("marker column=%d, want token %q at column %d; source=%q marker=%q", got, token, want, sourceLine, lines[index+1])
		}
		return
	}
	t.Fatalf("human output omitted source line %q: %q", sourceLine, output)
}

func TestPhase40ProductDiagnosticReviewEvidence(t *testing.T) {
	const phaseDir = ".planning/phases/40-shared-scanstats-and-product-types"
	evidencePath := testsupport.ProjectPath(phaseDir, "evidence", "diagnostic-uat-samples-g40-1.json")
	markdownPath := testsupport.ProjectPath(phaseDir, "evidence", "diagnostic-uat-g40-1.md")
	glowPath := testsupport.ProjectPath(phaseDir, "evidence", "diagnostic-uat-g40-1-glow80.txt")
	evidenceBytes, err := os.ReadFile(evidencePath)
	if err != nil {
		t.Fatalf("fresh diagnostic sample evidence is required: %v", err)
	}
	var evidence phase40DiagnosticEvidence
	if err := json.Unmarshal(evidenceBytes, &evidence); err != nil {
		t.Fatalf("decode fresh diagnostic sample evidence: %v", err)
	}
	if evidence.Schema != "schway.phase40.diagnostic-uat-samples/1" || evidence.CapturedAt == "" ||
		evidence.TemporaryPrefix == "" || evidence.GlowPath == "" || evidence.GlowVersion == "" {
		t.Fatalf("fresh diagnostic evidence metadata is incomplete: %+v", evidence)
	}
	markdownBytes, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatalf("concise diagnostic review excerpt is required: %v", err)
	}
	glowBytes, err := os.ReadFile(glowPath)
	if err != nil {
		t.Fatalf("retained Glow80 output is required: %v", err)
	}
	markdown, rendered := string(markdownBytes), string(glowBytes)
	wants := []struct {
		name, code, anchor, token string
		accepted                  bool
	}{
		{name: "missing-fields", code: "check.product_missing_fields", anchor: "let pair = Pair {", token: "Pair"},
		{name: "unknown-projection", code: "check.product_projection", anchor: "count.typo", token: "typo"},
		{name: "unsupported-constructor", code: "surface.unsupported_product_form", anchor: "value: 7", token: "7"},
		{name: "hidden-type-import", code: "module.not_exported", anchor: "type Count", token: "type Count"},
		{name: "bound-local-correction", accepted: true},
	}
	if len(evidence.Cases) != len(wants) {
		t.Fatalf("saved case count=%d, want explicit five-case inventory", len(evidence.Cases))
	}
	byName := make(map[string]phase40DiagnosticEvidenceCase, len(evidence.Cases))
	for _, sample := range evidence.Cases {
		if _, duplicate := byName[sample.Name]; duplicate {
			t.Fatalf("duplicate saved diagnostic sample %q", sample.Name)
		}
		byName[sample.Name] = sample
	}
	for _, want := range wants {
		want := want
		t.Run(want.name, func(t *testing.T) {
			sample, exists := byName[want.name]
			if !exists || sample.MainFile == "" || sample.Source == "" || sample.Files[sample.MainFile] != sample.Source {
				t.Fatalf("saved sample %q is absent or incomplete: %+v", want.name, sample)
			}
			for file, source := range sample.Files {
				if filepath.IsAbs(file) || filepath.Clean(file) == ".." || strings.HasPrefix(filepath.Clean(file), ".."+string(filepath.Separator)) {
					t.Fatalf("saved sample path escapes its fixture root: %q", file)
				}
				phase40AssertShortASCII(t, file, source)
			}
			section := phase40ReviewSection(markdown, want.name)
			if section == "" || !strings.Contains(section, sample.Source) {
				t.Fatalf("review Markdown omits the full %q source", want.name)
			}
			for file, source := range sample.Files {
				if !strings.Contains(section, source) {
					t.Fatalf("review Markdown omits source file %q for %s", file, want.name)
				}
			}
			fixtureRoot := t.TempDir()
			for relative, source := range sample.Files {
				path := filepath.Join(fixtureRoot, relative)
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			mainPath := filepath.Join(fixtureRoot, sample.MainFile)
			actualExit, actualStdout, actualStderr := captureLangRun(t, []string{"check", mainPath})
			if want.accepted {
				if sample.Exit != exitcode.Success || actualExit != exitcode.Success || sample.Stderr != "" || actualStderr != "" ||
					!strings.Contains(sample.Stdout, "check pass") || !strings.Contains(actualStdout, "check pass") {
					t.Fatalf("bound-local sample did not check: saved=(%d,%q,%q) actual=(%d,%q,%q)", sample.Exit, sample.Stdout, sample.Stderr, actualExit, actualStdout, actualStderr)
				}
				if !strings.Contains(sample.Source, "let value = 7") || !strings.Contains(sample.Source, "let count = Count { value: value }") ||
					strings.Index(sample.Source, "let value = 7") > strings.Index(sample.Source, "let count = Count {") {
					t.Fatalf("bound-local correction no longer binds 7 before construction: %q", sample.Source)
				}
				if len(phase40DiagnosticFacts(t, sample.Stderr)) != 0 || len(phase40DiagnosticFacts(t, actualStderr)) != 0 {
					t.Fatalf("passing correction unexpectedly retained diagnostics: saved=%q actual=%q", sample.Stderr, actualStderr)
				}
				return
			}
			if sample.Exit != exitcode.Invalid || actualExit != exitcode.Invalid || sample.Stdout != "" || actualStdout != "" || sample.Stderr == "" || actualStderr == "" {
				t.Fatalf("refused sample has wrong process outcome: saved=(%d,%q,%q) actual=(%d,%q,%q)", sample.Exit, sample.Stdout, sample.Stderr, actualExit, actualStdout, actualStderr)
			}
			start := strings.Index(sample.Source, want.anchor)
			if start < 0 {
				t.Fatalf("expected token anchor %q absent from saved source", want.anchor)
			}
			switch want.name {
			case "missing-fields":
				start += len("let pair = ")
			case "unknown-projection":
				start += len("count.")
			case "unsupported-constructor":
				start += len("value: ")
			}
			end := start + len(want.token)
			for _, output := range []string{sample.Stderr, actualStderr} {
				facts := phase40DiagnosticFacts(t, output)
				if len(facts) != 1 || facts[0] != (phase40DiagnosticFact{Code: want.code, Start: start, End: end}) {
					t.Fatalf("%s diagnostics=%+v, want code %s at token [%d:%d]", want.name, facts, want.code, start, end)
				}
			}
			jsonExit, jsonOutput, jsonError := captureLangRun(t, []string{"--json", "check", mainPath})
			if jsonExit != exitcode.Invalid || jsonError != "" {
				t.Fatalf("JSON check outcome=(%d,%q,%q), want invalid result on stdout", jsonExit, jsonOutput, jsonError)
			}
			var jsonResult struct {
				Diagnostics []struct {
					Code    string `json:"code"`
					Primary struct {
						Start int `json:"start"`
						End   int `json:"end"`
					} `json:"primary_span"`
					Repairs []json.RawMessage `json:"repairs"`
				} `json:"diagnostics"`
			}
			if err := json.Unmarshal([]byte(jsonOutput), &jsonResult); err != nil || len(jsonResult.Diagnostics) != 1 {
				t.Fatalf("decode one refusal with no repairs: err=%v output=%q", err, jsonOutput)
			}
			diagnostic := jsonResult.Diagnostics[0]
			if diagnostic.Code != want.code || diagnostic.Primary.Start != start || diagnostic.Primary.End != end || len(diagnostic.Repairs) != 0 {
				t.Fatalf("JSON diagnostic=%+v, want %s [%d:%d] without repairs", diagnostic, want.code, start, end)
			}
		})
	}
	for _, testCase := range []struct{ name, line, token string }{
		{name: "unknown-projection", line: "  let result = count.typo", token: "typo"},
		{name: "unsupported-constructor", line: "  let count = Count { value: 7 }", token: "7"},
	} {
		section := phase40ReviewSection(markdown, testCase.name)
		phase40AssertAlignedReviewRow(t, section, testCase.line, testCase.token, "raw Markdown")
		section = phase40ReviewSection(rendered, testCase.name)
		phase40AssertAlignedReviewRow(t, section, testCase.line, testCase.token, "retained Glow80 output")
	}
}

func phase40AssertShortASCII(t *testing.T, name, source string) {
	t.Helper()
	for lineNumber, line := range strings.Split(source, "\n") {
		if len(line) > 60 {
			t.Fatalf("%s source line %d has %d columns, want at most 60: %q", name, lineNumber+1, len(line), line)
		}
		for column := 0; column < len(line); column++ {
			if line[column] < 0x20 || line[column] > 0x7e {
				t.Fatalf("%s source line %d contains non-printable ASCII at %d: %q", name, lineNumber+1, column, line)
			}
		}
	}
}

func phase40DiagnosticFacts(t *testing.T, output string) []phase40DiagnosticFact {
	t.Helper()
	var facts []phase40DiagnosticFact
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "diagnostic:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			t.Fatalf("malformed diagnostic line %q", line)
		}
		span := strings.Trim(fields[2], "[]")
		parts := strings.Split(span, ":")
		if len(parts) != 2 {
			t.Fatalf("malformed diagnostic span %q in %q", span, line)
		}
		start, errStart := strconv.Atoi(parts[0])
		end, errEnd := strconv.Atoi(parts[1])
		if errStart != nil || errEnd != nil {
			t.Fatalf("malformed diagnostic byte span %q in %q", span, line)
		}
		facts = append(facts, phase40DiagnosticFact{Code: fields[1], Start: start, End: end})
	}
	return facts
}

func phase40ReviewSection(content, name string) string {
	start := strings.Index(content, name)
	if start < 0 {
		return ""
	}
	end := len(content)
	for _, other := range []string{"missing-fields", "unknown-projection", "unsupported-constructor", "hidden-type-import", "bound-local-correction"} {
		if other == name {
			continue
		}
		if next := strings.Index(content[start+len(name):], other); next >= 0 && start+len(name)+next < end {
			end = start + len(name) + next
		}
	}
	return content[start:end]
}

func phase40AssertAlignedReviewRow(t *testing.T, content, sourceLine, token, artifact string) {
	t.Helper()
	wantColumn := strings.Index(sourceLine, token)
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for index, line := range lines {
		sourceColumn := strings.Index(line, sourceLine)
		if sourceColumn < 0 {
			continue
		}
		for next := index + 1; next < len(lines) && next <= index+2; next++ {
			caretColumn := strings.Index(lines[next], "^")
			if caretColumn >= 0 && caretColumn-sourceColumn == wantColumn {
				if wantColumn < 0 {
					t.Fatalf("%s source row does not contain target %q", artifact, token)
				}
				return
			}
		}
	}
	t.Fatalf("%s does not retain source/caret alignment for token %q at column %d", artifact, token, wantColumn)
}
