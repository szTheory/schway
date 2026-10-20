package main

import (
	"os"
	"testing"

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
