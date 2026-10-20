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
