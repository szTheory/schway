package pathoracle_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func phase40PathProgram(t *testing.T, body, result string) core.Program {
	t.Helper()
	source := "module phase40.path\nexport {}\nrecord Count { value: U64 }\nrecord Pair { left: U64\nright: U64 }\nfn main(input: U64) -> " + result + " {\n" + body + "\n}\n"
	parsed := syntax.Parse([]byte(source))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("parse: %v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("check: %v", checked.Diagnostics)
	}
	return checked.Program
}

func phase40PathImportedProgram(t *testing.T) core.Program {
	t.Helper()
	program := phase40PathProgram(t, "let count = Count { value: input }\ncount", "Count")
	oldID := program.ProductTypes[0].ID
	const importedID = "s1:lib.counts:record:Count"
	program.ProductTypes[0].ID, program.ProductTypes[0].Module, program.ProductTypes[0].Exported = importedID, "lib.counts", true
	for functionIndex := range program.Functions {
		function := &program.Functions[functionIndex]
		for typeIndex := range function.Linear.Types {
			if function.Linear.Types[typeIndex].Shape.Constructor == oldID {
				function.Linear.Types[typeIndex].Shape.Constructor = importedID
			}
		}
		for operationIndex := range function.Linear.Operations {
			if function.Linear.Operations[operationIndex].ProductID == oldID {
				function.Linear.Operations[operationIndex].ProductID = importedID
			}
		}
	}
	program.TypeImports = []core.ModuleTypeImport{{From: "", Module: "lib.counts", Name: "Count", TypeID: importedID}}
	return program
}

func phase40PathCells(cells int) core.Program {
	p := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m"}
	for index, remaining := 0, cells; remaining > 0; index++ {
		width := remaining - 1
		if width > 64 {
			width = 64
		}
		product := core.ProductType{ID: fmt.Sprintf("s1:m:record:R%d", index), Module: "m", Name: fmt.Sprintf("R%d", index)}
		for i := 0; i < width; i++ {
			product.Fields = append(product.Fields, core.ProductField{Name: fmt.Sprintf("f%d", i), Type: "U64"})
		}
		p.ProductTypes = append(p.ProductTypes, product)
		remaining -= width + 1
	}
	return p
}

func phase40PathLimit(err error) bool {
	return err != nil && strings.Contains(err.Error(), "product_limit")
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

func TestPhase40ProductPathFactsAndBounds(t *testing.T) {
	children := []string{"valid-complete-product", "arbitrary-source-order", "let-var-snapshot", "repeated-projection-copyable", "forged-type-id", "forged-field-map", "authority-field", "raw-cell-limit-N", "raw-cell-limit-N-plus-one", "metadata-bytes-N", "metadata-bytes-N-plus-one", "product-work-N", "product-work-N-plus-one", "guard-mutant-reached", "imported-wrong-module", "imported-forged-visibility"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			if child == "product-work-N" || child == "product-work-N-plus-one" {
				phase40AssertProductWorkBoundary(t, child == "product-work-N-plus-one")
			}
			program := phase40PathProgram(t, "let count = Count { value: input }\ncount", "Count")
			wantValid := child == "valid-complete-product" || child == "let-var-snapshot" || child == "raw-cell-limit-N" || child == "metadata-bytes-N" || child == "product-work-N"
			if child == "metadata-bytes-N" {
				wantValid = false
			}
			if child == "let-var-snapshot" {
				program = phase40PathProgram(t, "var original = input\nlet count = Count { value: original }\noriginal = 0\nlet answer = count.value\nanswer", "U64")
			}
			if child == "arbitrary-source-order" {
				program = phase40PathProgram(t, "let left_value = input\nlet right_value = input\nlet pair = Pair { right: right_value\nleft: left_value }\nlet answer = pair.left\nanswer", "U64")
				wantValid = true
			}
			if child == "repeated-projection-copyable" {
				program = phase40PathProgram(t, "let count = Count { value: input }\nlet first = count.value\nlet second = count.value\nsecond", "U64")
				wantValid = true
			}
			wantLimit := child == "raw-cell-limit-N-plus-one" || child == "metadata-bytes-N-plus-one" || child == "product-work-N-plus-one"
			if child == "raw-cell-limit-N" || child == "product-work-N" {
				program = phase40PathCells(65536)
			}
			if child == "raw-cell-limit-N-plus-one" || child == "product-work-N-plus-one" {
				program = phase40PathCells(65537)
			}
			if child == "metadata-bytes-N" || child == "metadata-bytes-N-plus-one" {
				n := (4 << 20) - len("m") - len("R") - len("f") - len("U64")
				if child == "metadata-bytes-N-plus-one" {
					n++
				}
				program = core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", ProductTypes: []core.ProductType{{ID: strings.Repeat("x", n), Module: "m", Name: "R", Fields: []core.ProductField{{Name: "f", Type: "U64"}}}}}
			}
			if child == "forged-type-id" {
				program.ProductTypes[0].ID += ":forged"
			}
			if child == "forged-field-map" {
				program.ProductTypes[0].Fields[0].Name = "other"
			}
			if child == "authority-field" {
				program.ProductTypes[0].Fields[0].Type = "FileByteOwner"
			}
			if child == "guard-mutant-reached" {
				program.ProductTypes[0].Fields[0].Type = "ByteView"
			}
			if child == "imported-wrong-module" || child == "imported-forged-visibility" {
				program = phase40PathImportedProgram(t)
				wantValid = false
				if child == "imported-wrong-module" {
					program.TypeImports[0].Module = "lib.other"
					program.TypeImports[0].TypeID = "s1:lib.other:record:Count"
				} else {
					program.ProductTypes[0].Exported = false
				}
			}
			err := pathoracle.ValidateLocalOwnerPaths(program)
			boundaryN := child == "metadata-bytes-N"
			if wantValid && err != nil {
				t.Fatalf("valid local product refused: %v", err)
			}
			if !wantValid && !boundaryN && err == nil {
				t.Fatal("forged or over-limit local product admitted")
			}
			if phase40PathLimit(err) != wantLimit {
				t.Fatalf("product limit=%v want=%v err=%v", phase40PathLimit(err), wantLimit, err)
			}
			if child == "guard-mutant-reached" && !strings.Contains(err.Error(), "product") {
				t.Fatalf("guard mutation did not reach product check: %v", err)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("children=%d seen=%d", len(children), len(seen))
	}
}

func TestPhase40ProductFileOwnerPaths(t *testing.T) {
	children := []string{
		"valid-route", "early-release", "double-release", "missing-release", "projection-after-release", "forged-product-identity",
		"forged-field-mapping", "wrong-view-owner", "authority-escape", "unsupported-interleaving", "pure-product-not-file-authority",
		"Unit-entry-refused", "product-parameter-refused", "route-guard-fault-reached",
	}
	fixture := phase40productfixture.NewPhase40ProductOwnerFixture(t)
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate independent path-owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "valid-route":
				if err := pathoracle.ValidateFileBytesOwnerPaths(fixture.Program); err != nil {
					t.Fatalf("path peer refused product-owner route: %v", err)
				}
			case "pure-product-not-file-authority":
				program := phase40productfixture.NewPhase40PureProductProgram(t)
				if err := pathoracle.ValidateLocalOwnerPaths(program); err != nil {
					t.Fatalf("pure product acquired an owner-path refusal: %v", err)
				}
				for _, function := range program.Functions {
					for _, operation := range function.Linear.Operations {
						if operation.Foreign != nil && operation.Foreign.ParameterType == "FileBytes" {
							t.Fatal("pure product route unexpectedly contains file-owner authority")
						}
					}
				}
			case "route-guard-fault-reached":
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "wrong-view-owner")
				normal := pathoracle.ValidateFileBytesOwnerPaths(program)
				if normal == nil || strings.SplitN(normal.Error(), ":", 2)[0] != "pathoracle.file_bytes_owner_borrow" {
					t.Fatalf("unarmed path peer code for wrong view owner = %v", normal)
				}
				restore := pathoracle.SetDisableFileBytesProductRoutePeerForTest(true)
				defer restore()
				armed := pathoracle.ValidateFileBytesOwnerPaths(program)
				if armed != nil {
					t.Fatalf("armed direct path route-fault control did not change the result: %v", armed)
				}
			default:
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, child)
				err := pathoracle.ValidateFileBytesOwnerPaths(program)
				wantCode := map[string]string{
					"early-release": "pathoracle.release_while_view_live", "double-release": "pathoracle.file_bytes_owner_product_route",
					"missing-release": "pathoracle.file_bytes_owner_product_route", "projection-after-release": "pathoracle.file_bytes_owner_borrow",
					"forged-product-identity": "pathoracle.file_bytes_owner_product_projection", "forged-field-mapping": "pathoracle.file_bytes_owner_product_projection",
					"wrong-view-owner": "pathoracle.file_bytes_owner_borrow", "authority-escape": "pathoracle.release_while_view_live",
					"unsupported-interleaving": "pathoracle.file_bytes_owner_borrow", "Unit-entry-refused": "pathoracle.file_bytes_owner_product_route",
					"product-parameter-refused": "pathoracle.file_bytes_owner_product_route",
				}[child]
				gotCode := ""
				if err != nil {
					gotCode = strings.SplitN(err.Error(), ":", 2)[0]
				}
				if gotCode != wantCode {
					t.Fatalf("path peer code=%s for %s, want %s (err=%v)", gotCode, child, wantCode, err)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("independent path-owner subjects=%d seen=%d", len(children), len(seen))
	}
}
