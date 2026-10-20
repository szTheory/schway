package cgen_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func phase40CProgram(t *testing.T, body string) core.Program {
	t.Helper()
	source := "module phase40.cgen\nexport {}\nrecord Count { value: U64 }\nrecord Pair { left: U64\nright: U64 }\nfn main(input: U64) -> U64 {\n" + body + "\n}\n"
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

func TestPhase40NativeEmitterSupportsSharedScannerProductTail(t *testing.T) {
	entryPath := filepath.Join("..", "..", "..", "examples", "longest_line", "longest_line.schway")
	checked, err := session.CheckFile(entryPath)
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check actual shared-scanner entry: err=%v diagnostics=%+v", err, checked.Diagnostics)
	}
	generated, err := cgen.EmitApplication(checked.Program)
	if err != nil {
		t.Fatalf("native C emitter refused actual shared-scanner product tail: %v", err)
	}
	if !strings.Contains(generated, "longest_line") || !strings.Contains(generated, "scan") {
		t.Fatalf("native emission omitted actual entry or shared scan symbols")
	}
	source, err := os.ReadFile(entryPath)
	if err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(filepath.Dir(entryPath), "file_bytes.bindings.json")
	artifact := filepath.Join(t.TempDir(), "longest-line")
	if _, err := native.BuildApplication(context.Background(), source, generated, artifact, manifest); err != nil {
		t.Fatalf("build actual shared-scanner application C: %v", err)
	}
}

func phase40CImportedProgram(t *testing.T) core.Program {
	t.Helper()
	program := phase40CProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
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

func phase40CCells(cells int) core.Program {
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

func phase40CLimit(err error) bool {
	return err != nil && strings.Contains(err.Error(), "cgen.product_limit")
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

func TestPhase40ProductC17FieldMapping(t *testing.T) {
	children := []string{"valid-complete-product", "arbitrary-source-order", "let-var-snapshot", "repeated-projection-copyable", "forged-type-id", "forged-field-map", "authority-field", "raw-cell-limit-N", "raw-cell-limit-N-plus-one", "metadata-bytes-N", "metadata-bytes-N-plus-one", "product-work-N", "product-work-N-plus-one", "guard-mutant-reached", "imported-wrong-module", "imported-forged-visibility"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			if child == "product-work-N" || child == "product-work-N-plus-one" {
				phase40AssertProductWorkBoundary(t, child == "product-work-N-plus-one")
			}
			program := phase40CProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
			wantOutput := child == "valid-complete-product" || child == "let-var-snapshot" || child == "repeated-projection-copyable"
			if child == "let-var-snapshot" {
				program = phase40CProgram(t, "var original = input\nlet count = Count { value: original }\noriginal = 0\nlet answer = count.value\nanswer")
			}
			if child == "arbitrary-source-order" {
				program = phase40CProgram(t, "let left_value = input\nlet right_value = input\nlet pair = Pair { right: right_value\nleft: left_value }\nlet answer = pair.left\nanswer")
				wantOutput = true
			}
			wantLimit := child == "raw-cell-limit-N-plus-one" || child == "metadata-bytes-N-plus-one" || child == "product-work-N-plus-one"
			if child == "raw-cell-limit-N" || child == "product-work-N" {
				program = phase40CCells(65536)
			}
			if child == "raw-cell-limit-N-plus-one" || child == "product-work-N-plus-one" {
				program = phase40CCells(65537)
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
				program = phase40CImportedProgram(t)
				wantOutput = false
				if child == "imported-wrong-module" {
					program.TypeImports[0].Module = "lib.other"
					program.TypeImports[0].TypeID = "s1:lib.other:record:Count"
				} else {
					program.ProductTypes[0].Exported = false
				}
			}
			output, err := cgen.Emit(program)
			if wantOutput && err != nil {
				t.Fatalf("emit local product: %v", err)
			}
			if !wantOutput && err == nil {
				t.Fatal("forged or over-limit product emitted")
			}
			if phase40CLimit(err) != wantLimit {
				t.Fatalf("cgen limit=%v want=%v err=%v", phase40CLimit(err), wantLimit, err)
			}
			if child == "arbitrary-source-order" {
				left, right := strings.Index(output, ".schway_value_field_left ="), strings.Index(output, ".schway_value_field_right =")
				if left < 0 || right < 0 || left > right {
					t.Fatalf("C field map does not follow declaration order: left=%d right=%d source=%q", left, right, output)
				}
			}
			if child == "guard-mutant-reached" && !strings.Contains(err.Error(), "product") {
				t.Fatalf("field authority mutation missed product guard: %v", err)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("children=%d seen=%d", len(children), len(seen))
	}
}

func TestPhase40ProductEmitterOwnerControls(t *testing.T) {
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
				t.Fatalf("duplicate emitter product-owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "valid-route":
				if err := cgen.Phase31FileBytesOwnerProgram(fixture.Program, phase40CFileEntry(t, fixture.Program)); err != nil {
					t.Fatalf("emitter peer refused product-owner route: %v", err)
				}
			case "pure-product-not-file-authority":
				program := phase40productfixture.NewPhase40PureProductProgram(t)
				if err := cgen.Phase31FileBytesOwnerProgram(program, phase40CFileEntry(t, program)); err != nil {
					t.Fatalf("pure product route acquired file-owner refusal: %v", err)
				}
			case "route-guard-fault-reached":
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "forged-product-identity")
				function := phase40CFileEntry(t, program)
				normal := cgen.ValidateFileBytesOwnerFunctionForTest(function)
				if normal == nil || !strings.Contains(normal.Error(), "call result is not followed by one named U64 product projection") {
					t.Fatalf("unarmed emitter did not reject forged identity at its product route guard: %v", normal)
				}
				restore := cgen.SetDisableFileBytesProductRouteEmitterForTest(true)
				defer restore()
				if armed := cgen.ValidateFileBytesOwnerFunctionForTest(function); armed != nil {
					t.Fatalf("armed direct emitter route-fault control did not change result: %v", armed)
				}
			default:
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, child)
				err := cgen.Phase31FileBytesOwnerProgram(program, phase40CFileEntry(t, program))
				wantSuffix := map[string]string{
					"early-release":             "release contract does not match the file bytes owner ABI",
					"double-release":            "trailing operation is not a call over the library result",
					"missing-release":           "release contract does not match the file bytes owner ABI",
					"projection-after-release":  "trailing operation is not a call over the library result",
					"forged-product-identity":   "call result is not followed by one named U64 product projection",
					"forged-field-mapping":      "call result is not an imported product with a declared U64 projection",
					"wrong-view-owner":          "operation sources, targets or order do not form the acquire-view-call-release-return path",
					"authority-escape":          "operation sources, targets or order do not form the acquire-view-call-release-return path",
					"unsupported-interleaving":  "entry operation count is outside the bounded owner route",
					"Unit-entry-refused":        "entry is not a bounded PathToken-to-U64 owner body",
					"product-parameter-refused": "entry is not a bounded PathToken-to-U64 owner body",
				}[child]
				if err == nil || !strings.HasSuffix(err.Error(), wantSuffix) {
					t.Fatalf("emitter peer refusal=%v for %s, want suffix %q", err, child, wantSuffix)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("emitter product-owner subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40CFileEntry(t *testing.T, program core.Program) core.Function {
	t.Helper()
	for _, function := range program.Functions {
		if function.Name == "main" && function.Module == "" {
			return function
		}
	}
	t.Fatal("product-owner fixture has no entry main")
	return core.Function{}
}

func TestPhase40ProductC17ByValueLowering(t *testing.T) {
	children := []string{"four-field-by-value-projections", "declared-order-and-var-snapshot", "legacy-product-emission"}
	seen := map[string]bool{}
	var generated string
	var program core.Program
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate C17 product-lowering subject %q", child)
			}
			seen[child] = true
			if child == "legacy-product-emission" {
				legacy := phase40CProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
				legacyC, err := cgen.Emit(legacy)
				if err != nil {
					t.Fatalf("legacy local product emission: %v", err)
				}
				if !strings.Contains(legacyC, "schway_value_field_value") || !strings.Contains(legacyC, "schway_value_field_value =") {
					t.Fatalf("legacy local product field mapping disappeared: %s", legacyC)
				}
				return
			}
			if generated == "" {
				parsed := syntax.Parse([]byte(phase40productfixture.Phase40FourFieldProductProgram))
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("parse four-field lowering fixture: %+v", parsed.Diagnostics)
				}
				checked := check.Program(parsed.Program)
				if len(checked.Diagnostics) != 0 {
					t.Fatalf("check four-field lowering fixture: %+v", checked.Diagnostics)
				}
				program = checked.Program
				var err error
				generated, err = cgen.EmitNative(program)
				if err != nil {
					t.Fatalf("emit strict C17 four-field product: %v", err)
				}
			}
			switch child {
			case "four-field-by-value-projections":
				for _, field := range []string{"first", "second", "third", "fourth"} {
					if !strings.Contains(generated, "schway_value_field_"+field) {
						t.Fatalf("generated C omitted U64 projection %s", field)
					}
				}
				if strings.Contains(generated, "malloc(") || strings.Contains(generated, "realloc(") {
					t.Fatalf("four-field value unexpectedly allocates: %s", generated)
				}
			case "declared-order-and-var-snapshot":
				var makeQuad *core.Function
				for index := range program.Functions {
					if program.Functions[index].Name == "make_quad" {
						makeQuad = &program.Functions[index]
					}
				}
				if makeQuad == nil || makeQuad.Linear == nil {
					t.Fatal("checked make_quad function is absent")
				}
				var construction *core.LinearOperation
				for index := range makeQuad.Linear.Operations {
					if makeQuad.Linear.Operations[index].Kind == core.OpConstructProduct {
						construction = &makeQuad.Linear.Operations[index]
						break
					}
				}
				if construction == nil || len(construction.ProductFields) != 4 {
					t.Fatalf("complete product construction facts = %+v", construction)
				}
				for index, name := range []string{"first", "second", "third", "fourth"} {
					if construction.ProductFields[index].Name != name {
						t.Fatalf("constructor source order escaped checker declaration map: %+v", construction.ProductFields)
					}
				}
				if !strings.Contains(generated, "schway_value_field_first =") {
					t.Fatal("C emitter did not materialize the snapshotted first field")
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("C17 product-lowering subjects=%d seen=%d", len(children), len(seen))
	}
}
