package session_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	compilercheck "github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/evidence"
	"github.com/szTheory/schway/internal/compiler/reduce"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/syntax"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase40ProductSchemaSource(field string) string {
	return "module phase40.schema_product\nexport {}\nrecord Count { " + field + ": U64 }\nfn main(input: U64) -> U64 { let count = Count { " + field + ": input } let answer = count." + field + " answer }\n"
}

func phase40LegacySchema0Source(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile(testsupport.ProjectPath("testdata", "phase1", "toggle.schway"))
	if err != nil {
		t.Fatalf("read legacy /0 source: %v", err)
	}
	return string(source)
}

func phase40LegacySchema1Source() string {
	return "module phase40.schema_one\nexport {}\nfn main(input: U64) -> U64 { var result = input if input < 1 { result = input } else { result = input } result }\n"
}

func phase40SchemaEvidenceFacts() evidence.Facts {
	return evidence.Facts{
		CompilerIdentity: "phase40-test-compiler/1",
		ClangIdentity:    "phase40-test-clang/1",
		Target:           "phase40-test-target",
		Flags:            []string{"-O0"},
		Policy:           "phase1-pure-c17-v1",
	}
}

func phase40CheckedSchemaSource(t *testing.T, source string) core.Program {
	t.Helper()
	checked := session.Check([]byte(source))
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("schema fixture refused: %+v", checked.Diagnostics)
	}
	return checked.Program
}

func phase40AssertLegacyProductKeysAbsent(t *testing.T, program core.Program) {
	t.Helper()
	encoded, err := json.Marshal(program)
	if err != nil {
		t.Fatalf("marshal legacy core: %v", err)
	}
	for _, key := range []string{`"product_types"`, `"product_id"`, `"product_fields"`, `"product_field"`} {
		if strings.Contains(string(encoded), key) {
			t.Fatalf("legacy core JSON grew optional product key %s: %s", key, encoded)
		}
	}
}

func phase40Evidence(t *testing.T, source string) evidence.Product {
	t.Helper()
	firstFormat := session.Format([]byte(source))
	secondFormat := session.Format(firstFormat.Canonical)
	formatted, reformatted := firstFormat.Canonical, secondFormat.Canonical
	if len(secondFormat.Diagnostics) != 0 {
		t.Logf("formatted product evidence source:\n%s", formatted)
	}
	if !bytes.Equal(formatted, reformatted) {
		t.Logf("product evidence formatter is not a fixed point:\n%s\n--- second pass ---\n%s", formatted, reformatted)
	}
	product, diagnostics, err := evidence.Build([]byte(source), phase40SchemaEvidenceFacts())
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("evidence build failed: product=%+v diagnostics=%+v err=%v; formatter diagnostics first=%+v second=%+v", product.Manifest, diagnostics, err, firstFormat.Diagnostics, secondFormat.Diagnostics)
	}
	return product
}

func TestPhase40ProductSchemaCompatibility(t *testing.T) {
	children := []string{
		"legacy-core-0-json", "legacy-core-1-json", "product-core-1", "product-core-1-with-legacy-match-and-unused-record", "product-core-0-refused", "unknown-schema-refused",
		"evidence-0-mapping", "evidence-1-mapping", "product-evidence-1-mapping", "reducer-legacy-schema-branch",
		"product-digest-visible", "legacy-optional-facts-absent",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate schema subject %q", child)
			}
			seen[child] = true
			switch child {
			case "legacy-core-0-json":
				program := phase40CheckedSchemaSource(t, phase40LegacySchema0Source(t))
				if program.Schema != core.Schema {
					t.Fatalf("legacy producer schema = %q, want %q", program.Schema, core.Schema)
				}
				phase40AssertLegacyProductKeysAbsent(t, program)
			case "legacy-core-1-json":
				program := phase40CheckedSchemaSource(t, phase40LegacySchema1Source())
				if program.Schema != core.Schema1 {
					t.Fatalf("legacy /1 producer schema = %q, want %q", program.Schema, core.Schema1)
				}
				phase40AssertLegacyProductKeysAbsent(t, program)
			case "product-core-1":
				program := phase40CheckedSchemaSource(t, phase40ProductSchemaSource("value"))
				if program.Schema != core.Schema1 || len(program.ProductTypes) != 1 {
					t.Fatalf("product core = schema %q types=%d, want /1 and one product", program.Schema, len(program.ProductTypes))
				}
				if validated := corevalidate.Validate(program); !validated.Valid {
					t.Fatalf("product /1 refused: %+v", validated.Problems)
				}
			case "product-core-1-with-legacy-match-and-unused-record":
				source := []byte("module phase40.schema_legacy\nexport {}\ndata Switch =\n  | Off\n  | On\nrecord Unused { value: U64 }\nfn toggle(state: Switch) -> Switch {\n  match state {\n    Off => On\n    On => Off\n  }\n}\n")
				parsed := syntax.Parse(source)
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("legacy match/product source parse: %+v", parsed.Diagnostics)
				}
				checked := compilercheck.Program(parsed.Program)
				if len(checked.Diagnostics) != 0 {
					t.Fatalf("legacy match/product source check: %+v", checked.Diagnostics)
				}
				if checked.Program.Schema != core.Schema1 || len(checked.Program.ProductTypes) != 1 || checked.Program.ProductTypes[0].Name != "Unused" {
					t.Fatalf("unused product with only a legacy match body = schema %q products=%+v, want /1 with the retained Unused declaration", checked.Program.Schema, checked.Program.ProductTypes)
				}
				for _, function := range checked.Program.Functions {
					if function.Linear != nil || function.Match == nil {
						t.Fatalf("fixture did not retain only the legacy match body: %+v", function)
					}
				}
				if validated := corevalidate.Validate(checked.Program); !validated.Valid {
					t.Fatalf("checker-produced product core failed independent validation: %+v", validated.Problems)
				}
			case "product-core-0-refused":
				program := phase40CheckedSchemaSource(t, phase40ProductSchemaSource("value"))
				program.Schema = core.Schema
				validated := corevalidate.Validate(program)
				if validated.Valid {
					t.Fatal("product table on /0 was admitted")
				}
				found := false
				for _, problem := range validated.Problems {
					found = found || problem.Code == "core.product_schema_required"
				}
				if !found {
					t.Fatalf("product /0 refusal did not identify the schema boundary: %+v", validated.Problems)
				}
			case "unknown-schema-refused":
				program := phase40CheckedSchemaSource(t, phase40LegacySchema0Source(t))
				program.Schema = "lang.core/9"
				validated := corevalidate.Validate(program)
				if validated.Valid {
					t.Fatal("unknown core schema was admitted")
				}
				found := false
				for _, problem := range validated.Problems {
					found = found || problem.Code == "core.schema"
				}
				if !found {
					t.Fatalf("unknown schema refusal was not explicit: %+v", validated.Problems)
				}
			case "evidence-0-mapping":
				product := phase40Evidence(t, phase40LegacySchema0Source(t))
				if product.Manifest.Schema != evidence.Schema0 || product.Manifest.CoreSchema != core.Schema {
					t.Fatalf("/0 evidence mapping = %+v", product.Manifest)
				}
			case "evidence-1-mapping":
				product := phase40Evidence(t, phase40LegacySchema1Source())
				if product.Manifest.Schema != evidence.Schema1 || product.Manifest.CoreSchema != core.Schema1 {
					t.Fatalf("legacy /1 evidence mapping = %+v", product.Manifest)
				}
			case "product-evidence-1-mapping":
				product := phase40Evidence(t, phase40ProductSchemaSource("value"))
				if product.Manifest.Schema != evidence.Schema1 || product.Manifest.CoreSchema != core.Schema1 {
					t.Fatalf("product evidence mapping = %+v", product.Manifest)
				}
			case "reducer-legacy-schema-branch":
				source, err := os.ReadFile(testsupport.ProjectPath("testdata", "phase4", "foreign_acquire_one.schway"))
				if err != nil {
					t.Fatalf("read reducer fixture: %v", err)
				}
				program := phase40CheckedSchemaSource(t, string(source))
				program.Schema = core.Schema
				var apply func(core.Program) (core.Program, bool)
				for _, move := range reduce.Moves() {
					if move.Name == "drop-offpath-foreign-stage" {
						apply = move.Apply
					}
				}
				if apply == nil {
					t.Fatal("legacy reducer move is absent")
				}
				reduced, changed := apply(program)
				if !changed || reduced.Schema != core.Schema {
					t.Fatalf("legacy schema reducer branch changed=%v schema=%q", changed, reduced.Schema)
				}
			case "product-digest-visible":
				left := phase40Evidence(t, phase40ProductSchemaSource("value"))
				right := phase40Evidence(t, phase40ProductSchemaSource("amount"))
				if left.Manifest.Schema != evidence.Schema1 || right.Manifest.Schema != evidence.Schema1 || left.Manifest.CoreDigest == right.Manifest.CoreDigest || left.Manifest.ID == right.Manifest.ID {
					t.Fatalf("product field edit was invisible to core/evidence identity: left=%+v right=%+v", left.Manifest, right.Manifest)
				}
			case "legacy-optional-facts-absent":
				phase40AssertLegacyProductKeysAbsent(t, phase40CheckedSchemaSource(t, phase40LegacySchema0Source(t)))
				phase40AssertLegacyProductKeysAbsent(t, phase40CheckedSchemaSource(t, phase40LegacySchema1Source()))
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("schema subjects=%d seen=%d", len(children), len(seen))
	}
}
