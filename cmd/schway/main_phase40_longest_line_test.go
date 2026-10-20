package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func TestPhase40SharedScanPublicTracer(t *testing.T) {
	seen := make(map[string]bool)
	children := []string{
		"source-one-pass",
		"direct-product-entry",
		"interpreter-with-clang-unavailable",
		"native-private-one-shot",
	}
	t.Run("source-one-pass", func(t *testing.T) {
		seen["source-one-pass"] = true
		scanPath := testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway")
		scanSourceBytes, err := os.ReadFile(scanPath)
		if err != nil {
			t.Fatalf("shared lib.scan source is required: %v", err)
		}
		scanSource := string(scanSourceBytes)
		for _, required := range []string{
			"module lib.scan",
			"record ScanStats {",
			"lines: U64",
			"words: U64",
			"bytes: U64",
			"longest_line_bytes: U64",
			"fn scan(bytes: ByteView) -> ScanStats",
			"let stats = ScanStats {",
		} {
			if !strings.Contains(scanSource, required) {
				t.Errorf("shared scan source lacks %q", required)
			}
		}
		if got := strings.Count(scanSource, "while "); got != 1 {
			t.Errorf("shared scan loop count = %d, want exactly one", got)
		}
		if got := strings.Count(scanSource, "byte_at("); got != 1 {
			t.Errorf("byte_at read count = %d, want exactly one source read site", got)
		}
		loop := strings.Index(scanSource, "while ")
		construct := strings.Index(scanSource, "let stats = ScanStats {")
		if loop < 0 || construct <= loop {
			t.Errorf("ScanStats construction offset %d must follow the one scalar loop at %d", construct, loop)
		}

		root := t.TempDir()
		localScan := filepath.Join(root, "lib", "scan.schway")
		if err := os.MkdirAll(filepath.Dir(localScan), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(localScan, scanSourceBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		probe := `module phase40.scan_probe
import lib.scan {
  type ScanStats
  fn scan
}
export {
  fn read_lines
  fn read_words
  fn read_bytes
  fn read_longest_line_bytes
}
fn read_lines(bytes: ByteView) -> U64 {
  let stats = scan(bytes)
  let value = stats.lines
  value
}
fn read_words(bytes: ByteView) -> U64 {
  let stats = scan(bytes)
  let value = stats.words
  value
}
fn read_bytes(bytes: ByteView) -> U64 {
  let stats = scan(bytes)
  let value = stats.bytes
  value
}
fn read_longest_line_bytes(bytes: ByteView) -> U64 {
  let stats = scan(bytes)
  let value = stats.longest_line_bytes
  value
}
`
		probePath := filepath.Join(root, "probe.schway")
		if err := os.WriteFile(probePath, []byte(probe), 0o600); err != nil {
			t.Fatal(err)
		}
		checked, err := session.CheckFile(probePath)
		if err != nil || len(checked.Diagnostics) != 0 {
			t.Fatalf("check actual scan projection probe: err=%v diagnostics=%+v", err, checked.Diagnostics)
		}
		for _, test := range []struct {
			function string
			want     string
		}{
			{function: "read_lines", want: "1"},
			{function: "read_words", want: "2"},
			{function: "read_bytes", want: "6"},
			{function: "read_longest_line_bytes", want: "4"},
		} {
			run, err := interp.RunByteViewForTest(checked.Program, test.function, []byte("x\nlast"))
			if err != nil || run.Outcome.Kind != "returned" || run.Outcome.Value != test.want {
				t.Errorf("actual scan %s = (%+v, err=%v), want returned %s", test.function, run.Outcome, err, test.want)
			}
		}
	})

	t.Run("direct-product-entry", func(t *testing.T) {
		seen["direct-product-entry"] = true
		entryPath, _ := phase39RunFixture()
		entryBytes, err := os.ReadFile(entryPath)
		if err != nil {
			t.Fatal(err)
		}
		entry := string(entryBytes)
		for _, required := range []string{
			"import lib.scan {",
			"type ScanStats",
			"fn scan",
			"let stats = scan(view)",
			"let result = stats.longest_line_bytes",
		} {
			if !strings.Contains(entry, required) {
				t.Errorf("running entry lacks direct product behavior %q", required)
			}
		}
		if strings.Contains(entry, "import lib.longest_line {") || strings.Contains(entry, "longest_line(view)") {
			t.Error("running entry still hides the product behind the scalar compatibility helper")
		}
	})

	t.Run("interpreter-with-clang-unavailable", func(t *testing.T) {
		seen["interpreter-with-clang-unavailable"] = true
		entry, _ := phase39RunFixture()
		input := phase39WriteBytes(t, t.TempDir(), "longest-line-input.bin", []byte("x\nlast"))
		bin := t.TempDir()
		sentinel := filepath.Join(t.TempDir(), "clang-was-invoked")
		clang := filepath.Join(bin, "clang")
		script := "#!/bin/sh\n: > " + sentinel + "\nexit 99\n"
		if err := os.WriteFile(clang, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("interpreter", entry, "", input))
		if code != 0 || stdout != "4\n" || stderr != "" {
			t.Fatalf("interpreter longest_line run = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
		}
		if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
			t.Fatalf("interpreter invoked Clang; sentinel stat err=%v", err)
		}
	})

	t.Run("native-private-one-shot", func(t *testing.T) {
		seen["native-private-one-shot"] = true
		entry, manifest := phase39RunFixture()
		input := phase39WriteBytes(t, t.TempDir(), "longest-line-input.bin", []byte("x\nlast"))
		tempRoot := t.TempDir()
		t.Setenv("TMPDIR", tempRoot)
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("native", entry, manifest, input))
		if code != 0 || stdout != "4\n" || stderr != "" {
			t.Fatalf("native longest_line run = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
		}
		entries, err := os.ReadDir(tempRoot)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("native private build artifacts leaked: %v", entries)
		}
	})

	if len(children) != 4 || len(seen) != len(children) {
		t.Fatalf("tracer children executed = %d/%d, want exact inventory %v (seen %v)", len(seen), len(children), children, seen)
	}
	for _, child := range children {
		if !seen[child] {
			t.Errorf("required tracer child %q did not execute", child)
		}
	}
}

func TestPhase40LongestLineSharedScanPublicMatrix(t *testing.T) {
	type vector struct {
		name  string
		input []byte
		want  string
	}
	maxSize := make([]byte, 65536)
	for index := range maxSize {
		maxSize[index] = 'x'
	}
	vectors := []vector{
		{name: "empty", input: []byte{}, want: "0\n"},
		{name: "lf-only", input: []byte("\n"), want: "0\n"},
		{name: "two-lf", input: []byte("\n\n"), want: "0\n"},
		{name: "one-byte-lf", input: []byte("a\n"), want: "1\n"},
		{name: "crlf", input: []byte("\r\n"), want: "1\n"},
		{name: "nul-byte", input: []byte{'a', 0, 'b', 'c'}, want: "4\n"},
		{name: "unterminated-suffix", input: []byte("x\nlast"), want: "4\n"},
		{name: "high-bytes", input: []byte{0xc3, 0xa9}, want: "2\n"},
		{name: "middle-shorter", input: []byte("ab\nc"), want: "2\n"},
		{name: "two-equal-lines", input: []byte("ab\ncd\n"), want: "2\n"},
		{name: "whitespace-only", input: []byte{9, 10, 11, 12, 13, 32}, want: "4\n"},
		{name: "max-file-size", input: maxSize, want: "65536\n"},
	}
	if len(vectors) != 12 {
		t.Fatalf("shared-scan public vector inventory=%d, want 12", len(vectors))
	}
	source, manifest := phase39RunFixture()
	inputRoot := t.TempDir()
	subjects := 0
	for _, vector := range vectors {
		vector := vector
		path := phase39WriteBytes(t, inputRoot, vector.name+".bin", vector.input)
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			t.Run(vector.name+"/"+engine, func(t *testing.T) {
				phase39AssertPublicAnswer(t, engine, source, manifest, path, vector.want)
				subjects++
			})
		}
	}
	if subjects != 24 {
		t.Fatalf("shared-scan public matrix subjects=%d, want 24", subjects)
	}
	t.Logf("checked %d shared-source public subjects", subjects)
}

func TestPhase40LongestLineMutationControls(t *testing.T) {
	snapshot := phase39TrackedSnapshot(t)
	t.Cleanup(func() { phase39AssertSnapshot(t, snapshot) })
	path := phase39WriteBytes(t, t.TempDir(), "phase40-shared-scan-input.bin", []byte("x\nlast"))
	source, manifest := phase39RunFixture()
	faithfulSubjects := 0
	for _, engine := range []string{"interpreter", "native"} {
		engine := engine
		t.Run("faithful/"+engine, func(t *testing.T) {
			phase39AssertPublicAnswer(t, engine, source, manifest, path, "4\n")
			faithfulSubjects++
		})
	}
	mutations := []struct {
		name  string
		apply func(*testing.T, string) string
	}{
		{name: "swapped-field-label-mutant", apply: func(t *testing.T, source string) string {
			return phase39ReplaceUnique(t, source, "    bytes: length\n    longest_line_bytes: maximum", "    bytes: maximum\n    longest_line_bytes: length")
		}},
		{name: "wrong-lf-delimiter-mutant", apply: func(t *testing.T, source string) string {
			return phase39ReplaceUnique(t, source, "if current_byte == 10 {", "if current_byte == 13 {")
		}},
		{name: "dropped-final-suffix-mutant", apply: func(t *testing.T, source string) string {
			return phase39ReplaceUnique(t, source, "  let retained_after_loop = maximum\n  if maximum < current {", "  let retained_after_loop = maximum\n  if current < maximum {")
		}},
	}
	if len(mutations) != 3 {
		t.Fatalf("public longest-line mutation inventory=%d, want 3", len(mutations))
	}
	mutantSubjects := 0
	for _, mutation := range mutations {
		mutation := mutation
		mutantSource, mutantManifest := phase39CopySourceClosure(t, func(source string) string { return mutation.apply(t, source) })
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			t.Run(mutation.name+"/"+engine, func(t *testing.T) {
				manifestArg := ""
				if engine == "native" {
					manifestArg = mutantManifest
				}
				code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, mutantSource, manifestArg, path))
				if code != 0 || stderr != "" || !strings.HasSuffix(stdout, "\n") || strings.Count(stdout, "\n") != 1 {
					t.Fatalf("%s failed to execute cleanly: (%d,%q,%q)", mutation.name, code, stdout, stderr)
				}
				if stdout == "4\n" {
					t.Fatalf("%s returned the independent longest-line answer", mutation.name)
				}
				mutantSubjects++
				t.Logf("reached %s on %s: independent=4 mutant=%q", mutation.name, engine, stdout)
			})
		}
	}
	if faithfulSubjects != 2 || mutantSubjects != 6 {
		t.Fatalf("public mutation subjects faithful=%d mutants=%d, want 2 and 6", faithfulSubjects, mutantSubjects)
	}
	t.Logf("checked %d faithful and reached mutant subjects", faithfulSubjects+mutantSubjects)
}
