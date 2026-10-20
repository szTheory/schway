package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// phase39RunFixture supplies a deliberately incorrect, but executable, source
// closure for the RED pass. The GREEN pass replaces it with the real example.
func phase39RunFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "longest_line.schway")
	library := filepath.Join(root, "lib", "longest_line.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	entrySource := `module examples.longest_line.longest_line

import lib.longest_line {
  fn longest_line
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

fn main(path: PathToken) -> U64 {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let result = longest_line(view)
  result
}
`
	librarySource := `module lib.longest_line

export {
  fn longest_line
}

fn longest_line(bytes: ByteView) -> U64 {
  let count = byte_len(bytes)
  count
}
`
	if err := os.WriteFile(entry, []byte(entrySource), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(library, []byte(librarySource), 0o600); err != nil {
		t.Fatal(err)
	}
	return entry, testsupport.ProjectPath("examples", "crc32", "file_bytes.bindings.json")
}

func TestPhase39LongestLinePublicFileRunTracer(t *testing.T) {
	source, manifest := phase39RunFixture(t)
	inputDir := t.TempDir()
	path := filepath.Join(inputDir, "longest-line input.bin")
	if err := os.WriteFile(path, []byte("x\nlast"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("interpreter-with-clang-unavailable", func(t *testing.T) {
		bin := t.TempDir()
		sentinel := filepath.Join(t.TempDir(), "clang-was-invoked")
		clang := filepath.Join(bin, "clang")
		script := "#!/bin/sh\n: > " + sentinel + "\nexit 99\n"
		if err := os.WriteFile(clang, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("interpreter", source, "", path))
		if code != 0 || stdout != "4\n" || stderr != "" {
			t.Fatalf("interpreter longest-line run = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
		}
		if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
			t.Fatalf("interpreter invoked Clang; sentinel stat err=%v", err)
		}
	})

	t.Run("native-private-one-shot", func(t *testing.T) {
		tempRoot := t.TempDir()
		t.Setenv("TMPDIR", tempRoot)
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("native", source, manifest, path))
		if code != 0 || stdout != "4\n" || stderr != "" {
			t.Fatalf("native longest-line run = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
		}
		entries, err := os.ReadDir(tempRoot)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("native private build artifacts leaked: %v", entries)
		}
	})
}
