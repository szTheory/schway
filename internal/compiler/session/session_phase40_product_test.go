package session_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/modload"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

const phase40LocalProductTracerSource = `module phase40.local_product

export {
  type Count
  fn make_count
  fn main
}

record Count {
  value: U64
}

fn make_count(input: U64) -> Count {
  let count = Count { value: input }
  count
}

fn main(input: U64) -> U64 {
  let count = make_count(input)
  let answer = count.value
  answer
}
`

func phase40CheckedLocalProduct(t *testing.T) session.CheckResult {
	t.Helper()
	checked := session.Check([]byte(phase40LocalProductTracerSource))
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("local product source should be admitted; got diagnostics: %+v", checked.Diagnostics)
	}
	return checked
}

func TestPhase40LocalProductTracer(t *testing.T) {
	want := []string{"interpreter", "core-peer", "origin-peer", "path-peer"}
	seen := make(map[string]bool, len(want))
	checkedCount := 0
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate tracer subject %q", name)
			return
		}
		seen[name] = true
		checkedCount++
	}
	run("interpreter", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		result, err := interp.Run(checked.Program, "main", "7")
		if err != nil || result.Outcome.Value != "7" {
			t.Fatalf("interpreter product projection = (%+v, %v), want 7", result.Outcome, err)
		}
	})
	run("core-peer", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		result := corevalidate.Validate(checked.Program)
		if !result.Valid {
			t.Fatalf("raw-core peer refused checked local product: %+v", result.Problems)
		}
	})
	run("origin-peer", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		if problems := originvalidate.ValidatePublished(checked.Program); len(problems) != 0 {
			t.Fatalf("origin peer refused checked local product: %+v", problems)
		}
	})
	run("path-peer", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		if err := pathoracle.ValidateLocalOwnerPaths(checked.Program); err != nil {
			t.Fatalf("path peer refused checked local product: %v", err)
		}
	})
	if checkedCount != len(want) {
		t.Fatalf("tracer subject count = %d, want %d", checkedCount, len(want))
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing tracer subject %q", name)
		}
	}
}

const phase40ImportedProductEntry = `module phase40.imported_product

import lib.counts {
  type Count
  fn make_count
}

export {
  fn main
}

fn main(input: U64) -> U64 {
  let made = make_count(input)
  let from_call = made.value
  let complete = Count { value: from_call }
  let answer = complete.value
  answer
}
`

const phase40ImportedProductLibrary = `module lib.counts

export {
  type Count
  fn make_count
}

record Count {
  value: U64
}

fn make_count(input: U64) -> Count {
  let count = Count { value: input }
  count
}
`

func phase40ImportedProductClosure(t *testing.T) (session.CheckResult, string) {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "counts.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte(phase40ImportedProductEntry), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(library, []byte(phase40ImportedProductLibrary), 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err := session.CheckFile(entry)
	if err != nil {
		t.Fatalf("load imported-product source closure: %v", err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("explicit imported product source should be admitted; diagnostics: %+v", checked.Diagnostics)
	}
	return checked, entry
}

func TestPhase40ImportedProductTracer(t *testing.T) {
	want := []string{"complete-import", "imported-complete-construction", "interpreter", "c17-O0", "defining-module-facts"}
	seen := make(map[string]bool, len(want))
	checkedCount := 0
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate imported-product subject %q", name)
			return
		}
		seen[name] = true
		checkedCount++
	}
	run("complete-import", func(t *testing.T) {
		checked, _ := phase40ImportedProductClosure(t)
		if len(checked.Program.ProductTypes) != 1 || checked.Program.ProductTypes[0].Module != "lib.counts" {
			t.Fatalf("merged product declarations = %+v, want the defining lib.counts declaration", checked.Program.ProductTypes)
		}
	})
	run("imported-complete-construction", func(t *testing.T) {
		checked, _ := phase40ImportedProductClosure(t)
		constructed := 0
		for _, function := range checked.Program.Functions {
			if function.Module != "" || function.Linear == nil {
				continue
			}
			for _, operation := range function.Linear.Operations {
				if operation.Kind == "construct_product" && operation.ProductID == "s1:lib.counts:record:Count" {
					constructed++
				}
			}
		}
		if constructed != 1 {
			t.Fatalf("complete imported-product construction count = %d, want 1", constructed)
		}
	})
	run("interpreter", func(t *testing.T) {
		checked, _ := phase40ImportedProductClosure(t)
		result, err := interp.Run(checked.Program, "main", "9")
		if err != nil || result.Outcome.Kind != "returned" || result.Outcome.Value != "9" {
			t.Fatalf("interpreter imported-product result = (%+v, %v), want returned 9", result.Outcome, err)
		}
	})
	run("c17-O0", func(t *testing.T) {
		checked, _ := phase40ImportedProductClosure(t)
		source, err := cgen.EmitNative(checked.Program)
		if err != nil {
			t.Fatalf("emit imported-product C17: %v", err)
		}
		result, err := native.DefaultRunner().Run(context.Background(), source, "-O0", []string{"9"})
		if err != nil {
			t.Fatalf("run imported-product C17 O0: %v", err)
		}
		if len(result.Pairs) != 1 || result.Pairs[0].Execution.Outcome.Kind != "returned" || result.Pairs[0].Execution.Outcome.Value != "9" {
			t.Fatalf("C17 O0 imported-product results = %+v, want one returned 9", result.Pairs)
		}
	})
	run("defining-module-facts", func(t *testing.T) {
		checked, _ := phase40ImportedProductClosure(t)
		const identity = "s1:lib.counts:record:Count"
		productCount, returnCount, callCount, projectionCount := 0, 0, 0, 0
		for _, product := range checked.Program.ProductTypes {
			if product.ID == identity && product.Module == "lib.counts" && product.Name == "Count" {
				productCount++
			}
		}
		for _, function := range checked.Program.Functions {
			if function.Module == "lib.counts" && function.Name == "make_count" && function.ReturnType == identity {
				returnCount++
			}
			if function.Module != "" || function.Linear == nil {
				continue
			}
			for _, operation := range function.Linear.Operations {
				if operation.Kind == "call" {
					for _, fact := range function.Linear.Types {
						if fact.ID == operation.TypeID && fact.Shape.Constructor == identity {
							callCount++
						}
					}
				}
				if operation.Kind == "project_product" && operation.ProductID == identity {
					projectionCount++
				}
			}
		}
		encoded, err := json.Marshal(checked.Program)
		if err != nil {
			t.Fatal(err)
		}
		var imports struct {
			TypeImports []struct {
				From   string `json:"from"`
				Module string `json:"module"`
				Name   string `json:"name"`
				TypeID string `json:"type_id"`
			} `json:"type_imports"`
			ProductTypes []struct {
				ID       string `json:"id"`
				Exported bool   `json:"exported"`
			} `json:"product_types"`
		}
		if err := json.Unmarshal(encoded, &imports); err != nil {
			t.Fatal(err)
		}
		if productCount != 1 || returnCount != 1 || callCount != 1 || projectionCount != 2 {
			t.Fatalf("defining identity counts product/return/call/projection = %d/%d/%d/%d, want 1/1/1/2", productCount, returnCount, callCount, projectionCount)
		}
		if len(imports.TypeImports) != 1 || imports.TypeImports[0] != (struct {
			From   string `json:"from"`
			Module string `json:"module"`
			Name   string `json:"name"`
			TypeID string `json:"type_id"`
		}{From: "", Module: "lib.counts", Name: "Count", TypeID: identity}) {
			t.Fatalf("explicit type-import facts = %+v, want the entry's exact defining identity", imports.TypeImports)
		}
		if len(imports.ProductTypes) != 1 || imports.ProductTypes[0].ID != identity || !imports.ProductTypes[0].Exported {
			t.Fatalf("product export fact = %+v, want exported defining declaration %s", imports.ProductTypes, identity)
		}
	})
	if checkedCount != len(want) {
		t.Fatalf("imported-product subject count = %d, want %d", checkedCount, len(want))
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing imported-product subject %q", name)
		}
	}
}

func phase40Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func phase40WriteImportedProduct(t *testing.T, entrySource, librarySource string) string {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "counts.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte(entrySource), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(library, []byte(librarySource), 0o600); err != nil {
		t.Fatal(err)
	}
	return entry
}

func phase40CheckedDigest(t *testing.T, entrySource, librarySource string) session.CheckResult {
	t.Helper()
	entry := phase40WriteImportedProduct(t, entrySource, librarySource)
	checked, err := session.CheckFile(entry)
	if err != nil {
		t.Fatalf("check imported product: %v", err)
	}
	return checked
}

func TestPhase40ProductImportDigestControls(t *testing.T) {
	children := []string{"imported-body-edit", "imported-field-name-edit", "imported-field-order-edit", "imported-field-type-refused", "defining-module-edit", "source-digest-changes", "core-digest-changes", "evidence-id-changes", "no-stale-facts", "loader-read-once"}
	seen := map[string]bool{}
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate import digest subject %q", name)
		}
		seen[name] = true
	}
	bodyEditedLibrary := strings.Replace(phase40ImportedProductLibrary, "let count = Count { value: input }", "let copied = input\n  let count = Count { value: copied }", 1)
	run("imported-body-edit", func(t *testing.T) {
		before := phase40CheckedDigest(t, phase40ImportedProductEntry, phase40ImportedProductLibrary)
		after := phase40CheckedDigest(t, phase40ImportedProductEntry, bodyEditedLibrary)
		beforeCore, _ := json.Marshal(before.Program)
		afterCore, _ := json.Marshal(after.Program)
		if len(after.Diagnostics) != 0 || phase40Digest(beforeCore) == phase40Digest(afterCore) {
			t.Fatalf("imported body edit did not produce current core facts: diagnostics=%+v", after.Diagnostics)
		}
	})
	run("imported-field-name-edit", func(t *testing.T) {
		entry := strings.ReplaceAll(phase40ImportedProductEntry, "value", "amount")
		library := strings.ReplaceAll(phase40ImportedProductLibrary, "value", "amount")
		checked := phase40CheckedDigest(t, entry, library)
		if len(checked.Diagnostics) != 0 || checked.Program.ProductTypes[0].Fields[0].Name != "amount" {
			t.Fatalf("renamed imported field facts=%+v diagnostics=%+v", checked.Program.ProductTypes, checked.Diagnostics)
		}
	})
	run("imported-field-order-edit", func(t *testing.T) {
		entry := `module phase40.imported_pair
import lib.counts {
  type Pair
  fn make_pair
}


export { fn main }
fn main(input: U64) -> U64 {
  let pair = make_pair(input)
  let answer = pair.left
  answer
}
`
		library := func(order string) string {
			return "module lib.counts\nexport { type Pair fn make_pair }\nrecord Pair {\n" + order + "}\nfn make_pair(input: U64) -> Pair {\n  let right = input\n  let left = input\n  let pair = Pair { right: right\n  left: left }\n  pair\n}\n"
		}
		leftFirst := phase40CheckedDigest(t, entry, library("  left: U64\n  right: U64\n"))
		rightFirst := phase40CheckedDigest(t, entry, library("  right: U64\n  left: U64\n"))
		a, _ := json.Marshal(leftFirst.Program)
		b, _ := json.Marshal(rightFirst.Program)
		if len(leftFirst.Diagnostics) != 0 || len(rightFirst.Diagnostics) != 0 || phase40Digest(a) == phase40Digest(b) {
			t.Fatalf("imported field order did not change valid core facts: left=%+v right=%+v", leftFirst.Diagnostics, rightFirst.Diagnostics)
		}
	})
	run("imported-field-type-refused", func(t *testing.T) {
		library := strings.Replace(phase40ImportedProductLibrary, "value: U64", "value: Bool", 1)
		checked := phase40CheckedDigest(t, phase40ImportedProductEntry, library)
		if len(checked.Diagnostics) == 0 || checked.Diagnostics[0].Code != "check.product_field_type_unsupported" {
			t.Fatalf("non-U64 imported field diagnostics=%+v", checked.Diagnostics)
		}
	})
	run("defining-module-edit", func(t *testing.T) {
		library := strings.Replace(phase40ImportedProductLibrary, "module lib.counts", "module lib.other", 1)
		entry := phase40WriteImportedProduct(t, phase40ImportedProductEntry, library)
		_, diagnostics, err := modload.Load(entry)
		if err != nil || len(diagnostics) == 0 || diagnostics[0].Code != "module.path_mismatch" {
			t.Fatalf("defining module edit diagnostics=%+v err=%v", diagnostics, err)
		}
	})
	run("source-digest-changes", func(t *testing.T) {
		entry := phase40WriteImportedProduct(t, phase40ImportedProductEntry, phase40ImportedProductLibrary)
		first, diagnostics, err := modload.Load(entry)
		if err != nil || len(diagnostics) != 0 {
			t.Fatalf("first module load: %+v %v", diagnostics, err)
		}
		libraryPath := filepath.Join(filepath.Dir(entry), "lib", "counts.schway")
		if err := os.WriteFile(libraryPath, []byte(bodyEditedLibrary), 0o600); err != nil {
			t.Fatal(err)
		}
		second, diagnostics, err := modload.Load(entry)
		if err != nil || len(diagnostics) != 0 {
			t.Fatalf("edited module load: %+v %v", diagnostics, err)
		}
		if session.ModuleDigestsForTest(first)[0].Digest == session.ModuleDigestsForTest(second)[0].Digest {
			t.Fatal("imported source bytes did not change their module digest")
		}
	})
	run("core-digest-changes", func(t *testing.T) {
		first := phase40CheckedDigest(t, phase40ImportedProductEntry, phase40ImportedProductLibrary)
		second := phase40CheckedDigest(t, phase40ImportedProductEntry, bodyEditedLibrary)
		a, _ := json.Marshal(first.Program)
		b, _ := json.Marshal(second.Program)
		if phase40Digest(a) == phase40Digest(b) {
			t.Fatal("changed imported function body did not change the whole-program core digest")
		}
	})
	run("evidence-id-changes", func(t *testing.T) {
		build := func(library string) native.BuildReceipt {
			entry := phase40WriteImportedProduct(t, phase40ImportedProductEntry, library)
			receipt, diagnostics, err := session.BuildApplicationFile(context.Background(), entry, filepath.Join(t.TempDir(), "app"), native.DefaultRunner())
			if err != nil || len(diagnostics) != 0 || receipt.Identity == nil {
				t.Fatalf("module-aware build: receipt=%+v diagnostics=%+v err=%v", receipt, diagnostics, err)
			}
			return receipt
		}
		before := build(phase40ImportedProductLibrary)
		after := build(bodyEditedLibrary)
		if before.Identity.ID() == after.Identity.ID() {
			t.Fatal("build evidence identity ignored imported source/core changes")
		}
	})
	run("no-stale-facts", func(t *testing.T) {
		entry := strings.ReplaceAll(phase40ImportedProductEntry, "value", "amount")
		library := strings.ReplaceAll(phase40ImportedProductLibrary, "value", "amount")
		checked := phase40CheckedDigest(t, entry, library)
		if len(checked.Diagnostics) != 0 || checked.Program.TypeImports[0].TypeID != "s1:lib.counts:record:Count" || checked.Program.ProductTypes[0].Fields[0].Name != "amount" {
			t.Fatalf("current import facts retained a stale field shape: types=%+v imports=%+v diagnostics=%+v", checked.Program.ProductTypes, checked.Program.TypeImports, checked.Diagnostics)
		}
	})
	run("loader-read-once", func(t *testing.T) {
		entry := phase40WriteImportedProduct(t, phase40ImportedProductEntry, phase40ImportedProductLibrary)
		set, diagnostics, err := modload.Load(entry)
		if err != nil || len(diagnostics) != 0 || len(set.Sources) != 2 {
			t.Fatalf("module source snapshot: sources=%d diagnostics=%+v err=%v", len(set.Sources), diagnostics, err)
		}
		rows := session.ModuleDigestsForTest(set)
		if len(rows) != 2 || rows[0].Digest != phase40Digest(set.Sources[1].Bytes) {
			t.Fatalf("module digest rows are not derived from the loaded source snapshot: %+v", rows)
		}
	})
	if len(seen) != len(children) {
		t.Fatalf("import digest subjects=%d seen=%d", len(children), len(seen))
	}
}

const phase40ProductOwnerEntry = `module phase40.product_owner_entry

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

const phase40ProductOwnerLibrary = `module lib.scan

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

type phase40ProductOwnerFixture struct {
	checked  session.CheckResult
	entry    string
	manifest string
	input    string
}

func phase40ProductOwnerClosure(t *testing.T) phase40ProductOwnerFixture {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string][]byte{
		entry:   []byte(phase40ProductOwnerEntry),
		library: []byte(phase40ProductOwnerLibrary),
	} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		original := testsupport.ProjectPath("examples", "longest_line", name)
		data, err := os.ReadFile(original)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	input := filepath.Join(root, "input.bin")
	if err := os.WriteFile(input, []byte("x\nlast"), 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err := session.CheckFile(entry)
	if err != nil {
		t.Fatalf("load product file-owner source closure: %v", err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("product-through-owner source should be admitted; diagnostics: %+v", checked.Diagnostics)
	}
	return phase40ProductOwnerFixture{checked: checked, entry: entry, manifest: filepath.Join(root, "file_bytes.bindings.json"), input: input}
}

func TestPhase40ProductOwnerTracer(t *testing.T) {
	want := []string{"checker", "raw-core", "origin", "path", "interpreter-public", "native-public", "last-read-before-release"}
	seen := make(map[string]bool, len(want))
	checkedCount := 0
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate product-owner tracer subject %q", name)
			return
		}
		seen[name] = true
		checkedCount++
	}
	run("checker", func(t *testing.T) {
		_ = phase40ProductOwnerClosure(t)
	})
	run("raw-core", func(t *testing.T) {
		fixture := phase40ProductOwnerClosure(t)
		result := corevalidate.Validate(fixture.checked.Program)
		if !result.Valid {
			t.Fatalf("raw-core peer refused checked product-owner route: %+v", result.Problems)
		}
	})
	run("origin", func(t *testing.T) {
		fixture := phase40ProductOwnerClosure(t)
		if problems := originvalidate.ValidatePublished(fixture.checked.Program); len(problems) != 0 {
			t.Fatalf("origin peer refused checked product-owner route: %+v", problems)
		}
	})
	run("path", func(t *testing.T) {
		fixture := phase40ProductOwnerClosure(t)
		if err := pathoracle.ValidateFileBytesOwnerPaths(fixture.checked.Program); err != nil {
			t.Fatalf("path peer refused checked product-owner route: %v", err)
		}
	})
	run("interpreter-public", func(t *testing.T) {
		fixture := phase40ProductOwnerClosure(t)
		result, err := interp.RunFileApplication(fixture.checked.Program, "main", fixture.input)
		if err != nil || result.Execution.Outcome.Kind != "returned" || result.Execution.Outcome.Value != "6" || string(result.Output) != "6\n" {
			t.Fatalf("interpreter product-owner result = (outcome=%+v output=%q err=%v), want returned 6 and 6 LF", result.Execution.Outcome, result.Output, err)
		}
	})
	run("native-public", func(t *testing.T) {
		fixture := phase40ProductOwnerClosure(t)
		artifact := filepath.Join(t.TempDir(), "phase40-product-owner")
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		_, diagnostics, err := session.BuildApplicationFile(ctx, fixture.entry, artifact, native.DefaultRunner(), fixture.manifest)
		if err != nil || len(diagnostics) != 0 {
			t.Fatalf("build product-owner C17 application: diagnostics=%+v err=%v", diagnostics, err)
		}
		var stdout, stderr bytes.Buffer
		outcome, err := native.RunApplication(ctx, artifact, fixture.input, &stdout, &stderr)
		if err != nil || outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout.String() != "6\n" || stderr.Len() != 0 {
			t.Fatalf("native product-owner result = (outcome=%+v stdout=%q stderr=%q err=%v), want exit 0, 6 LF, empty stderr", outcome, stdout.String(), stderr.String(), err)
		}
	})
	run("last-read-before-release", func(t *testing.T) {
		fixture := phase40ProductOwnerClosure(t)
		function, ok := findPhase40Function(fixture.checked.Program, "main")
		if !ok || function.Linear == nil || len(function.Linear.Operations) != 6 {
			t.Fatalf("product-owner main operations = %+v, want acquire/view/call/project/release/return", function.Linear)
		}
		operations := function.Linear.Operations
		if operations[2].Kind != core.OpCall || operations[3].Kind != core.OpProjectProduct || operations[4].Kind != core.OpRelease || operations[5].Kind != core.OpReturn || operations[3].SourceID != operations[2].TargetID {
			t.Fatalf("product-owner operation order = %+v, want call/project/release/return", operations)
		}
		lastViewRead := -1
		viewID := operations[1].TargetID
		for index, operation := range operations {
			if operation.SourceID == viewID || operation.RightID == viewID {
				lastViewRead = index
			}
		}
		if lastViewRead != 2 || operations[4].Kind != core.OpRelease || lastViewRead >= 4 {
			t.Fatalf("last ByteView read index = %d, release index = 4, want call index 2 before release", lastViewRead)
		}
	})
	if checkedCount != len(want) {
		t.Fatalf("product-owner tracer subject count = %d, want %d", checkedCount, len(want))
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing product-owner tracer subject %q", name)
		}
	}
}

type phase40ScanVector struct {
	name  string
	input []byte
	want  [4]string
}

type phase40ScanNativeBuild struct {
	artifact string
	entry    string
	manifest string
}

var phase40ScanFields = []string{"lines", "words", "bytes", "longest_line_bytes"}

func phase40ScanSource(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway"))
	if err != nil {
		t.Fatalf("read actual shared scanner: %v", err)
	}
	return data
}

func phase40ScanProbeSource(field string) []byte {
	return []byte(`module phase40.scan_metric_probe
import lib.scan {
  type ScanStats
  fn scan
}
export {}
fn project(bytes: ByteView) -> U64 {
  let stats = scan(bytes)
  let answer = stats.` + field + `
  answer
}
`)
}

func phase40CheckScanProjection(t *testing.T, scanner []byte, field string) session.CheckResult {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "lib"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "lib", "scan.schway"), scanner, 0o600); err != nil {
		t.Fatal(err)
	}
	probe := filepath.Join(root, "probe.schway")
	if err := os.WriteFile(probe, phase40ScanProbeSource(field), 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err := session.CheckFile(probe)
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check actual scan %s projection: err=%v diagnostics=%+v", field, err, checked.Diagnostics)
	}
	return checked
}

func phase40BuildNativeScanProjection(t *testing.T, scanner []byte, field string) phase40ScanNativeBuild {
	t.Helper()
	root := t.TempDir()
	for _, relative := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json", "longest_line.schway", "lib/longest_line.schway"} {
		data, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", filepath.FromSlash(relative)))
		if err != nil {
			t.Fatalf("read actual native source %s: %v", relative, err)
		}
		path := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if relative == "longest_line.schway" {
			original := string(data)
			anchor := "stats.longest_line_bytes"
			if strings.Count(original, anchor) != 1 {
				t.Fatalf("actual longest_line projection anchor count = %d, want one", strings.Count(original, anchor))
			}
			data = []byte(strings.Replace(original, anchor, "stats."+field, 1))
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	scanPath := filepath.Join(root, "lib", "scan.schway")
	if err := os.WriteFile(scanPath, scanner, 0o600); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(root, "longest_line.schway")
	manifest := filepath.Join(root, "file_bytes.bindings.json")
	artifact := filepath.Join(t.TempDir(), "phase40_shared_scan_"+field)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	_, diagnostics, err := session.BuildApplicationFile(ctx, entry, artifact, native.DefaultRunner(), manifest)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build actual shared scan projection %s: diagnostics=%+v err=%v", field, diagnostics, err)
	}
	return phase40ScanNativeBuild{artifact: artifact, entry: entry, manifest: manifest}
}

func phase40RunNativeScanProjection(t *testing.T, artifact string, input []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "phase40-shared-scan-input.bin")
	if err := os.WriteFile(path, input, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	outcome, err := native.RunApplication(ctx, artifact, path, &stdout, &stderr)
	if err != nil || outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stderr.Len() != 0 || strings.Count(stdout.String(), "\n") != 1 {
		t.Fatalf("native shared scan input=%q outcome=%+v stdout=%q stderr=%q err=%v", input, outcome, stdout.String(), stderr.String(), err)
	}
	return strings.TrimSuffix(stdout.String(), "\n")
}

func phase40RunInterpreterScanProjection(t *testing.T, checked session.CheckResult, input []byte) string {
	t.Helper()
	run, err := interp.RunByteViewForTest(checked.Program, "project", input)
	if err != nil || run.Outcome.Kind != "returned" {
		t.Fatalf("interpreter shared scan input=%q outcome=%+v err=%v", input, run.Outcome, err)
	}
	return run.Outcome.Value
}

func phase40ScanMutation(t *testing.T, source, anchor, replacement string) []byte {
	t.Helper()
	if count := strings.Count(source, anchor); count != 1 {
		t.Fatalf("shared scan mutation anchor occurs %d times, want exactly once: %q", count, anchor)
	}
	return []byte(strings.Replace(source, anchor, replacement, 1))
}

func TestPhase40ProductLiteralFields(t *testing.T) {
	source := phase40ScanSource(t)
	vectors := []phase40ScanVector{
		{name: "empty", input: []byte{}, want: [4]string{"0", "0", "0", "0"}},
		{name: "lf-only", input: []byte("\n"), want: [4]string{"1", "0", "1", "0"}},
		{name: "two-lf", input: []byte("\n\n"), want: [4]string{"2", "0", "2", "0"}},
		{name: "one-byte-lf", input: []byte("a\n"), want: [4]string{"1", "1", "2", "1"}},
		{name: "crlf", input: []byte("\r\n"), want: [4]string{"1", "0", "2", "1"}},
		{name: "nul-byte", input: []byte{'a', 0, 'b', 'c'}, want: [4]string{"0", "1", "4", "4"}},
		{name: "unterminated-suffix", input: []byte("x\nlast"), want: [4]string{"1", "2", "6", "4"}},
		{name: "high-bytes", input: []byte{0xc3, 0xa9}, want: [4]string{"0", "1", "2", "2"}},
		{name: "middle-shorter", input: []byte("ab\nc"), want: [4]string{"1", "2", "4", "2"}},
		{name: "two-equal-lines", input: []byte("ab\ncd\n"), want: [4]string{"2", "2", "6", "2"}},
		{name: "all-six-ascii-whitespace", input: []byte{'a', 9, 'b', 11, 'c', 12, 'd', 13, 32, 'e', 10, 'f'}, want: [4]string{"1", "6", "12", "10"}},
		{name: "max-file-size", input: bytes.Repeat([]byte{'x'}, 65536), want: [4]string{"0", "1", "65536", "65536"}},
		{name: "whitespace-only", input: []byte{9, 10, 11, 12, 13, 32}, want: [4]string{"1", "0", "6", "4"}},
		{name: "adjacent-whitespace", input: []byte{'a', 32, 9, 32, 'b'}, want: [4]string{"0", "2", "5", "5"}},
		{name: "whitespace-boundary-neighbors", input: []byte{8, 9, 14, 32, 31, 33}, want: [4]string{"0", "3", "6", "6"}},
	}
	if len(vectors) != 15 {
		t.Fatalf("literal shared-scan vectors=%d, want 15", len(vectors))
	}
	if len(phase40ScanFields) != 4 {
		t.Fatalf("shared-scan field inventory=%d, want 4", len(phase40ScanFields))
	}
	subjects := 0
	for fieldIndex, field := range phase40ScanFields {
		checked := phase40CheckScanProjection(t, source, field)
		nativeBuild := phase40BuildNativeScanProjection(t, source, field)
		for _, vector := range vectors {
			vector := vector
			for _, engine := range []string{"interpreter", "native"} {
				engine := engine
				t.Run(vector.name+"/"+field+"/"+engine, func(t *testing.T) {
					want := vector.want[fieldIndex]
					var got string
					if engine == "interpreter" {
						got = phase40RunInterpreterScanProjection(t, checked, vector.input)
					} else {
						got = phase40RunNativeScanProjection(t, nativeBuild.artifact, vector.input)
					}
					if got != want {
						t.Fatalf("%s shared scan %s = %q, want independent literal %q", engine, field, got, want)
					}
					subjects++
				})
			}
		}
	}
	if subjects != 120 {
		t.Fatalf("shared scan field-result subjects=%d, want 120", subjects)
	}
	t.Logf("checked %d literal field results from the actual single-pass source", subjects)
}

func TestPhase40ScanMetricMutationControls(t *testing.T) {
	source := string(phase40ScanSource(t))
	mutations := []struct {
		name  string
		field string
		input []byte
		want  string
		apply func(*testing.T, string) []byte
	}{
		{name: "swapped-field-labels-longest-line-bytes", field: "longest_line_bytes", input: []byte("x\nlast"), want: "4", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "    bytes: length\n    longest_line_bytes: maximum", "    bytes: maximum\n    longest_line_bytes: length")
		}},
		{name: "wrong-lf-delimiter-longest-line-bytes", field: "longest_line_bytes", input: []byte("x\nlast"), want: "4", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "if current_byte == 10 {", "if current_byte == 13 {")
		}},
		{name: "dropped-final-suffix-longest-line-bytes", field: "longest_line_bytes", input: []byte("x\nlast"), want: "4", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "  let retained_after_loop = maximum\n  if maximum < current {", "  let retained_after_loop = maximum\n  if current < maximum {")
		}},
		{name: "wrong-whitespace-words", field: "words", input: []byte{'a', 13, 'b'}, want: "2", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "if current_byte < 14 {", "if current_byte < 13 {")
		}},
		{name: "dropped-word-start-words", field: "words", input: []byte{8}, want: "1", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "if in_word < 1 {\n          words = words + 1\n        } else {\n          words = retained_words_below_nine", "if in_word < 1 {\n          words = retained_words_below_nine\n        } else {\n          words = retained_words_below_nine")
		}},
		{name: "wrong-bytes-field-bytes", field: "bytes", input: []byte("x\nlast"), want: "6", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "    bytes: length", "    bytes: maximum")
		}},
		{name: "wrong-line-count-lines", field: "lines", input: []byte("x\nlast"), want: "1", apply: func(t *testing.T, source string) []byte {
			return phase40ScanMutation(t, source, "    lines: lines", "    lines: words")
		}},
	}
	if len(mutations) != 7 {
		t.Fatalf("metric-specific mutation controls=%d, want 7", len(mutations))
	}
	faithful := []byte(source)
	faithfulSubjects := 0
	for _, engine := range []string{"interpreter", "native"} {
		t.Run("faithful/"+engine, func(t *testing.T) {
			for fieldIndex, field := range phase40ScanFields {
				want := []string{"1", "2", "6", "4"}[fieldIndex]
				if engine == "interpreter" {
					checked := phase40CheckScanProjection(t, faithful, field)
					if got := phase40RunInterpreterScanProjection(t, checked, []byte("x\nlast")); got != want {
						t.Fatalf("faithful interpreter %s=%q, want %q", field, got, want)
					}
				} else {
					build := phase40BuildNativeScanProjection(t, faithful, field)
					if got := phase40RunNativeScanProjection(t, build.artifact, []byte("x\nlast")); got != want {
						t.Fatalf("faithful native %s=%q, want %q", field, got, want)
					}
				}
			}
			faithfulSubjects++
		})
	}
	mutantSubjects := 0
	for _, mutation := range mutations {
		mutation := mutation
		for _, engine := range []string{"interpreter", "native"} {
			engine := engine
			t.Run(mutation.name+"/"+engine, func(t *testing.T) {
				mutant := mutation.apply(t, source)
				var got string
				if engine == "interpreter" {
					checked := phase40CheckScanProjection(t, mutant, mutation.field)
					got = phase40RunInterpreterScanProjection(t, checked, mutation.input)
				} else {
					build := phase40BuildNativeScanProjection(t, mutant, mutation.field)
					got = phase40RunNativeScanProjection(t, build.artifact, mutation.input)
				}
				if got == mutation.want {
					t.Fatalf("%s %s mutant was not reached through the %s projection", mutation.name, mutation.field, engine)
				}
				mutantSubjects++
				t.Logf("reached %s on the %s projection: independent=%s mutant=%s", mutation.name, mutation.field, mutation.want, got)
			})
		}
	}
	if faithfulSubjects != 2 || mutantSubjects != 14 {
		t.Fatalf("metric mutation subjects: faithful=%d mutants=%d, want faithful=2 and reached mutants=14", faithfulSubjects, mutantSubjects)
	}
}

func findPhase40Function(program core.Program, name string) (core.Function, bool) {
	for _, function := range program.Functions {
		if function.Name == name && function.Module == "" {
			return function, true
		}
	}
	return core.Function{}, false
}

func TestPhase40SharedScanSourceIdentity(t *testing.T) {
	root := testsupport.ProjectPath()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "--", "examples/longest_line")
	trackedOutput, stderr, err := testsupport.RunBounded(list)
	if err != nil {
		t.Fatalf("enumerate tracked longest_line sources: %v\n%s", err, stderr)
	}
	var tracked []string
	for _, path := range strings.Fields(string(trackedOutput)) {
		if strings.HasSuffix(path, ".schway") {
			tracked = append(tracked, path)
		}
	}
	want := []string{
		"examples/longest_line/lib/longest_line.schway",
		"examples/longest_line/lib/scan.schway",
		"examples/longest_line/longest_line.schway",
		"examples/longest_line/wc.schway",
	}
	if len(tracked) != len(want) {
		t.Fatalf("tracked longest_line source closure = %v, want exactly %v", tracked, want)
	}
	for index := range want {
		if tracked[index] != want[index] {
			t.Fatalf("tracked longest_line source[%d]=%q, want %q (closure=%v)", index, tracked[index], want[index], tracked)
		}
	}

	read := func(parts ...string) string {
		t.Helper()
		path := testsupport.ProjectPath(parts...)
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("read tracked source %s: %v", path, readErr)
		}
		return string(data)
	}
	entry := read("examples", "longest_line", "longest_line.schway")
	helper := read("examples", "longest_line", "lib", "longest_line.schway")
	scan := read("examples", "longest_line", "lib", "scan.schway")
	wc := read("examples", "longest_line", "wc.schway")

	t.Run("entry-imports-and-projects-product-directly", func(t *testing.T) {
		for _, fragment := range []string{
			"import lib.scan {\n  type ScanStats\n  fn scan\n}",
			"let stats = scan(view)",
			"let result = stats.longest_line_bytes",
		} {
			if !strings.Contains(entry, fragment) {
				t.Errorf("running entry omits direct product witness %q", fragment)
			}
		}
		if strings.Contains(entry, "import lib.longest_line") {
			t.Fatal("running entry still hides the product behind the compatibility helper")
		}
	})
	t.Run("compatibility-helper-only-delegates", func(t *testing.T) {
		for _, fragment := range []string{
			"import lib.scan {\n  type ScanStats\n  fn scan\n}",
			"let stats = scan(bytes)",
			"let result = stats.longest_line_bytes",
		} {
			if !strings.Contains(helper, fragment) {
				t.Errorf("compatibility helper omits delegated projection %q", fragment)
			}
		}
		if strings.Contains(helper, "byte_at(") {
			t.Fatal("compatibility helper retains a second scanner")
		}
	})
	t.Run("single-scalar-loop-then-complete-product", func(t *testing.T) {
		function := strings.Index(scan, "fn scan(")
		if function < 0 {
			t.Fatal("shared scan function is absent")
		}
		body := scan[function:]
		if strings.Count(body, "while index < length {") != 1 || strings.Count(body, "byte_at(") != 1 {
			t.Fatalf("shared scan does not contain exactly one scalar byte loop/read")
		}
		loopEnd := strings.Index(body, "\n  }\n  let retained_after_loop")
		construction := strings.Index(body, "let stats = ScanStats {")
		if loopEnd < 0 || construction <= loopEnd {
			t.Fatal("complete ScanStats construction is not after the scan loop")
		}
		fields := []string{"lines: lines", "words: words", "bytes: length", "longest_line_bytes: maximum"}
		previous := construction
		for _, field := range fields {
			at := strings.Index(body[previous:], field)
			if at < 0 {
				t.Errorf("post-loop product omits bound field %q", field)
				continue
			}
			previous += at + len(field)
		}
		declaration := strings.Index(scan, "record ScanStats {")
		if declaration < 0 {
			t.Fatal("ScanStats declaration is absent")
		}
		declarationBody := scan[declaration:]
		previous = 0
		for _, field := range []string{"lines: U64", "words: U64", "bytes: U64", "longest_line_bytes: U64"} {
			at := strings.Index(declarationBody[previous:], field)
			if at < 0 {
				t.Errorf("ScanStats declaration omits %q", field)
				continue
			}
			previous += at + len(field)
		}
	})
	t.Run("wc-direct-unit-entry", func(t *testing.T) {
		for _, fragment := range []string{
			"import lib.scan {\n  type ScanStats\n  fn scan\n}",
			"fn main(path: PathToken) -> Unit {",
			"let stats = scan(view)",
			"let lines = stats.lines",
			"let words = stats.words",
			"let bytes = stats.bytes",
			"write_u64(lines)",
			"write_u64(words)",
			"write_u64(bytes)",
			"write_newline()",
		} {
			if !strings.Contains(wc, fragment) {
				t.Errorf("wc entry omits explicit shared-scan/output fragment %q", fragment)
			}
		}
		if strings.Contains(wc, "schway_file_bytes_release(owner)") {
			t.Fatal("wc source manually releases the adapter-owned file handle")
		}
		if strings.Count(wc, "write_text(\" \"") != 2 {
			t.Fatal("wc source must emit exactly two explicit single-space separators")
		}
	})
}
