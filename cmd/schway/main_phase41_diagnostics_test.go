package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/exitcode"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase41UnitDiagnosticSpec struct {
	name, code, message string
	importType          string
	entryEdit           string
	libraryEdit         string
	entryHelper         string
	spanFile            string
	spanText            string
	markerLine          string
	markerToken         string
	correctionNote      string
}

const phase41UnitDiagnosticBody = `  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let stats = scan(view)
  let value = stats.amount
  write_u64(value)
  write_newline()`

const phase41UnitDiagnosticEntry = `module app.main

import lib.scan {
@@TYPE@@
  fn scan
}

export {}

foreign C {
  fn schway_file_bytes_acquire(
    path: PathToken
  ) -> FileBytes {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "acquire"
    abi: schway_file_bytes_acquire_fn
    allocator: "libc_malloc"
    release: "schway_file_bytes_release"
    fails: FileError
  }
  fn schway_file_bytes_view(
    owner: FileBytes
  ) -> ByteView {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "borrow"
    abi: schway_file_bytes_view_fn
  }
  fn schway_file_bytes_release(
    owner: FileBytes
  ) -> Unit {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "consume"
    abi: schway_file_bytes_release_fn
    allocator: "libc_malloc"
  }
}

data FileError =
  | FileTooLarge
  | FileUnavailable
  | AllocFailed

@@HELPER@@fn main(path: PathToken) -> Unit {
@@BODY@@
}
`

const phase41UnitDiagnosticLibrary = `module lib.scan

export {
  type Stats
  fn scan
}

record Stats {
  amount: U64
}

@@HELPER@@fn scan(bytes: ByteView) -> Stats {
  let amount = byte_len(bytes)
@@SCAN_BODY@@
}
`

var phase41UnitDiagnosticBaseBody = phase41UnitDiagnosticBody

func phase41UnitDiagnosticSources(spec phase41UnitDiagnosticSpec) (string, string) {
	typeImport := "  type Stats"
	if spec.name == "missing-imported-type" {
		typeImport = ""
	} else if spec.importType != "" && spec.importType != "@@default@@" {
		typeImport = spec.importType
	}
	body := phase41UnitDiagnosticBaseBody
	switch spec.entryEdit {
	case "unknown-projection":
		body = strings.Replace(body, "stats.amount", "stats.missing", 1)
	case "non-u64-projection":
		body = strings.Replace(body, "stats.amount", "stats.ready", 1)
	case "entry-loop":
		body = strings.Replace(body, "  write_u64(value)", "  while value < 1 {\n    write_u64(value)\n  }\n  write_u64(value)", 1)
	case "entry-branch":
		body = strings.Replace(body, "  write_u64(value)", "  if value < 1 {\n    write_u64(value)\n  } else {\n    write_newline()\n  }\n  write_u64(value)", 1)
	case "extra-call":
		body = strings.Replace(body, "  write_u64(value)", "  let adjusted = tweak(value)\n  write_u64(adjusted)", 1)
	case "":
	default:
		panic("unknown Phase 41 diagnostic entry edit: " + spec.entryEdit)
	}
	entry := strings.Replace(phase41UnitDiagnosticEntry, "@@TYPE@@", typeImport, 1)
	entry = strings.Replace(entry, "@@HELPER@@", spec.entryHelper, 1)
	entry = strings.Replace(entry, "@@BODY@@", body, 1)
	library := phase41UnitDiagnosticLibrary
	scanBody := "  let stats = Stats { amount: amount }\n  stats"
	helper := ""
	if spec.libraryEdit == "non-u64-projection" {
		library = strings.Replace(library, "  amount: U64", "  amount: U64\n  ready: Bool", 1)
		scanBody = "  let stats = Stats { amount: amount ready: amount }\n  stats"
	} else if spec.libraryEdit == "non-u64-correction" {
		library = strings.Replace(library, "  amount: U64", "  amount: U64\n  ready: U64", 1)
		scanBody = "  let stats = Stats { amount: amount ready: amount }\n  stats"
	}
	if spec.libraryEdit == "pre-release-write" {
		helper = `fn announce(value: U64) -> U64 {
  write_u64(value)
  value
}

`
		scanBody = "  let announced = announce(amount)\n" +
			"  let stats = Stats { amount: announced }\n  stats"
	}
	if spec.libraryEdit == "helper-effect" {
		helper = `fn emit(value: U64) -> U64 {
  write_u64(value)
  value
}

fn announce(value: U64) -> U64 {
  let emitted = emit(value)
  emitted
}

`
		scanBody = "  let announced = announce(amount)\n" +
			"  let stats = Stats { amount: announced }\n  stats"
	}
	if spec.libraryEdit != "" && spec.libraryEdit != "non-u64-projection" &&
		spec.libraryEdit != "non-u64-correction" && spec.libraryEdit != "pre-release-write" &&
		spec.libraryEdit != "helper-effect" {
		panic("unknown Phase 41 diagnostic library edit: " + spec.libraryEdit)
	}
	library = strings.Replace(library, "@@HELPER@@", helper, 1)
	library = strings.Replace(library, "@@SCAN_BODY@@", scanBody, 1)
	return entry, library
}

func phase41UnitDiagnosticCases() []phase41UnitDiagnosticSpec {
	return []phase41UnitDiagnosticSpec{
		{
			name: "missing-imported-type", code: "module.product_type_import",
			message: "explicitly imported flat product type", importType: "",
			spanFile: "main.schway", spanText: "scan",
			markerLine: "  let stats = scan(view)", markerToken: "scan",
			correctionNote: "add `type Stats` to the `lib.scan` import",
		},
		{
			name: "incorrect-imported-type", code: "module.not_exported",
			message: `does not export type "Hidden"`, importType: "  type Hidden",
			spanFile: "main.schway", spanText: "type Hidden",
			markerLine: "  type Hidden", markerToken: "type Hidden",
			correctionNote: "replace `type Hidden` with `type Stats`",
		},
		{
			name: "unknown-projection", code: "check.file_bytes_owner_product_projection",
			message:   phase41NeighborProjectionOnlyMessage,
			entryEdit: "unknown-projection", spanFile: "main.schway",
			spanText: "missing", markerLine: "  let value = stats.missing",
			markerToken: "missing", correctionNote: "project `stats.amount`",
		},
		{
			name: "non-u64-projection", code: "check.product_field_type_unsupported",
			message:   "record fields must have type U64 in this phase",
			entryEdit: "non-u64-projection", libraryEdit: "non-u64-projection",
			spanFile: "lib/scan.schway", spanText: "Bool",
			markerLine: "  ready: Bool", markerToken: "Bool",
			correctionNote: "declare `ready: U64` before projecting `stats.ready`",
		},
		{
			name: "pre-release-write", code: "check.file_bytes_owner_effect_closure",
			message:     "application output before owner release",
			libraryEdit: "pre-release-write", spanFile: "main.schway",
			spanText: "scan", markerLine: "  let stats = scan(view)",
			markerToken:    "scan",
			correctionNote: "remove the output-producing helper path from the reachable `scan` body",
		},
		{
			name: "hidden-helper-effect", code: "check.file_bytes_owner_effect_closure",
			message:     "application output before owner release",
			libraryEdit: "helper-effect", spanFile: "main.schway",
			spanText: "scan", markerLine: "  let stats = scan(view)",
			markerToken:    "scan",
			correctionNote: "remove the output-producing helper path from the reachable `scan` body",
		},
		{
			name: "entry-loop", code: "check.file_bytes_owner_shape_unsupported",
			message:   "does not admit entry-level while control flow",
			entryEdit: "entry-loop", spanFile: "main.schway",
			spanText: "while value < 1 {\n    write_u64(value)\n  }", markerLine: "  while value < 1 {",
			markerToken: "while", correctionNote: "remove the entry loop",
		},
		{
			name: "entry-branch", code: "check.file_bytes_owner_shape_unsupported",
			message:   "does not admit entry-level if control flow",
			entryEdit: "entry-branch", spanFile: "main.schway",
			spanText: "if value < 1 {\n    write_u64(value)\n  } else {\n    write_newline()\n  }", markerLine: "  if value < 1 {",
			markerToken: "if", correctionNote: "remove the entry branch",
		},
		{
			name: "extra-call", code: "check.file_bytes_owner_product_projection",
			message:   phase41NeighborProjectionOnlyMessage,
			entryEdit: "extra-call", entryHelper: `fn tweak(value: U64) -> U64 {
  value
}

`, spanFile: "main.schway", spanText: "tweak",
			markerLine: "  let adjusted = tweak(value)", markerToken: "tweak",
			correctionNote: "remove the extra call and write the projected value",
		},
	}
}

func TestPhase41UnitFileDiagnosticGuidance(t *testing.T) {
	cases := phase41UnitDiagnosticCases()
	seen := make(map[string]bool, len(cases))
	for _, spec := range cases {
		spec := spec
		t.Run(spec.name, func(t *testing.T) {
			if seen[spec.name] {
				t.Fatalf("duplicate Unit diagnostic case %q", spec.name)
			}
			seen[spec.name] = true
			entry, library := phase41UnitDiagnosticSources(spec)
			phase40AssertShortASCII(t, "main.schway", entry)
			phase40AssertShortASCII(t, "lib/scan.schway", library)
			root := t.TempDir()
			mainPath, _ := phase41WriteDiagnosticFixture(t, root, entry, library)
			code, stdout, stderr := captureLangRun(t, []string{"check", mainPath})
			if code != exitcode.Invalid || stdout != "" || stderr == "" {
				t.Fatalf("refused check = (%d,%q,%q), want invalid source on stderr", code, stdout, stderr)
			}
			source := entry
			if spec.spanFile == "lib/scan.schway" {
				source = library
				if !strings.Contains(stderr, filepath.ToSlash("lib/scan.schway")) {
					t.Fatalf("diagnostic points outside the offending product field file: %q", stderr)
				}
			}
			start := strings.LastIndex(source, spec.spanText)
			if start < 0 {
				t.Fatalf("source span anchor %q is absent from %s", spec.spanText, spec.spanFile)
			}
			want := phase40DiagnosticFact{Code: spec.code, Start: start, End: start + len(spec.spanText)}
			facts := phase41DiagnosticFacts(t, stderr)
			if len(facts) != 1 || facts[0] != want {
				t.Fatalf("diagnostic facts=%+v, want %+v; output=%q", facts, want, stderr)
			}
			if !strings.Contains(stderr, spec.message) {
				t.Fatalf("diagnostic omitted actionable detail %q: %q", spec.message, stderr)
			}
			phase40AssertHumanMarker(t, stderr, spec.markerLine, spec.markerToken)

			corrected := spec
			corrected.name = ""
			corrected.importType = "@@default@@"
			corrected.entryEdit, corrected.libraryEdit = "", ""
			corrected.entryHelper = ""
			if spec.name == "non-u64-projection" {
				corrected.entryEdit = "non-u64-projection"
				corrected.libraryEdit = "non-u64-correction"
			}
			if spec.name == "extra-call" {
				corrected.entryHelper = spec.entryHelper
				corrected.entryEdit = ""
			}
			correctedEntry, correctedLibrary := phase41UnitDiagnosticSources(corrected)
			correctedRoot := t.TempDir()
			correctedMain, _ := phase41WriteDiagnosticFixture(t, correctedRoot, correctedEntry, correctedLibrary)
			fixedCode, fixedStdout, fixedStderr := captureLangRun(t, []string{"check", correctedMain})
			if fixedCode != exitcode.Success || fixedStderr != "" || !strings.Contains(fixedStdout, "check pass") {
				t.Fatalf("minimal correction %q did not check: (%d,%q,%q)", spec.name, fixedCode, fixedStdout, fixedStderr)
			}
		})
	}
	if len(seen) != len(cases) {
		t.Fatalf("executed Unit diagnostic cases=%d, want exact inventory %v", len(seen), cases)
	}
}

func phase41DiagnosticFacts(t *testing.T, output string) []phase40DiagnosticFact {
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
		var span string
		for _, field := range fields[2:] {
			if strings.HasPrefix(field, "[") && strings.HasSuffix(field, "]") {
				span = strings.Trim(field, "[]")
				break
			}
		}
		parts := strings.Split(span, ":")
		if len(parts) != 2 {
			t.Fatalf("malformed diagnostic span %q in %q", span, line)
		}
		start, errStart := strconv.Atoi(parts[0])
		end, errEnd := strconv.Atoi(parts[1])
		if errStart != nil || errEnd != nil {
			t.Fatalf("malformed diagnostic span %q in %q", span, line)
		}
		facts = append(facts, phase40DiagnosticFact{Code: fields[1], Start: start, End: end})
	}
	return facts
}

func phase41WriteDiagnosticFixture(t *testing.T, root, entry, library string) (string, string) {
	t.Helper()
	mainPath := filepath.Join(root, "main.schway")
	libraryPath := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(libraryPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mainPath, []byte(entry), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(libraryPath, []byte(library), 0o600); err != nil {
		t.Fatal(err)
	}
	return mainPath, libraryPath
}

func TestPhase41UnitDiagnosticExamples(t *testing.T) {
	path := testsupport.ProjectPath("testdata", "phase41", "diagnostic-examples.md")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("tracked diagnostic examples are required: %v", err)
	}
	document := string(content)
	if !strings.Contains(document, "compiler-generated release occurs before the explicit writes") ||
		!strings.Contains(document, "does not promise cleanup on arbitrary abort-like defects") {
		t.Fatalf("diagnostic examples omit the generated-release or defect boundary")
	}
	cases := phase41UnitDiagnosticCases()
	seen := make(map[string]bool, len(cases))
	for _, spec := range cases {
		spec := spec
		t.Run(spec.name, func(t *testing.T) {
			if seen[spec.name] {
				t.Fatalf("duplicate tracked Unit example %q", spec.name)
			}
			seen[spec.name] = true
			section := phase41DiagnosticExampleSection(document, spec.name)
			if section == "" || !strings.Contains(section, spec.code) ||
				!strings.Contains(section, spec.markerLine) ||
				!strings.Contains(section, spec.correctionNote) {
				t.Fatalf("tracked example omits code, offending line, or correction for %s", spec.name)
			}
			if !strings.Contains(section, "check pass") && !strings.Contains(section, "accepted correction") {
				t.Fatalf("tracked example %s omits its checked correction result", spec.name)
			}
			for _, line := range strings.Split(section, "\n") {
				if len(line) > 120 {
					t.Fatalf("tracked example %s has an overlong line (%d): %q", spec.name, len(line), line)
				}
			}
		})
	}
	if len(seen) != len(cases) {
		t.Fatalf("tracked Unit diagnostic examples=%d, want exact inventory", len(seen))
	}
	inSourceBlock := false
	for lineNumber, line := range strings.Split(document, "\n") {
		switch strings.TrimSpace(line) {
		case "```schway":
			inSourceBlock = true
			continue
		case "```":
			inSourceBlock = false
			continue
		}
		if inSourceBlock && len(line) > 60 {
			t.Fatalf("tracked source line %d exceeds the retained 60-column review width: %q", lineNumber+1, line)
		}
	}
}

func phase41DiagnosticExampleSection(document, name string) string {
	start := strings.Index(document, "### "+name)
	if start < 0 {
		return ""
	}
	end := len(document)
	if next := strings.Index(document[start+4:], "\n### "); next >= 0 {
		end = start + 4 + next
	}
	return document[start:end]
}

const (
	phase41NeighborImportBlock = "import lib.scan {\n  type Stats\n  fn scan\n}\n\n"
	phase41NeighborWrites      = "  write_u64(value)\n  write_newline()"

	phase41NeighborRecordImportMessage = "file route consumer must return an imported record: " +
		"move the record to a library module and import it"
	phase41NeighborMissingProjectionMessage = "the Unit file route needs `let n = result.field` " +
		"before writing, where result is the consumer's imported record"
	phase41NeighborProjectionOnlyMessage = "for now a binding after the consumer call " +
		"may only project a declared U64 field, each field at most once"
	phase41NeighborNoOtherCallMessage = "for now the Unit file route admits only acquire, view, " +
		"one consumer call, its projections, then writes"
	phase41NeighborAfterWriteMessage = "for now only writes may follow the first write: " +
		"keep the consumer call and projections above it, remove the rest"
)

// phase41NeighborVariant applies ordered old/new replacements to the admitted
// Unit entry. Every old text must be present so a mutation cannot silently no-op.
func phase41NeighborVariant(t *testing.T, entry string, replacements ...string) string {
	t.Helper()
	for index := 0; index+1 < len(replacements); index += 2 {
		if !strings.Contains(entry, replacements[index]) {
			t.Fatalf("neighbor mutation anchor %q is absent from the entry", replacements[index])
		}
		entry = strings.Replace(entry, replacements[index], replacements[index+1], 1)
	}
	return entry
}

// phase41NeighborAccepted checks a whole program and requires check pass.
func phase41NeighborAccepted(t *testing.T, entry, library string) {
	t.Helper()
	phase40AssertShortASCII(t, "main.schway", entry)
	mainPath, _ := phase41WriteDiagnosticFixture(t, t.TempDir(), entry, library)
	code, stdout, stderr := captureLangRun(t, []string{"check", mainPath})
	if code != exitcode.Success || stderr != "" || !strings.Contains(stdout, "check pass") {
		t.Fatalf("admitted neighbor did not check: (%d,%q,%q)", code, stdout, stderr)
	}
}

// phase41NeighborRefused requires exactly one located diagnostic. The span and
// the human marker are derived from the last occurrence of the marker line.
func phase41NeighborRefused(t *testing.T, entry, library, code, message, markerLine, markerToken string) {
	t.Helper()
	phase40AssertShortASCII(t, "main.schway", entry)
	if len(message) > 120 {
		t.Fatalf("message exceeds the 120-column crop: %q", message)
	}
	mainPath, _ := phase41WriteDiagnosticFixture(t, t.TempDir(), entry, library)
	status, stdout, stderr := captureLangRun(t, []string{"check", mainPath})
	if status != exitcode.Invalid || stdout != "" || stderr == "" {
		t.Fatalf("refused check = (%d,%q,%q), want invalid source on stderr", status, stdout, stderr)
	}
	line := strings.LastIndex(entry, markerLine)
	if line < 0 {
		t.Fatalf("marker line %q is absent", markerLine)
	}
	start := line + strings.Index(markerLine, markerToken)
	want := phase40DiagnosticFact{Code: code, Start: start, End: start + len(markerToken)}
	facts := phase41DiagnosticFacts(t, stderr)
	if len(facts) != 1 || facts[0] != want {
		t.Fatalf("diagnostic facts=%+v, want %+v; output=%q", facts, want, stderr)
	}
	if !strings.Contains(stderr, message) {
		t.Fatalf("diagnostic omitted %q: %q", message, stderr)
	}
	phase40AssertHumanMarker(t, stderr, markerLine, markerToken)
}

// TestPhase41UnitRouteNeighborDiagnostics covers the refused neighbors of the
// Unit file route named by the DX-26 verification gap, with accept-set controls.
func TestPhase41UnitRouteNeighborDiagnostics(t *testing.T) {
	base, library := phase41UnitDiagnosticSources(phase41UnitDiagnosticSpec{})
	u64 := func(t *testing.T, entry string) string {
		return phase41NeighborVariant(t, entry, "(path: PathToken) -> Unit {\n  let owner", "(path: PathToken) -> U64 {\n  let owner",
			phase41NeighborWrites, "  value")
	}
	localRecord := func(t *testing.T, entry string) string {
		return phase41NeighborVariant(t, entry, phase41NeighborImportBlock, "",
			"fn main(", "record Stats {\n  amount: U64\n}\n\n"+
				"fn scan(bytes: ByteView) -> Stats {\n  let amount = byte_len(bytes)\n"+
				"  let stats = Stats { amount: amount }\n  stats\n}\n\nfn main(")
	}
	const consumerCall = "  let stats = scan(view)"

	t.Run("unit-local-record-consumer", func(t *testing.T) {
		phase41NeighborRefused(t, localRecord(t, base), library, "check.file_bytes_owner_product_route",
			phase41NeighborRecordImportMessage, consumerCall, "scan")
		phase41NeighborAccepted(t, base, library)
	})
	t.Run("u64-local-record-consumer", func(t *testing.T) {
		phase41NeighborRefused(t, u64(t, localRecord(t, base)), library, "check.file_bytes_owner_product_route",
			phase41NeighborRecordImportMessage, consumerCall, "scan")
		phase41NeighborAccepted(t, u64(t, base), library)
	})
	t.Run("unit-local-consumer-imported-record-accepted", func(t *testing.T) {
		phase41NeighborAccepted(t, phase41NeighborVariant(t, base,
			phase41NeighborImportBlock, "import lib.scan {\n  type Stats\n}\n\n",
			"fn main(", "fn scan(bytes: ByteView) -> Stats {\n  let amount = byte_len(bytes)\n"+
				"  let stats = Stats { amount: amount }\n  stats\n}\n\nfn main("), library)
	})
	t.Run("u64-local-scalar-consumer-accepted", func(t *testing.T) {
		phase41NeighborAccepted(t, phase41NeighborVariant(t, u64(t, base),
			phase41NeighborImportBlock, "",
			"fn main(", "fn scan(bytes: ByteView) -> U64 {\n  let amount = byte_len(bytes)\n  amount\n}\n\nfn main(",
			"  let value = stats.amount\n  value", "  stats"), library)
	})

	const projection = "  let value = stats.amount\n"
	const firstWrite = "  write_u64(value)\n"
	tweak := "fn tweak(value: U64) -> U64 {\n  value\n}\n\nfn main("
	for _, spec := range []struct {
		name, code, message, markerLine, markerToken string
		replacements, correction                     []string
	}{
		{
			name: "write-without-projection", code: "check.file_bytes_owner_product_projection",
			message:    phase41NeighborMissingProjectionMessage,
			markerLine: "  write_newline()", markerToken: "write_newline()",
			replacements: []string{projection + firstWrite, ""},
			correction:   []string{"  write_newline()", projection + "  write_newline()"},
		},
		{
			name: "write-without-consumer-call", code: "check.file_bytes_owner_product_projection",
			message:    phase41NeighborMissingProjectionMessage,
			markerLine: "  write_newline()", markerToken: "write_newline()",
			replacements: []string{consumerCall + "\n" + projection + firstWrite, ""},
			correction:   []string{"  write_newline()", consumerCall + "\n" + projection + "  write_newline()"},
		},
		{
			name: "extra-call-after-projection", code: "check.file_bytes_owner_product_projection",
			message:    phase41NeighborProjectionOnlyMessage,
			markerLine: "  let adjusted = tweak(value)", markerToken: "tweak",
			replacements: []string{"fn main(", tweak,
				firstWrite, "  let adjusted = tweak(value)\n  write_u64(adjusted)\n"},
			correction: []string{"  let adjusted = tweak(value)\n  write_u64(adjusted)\n", firstWrite},
		},
		{
			name: "value-tail", code: "syntax.expected_rbrace", message: phase41NeighborAfterWriteMessage,
			markerLine: "  value", markerToken: "value",
			replacements: []string{"  write_newline()", "  write_newline()\n  value"},
			correction:   []string{"\n  value\n", "\n"},
		},
		{
			name: "owner-result", code: "syntax.expected_rbrace", message: phase41NeighborAfterWriteMessage,
			markerLine: "  owner", markerToken: "owner",
			replacements: []string{"  write_newline()", "  write_newline()\n  owner"},
			correction:   []string{"\n  owner\n", "\n"},
		},
		{
			name: "owner-live-output", code: "syntax.expected_rbrace", message: phase41NeighborAfterWriteMessage,
			markerLine: consumerCall, markerToken: "let",
			replacements: []string{consumerCall, "  write_newline()\n" + consumerCall},
			correction:   []string{"  write_newline()\n" + consumerCall, consumerCall},
		},
		{
			name: "post-release-view", code: "syntax.expected_rbrace", message: phase41NeighborAfterWriteMessage,
			markerLine: "  let n = byte_len(view)", markerToken: "let",
			replacements: []string{"  write_newline()", "  write_newline()\n  let n = byte_len(view)\n  write_u64(n)"},
			correction:   []string{"\n  let n = byte_len(view)\n  write_u64(n)", ""},
		},
		{
			name: "post-release-loop", code: "syntax.expected_rbrace", message: phase41NeighborAfterWriteMessage,
			markerLine: "  while value < 1 {", markerToken: "while",
			replacements: []string{"  write_newline()",
				"  write_newline()\n  while value < 1 {\n    write_u64(value)\n  }"},
			correction: []string{"\n  while value < 1 {\n    write_u64(value)\n  }", ""},
		},
	} {
		t.Run(spec.name, func(t *testing.T) {
			refused := phase41NeighborVariant(t, base, spec.replacements...)
			phase41NeighborRefused(t, refused, library,
				spec.code, spec.message, spec.markerLine, spec.markerToken)
			phase41NeighborAccepted(t, phase41NeighborVariant(t, refused, spec.correction...), library)
		})
	}

	// A missing entry brace is not a statement-ordering problem.
	t.Run("missing-brace-before-declaration", func(t *testing.T) {
		entry := phase41NeighborVariant(t, base, "  write_newline()\n}", "  write_newline()\nrecord Extra {\n  a: U64\n}")
		mainPath, _ := phase41WriteDiagnosticFixture(t, t.TempDir(), entry, library)
		status, stdout, stderr := captureLangRun(t, []string{"check", mainPath})
		facts := phase41DiagnosticFacts(t, stderr)
		if status != exitcode.Invalid || stdout != "" || len(facts) != 1 || facts[0].Code != "syntax.expected_rbrace" ||
			strings.Contains(stderr, "only writes may follow") {
			t.Fatalf("missing brace = (%d,%q,%q), want the plain brace diagnostic", status, stdout, stderr)
		}
	})

	// This refusal keeps the whole-body span, so it is pinned separately.
	t.Run("extra-call-before-projection", func(t *testing.T) {
		entry := phase41NeighborVariant(t, base, consumerCall+"\n", consumerCall+"\n  let other = scan(view)\n")
		phase40AssertShortASCII(t, "main.schway", entry)
		mainPath, _ := phase41WriteDiagnosticFixture(t, t.TempDir(), entry, library)
		status, stdout, stderr := captureLangRun(t, []string{"check", mainPath})
		if status != exitcode.Invalid || stdout != "" {
			t.Fatalf("refused check = (%d,%q,%q), want invalid source on stderr", status, stdout, stderr)
		}
		const last = "  write_newline()"
		want := phase40DiagnosticFact{
			Code:  "check.file_bytes_owner_shape_unsupported",
			Start: strings.Index(entry, "let owner"),
			End:   strings.LastIndex(entry, last) + len(last),
		}
		facts := phase41DiagnosticFacts(t, stderr)
		if len(facts) != 1 || facts[0] != want {
			t.Fatalf("diagnostic facts=%+v, want %+v; output=%q", facts, want, stderr)
		}
		if len(phase41NeighborNoOtherCallMessage) > 120 || !strings.Contains(stderr, phase41NeighborNoOtherCallMessage) ||
			strings.Contains(stderr, "optional local U64 tail") {
			t.Fatalf("diagnostic does not state the Unit route rule: %q", stderr)
		}
		phase41NeighborAccepted(t, base, library)
	})
}
