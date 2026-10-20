package session_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/modload"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/session"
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
