package session_test

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase39CheckedClosure(t *testing.T, mutateScan func(string) string) (session.CheckResult, string) {
	t.Helper()
	libraryPath := testsupport.ProjectPath("examples", "longest_line", "lib", "longest_line.schway")
	scanPath := testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway")
	libraryBytes, err := os.ReadFile(libraryPath)
	if err != nil {
		t.Fatal(err)
	}
	scanBytes, err := os.ReadFile(scanPath)
	if err != nil {
		t.Fatal(err)
	}
	if mutateScan != nil {
		scanBytes = []byte(mutateScan(string(scanBytes)))
	}
	root := t.TempDir()
	entry := filepath.Join(root, "longest_line_probe.schway")
	localScan := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(localScan), 0o700); err != nil {
		t.Fatal(err)
	}
	const oldModule = "module lib.longest_line"
	if strings.Count(string(libraryBytes), oldModule) != 1 {
		t.Fatalf("delegating helper module header count = %d, want 1", strings.Count(string(libraryBytes), oldModule))
	}
	probe := strings.Replace(string(libraryBytes), oldModule, "module phase39.longest_line_probe", 1)
	if err := os.WriteFile(entry, []byte(probe), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localScan, scanBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err := session.CheckFile(entry)
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check longest-line helper closure: err=%v diagnostics=%+v", err, checked.Diagnostics)
	}
	return checked, entry
}

func phase39SessionReplaceUnique(t *testing.T, source, anchor, replacement string) string {
	t.Helper()
	if count := strings.Count(source, anchor); count != 1 {
		t.Fatalf("mutation anchor occurs %d times, want exactly once: %q", count, anchor)
	}
	return strings.Replace(source, anchor, replacement, 1)
}

func TestPhase39LongestLineBindingIdentity(t *testing.T) {
	exampleRoot := testsupport.ProjectPath("examples", "longest_line")
	crcRoot := testsupport.ProjectPath("examples", "crc32")
	for _, name := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		got, err := os.ReadFile(filepath.Join(exampleRoot, name))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(crcRoot, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("longest_line binding copy %s differs from the established CRC bytes", name)
		}
	}

	var sources []string
	err := filepath.WalkDir(exampleRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".schway") {
			rel, err := filepath.Rel(testsupport.ProjectPath("."), path)
			if err != nil {
				return err
			}
			sources = append(sources, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(sources)
	wantSources := []string{
		"examples/longest_line/lib/longest_line.schway",
		"examples/longest_line/lib/scan.schway",
		"examples/longest_line/longest_line.schway",
		// Phase 41 (APP-19, 41-01): the public wc sibling, admitted by
		// testdata/phase41/new-fixture-ledger.json. It consumes lib.scan.
		"examples/longest_line/wc.schway",
	}
	if strings.Join(sources, "\n") != strings.Join(wantSources, "\n") {
		t.Fatalf("longest_line local source census = %v, want exactly %v", sources, wantSources)
	}

	entryBytes, err := os.ReadFile(filepath.Join(exampleRoot, "longest_line.schway"))
	if err != nil {
		t.Fatal(err)
	}
	libraryBytes, err := os.ReadFile(filepath.Join(exampleRoot, "lib", "longest_line.schway"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(entryBytes), "import lib.scan {") != 1 || strings.Contains(string(entryBytes), "import lib.longest_line {") || !strings.Contains(string(entryBytes), "let stats = scan(view)") || !strings.Contains(string(entryBytes), "let result = stats.longest_line_bytes") || strings.Contains(string(entryBytes), "while ") || strings.Contains(string(entryBytes), "byte_at(") {
		t.Fatal("longest_line entry must import and project the shared ScanStats result without copying its scan")
	}
	if strings.Count(string(libraryBytes), "fn longest_line(") != 1 || !strings.Contains(string(libraryBytes), "export {\n  fn longest_line\n}") || !strings.Contains(string(libraryBytes), "let stats = scan(bytes)") || !strings.Contains(string(libraryBytes), "let result = stats.longest_line_bytes") || strings.Contains(string(libraryBytes), "while ") || strings.Contains(string(libraryBytes), "byte_at(") {
		t.Fatal("longest_line compatibility library must only delegate and project the shared scanner")
	}
	wcBytes, err := os.ReadFile(filepath.Join(exampleRoot, "wc.schway"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(wcBytes), "import lib.scan {") != 1 || strings.Contains(string(wcBytes), "import lib.longest_line {") || !strings.Contains(string(wcBytes), "let stats = scan(view)") || strings.Contains(string(wcBytes), "while ") || strings.Contains(string(wcBytes), "byte_at(") {
		t.Fatal("wc must import the shared scanner without copying its scan")
	}
	checked, err := session.CheckFile(filepath.Join(exampleRoot, "longest_line.schway"))
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check imported longest_line closure: err=%v diagnostics=%+v", err, checked.Diagnostics)
	}
	scanDefinitions := 0
	for _, function := range checked.Program.Functions {
		if function.Name == "scan" {
			scanDefinitions++
			if function.Module != "lib.scan" {
				t.Fatalf("scan definition module = %q, want lib.scan", function.Module)
			}
		}
	}
	if scanDefinitions != 1 {
		t.Fatalf("checked entry closure has %d scan definitions, want exactly one shared implementation", scanDefinitions)
	}
	// This copied closure is the Phase39 test seam: it must preserve the exact
	// three-source import graph while later roots mutate the shared scan.
	phase39CheckedClosure(t, nil)
}

func TestPhase39LongestLineAnswersAndDefects(t *testing.T) {
	type vector struct {
		name  string
		input []byte
		want  string
	}
	cases := []vector{
		{name: "empty", input: []byte{}, want: "0"},
		{name: "lf-only", input: []byte("\n"), want: "0"},
		{name: "two-lf", input: []byte("\n\n"), want: "0"},
		{name: "one-byte-lf", input: []byte("a\n"), want: "1"},
		{name: "crlf", input: []byte("\r\n"), want: "1"},
		{name: "nul-byte", input: []byte{'a', 0x00, 'b', 'c'}, want: "4"},
		{name: "unterminated-suffix", input: []byte("x\nlast"), want: "4"},
		{name: "high-bytes", input: []byte{0xc3, 0xa9}, want: "2"},
		{name: "middle-shorter", input: []byte("ab\nc"), want: "2"},
		{name: "two-equal-lines", input: []byte("ab\ncd\n"), want: "2"},
	}
	if len(cases) != 10 {
		t.Fatalf("helper literal answer rows = %d, want 10", len(cases))
	}
	checked, _ := phase39CheckedClosure(t, nil)
	for _, test := range cases {
		run, err := interp.RunByteViewForTest(checked.Program, "longest_line", test.input)
		if err != nil || run.Outcome.Kind != "returned" || run.Outcome.Value != test.want {
			t.Fatalf("helper %s = (%+v, err=%v), want returned %s", test.name, run.Outcome, err, test.want)
		}
	}

	faithfulInput := []byte("x\nlast")
	faithful, err := interp.RunByteViewForTest(checked.Program, "longest_line", faithfulInput)
	if err != nil || faithful.Outcome.Kind != "returned" || faithful.Outcome.Value != "4" {
		t.Fatalf("faithful helper source = (%+v, err=%v), want 4", faithful.Outcome, err)
	}
	delimiterAnchor := "if current_byte == 10 {"
	finalSuffixAnchor := "  let retained_after_loop = maximum\n  if maximum < current {\n    maximum = current\n  } else {\n    maximum = retained_after_loop\n  }"
	mutations := []struct {
		name  string
		apply func(string) string
	}{
		{name: "wrong-delimiter", apply: func(source string) string {
			return phase39SessionReplaceUnique(t, source, delimiterAnchor, "if current_byte == 13 {")
		}},
		{name: "drop-final-suffix", apply: func(source string) string {
			return phase39SessionReplaceUnique(t, source, finalSuffixAnchor, "  let retained_after_loop = maximum\n  if current < maximum {\n    maximum = current\n  } else {\n    maximum = retained_after_loop\n  }")
		}},
	}
	mutantSubjects := 0
	for _, mutation := range mutations {
		mutant, _ := phase39CheckedClosure(t, mutation.apply)
		run, err := interp.RunByteViewForTest(mutant.Program, "longest_line", faithfulInput)
		if err != nil || run.Outcome.Kind != "returned" {
			t.Fatalf("%s helper mutant did not execute: outcome=%+v err=%v", mutation.name, run.Outcome, err)
		}
		if run.Outcome.Value == "4" {
			t.Fatalf("%s helper mutant matched the independent answer", mutation.name)
		}
		mutantSubjects++
	}
	if mutantSubjects != 2 {
		t.Fatalf("reached helper mutation subjects = %d, want 2", mutantSubjects)
	}
}
