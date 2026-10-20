package testsupport

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/modload"
)

const Phase40ProductOwnerEntry = `module phase40.product_owner_entry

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

fn main(path: PathToken) -> U64 {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let stats = scan(view)
  let answer = stats.bytes
  answer
}
`

const Phase40ProductOwnerLibrary = `module lib.scan

export {
  type ScanStats
  fn scan
}

record ScanStats {
  bytes: U64
}

fn scan(view: ByteView) -> ScanStats {
  let bytes = byte_len(view)
  let stats = ScanStats { bytes: bytes }
  stats
}
`

type Phase40ProductOwnerFixture struct {
	Program   core.Program
	EntryPath string
}

func NewPhase40ProductOwnerFixture(t testing.TB) Phase40ProductOwnerFixture {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, source := range map[string]string{entry: Phase40ProductOwnerEntry, library: Phase40ProductOwnerLibrary} {
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, diagnostics, err := modload.Load(entry)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("load product-owner fixture: diagnostics=%+v err=%v", diagnostics, err)
	}
	checked := check.Program(loaded.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("check product-owner fixture: %+v", checked.Diagnostics)
	}
	return Phase40ProductOwnerFixture{Program: checked.Program, EntryPath: entry}
}

func (f Phase40ProductOwnerFixture) WriteInput(t testing.TB, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
