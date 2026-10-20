package check

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/ast"
	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func TestPhase40ProductDiagnostics(t *testing.T) {
	children := []string{"stable-codes", "missing-fields-aggregate-and-anchor", "imported-unit-byte-span-and-path-privacy"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate diagnostic subject %q", child)
			}
			seen[child] = true
			switch child {
			case "stable-codes":
				source := []byte("module phase40.diag\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> Count { let count = Count { other: input } count }\n")
				parsed := syntax.Parse(source)
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("fixture parse diagnostics: %+v", parsed.Diagnostics)
				}
				result := Program(parsed.Program)
				var unknown *diagnostic.Diagnostic
				for index := range result.Diagnostics {
					if result.Diagnostics[index].Code == "check.product_unknown_field" {
						unknown = &result.Diagnostics[index]
					}
				}
				if unknown == nil {
					t.Fatalf("unknown-field diagnostic = %+v, want stable check.product_unknown_field", result.Diagnostics)
				}
				start := strings.Index(string(source), "other")
				if unknown.Primary.Start != start || unknown.Primary.End != start+len("other") {
					t.Fatalf("unknown-field span = %+v, want actual label bytes [%d:%d]", unknown.Primary, start, start+len("other"))
				}
			case "missing-fields-aggregate-and-anchor":
				source := []byte("module phase40.diag\nexport {}\nrecord Pair { first: U64\nsecond: U64 }\nfn main(input: U64) -> Pair { let pair = Pair { first: input } pair }\n")
				parsed := syntax.Parse(source)
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("fixture parse diagnostics: %+v", parsed.Diagnostics)
				}
				result := Program(parsed.Program)
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "check.product_missing_fields" || !strings.Contains(result.Diagnostics[0].Message, "second") || strings.Contains(result.Diagnostics[0].Message, "first") {
					t.Fatalf("missing-field diagnostics = %+v, want one aggregate naming only second", result.Diagnostics)
				}
				start := strings.LastIndex(string(source), "Pair {")
				if result.Diagnostics[0].Primary.Start != start || result.Diagnostics[0].Primary.End != start+len("Pair") {
					t.Fatalf("missing-field anchor = %+v, want constructor name bytes [%d:%d]", result.Diagnostics[0].Primary, start, start+len("Pair"))
				}
			case "imported-unit-byte-span-and-path-privacy":
				source := "module private.lib\nexport {}\nrecord Count { value: Bool }\nfn helper(input: U64) -> U64 { input }\n"
				typeStart := strings.Index(source, "Bool")
				parsed := syntax.Parse([]byte(source))
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("library fixture parse diagnostics: %+v", parsed.Diagnostics)
				}
				program := ast.Program{Module: "app", Records: parsed.Program.Records, Funcs: parsed.Program.Funcs}
				program.Records[0].Module = "private.lib"
				result := Program(program)
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "check.product_field_type_unsupported" || result.Diagnostics[0].Unit != "private.lib" {
					t.Fatalf("imported product diagnostic = %+v, want unsupported-field type attributed to private.lib", result.Diagnostics)
				}
				if result.Diagnostics[0].Primary.Start != typeStart || result.Diagnostics[0].Primary.End != typeStart+len("Bool") {
					t.Fatalf("imported product span = %+v, want original unit byte offsets [%d:%d]", result.Diagnostics[0].Primary, typeStart, typeStart+len("Bool"))
				}
				encoded, err := json.Marshal(result.Diagnostics[0])
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(encoded), "/Users/") || strings.Contains(string(encoded), "private/lib") {
					t.Fatalf("diagnostic leaked a filesystem path: %s", encoded)
				}
				baseline := diagnostic.Error("check.product_field_type_unsupported", result.Diagnostics[0].Primary, result.Diagnostics[0].Message)
				if result.Diagnostics[0].ID == baseline.ID {
					t.Fatal("imported unit attribution was omitted from diagnostic identity")
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("diagnostic subjects=%d seen=%d", len(children), len(seen))
	}
}
