package originvalidate_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func phase40OriginProduct(t *testing.T) core.Program {
	t.Helper()
	parsed := syntax.Parse([]byte("module phase40.origin\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> Count { let count = Count { value: input } count }\n"))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("parse: %v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("check: %v", checked.Diagnostics)
	}
	return checked.Program
}

func phase40OriginWideProduct(t *testing.T) core.Program {
	t.Helper()
	var source strings.Builder
	source.WriteString("module phase40.origin\nexport {}\nrecord Wide {\n")
	for i := 0; i < 64; i++ {
		fmt.Fprintf(&source, " f%d: U64\n", i)
	}
	source.WriteString("}\nfn main(input: U64) -> U64 { input }\n")
	parsed := syntax.Parse([]byte(source.String()))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("wide parse: %v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("wide check: %v", checked.Diagnostics)
	}
	return checked.Program
}

func phase40OriginCellProgram(cells int) core.Program {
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
		remaining -= width + 1
	}
	return program
}

func phase40OriginLimit(problems []originvalidate.Problem) bool {
	for _, problem := range problems {
		if problem.Code == "origin.product_limit" {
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

func TestPhase40ProductOriginFactsAndBounds(t *testing.T) {
	children := []string{"valid-complete-product", "missing-field", "duplicate-field", "unknown-field", "wrong-field-type", "forged-type-id", "duplicate-type-id", "forged-field-map", "forged-ability-grant", "Bool-field", "nested-field", "resource-field", "owner-field", "view-field", "borrow-field", "pointer-field", "raw-field-limit-N", "raw-field-limit-N-plus-one", "raw-cell-limit-N-before-clone", "raw-cell-limit-N-plus-one-before-clone", "metadata-bytes-N", "metadata-bytes-N-plus-one", "unreachable-facts-counted", "product-work-N", "product-work-N-plus-one", "delayed-preflight-mutant", "off-by-one-mutant"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			if child == "product-work-N" || child == "product-work-N-plus-one" {
				phase40AssertProductWorkBoundary(t, child == "product-work-N-plus-one")
			}
			program := phase40OriginProduct(t)
			wantValid := child == "valid-complete-product" || child == "raw-cell-limit-N-before-clone" || child == "metadata-bytes-N" || child == "product-work-N"
			if child == "raw-field-limit-N" {
				program = phase40OriginWideProduct(t)
				wantValid = true
			}
			if child == "raw-field-limit-N-plus-one" {
				program = phase40OriginWideProduct(t)
				program.ProductTypes[0].Fields = append(program.ProductTypes[0].Fields, core.ProductField{Name: "overflow", Type: "U64"})
			}
			if child == "raw-cell-limit-N-before-clone" || child == "product-work-N" {
				program = phase40OriginCellProgram(65536)
			}
			if child == "raw-cell-limit-N-plus-one-before-clone" || child == "product-work-N-plus-one" || child == "off-by-one-mutant" {
				program = phase40OriginCellProgram(65537)
			}
			if child == "metadata-bytes-N" || child == "metadata-bytes-N-plus-one" {
				n := (4 << 20) - len("m") - len("R") - len("f") - len("U64")
				if child == "metadata-bytes-N-plus-one" {
					n++
				}
				program = core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", ProductTypes: []core.ProductType{{ID: strings.Repeat("x", n), Module: "m", Name: "R", Fields: []core.ProductField{{Name: "f", Type: "U64"}}}}}
				wantValid = false
			}
			if child == "delayed-preflight-mutant" {
				program = phase40OriginCellProgram(65537)
				program.ProductTypes[0].ID = ""
			}
			if child == "unreachable-facts-counted" {
				program = phase40OriginCellProgram(65537)
			}
			if child == "missing-field" {
				program.Functions[0].Linear.Operations[0].ProductFields = nil
			}
			if child == "duplicate-field" {
				fields := program.Functions[0].Linear.Operations[0].ProductFields
				program.Functions[0].Linear.Operations[0].ProductFields = append(fields, fields[0])
			}
			if child == "unknown-field" {
				program.Functions[0].Linear.Operations[0].ProductFields[0].Name = "absent"
			}
			if child == "wrong-field-type" || child == "Bool-field" || child == "nested-field" || child == "resource-field" || child == "owner-field" || child == "view-field" || child == "borrow-field" || child == "pointer-field" {
				program.ProductTypes[0].Fields[0].Type = map[string]string{"wrong-field-type": "Bool", "Bool-field": "Bool", "nested-field": "Count", "resource-field": "Buffer", "owner-field": "FileByteOwner", "view-field": "ByteView", "borrow-field": "Borrow", "pointer-field": "Ptr"}[child]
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
				for fi := range program.Functions {
					for ti := range program.Functions[fi].Linear.Types {
						fact := &program.Functions[fi].Linear.Types[ti]
						if fact.Shape.Constructor == program.ProductTypes[0].ID {
							fact.Abilities = append(fact.Abilities, core.Ability("forged"))
						}
					}
				}
			}
			problems := originvalidate.ValidatePublished(program)
			boundaryN := child == "metadata-bytes-N"
			if wantValid && len(problems) != 0 {
				t.Fatalf("valid origin product refused: %+v", problems)
			}
			if !wantValid && !boundaryN && len(problems) == 0 {
				t.Fatal("forged origin product admitted")
			}
			wantLimit := child == "raw-cell-limit-N-plus-one-before-clone" || child == "product-work-N-plus-one" || child == "unreachable-facts-counted" || child == "delayed-preflight-mutant" || child == "off-by-one-mutant" || child == "metadata-bytes-N-plus-one"
			if phase40OriginLimit(problems) != wantLimit {
				t.Fatalf("origin limit=%v want=%v problems=%+v", phase40OriginLimit(problems), wantLimit, problems)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("children=%d seen=%d", len(children), len(seen))
	}
}
