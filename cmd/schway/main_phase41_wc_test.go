package main

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/exitcode"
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
	for _, engine := range []string{"interpreter", "native"} {
		manifestPath := ""
		if engine == "native" {
			manifestPath = manifest
		}
		code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, wc, manifestPath, input))
		if code != 0 || stdout != "1 2 4\n" || stderr != "" {
			t.Fatalf("%s Unit success = (%d,%q,%q), want (0,%q,empty)", engine, code, stdout, stderr, "1 2 4\n")
		}
		for _, outcome := range []struct{ name, path, stderr string }{
			{name: "missing", path: missing, stderr: "FileError.FileUnavailable\n"},
			{name: "too-large", path: tooLarge, stderr: "FileError.FileTooLarge\n"},
		} {
			code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, wc, manifestPath, outcome.path))
			if code != exitcode.AppInputRefused || stdout != "" || stderr != outcome.stderr {
				t.Fatalf("%s %s tuple = (%d,%q,%q), want (65,empty,%q)", engine, outcome.name, code, stdout, stderr, outcome.stderr)
			}
		}
	}
	short := &phase41ScriptedWriter{short: true}
	status, diagnostic := writeUnitFileApplicationOutcome(short, []byte("prefix"), true)
	if status != exitOperational || diagnostic != "schway: unable to write application output" || short.calls != 1 || string(short.accepted) != "prefi" {
		t.Fatalf("short write outcome=(%d,%q) calls=%d accepted=%q, want transport status 3 after one write", status, diagnostic, short.calls, short.accepted)
	}
	shortClassification := &phase41ScriptedWriter{short: true}
	if err := writeUnitFileApplicationOutput(shortClassification, []byte("prefix")); !errors.Is(err, io.ErrShortWrite) || shortClassification.calls != 1 {
		t.Fatalf("short nil-error classification err=%v calls=%d, want io.ErrShortWrite after one call", err, shortClassification.calls)
	}
	failed := &phase41ScriptedWriter{err: errors.New("injected transport failure")}
	status, diagnostic = writeUnitFileApplicationOutcome(failed, []byte("prefix"), true)
	if status != exitOperational || diagnostic != "schway: unable to write application output" || failed.calls != 1 || string(failed.accepted) != "pre" {
		t.Fatalf("failed write outcome=(%d,%q) calls=%d accepted=%q, want transport status 3 after one write", status, diagnostic, failed.calls, failed.accepted)
	}
	capWriter := &phase41ScriptedWriter{}
	status, diagnostic = writeUnitFileApplicationOutcome(capWriter, []byte("prefix"), true)
	if status != exitcode.AppInputRefused || diagnostic != "schway: application output limit exceeded" || capWriter.calls != 1 {
		t.Fatalf("healthy cap outcome=(%d,%q) calls=%d, want cap status 65 after prefix flush", status, diagnostic, capWriter.calls)
	}
	if strings.Contains(diagnostic, inputDir) {
		t.Fatal("cap diagnostic must be path-free")
	}
}

func bytesOf(length int, value byte) []byte {
	data := make([]byte, length)
	for index := range data {
		data[index] = value
	}
	return data
}
