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

func phase39CheckedClosure(t *testing.T, mutateLibrary func(string) string) (session.CheckResult, string) {
	t.Helper()
	source := testsupport.ProjectPath("examples", "longest_line", "longest_line.schway")
	libraryPath := testsupport.ProjectPath("examples", "longest_line", "lib", "longest_line.schway")
	entryBytes, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	libraryBytes, err := os.ReadFile(libraryPath)
	if err != nil {
		t.Fatal(err)
	}
	if mutateLibrary != nil {
		libraryBytes = []byte(mutateLibrary(string(libraryBytes)))
	}
	root := t.TempDir()
	entry := filepath.Join(root, "longest_line.schway")
	localLibrary := filepath.Join(root, "lib", "longest_line.schway")
	if err := os.MkdirAll(filepath.Dir(localLibrary), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, entryBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localLibrary, libraryBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err := session.CheckFile(entry)
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check longest-line source closure: err=%v diagnostics=%+v", err, checked.Diagnostics)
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
		"examples/longest_line/longest_line.schway",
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
	if strings.Count(string(entryBytes), "import lib.longest_line {") != 1 || strings.Contains(string(entryBytes), "while ") || strings.Contains(string(entryBytes), "byte_at(") {
		t.Fatal("longest_line entry must import the one library implementation without copying its scan")
	}
	if strings.Count(string(libraryBytes), "fn longest_line(") != 1 || !strings.Contains(string(libraryBytes), "export {\n  fn longest_line\n}") {
		t.Fatal("longest_line library must export exactly one scan implementation")
	}
	checked, err := session.CheckFile(filepath.Join(exampleRoot, "longest_line.schway"))
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check imported longest_line closure: err=%v diagnostics=%+v", err, checked.Diagnostics)
	}
	definitions := 0
	for _, function := range checked.Program.Functions {
		if function.Name == "longest_line" {
			definitions++
			if function.Module != "lib.longest_line" {
				t.Fatalf("longest_line definition module = %q, want lib.longest_line", function.Module)
			}
		}
	}
	if definitions != 1 {
		t.Fatalf("checked closure has %d longest_line definitions, want exactly one imported implementation", definitions)
	}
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
	delimiterAnchor := "byte_at(bytes, index) == 10"
	finalSuffixAnchor := "  let retained_after_loop = maximum\n  if maximum < current {\n    maximum = current\n  } else {\n    maximum = retained_after_loop\n  }\n  maximum"
	mutations := []struct {
		name  string
		apply func(string) string
	}{
		{name: "wrong-delimiter", apply: func(source string) string {
			return phase39SessionReplaceUnique(t, source, delimiterAnchor, "byte_at(bytes, index) == 13")
		}},
		{name: "drop-final-suffix", apply: func(source string) string {
			return phase39SessionReplaceUnique(t, source, finalSuffixAnchor, "  maximum")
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
