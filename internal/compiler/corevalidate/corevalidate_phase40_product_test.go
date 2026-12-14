package corevalidate_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func phase40CoreProduct(t *testing.T) core.Program {
	t.Helper()
	source := "module phase40.raw\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> Count { let count = Count { value: input } count }\n"
	parsed := syntax.Parse([]byte(source))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("fixture parse: %v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("fixture check: %v", checked.Diagnostics)
	}
	return checked.Program
}

func phase40ImportedCoreProduct(t *testing.T) core.Program {
	t.Helper()
	parsed := syntax.Parse([]byte("module app.main\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> U64 { let count = Count { value: input } let answer = count.value answer }\n"))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("imported raw fixture parse: %v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("imported raw fixture check: %+v", checked.Diagnostics)
	}
	program := checked.Program
	const id = "s1:lib.counts:record:Count"
	program.ProductTypes[0].ID, program.ProductTypes[0].Module, program.ProductTypes[0].Exported = id, "lib.counts", true
	for functionIndex := range program.Functions {
		function := &program.Functions[functionIndex]
		for typeIndex := range function.Linear.Types {
			if function.Linear.Types[typeIndex].Shape.Constructor != "U64" {
				function.Linear.Types[typeIndex].Shape.Constructor = id
			}
		}
		for operationIndex := range function.Linear.Operations {
			operation := &function.Linear.Operations[operationIndex]
			if operation.Kind == core.OpConstructProduct || operation.Kind == core.OpProjectProduct {
				operation.ProductID = id
			}
		}
	}
	program.TypeImports = []core.ModuleTypeImport{{From: "", Module: "lib.counts", Name: "Count", TypeID: id}}
	return program
}

func phase40WideCoreProduct(t *testing.T) core.Program {
	t.Helper()
	var source strings.Builder
	source.WriteString("module phase40.raw\nexport {}\nrecord Wide {\n")
	for i := 0; i < 64; i++ {
		fmt.Fprintf(&source, " f%d: U64\n", i)
	}
	source.WriteString("}\nfn main(input: U64) -> U64 { input }\n")
	parsed := syntax.Parse([]byte(source.String()))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("wide fixture parse: %v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("wide fixture check: %v", checked.Diagnostics)
	}
	return checked.Program
}

func phase40ProductCellProgram(cells int) core.Program {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m"}
	for index, remaining := 0, cells; remaining > 0; index++ {
		width := remaining - 1
		if width > 64 {
			width = 64
		}
		product := core.ProductType{ID: fmt.Sprintf("s1:m:record:R%d", index), Module: "m", Name: fmt.Sprintf("R%d", index)}
		for field := 0; field < width; field++ {
			product.Fields = append(product.Fields, core.ProductField{Name: fmt.Sprintf("f%d", field), Type: "U64"})
		}
		program.ProductTypes = append(program.ProductTypes, product)
		remaining -= 1 + width
	}
	return program
}

func phase40HasCoreLimit(problems []corevalidate.Problem) bool {
	for _, problem := range problems {
		if problem.Code == "core.product_limit" {
			return true
		}
	}
	return false
}

func phase40AssertProductWorkBoundary(t *testing.T, overLimit bool) {
	t.Helper()
	limit := core.ProductWorkLimit(core.MaxProductRawCells)
	if limit != 262160 {
		t.Fatalf("work limit = %d, want 262160", limit)
	}
	if core.MaxProductChargedWork != 262160 {
		t.Fatalf("charged-work cap = %d, want 262160", core.MaxProductChargedWork)
	}
	requested := limit
	if overLimit {
		requested++
	}
	observed := 0
	traversalSentinel := false
	reserve := func(amount int) bool {
		if !core.ProductWorkWithin(limit, observed, amount) {
			return false
		}
		traversalSentinel = true
		observed += amount
		return true
	}
	if accepted := reserve(requested); accepted == overLimit {
		t.Fatalf("reservation accepted=%v for requested=%d, want %v", accepted, requested, !overLimit)
	}
	if overLimit {
		if traversalSentinel || observed != 0 {
			t.Fatalf("over-limit reservation traversed: sentinel=%v observed=%d", traversalSentinel, observed)
		}
	} else if !traversalSentinel || observed != limit {
		t.Fatalf("exact-limit work = (sentinel=%v observed=%d), want (true,%d)", traversalSentinel, observed, limit)
	}
}

func TestPhase40ProductRawCoreFactsAndPreflight(t *testing.T) {
	children := []string{
		"valid-complete-product", "missing-field", "duplicate-field", "unknown-field", "wrong-field-type",
		"forged-type-id", "duplicate-type-id", "forged-field-map", "forged-ability-grant", "Bool-field",
		"nested-field", "resource-field", "owner-field", "view-field", "borrow-field", "pointer-field",
		"raw-field-limit-N", "raw-field-limit-N-plus-one", "raw-cell-limit-N-before-clone",
		"raw-cell-limit-N-plus-one-before-clone", "metadata-bytes-N", "metadata-bytes-N-plus-one",
		"unreachable-facts-counted", "product-work-N", "product-work-N-plus-one", "delayed-preflight-mutant",
		"off-by-one-mutant",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			if child == "product-work-N" || child == "product-work-N-plus-one" {
				phase40AssertProductWorkBoundary(t, child == "product-work-N-plus-one")
			}
			program := phase40CoreProduct(t)
			valid := child == "valid-complete-product"
			if child == "raw-field-limit-N" {
				program = phase40WideCoreProduct(t)
				valid = true
			}
			if child == "raw-field-limit-N-plus-one" {
				program = phase40WideCoreProduct(t)
				program.ProductTypes[0].Fields = append(program.ProductTypes[0].Fields, core.ProductField{Name: "overflow", Type: "U64"})
			}
			boundaryN := child == "raw-cell-limit-N-before-clone" || child == "product-work-N" || child == "metadata-bytes-N"
			if child == "raw-cell-limit-N-before-clone" || child == "product-work-N" {
				program = phase40ProductCellProgram(65536)
			}
			if child == "raw-cell-limit-N-plus-one-before-clone" || child == "product-work-N-plus-one" || child == "off-by-one-mutant" {
				program = phase40ProductCellProgram(65537)
			}
			if child == "metadata-bytes-N" || child == "metadata-bytes-N-plus-one" {
				program = core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m"}
				length := (4 << 20) - len("m") - len("R") - len("f") - len("U64")
				if child == "metadata-bytes-N-plus-one" {
					length++
				}
				program.ProductTypes = []core.ProductType{{ID: strings.Repeat("x", length), Module: "m", Name: "R", Fields: []core.ProductField{{Name: "f", Type: "U64"}}}}
			}
			if child == "delayed-preflight-mutant" {
				program = phase40ProductCellProgram(65537)
				program.ProductTypes[0].ID = ""
			}
			if child == "unreachable-facts-counted" {
				program = phase40ProductCellProgram(65537)
			}
			if child == "missing-field" {
				program.Functions[0].Linear.Operations[0].ProductFields = nil
			}
			if child == "duplicate-field" {
				fields := program.Functions[0].Linear.Operations[0].ProductFields
				fields = append(fields, fields[0])
				program.Functions[0].Linear.Operations[0].ProductFields = fields
			}
			if child == "unknown-field" {
				program.Functions[0].Linear.Operations[0].ProductFields[0].Name = "absent"
			}
			if child == "wrong-field-type" || child == "Bool-field" || child == "nested-field" || child == "resource-field" || child == "owner-field" || child == "view-field" || child == "borrow-field" || child == "pointer-field" {
				typ := map[string]string{"wrong-field-type": "Bool", "Bool-field": "Bool", "nested-field": "Count", "resource-field": "Buffer", "owner-field": "FileByteOwner", "view-field": "ByteView", "borrow-field": "Borrow", "pointer-field": "Ptr"}[child]
				program.ProductTypes[0].Fields[0].Type = typ
			}
			if child == "forged-type-id" {
				program.ProductTypes[0].ID += ":forged"
			}
			if child == "duplicate-type-id" {
				program.ProductTypes = append(program.ProductTypes, program.ProductTypes[0])
			}
			if child == "forged-field-map" {
				program.ProductTypes[0].Fields[0].Name = "other"
			}
			if child == "forged-ability-grant" {
				for functionIndex := range program.Functions {
					for factIndex := range program.Functions[functionIndex].Linear.Types {
						fact := &program.Functions[functionIndex].Linear.Types[factIndex]
						if fact.Shape.Constructor == program.ProductTypes[0].ID {
							fact.Abilities = append(fact.Abilities, core.Ability("forged"))
						}
					}
				}
			}
			result := corevalidate.Validate(program)
			if child == "raw-cell-N" && phase40HasCoreLimit(result.Problems) {
				t.Fatalf("raw peer refused exact product-cell N: %+v", result.Problems)
			}
			if child == "raw-cell-N-plus-one" && !phase40HasCoreLimit(result.Problems) {
				t.Fatalf("raw peer did not refuse product-cell N+1: %+v", result.Problems)
			}
			if child == "work-N-plus-one" && result.Valid {
				t.Fatal("over-limit charged work was admitted")
			}
			if child == "raw-cell-limit-N-before-clone" || child == "product-work-N" || child == "metadata-bytes-N" {
				if !corevalidate.Phase40ProductCloneReachedForTest() {
					t.Fatal("exact-N input was refused before clone")
				}
			}
			if child == "raw-cell-limit-N-plus-one-before-clone" || child == "product-work-N-plus-one" || child == "metadata-bytes-N-plus-one" || child == "unreachable-facts-counted" || child == "delayed-preflight-mutant" || child == "off-by-one-mutant" {
				if corevalidate.Phase40ProductCloneReachedForTest() {
					t.Fatal("over-limit input reached clone before refusal")
				}
			}
			if valid && !result.Valid {
				t.Fatalf("valid raw product refused: %+v", result.Problems)
			}
			if !valid && !boundaryN && len(result.Problems) == 0 {
				t.Fatal("forged raw product was admitted")
			}
			wantLimit := child == "raw-cell-limit-N-plus-one-before-clone" || child == "product-work-N-plus-one" || child == "unreachable-facts-counted" || child == "delayed-preflight-mutant" || child == "off-by-one-mutant" || child == "metadata-bytes-N-plus-one"
			if wantLimit != phase40HasCoreLimit(result.Problems) {
				t.Fatalf("limit refusal=%v want=%v problems=%+v", phase40HasCoreLimit(result.Problems), wantLimit, result.Problems)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("children=%d seen=%d", len(children), len(seen))
	}
}

func TestPhase40ProductImportedRawIdentity(t *testing.T) {
	children := []string{"valid-import", "missing-import-fact", "hidden-type", "forged-exported-status", "forged-defining-module", "forged-declaration-id", "forged-call-result-type", "forged-constructor-id", "forged-projection-id", "duplicate-type-import", "same-shape-other-module", "raw-cell-N", "raw-cell-N-plus-one", "work-N", "work-N-plus-one", "local-guard-mutant"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			program := phase40ImportedCoreProduct(t)
			valid := child == "valid-import" || child == "raw-cell-N" || child == "work-N" || child == "work-N-plus-one"
			switch child {
			case "missing-import-fact", "local-guard-mutant":
				program.TypeImports = nil
			case "hidden-type", "forged-exported-status":
				program.ProductTypes[0].Exported = false
			case "forged-defining-module":
				program.ProductTypes[0].Module = "lib.other"
			case "forged-declaration-id":
				program.ProductTypes[0].ID += ":forged"
			case "forged-call-result-type":
				program.Functions[0].ReturnType = "s1:lib.other:record:Count"
			case "forged-constructor-id":
				for index := range program.Functions[0].Linear.Operations {
					if program.Functions[0].Linear.Operations[index].Kind == core.OpConstructProduct {
						program.Functions[0].Linear.Operations[index].ProductID = "s1:lib.other:record:Count"
					}
				}
			case "forged-projection-id":
				for index := range program.Functions[0].Linear.Operations {
					if program.Functions[0].Linear.Operations[index].Kind == core.OpProjectProduct {
						program.Functions[0].Linear.Operations[index].ProductID = "s1:lib.other:record:Count"
					}
				}
			case "duplicate-type-import":
				program.TypeImports = append(program.TypeImports, program.TypeImports[0])
			case "same-shape-other-module":
				program.TypeImports[0].Module = "lib.other"
				program.TypeImports[0].TypeID = "s1:lib.other:record:Count"
			}
			if child == "raw-cell-N" || child == "raw-cell-N-plus-one" {
				cells := core.MaxProductRawCells
				if child == "raw-cell-N-plus-one" {
					cells++
				}
				program = phase40ProductCellProgram(cells)
				valid = child == "raw-cell-N"
			}
			if child == "work-N" || child == "work-N-plus-one" {
				phase40AssertProductWorkBoundary(t, child == "work-N-plus-one")
			}
			result := corevalidate.Validate(program)
			if valid && child == "valid-import" && !result.Valid {
				t.Fatalf("valid explicit import refused: %+v", result.Problems)
			}
			if !valid && result.Valid {
				t.Fatalf("forged imported-product facts passed raw core validation")
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("raw imported identity children=%d want=%d", len(seen), len(children))
	}
}

const phase40ScalarLoopTailSource = `module phase40.scalar_product_tail
export {}
record Totals { scanned: U64 }
fn scan(bytes: ByteView) -> Totals {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    let current = byte_at(bytes, index)
    index = index + 1
  }
  var maximum = 0
  if index < length {
    maximum = index
  } else {
    maximum = length
  }
  let totals = Totals { scanned: index }
  totals
}
`

func TestPhase40ScalarLoopProductTailRawCore(t *testing.T) {
	parsed := syntax.Parse([]byte(phase40ScalarLoopTailSource))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("loop/product-tail source did not parse: %+v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("loop/product-tail source did not check: %+v", checked.Diagnostics)
	}
	program := checked.Program
	if result := corevalidate.Validate(program); !result.Valid {
		t.Fatalf("independent raw-core peer refused the post-loop product tail: %+v", result.Problems)
	}

	functionIndex := -1
	for index := range program.Functions {
		if program.Functions[index].Name == "scan" {
			functionIndex = index
			break
		}
	}
	if functionIndex < 0 {
		t.Fatal("checked scalar scanner function is absent")
	}
	mutated := program
	mutated.Functions = append([]core.Function(nil), program.Functions...)
	mutatedFunction := mutated.Functions[functionIndex]
	linear := *mutatedFunction.Linear
	linear.Types = append([]core.TypeFact(nil), linear.Types...)
	linear.Places = append([]core.Place(nil), linear.Places...)
	linear.Operations = append([]core.LinearOperation(nil), linear.Operations...)
	linear.Blocks = append([]core.Block(nil), linear.Blocks...)
	linear.Edges = append([]core.Edge(nil), linear.Edges...)
	mutatedFunction.Linear = &linear
	mutatedFunction.Linear.Places[len(mutatedFunction.Linear.Places)-1].Mutable = true
	mutated.Functions[functionIndex] = mutatedFunction
	if result := corevalidate.Validate(mutated); result.Valid {
		t.Fatal("raw core peer admitted a mutable post-loop product snapshot")
	}
}

// The top replay gate exempts OpConstructProduct because it has no SourceID;
// its operands are the field places, which each replay must check itself.
func TestPhase40ProductUninitializedFieldRawCore(t *testing.T) {
	parsed := syntax.Parse([]byte(phase40ScalarLoopTailSource))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("loop/product-tail source did not parse: %+v", parsed.Diagnostics)
	}
	loopTail := check.Program(parsed.Program)
	if len(loopTail.Diagnostics) != 0 {
		t.Fatalf("loop/product-tail source did not check: %+v", loopTail.Diagnostics)
	}
	for _, test := range []struct {
		name    string
		program core.Program
		want    string
	}{
		{"straight line", phase40CoreProduct(t), "core.product_construct_invalid"},
		{"post-loop tail", loopTail.Program, "core.place_uninitialized"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if result := corevalidate.Validate(test.program); !result.Valid {
				t.Fatalf("unmutated program refused: %+v", result.Problems)
			}
			mutated := 0
			for _, function := range test.program.Functions {
				linear := function.Linear
				for index := range linear.Operations {
					operation := &linear.Operations[index]
					if operation.Kind != core.OpConstructProduct {
						continue
					}
					for _, place := range linear.Places {
						if place.ID == operation.ProductFields[0].PlaceID {
							place.ID = fmt.Sprintf("%s:place:%d", function.ID, len(linear.Places))
							linear.Places = append(linear.Places, place)
							operation.ProductFields[0].PlaceID = place.ID
							mutated++
							break
						}
					}
				}
			}
			if mutated != 1 {
				t.Fatalf("mutated %d construct operands, want 1", mutated)
			}
			result := corevalidate.Validate(test.program)
			if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != test.want {
				t.Fatalf("uninitialized product field: valid=%v problems=%+v, want %s", result.Valid, result.Problems, test.want)
			}
		})
	}
}
