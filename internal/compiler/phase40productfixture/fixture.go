package phase40productfixture

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/modload"
	"github.com/szTheory/schway/internal/compiler/syntax"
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

const Phase40FourFieldProductProgram = `module phase40.four_field_product
export {}

record Quad {
  first: U64
  second: U64
  third: U64
  fourth: U64
}

fn make_quad(input: U64) -> Quad {
  var first = input
  let second = 2
  let third = 3
  let fourth = 4
  let value = Quad {
    fourth: fourth
    second: second
    first: first
    third: third
  }
  first = 99
  value
}

fn get_first(input: U64) -> U64 {
  let value = make_quad(input)
  let answer = value.first
  answer
}

fn get_second(input: U64) -> U64 {
  let value = make_quad(input)
  let answer = value.second
  answer
}

fn get_third(input: U64) -> U64 {
  let value = make_quad(input)
  let answer = value.third
  answer
}

fn get_fourth(input: U64) -> U64 {
  let value = make_quad(input)
  let answer = value.fourth
  answer
}

fn main(selector: U64) -> U64 {
  var first = selector
  let second = 2
  let third = 3
  let fourth = 4
  let value = Quad {
    fourth: fourth
    second: second
    first: first
    third: third
  }
  first = 99
  let answer = value.first
  answer
}
`

const Phase40FourFieldProductOwnerLibrary = `module lib.scan

export {
  type ScanStats
  fn scan
}

record ScanStats {
  bytes: U64
  lines: U64
  marker: U64
  tail: U64
}

fn scan(view: ByteView) -> ScanStats {
  var bytes = byte_len(view)
  let lines = 2
  let marker = 3
  let tail = 4
  let stats = ScanStats {
    tail: tail
    marker: marker
    bytes: bytes
    lines: lines
  }
  bytes = 99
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

func ClonePhase40ProductOwnerProgram(t testing.TB, program core.Program) core.Program {
	t.Helper()
	encoded, err := json.Marshal(program)
	if err != nil {
		t.Fatalf("deep-copy product-owner core: %v", err)
	}
	var clone core.Program
	if err := json.Unmarshal(encoded, &clone); err != nil {
		t.Fatalf("decode deep-copied product-owner core: %v", err)
	}
	return clone
}

func CheckPhase40ProductOwnerEntry(t testing.TB, entryPath string) check.Result {
	t.Helper()
	loaded, diagnostics, err := modload.Load(entryPath)
	if err != nil {
		t.Fatalf("load product-owner source closure: diagnostics=%+v err=%v", diagnostics, err)
	}
	if len(diagnostics) != 0 {
		return check.Result{Diagnostics: diagnostics}
	}
	return check.Program(loaded.Program)
}

func MutatePhase40ProductOwnerProgram(t testing.TB, program core.Program, mutation string) core.Program {
	t.Helper()
	clone := ClonePhase40ProductOwnerProgram(t, program)
	main := -1
	for index := range clone.Functions {
		if clone.Functions[index].Name == "main" && clone.Functions[index].Module == "" {
			main = index
			break
		}
	}
	if main < 0 || clone.Functions[main].Linear == nil {
		t.Fatalf("product-owner core has no checked main")
	}
	function := &clone.Functions[main]
	operations := function.Linear.Operations
	if len(operations) != 6 || operations[3].Kind != core.OpProjectProduct || operations[4].Kind != core.OpRelease {
		t.Fatalf("product-owner route operations changed: %+v", operations)
	}
	switch mutation {
	case "early-release":
		function.Linear.Operations = []core.LinearOperation{operations[0], operations[1], operations[4], operations[2], operations[3], operations[5]}
	case "double-release":
		duplicate := operations[4]
		duplicate.ID += ":duplicate"
		duplicate.PointID += ":duplicate"
		function.Linear.Operations = append(append([]core.LinearOperation{}, operations[:5]...), duplicate, operations[5])
	case "missing-release":
		function.Linear.Operations = append(append([]core.LinearOperation{}, operations[:4]...), operations[5])
	case "projection-after-release":
		function.Linear.Operations = []core.LinearOperation{operations[0], operations[1], operations[2], operations[4], operations[3], operations[5]}
	case "forged-product-identity":
		function.Linear.Operations[3].ProductID += ":forged"
	case "forged-field-mapping":
		function.Linear.Operations[3].ProductField = "unknown"
	case "wrong-view-owner":
		function.Linear.Operations[1].SourceID = function.Parameter.ID
	case "authority-escape":
		function.Linear.Operations[5].SourceID = operations[1].TargetID
	case "unsupported-interleaving":
		u64Type := ""
		for _, fact := range function.Linear.Types {
			if fact.Shape.Constructor == "U64" {
				u64Type = fact.ID
			}
		}
		if u64Type == "" {
			t.Fatalf("product-owner core has no U64 type fact")
		}
		interleave := core.LinearOperation{ID: function.ID + ":op:3", PointID: function.ID + ":point:linear:3", Kind: core.OpConst, TargetID: function.ID + ":place:4", TypeID: u64Type, ConstU64: "0"}
		answerID := function.ID + ":place:5"
		function.Linear.Places[4].ID = answerID
		projection := operations[3]
		projection.ID, projection.PointID, projection.TargetID = function.ID+":op:4", function.ID+":point:linear:4", answerID
		release := operations[4]
		release.ID, release.PointID = function.ID+":op:5", function.ID+":point:linear:5"
		returned := operations[5]
		returned.ID, returned.PointID = function.ID+":op:6", function.ID+":point:linear:6"
		returned.SourceID = answerID
		function.Linear.Places = append(function.Linear.Places[:4], append([]core.Place{{ID: interleave.TargetID, Name: "interleave", TypeID: u64Type}}, function.Linear.Places[4:]...)...)
		function.Linear.Operations = []core.LinearOperation{operations[0], operations[1], operations[2], interleave, projection, release, returned}
	case "Unit-entry", "Unit-entry-refused":
		function.ReturnType = "Unit"
	case "product-parameter", "product-parameter-refused":
		for _, fact := range function.Linear.Types {
			if len(fact.Shape.Constructor) >= len(":record:") && fact.Shape.Constructor[len(fact.Shape.Constructor)-len(":record:"):] != ":record:" && fact.Shape.Constructor != "U64" && fact.Shape.Constructor != "PathToken" && fact.Shape.Constructor != "FileBytes" && fact.Shape.Constructor != "ByteView" {
				function.Parameter.Type = fact.Shape.Constructor
				for placeIndex := range function.Linear.Places {
					if function.Linear.Places[placeIndex].ID == function.Parameter.ID {
						function.Linear.Places[placeIndex].TypeID = fact.ID
					}
				}
				break
			}
		}
	default:
		t.Fatalf("unknown product-owner mutation %q", mutation)
	}
	return clone
}

func NewPhase40PureProductProgram(t testing.TB) core.Program {
	t.Helper()
	parsed := syntax.Parse([]byte("module phase40.pure_product\nexport {}\nrecord Count { value: U64 }\nfn make(input: U64) -> Count { let count = Count { value: input } count }\nfn main(input: U64) -> U64 { let count = make(input) let answer = count.value answer }\n"))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("parse pure product fixture: %+v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("check pure product fixture: %+v", checked.Diagnostics)
	}
	return checked.Program
}
