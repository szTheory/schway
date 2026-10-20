package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/exitcode"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// This is the planned source shape used for RED before the canonical wc file
// exists. Once the file is added, the tracer reads and runs that tracked source.
const phase41WCRedSource = `module examples.longest_line.wc

import lib.scan {
  type ScanStats
  fn scan
}

export {
  fn main
}

foreign C {
  fn schway_file_bytes_acquire(path: PathToken) -> FileBytes {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "acquire"
    abi: schway_file_bytes_acquire_fn
    allocator: "libc_malloc"
    release: "schway_file_bytes_release"
    fails: FileError
  }

  fn schway_file_bytes_view(owner: FileBytes) -> ByteView {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "borrow"
    abi: schway_file_bytes_view_fn
  }

  fn schway_file_bytes_release(owner: FileBytes) -> Unit {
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

fn main(path: PathToken) -> Unit {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let stats = scan(view)
  let lines = stats.lines
  let words = stats.words
  let bytes = stats.bytes
  write_u64(lines)
  write_text(" ")
  write_u64(words)
  write_text(" ")
  write_u64(bytes)
  write_newline()
}
`

func phase41WCRunFixture(t *testing.T) (string, string) {
	t.Helper()
	manifest := testsupport.ProjectPath("examples", "longest_line", "file_bytes.bindings.json")
	canonical := testsupport.ProjectPath("examples", "longest_line", "wc.schway")
	if _, err := os.Stat(canonical); err == nil {
		return canonical, manifest
	}
	entry, copiedManifest := phase39CopySourceClosure(t, nil)
	if err := os.WriteFile(entry, []byte(phase41WCRedSource), 0o600); err != nil {
		t.Fatalf("write private planned wc source: %v", err)
	}
	return entry, copiedManifest
}

func TestPhase41WCPublicTracer(t *testing.T) {
	children := []string{"interpreter", "native", "legacy-u64"}
	seen := make(map[string]bool, len(children))
	input := phase39WriteBytes(t, t.TempDir(), "wc input.bin", []byte("a b\n"))
	emptyInput := phase39WriteBytes(t, t.TempDir(), "wc empty.bin", []byte{})
	wc, manifest := phase41WCRunFixture(t)
	run := func(name string, check func(*testing.T)) {
		t.Run(name, check)
		if seen[name] {
			t.Errorf("duplicate public tracer child %q", name)
			return
		}
		seen[name] = true
	}
	run("interpreter", func(t *testing.T) {
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("interpreter", wc, "", input))
		if code != 0 || stdout != "1 2 4\n" || stderr != "" {
			t.Fatalf("wc interpreter tuple = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "1 2 4\n")
		}
		code, stdout, stderr = captureLangRun(t, phase37RunArgs("interpreter", wc, "", emptyInput))
		if code != 0 || stdout != "0 0 0\n" || stderr != "" {
			t.Fatalf("empty wc interpreter tuple = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "0 0 0\n")
		}
	})
	run("native", func(t *testing.T) {
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("native", wc, manifest, input))
		if code != 0 || stdout != "1 2 4\n" || stderr != "" {
			t.Fatalf("wc native tuple = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "1 2 4\n")
		}
		code, stdout, stderr = captureLangRun(t, phase37RunArgs("native", wc, manifest, emptyInput))
		if code != 0 || stdout != "0 0 0\n" || stderr != "" {
			t.Fatalf("empty wc native tuple = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "0 0 0\n")
		}
	})
	run("legacy-u64", func(t *testing.T) {
		longestLine, legacyManifest := phase39RunFixture()
		for _, engine := range []string{"interpreter", "native"} {
			manifestPath := ""
			if engine == "native" {
				manifestPath = legacyManifest
			}
			code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, longestLine, manifestPath, input))
			if code != 0 || stdout != "3\n" || stderr != "" {
				t.Fatalf("legacy %s tuple = (%d,%q,%q), want (0,%q,empty)", engine, code, stdout, stderr, "3\n")
			}
		}
	})
	if len(children) != 3 || len(seen) != len(children) {
		t.Fatalf("public tracer children = %d/%d, want exact inventory %v (seen %v)", len(seen), len(children), children, seen)
	}
	for _, child := range children {
		if !seen[child] {
			t.Errorf("required public tracer child %q did not execute", child)
		}
	}
}

type phase41ScriptedWriter struct {
	calls    int
	err      error
	short    bool
	accepted []byte
}

func (writer *phase41ScriptedWriter) Write(data []byte) (int, error) {
	writer.calls++
	accepted := len(data)
	if writer.short {
		accepted--
	}
	if writer.err != nil {
		accepted /= 2
	}
	if accepted > 0 {
		writer.accepted = append(writer.accepted, data[:accepted]...)
	}
	return accepted, writer.err
}

func TestPhase41UnitFilePublicOutcomes(t *testing.T) {
	wc := testsupport.ProjectPath("examples", "longest_line", "wc.schway")
	manifest := testsupport.ProjectPath("examples", "longest_line", "file_bytes.bindings.json")
	inputDir := t.TempDir()
	input := phase39WriteBytes(t, inputDir, "public input.bin", []byte("a b\n"))
	missing := inputDir + "/missing.bin"
	tooLarge := phase39WriteBytes(t, inputDir, "too large.bin", bytesOf(65537, 'x'))
	children := []string{
		"interpreter-success", "native-success", "interpreter-missing", "native-missing",
		"interpreter-too-large", "native-too-large", "short-nil-error", "failed-write",
		"zero-accepted-prefix", "cap-healthy-prefix", "cap-prefix-transport-fails", "no-effect-replay",
	}
	seen := make(map[string]bool, len(children))
	run := func(name string, check func(*testing.T)) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			if seen[name] {
				t.Fatalf("duplicate public outcome subject %q", name)
			}
			seen[name] = true
			check(t)
		})
	}
	for _, engine := range []string{"interpreter", "native"} {
		engine := engine
		manifestPath := ""
		if engine == "native" {
			manifestPath = manifest
		}
		run(engine+"-success", func(t *testing.T) {
			code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, wc, manifestPath, input))
			if code != 0 || stdout != "1 2 4\n" || stderr != "" {
				t.Fatalf("%s Unit success = (%d,%q,%q), want (0,%q,empty)", engine, code, stdout, stderr, "1 2 4\n")
			}
		})
		for _, outcome := range []struct{ name, path, stderr string }{
			{name: "missing", path: missing, stderr: "FileError.FileUnavailable\n"},
			{name: "too-large", path: tooLarge, stderr: "FileError.FileTooLarge\n"},
		} {
			outcome := outcome
			run(engine+"-"+outcome.name, func(t *testing.T) {
				code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, wc, manifestPath, outcome.path))
				if code != exitcode.AppInputRefused || stdout != "" || stderr != outcome.stderr {
					t.Fatalf("%s %s tuple = (%d,%q,%q), want (65,empty,%q)", engine, outcome.name, code, stdout, stderr, outcome.stderr)
				}
			})
		}
	}
	run("short-nil-error", func(t *testing.T) {
		short := &phase41ScriptedWriter{short: true}
		status, diagnostic := writeUnitFileApplicationOutcome(short, []byte("prefix"), true)
		if status != exitOperational || diagnostic != "schway: unable to write application output" || short.calls != 1 || string(short.accepted) != "prefi" {
			t.Fatalf("short write outcome=(%d,%q) calls=%d accepted=%q, want transport status 3 after one write", status, diagnostic, short.calls, short.accepted)
		}
		shortClassification := &phase41ScriptedWriter{short: true}
		if err := writeUnitFileApplicationOutput(shortClassification, []byte("prefix")); !errors.Is(err, io.ErrShortWrite) || shortClassification.calls != 1 {
			t.Fatalf("short nil-error classification err=%v calls=%d, want io.ErrShortWrite after one call", err, shortClassification.calls)
		}
	})
	run("failed-write", func(t *testing.T) {
		failed := &phase41ScriptedWriter{err: errors.New("injected transport failure")}
		status, diagnostic := writeUnitFileApplicationOutcome(failed, []byte("prefix"), true)
		if status != exitOperational || diagnostic != "schway: unable to write application output" || failed.calls != 1 || string(failed.accepted) != "pre" {
			t.Fatalf("failed write outcome=(%d,%q) calls=%d accepted=%q, want transport status 3 after one write", status, diagnostic, failed.calls, failed.accepted)
		}
	})
	run("zero-accepted-prefix", func(t *testing.T) {
		failed := &phase41ScriptedWriter{err: errors.New("injected transport failure")}
		status, diagnostic := writeUnitFileApplicationOutcome(failed, []byte("x"), true)
		if status != exitOperational || diagnostic != "schway: unable to write application output" || failed.calls != 1 || len(failed.accepted) != 0 {
			t.Fatalf("zero-prefix outcome=(%d,%q) calls=%d accepted=%q", status, diagnostic, failed.calls, failed.accepted)
		}
	})
	run("cap-healthy-prefix", func(t *testing.T) {
		capWriter := &phase41ScriptedWriter{}
		status, diagnostic := writeUnitFileApplicationOutcome(capWriter, []byte("prefix"), true)
		if status != exitcode.AppInputRefused || diagnostic != "schway: application output limit exceeded" || capWriter.calls != 1 || string(capWriter.accepted) != "prefix" {
			t.Fatalf("healthy cap outcome=(%d,%q) calls=%d accepted=%q", status, diagnostic, capWriter.calls, capWriter.accepted)
		}
		if strings.Contains(diagnostic, inputDir) {
			t.Fatal("cap diagnostic must be path-free")
		}
	})
	run("cap-prefix-transport-fails", func(t *testing.T) {
		failed := &phase41ScriptedWriter{err: errors.New("injected transport failure")}
		status, diagnostic := writeUnitFileApplicationOutcome(failed, []byte("prefix"), true)
		if status != exitOperational || diagnostic != "schway: unable to write application output" || failed.calls != 1 || string(failed.accepted) != "pre" {
			t.Fatalf("cap-prefix transport failure=(%d,%q) calls=%d accepted=%q, want transport status 3", status, diagnostic, failed.calls, failed.accepted)
		}
	})
	run("no-effect-replay", func(t *testing.T) {
		failed := &phase41ScriptedWriter{err: errors.New("injected transport failure")}
		status, diagnostic := writeUnitFileApplicationOutcome(failed, []byte("prefix"), false)
		if status != exitOperational || diagnostic != "schway: unable to write application output" || failed.calls != 1 || string(failed.accepted) != "pre" {
			t.Fatalf("no-replay outcome=(%d,%q) calls=%d accepted=%q", status, diagnostic, failed.calls, failed.accepted)
		}
	})
	if len(seen) != len(children) {
		t.Fatalf("public output subjects=%d, want %d", len(seen), len(children))
	}
}

func bytesOf(length int, value byte) []byte {
	data := make([]byte, length)
	for index := range data {
		data[index] = value
	}
	return data
}

func TestPhase41WCIndependentByteAnswers(t *testing.T) {
	type vector struct {
		name       string
		input      []byte
		want       string
		wantStatus int
		wantStderr string
	}
	pairs := bytesOf(65536, ' ')
	for i := 0; i < 32768; i++ {
		pairs[i*2] = 'a'
	}
	cases := []vector{
		{name: "empty", input: []byte{}, want: "0 0 0\n"},
		{name: "one-byte", input: []byte{'a'}, want: "0 1 1\n"},
		{name: "lf-only", input: []byte{'\n'}, want: "1 0 1\n"},
		{name: "ascii-separator-09", input: []byte{'a', 9, 'b'}, want: "0 2 3\n"},
		{name: "ascii-separator-10", input: []byte{'a', 10, 'b'}, want: "1 2 3\n"},
		{name: "ascii-separator-11", input: []byte{'a', 11, 'b'}, want: "0 2 3\n"},
		{name: "ascii-separator-12", input: []byte{'a', 12, 'b'}, want: "0 2 3\n"},
		{name: "ascii-separator-13", input: []byte{'a', 13, 'b'}, want: "0 2 3\n"},
		{name: "ascii-separator-32", input: []byte{'a', 32, 'b'}, want: "0 2 3\n"},
		{name: "adjacent-whitespace-09-10-11-12-13-32", input: []byte{'a', 9, 10, 11, 12, 13, 'b', 32}, want: "1 2 8\n"},
		{name: "final-unterminated-word", input: []byte("one two"), want: "0 2 7\n"},
		{name: "crlf-lines", input: []byte{'a', 13, 10, 'b', 13, 10}, want: "2 2 6\n"},
		{name: "nul-bytes", input: []byte{'a', 0, 'b', 32, 0}, want: "0 2 5\n"},
		{name: "non-ascii-bytes", input: []byte{0xc3, 0xa9, 32, 0xff}, want: "0 2 4\n"},
		{name: "maximum-lf-bytes", input: bytesOf(65536, '\n'), want: "65536 0 65536\n"},
		{name: "maximum-non-whitespace-bytes", input: bytesOf(65536, 'a'), want: "0 1 65536\n"},
		{name: "maximum-adjacent-pairs", input: pairs, want: "0 32768 65536\n"},
		{name: "maximum-minus-one", input: bytesOf(65535, 'a'), want: "0 1 65535\n"},
		{name: "maximum-plus-one", input: bytesOf(65537, 'a'), wantStatus: 65, wantStderr: "FileError.FileTooLarge\n"},
	}
	wantNames := []string{
		"empty", "one-byte", "lf-only", "ascii-separator-09", "ascii-separator-10", "ascii-separator-11",
		"ascii-separator-12", "ascii-separator-13", "ascii-separator-32", "adjacent-whitespace-09-10-11-12-13-32",
		"final-unterminated-word", "crlf-lines", "nul-bytes", "non-ascii-bytes", "maximum-lf-bytes",
		"maximum-non-whitespace-bytes", "maximum-adjacent-pairs", "maximum-minus-one", "maximum-plus-one",
	}
	if len(cases) != len(wantNames) {
		t.Fatalf("independent wc literal rows=%d, want %d", len(cases), len(wantNames))
	}
	for index, test := range cases {
		if test.name != wantNames[index] {
			t.Fatalf("literal row %d=%q, want fixed independent row %q", index, test.name, wantNames[index])
		}
	}
	wc, manifest := phase41WCRunFixture(t)
	inputRoot := t.TempDir()
	subjects := make(map[string]bool, len(cases)*2)
	for _, test := range cases {
		test := test
		path := phase39WriteBytes(t, inputRoot, test.name+".bin", test.input)
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			name := test.name + "/" + engine
			t.Run(name, func(t *testing.T) {
				if subjects[name] {
					t.Fatalf("duplicate literal subject %q", name)
				}
				subjects[name] = true
				manifestPath := ""
				if engine == "native" {
					manifestPath = manifest
				}
				code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, wc, manifestPath, path))
				if code != test.wantStatus || stdout != test.want || stderr != test.wantStderr {
					t.Fatalf("%s/%s wc tuple=(%d,%q,%q), want (%d,%q,%q)", test.name, engine, code, stdout, stderr, test.wantStatus, test.want, test.wantStderr)
				}
				if test.wantStatus == 0 && (strings.Count(stdout, "\n") != 1 || strings.Contains(stdout, filepath.Base(path))) {
					t.Fatalf("%s/%s output must contain one LF and no filename: %q", test.name, engine, stdout)
				}
			})
		}
	}
	if len(subjects) != 2*len(wantNames) {
		t.Fatalf("literal public subjects=%d, want %d", len(subjects), 2*len(wantNames))
	}
}

func phase41CopyWCSourceClosure(t *testing.T, mutateEntry, mutateScan func(string) string) (string, string, string, string) {
	t.Helper()
	root := t.TempDir()
	project := testsupport.ProjectPath("examples", "longest_line")
	copySource := func(relative, destination string, mutate func(string) string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatalf("read %s for private wc mutant: %v", relative, err)
		}
		if mutate != nil {
			data = []byte(mutate(string(data)))
		}
		path := filepath.Join(root, filepath.FromSlash(destination))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return data
	}
	entry := copySource("wc.schway", "wc.schway", mutateEntry)
	scan := copySource("lib/scan.schway", "lib/scan.schway", mutateScan)
	for _, name := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		copySource(name, name, nil)
	}
	entryDigest := sha256.Sum256(entry)
	scanDigest := sha256.Sum256(scan)
	return filepath.Join(root, "wc.schway"), filepath.Join(root, "file_bytes.bindings.json"), fmt.Sprintf("%x", entryDigest), fmt.Sprintf("%x", scanDigest)
}

func TestPhase41WCReachedMutationControls(t *testing.T) {
	snapshot := phase39TrackedSnapshot(t)
	wcPath := testsupport.ProjectPath("examples", "longest_line", "wc.schway")
	wcOriginal, err := os.ReadFile(wcPath)
	if err != nil {
		t.Fatal(err)
	}
	snapshot[wcPath] = wcOriginal
	t.Cleanup(func() { phase39AssertSnapshot(t, snapshot) })
	scanBytes, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway"))
	if err != nil {
		t.Fatal(err)
	}
	scanDigest := sha256.Sum256(scanBytes)
	t.Logf("faithful shared scan sha256=%x", scanDigest)
	faithful, faithfulManifest := phase41WCRunFixture(t)
	witnesses := []struct {
		name, input, want string
	}{
		{name: "wrong-whitespace", input: "a\vb", want: "0 2 3\n"},
		{name: "lost-final-word", input: "one two", want: "0 2 7\n"},
		{name: "swapped-output-field", input: "one two\nxyz", want: "1 3 11\n"},
	}
	mutations := []struct {
		name         string
		mutateEntry  func(string) string
		mutateScan   func(string) string
		mutantOutput string
		witnessIndex int
	}{
		{
			name: "wrong-whitespace-vt11",
			mutateScan: func(source string) string {
				return phase39ReplaceUnique(t, source, "if current_byte < 14 {", "if current_byte < 11 {")
			},
			mutantOutput: "0 1 3\n", witnessIndex: 0,
		},
		{
			name: "lost-final-word",
			mutateScan: func(source string) string {
				for _, reset := range []struct{ before, after string }{
					{"let retained_words_below_nine = words\n        if in_word < 1 {\n          words = words + 1", "let retained_words_below_nine = words\n        if in_word < 1 {\n          words = retained_words_below_nine"},
					{"let retained_words_outside_ascii_whitespace = words\n            if in_word < 1 {\n              words = words + 1", "let retained_words_outside_ascii_whitespace = words\n            if in_word < 1 {\n              words = retained_words_outside_ascii_whitespace"},
					{"\n      in_word = 0", "\n      let retained_words_at_lf = words\n      if in_word < 1 { words = retained_words_at_lf } else { words = words + 1 }\n      in_word = 0"},
					{"\n          in_word = 0", "\n          let retained_words_at_control = words\n          if in_word < 1 { words = retained_words_at_control } else { words = words + 1 }\n          in_word = 0"},
					{"\n            in_word = 0", "\n            let retained_words_at_space = words\n            if in_word < 1 { words = retained_words_at_space } else { words = words + 1 }\n            in_word = 0"},
				} {
					source = phase39ReplaceUnique(t, source, reset.before, reset.after)
				}
				return source
			},
			mutantOutput: "0 1 7\n", witnessIndex: 1,
		},
		{
			name: "swapped-words-and-bytes-projections",
			mutateEntry: func(source string) string {
				return phase39ReplaceUnique(t, source, "  let words = stats.words\n  let bytes = stats.bytes", "  let words = stats.bytes\n  let bytes = stats.words")
			},
			mutantOutput: "1 11 3\n", witnessIndex: 2,
		},
	}
	if len(witnesses) != 3 || len(mutations) != len(witnesses) {
		t.Fatalf("mutation witness/control inventories=%d/%d, want 3/3", len(witnesses), len(mutations))
	}
	run := func(name, engine, source, manifest, path, want string) {
		t.Helper()
		manifestPath := ""
		if engine == "native" {
			manifestPath = manifest
		}
		code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, source, manifestPath, path))
		if code != 0 || stdout != want || stderr != "" {
			if engine == "native" {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				artifact := filepath.Join(t.TempDir(), "wc-diagnostic")
				_, diagnostics, buildErr := session.BuildApplicationFile(ctx, source, artifact, native.DefaultRunner(), manifest)
				t.Fatalf("%s/native result=(%d,%q,%q), direct build diagnostics=%+v err=%v, want (0,%q,empty)", name, code, stdout, stderr, diagnostics, buildErr, want)
			}
			t.Fatalf("%s/%s result=(%d,%q,%q), want (0,%q,empty)", name, engine, code, stdout, stderr, want)
		}
	}
	for _, witness := range witnesses {
		witness := witness
		path := phase39WriteBytes(t, t.TempDir(), "faithful-before.bin", []byte(witness.input))
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			t.Run("faithful-before/"+strings.ReplaceAll(witness.name, "-", "_")+"/"+engine, func(t *testing.T) {
				run("faithful-before/"+witness.name, engine, faithful, faithfulManifest, path, witness.want)
			})
		}
	}
	mutantSubjects := make(map[string]bool, 6)
	for _, mutation := range mutations {
		mutation := mutation
		witness := witnesses[mutation.witnessIndex]
		mutantSource, mutantManifest, mutantEntryDigest, mutantScanDigest := phase41CopyWCSourceClosure(t, mutation.mutateEntry, mutation.mutateScan)
		t.Logf("mutant=%s source_edits=temporary-copy entry_sha256=%s scan_sha256=%s predicted_output=%q", mutation.name, mutantEntryDigest, mutantScanDigest, mutation.mutantOutput)
		path := phase39WriteBytes(t, t.TempDir(), mutation.name+".bin", []byte(witness.input))
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			name := mutation.name + "/" + engine
			t.Run(name, func(t *testing.T) {
				if mutantSubjects[name] {
					t.Fatalf("duplicate mutant child %q", name)
				}
				mutantSubjects[name] = true
				run(mutation.name, engine, mutantSource, mutantManifest, path, mutation.mutantOutput)
				if mutation.mutantOutput == witness.want {
					t.Fatalf("%s mutant output equals its independent literal %q", mutation.name, witness.want)
				}
			})
		}
	}
	for _, witness := range witnesses {
		witness := witness
		path := phase39WriteBytes(t, t.TempDir(), "faithful-after.bin", []byte(witness.input))
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			t.Run("faithful-after/"+strings.ReplaceAll(witness.name, "-", "_")+"/"+engine, func(t *testing.T) {
				run("faithful-after/"+witness.name, engine, faithful, faithfulManifest, path, witness.want)
			})
		}
	}
	if len(mutantSubjects) != 6 {
		t.Fatalf("reached semantic mutants=%d, want six engine/control subjects", len(mutantSubjects))
	}
}
