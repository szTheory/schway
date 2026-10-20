package session_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/interp"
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
