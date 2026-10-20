package check

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"github.com/szTheory/schway/internal/compiler/protocol"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func phase40CheckSource(source string) Result {
	parsed := phase40Parse([]byte(source))
	if len(parsed.Diagnostics) != 0 {
		return Result{Diagnostics: parsed.Diagnostics}
	}
	return Program(parsed.Program)
}

func phase40Parse(source []byte) syntax.ParseResult {
	text := string(source)
	if newline := strings.IndexByte(text, '\n'); newline >= 0 && !strings.Contains(text, "\nexport") {
		text = text[:newline+1] + "export {}\n" + text[newline+1:]
	}
	return syntax.Parse([]byte(text))
}

func phase40OneRecord(body string, result string) string {
	return "module phase40.check\nrecord Count { value: U64 }\nfn main(input: U64) -> " + result + " {\n" + body + "\n}\n"
}

func TestPhase40ProductConstructionProjectionAndDiagnostics(t *testing.T) {
	children := []string{"all-fields-declaration-order", "all-fields-any-order", "let-var-snapshot", "repeated-projection-copyable", "bound-local-return", "unary-product-call-return", "missing-fields-declaration-order-and-name-anchor", "duplicate-field", "duplicate-declared-field", "unknown-field", "wrong-field-type", "unknown-projection-local", "unknown-projection-field", "non-u64-Bool", "nested-product", "resource-field", "owner-field", "ByteView-field", "borrow-field", "pointer-field", "expression-valued-field", "positional-field", "shorthand-field", "default-field", "spread-field", "product-parameter", "copy-expression", "chained-expression", "equality", "mutation", "partial-initialization", "product-loop-carry", "U64-zero", "U64-max", "U64-max-plus-one", "independent-causes-source-order", "CRLF-and-unicode-spans", "semantic-id-location-invariant", "no-semantic-repairs", "stable-diagnostic-codes-and-spans", "diagnostic-identity-location-invariant"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			var source string
			wantPass := false
			switch child {
			case "all-fields-declaration-order", "all-fields-any-order":
				fields := "left: U64\nright: U64"
				values := "left: input\nright: input"
				if child == "all-fields-any-order" {
					values = "right: input\nleft: input"
				}
				source = "module phase40.check\nrecord Pair {\n" + fields + "\n}\nfn main(input: U64) -> Pair { let pair = Pair {\n" + values + "\n} pair }\n"
				wantPass = true
			case "repeated-projection-copyable":
				source = phase40OneRecord("let count = Count { value: input }\nlet first = count.value\nlet second = count.value\nsecond", "U64")
				wantPass = true
			case "bound-local-return", "unary-product-call-return":
				source = "module phase40.check\nrecord Count { value: U64 }\nfn make(input: U64) -> Count { let count = Count { value: input } count }\nfn main(input: U64) -> U64 { let count = make(input) let answer = count.value answer }\n"
				wantPass = true
			case "missing-fields-declaration-order-and-name-anchor":
				source = "module phase40.check\nrecord Pair { first: U64\nsecond: U64 }\nfn main(input: U64) -> Pair { let pair = Pair { first: input } pair }\n"
			case "duplicate-field":
				source = phase40OneRecord("let count = Count { value: input\nvalue: input } count", "Count")
			case "duplicate-declared-field":
				source = "module phase40.check\nrecord Count { value: U64\nvalue: U64 }\nfn main(input: U64) -> U64 { input }\n"
			case "unknown-field":
				source = phase40OneRecord("let count = Count { other: input } count", "Count")
			case "wrong-field-type":
				source = "module phase40.check\nrecord Count { value: Bool }\nfn main(input: U64) -> U64 { input }\n"
			case "unknown-projection-local":
				source = phase40OneRecord("let answer = absent.value\nanswer", "U64")
			case "unknown-projection-field":
				source = phase40OneRecord("let count = Count { value: input }\nlet answer = count.other\nanswer", "U64")
			case "non-u64-Bool":
				source = "module phase40.check\nrecord Flag { value: Bool }\nfn main(input: U64) -> U64 { input }\n"
			case "nested-product":
				source = "module phase40.check\nrecord Inner { value: U64 }\nrecord Outer { inner: Inner }\nfn main(input: U64) -> U64 { input }\n"
			case "resource-field", "owner-field", "ByteView-field", "borrow-field", "pointer-field":
				typ := "Buffer"
				if child == "ByteView-field" {
					typ = "ByteView"
				}
				if child == "owner-field" {
					typ = "FileByteOwner"
				}
				if child == "pointer-field" {
					typ = "Ptr"
				}
				if child == "borrow-field" {
					typ = "Borrow"
				}
				source = "module phase40.check\nrecord Count { value: " + typ + " }\nfn main(input: U64) -> U64 { input }\n"
			case "expression-valued-field":
				source = phase40OneRecord("let count = Count { value: input + input } count", "Count")
			case "positional-field", "shorthand-field", "default-field", "spread-field":
				value := "input"
				if child == "positional-field" {
					value = "input"
				}
				if child == "default-field" {
					value = "value = input"
				}
				if child == "spread-field" {
					value = "..input"
				}
				if child == "shorthand-field" {
					value = "value"
				}
				source = phase40OneRecord("let count = Count { "+value+" } count", "Count")
			case "product-parameter":
				source = "module phase40.check\nrecord Count { value: U64 }\nfn use(count: Count) -> Count { count }\nfn main(input: U64) -> U64 { input }\n"
			case "copy-expression":
				source = phase40OneRecord("let count = Count { value: input }\nlet other = copy count\nother", "Count")
			case "chained-expression":
				source = phase40OneRecord("let count = Count { value: input }\nlet answer = count.value.value\nanswer", "U64")
			case "equality":
				source = phase40OneRecord("let a = Count { value: input }\nlet b = Count { value: input }\nlet equal = a == b\nequal", "Bool")
			case "mutation":
				source = phase40OneRecord("let count = Count { value: input }\ncount = input\nlet answer = count.value\nanswer", "U64")
			case "let-var-snapshot":
				source = phase40OneRecord("var value = input\nlet count = Count { value: value }\nvalue = input\nlet answer = count.value\nanswer", "U64")
				wantPass = true
			case "partial-initialization":
				source = "module phase40.check\nrecord Pair { left: U64\nright: U64 }\nfn main(input: U64) -> Pair { let pair = Pair { left: input } pair }\n"
			case "product-loop-carry":
				source = "module phase40.check\nrecord Count { value: U64 }\nfn main(input: U64) -> U64 { while true { let count = Count { value: input } } input }\n"
			case "U64-zero", "U64-max", "U64-max-plus-one":
				literal := "0"
				if child == "U64-max" {
					literal = "18446744073709551615"
				}
				if child == "U64-max-plus-one" {
					literal = "18446744073709551616"
				}
				source = phase40OneRecord("let value = "+literal+"\nlet count = Count { value: value } count", "Count")
				wantPass = child != "U64-max-plus-one"
			case "independent-causes-source-order":
				source = phase40OneRecord("let count = Count { value: first_unknown\nvalue: second_unknown } count", "Count")
			case "CRLF-and-unicode-spans":
				source = strings.ReplaceAll(phase40OneRecord("let count = Count { value: missing }\ncount", "Count"), "\n", "\r\n") + "// λ\r\n"
			case "semantic-id-location-invariant":
				left := phase40CheckSource(phase40OneRecord("let count = Count { value: input } count", "Count"))
				right := phase40CheckSource("module phase40.check\n// moved comment\nrecord Count { value: U64 }\nfn main(input: U64) -> Count { let count = Count { value: input } count }\n")
				if len(left.Diagnostics) != 0 || len(right.Diagnostics) != 0 || len(left.Program.ProductTypes) != 1 || len(right.Program.ProductTypes) != 1 || left.Program.ProductTypes[0].ID != right.Program.ProductTypes[0].ID {
					t.Fatalf("nominal product identity depends on location: %v %v", left.Diagnostics, right.Diagnostics)
				}
				return
			case "no-semantic-repairs":
				source = phase40OneRecord("let count = Count { other: input } count", "Count")
			case "stable-diagnostic-codes-and-spans":
				source = "module phase40.check\nexport {}\nrecord Pair { first: U64\nsecond: U64 }\nfn main(input: U64) -> Pair { let pair = Pair { first: input } pair }\n"
			case "diagnostic-identity-location-invariant":
				left := phase40CheckSource("module phase40.check\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> Count { let count = Count { other: input } count }\n")
				right := phase40CheckSource("module phase40.check\nexport {}\nrecord Count { value: U64 }\nfn main(iλut: U64) -> Count { let count = Count { other: iλut } count }\n")
				findUnknown := func(result Result) *diagnostic.Diagnostic {
					for index := range result.Diagnostics {
						if result.Diagnostics[index].Code == "check.product_unknown_field" {
							return &result.Diagnostics[index]
						}
					}
					return nil
				}
				leftUnknown, rightUnknown := findUnknown(left), findUnknown(right)
				if leftUnknown == nil || rightUnknown == nil {
					t.Fatalf("unknown-field diagnostic identity fixtures = left:%+v right:%+v", left.Diagnostics, right.Diagnostics)
				}
				locate := func(problem diagnostic.Diagnostic, source string) diagnostic.Diagnostic {
					result := protocol.New("check", "error")
					result.Diagnostics = []diagnostic.Diagnostic{problem}
					result = protocol.WithPresentation(result, protocol.PresentationContext{Sources: map[string]protocol.CapturedSource{"": {Label: "memory.schway", Bytes: []byte(source)}}})
					encoded, err := protocol.JSON(result)
					if err != nil {
						t.Fatal(err)
					}
					var wire struct {
						Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
					}
					if err := json.Unmarshal(encoded, &wire); err != nil || len(wire.Diagnostics) != 1 {
						t.Fatalf("decode located product diagnostic: diagnostics=%+v err=%v", wire.Diagnostics, err)
					}
					return wire.Diagnostics[0]
				}
				leftLocated, rightLocated := locate(*leftUnknown, "module phase40.check\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> Count { let count = Count { other: input } count }\n"), locate(*rightUnknown, "module phase40.check\nexport {}\nrecord Count { value: U64 }\nfn main(iλut: U64) -> Count { let count = Count { other: iλut } count }\n")
				if leftUnknown.ID != rightUnknown.ID || leftUnknown.Primary.Start != rightUnknown.Primary.Start || leftUnknown.Primary.End != rightUnknown.Primary.End || leftLocated.Primary.Col == rightLocated.Primary.Col {
					t.Fatalf("diagnostic identity includes rendered coordinates or lost byte offsets: left=%+v right=%+v located=%+v/%+v", leftUnknown, rightUnknown, leftLocated.Primary, rightLocated.Primary)
				}
				return
			}
			result := phase40CheckSource(source)
			if (len(result.Diagnostics) == 0) != wantPass {
				t.Fatalf("source pass=%v want=%v diagnostics=%v", len(result.Diagnostics) == 0, wantPass, result.Diagnostics)
			}
			expectedCodes := map[string]string{
				"missing-fields-declaration-order-and-name-anchor": "check.product_missing_fields",
				"duplicate-field": "check.product_duplicate_field", "duplicate-declared-field": "check.product_duplicate_field",
				"unknown-field": "check.product_unknown_field", "unknown-projection-local": "check.product_projection", "unknown-projection-field": "check.product_projection",
				"wrong-field-type": "check.product_field_type_unsupported", "non-u64-Bool": "check.product_field_type_unsupported", "nested-product": "check.product_field_type_unsupported",
				"resource-field": "check.product_field_type_unsupported", "owner-field": "check.product_field_type_unsupported", "ByteView-field": "check.product_field_type_unsupported",
				"borrow-field": "check.product_field_type_unsupported", "pointer-field": "check.product_field_type_unsupported",
				"expression-valued-field": "surface.unsupported_product_form", "positional-field": "surface.unsupported_product_form", "shorthand-field": "surface.unsupported_product_form",
				"default-field": "surface.unsupported_product_form", "spread-field": "surface.unsupported_product_form", "product-parameter": "surface.unsupported_product_form",
				"copy-expression": "surface.unsupported_product_form", "chained-expression": "surface.unsupported_product_form", "equality": "surface.unsupported_product_form",
				"mutation": "surface.unsupported_product_form", "partial-initialization": "check.product_missing_fields", "product-loop-carry": "surface.unsupported_product_form",
			}
			if expected := expectedCodes[child]; expected != "" {
				found := false
				for _, problem := range result.Diagnostics {
					if problem.Code == expected {
						found = true
						if len(problem.Repairs) != 0 {
							t.Fatalf("%s diagnostic gained repair authority: %+v", child, problem.Repairs)
						}
					}
				}
				if !found {
					t.Fatalf("%s diagnostic codes = %v, want %s", child, diagnosticCodes(result.Diagnostics), expected)
				}
			}
			if child == "missing-fields-declaration-order-and-name-anchor" {
				if len(result.Diagnostics) == 0 || result.Diagnostics[0].Code != "check.product_missing_fields" || result.Diagnostics[0].Primary.Start == result.Diagnostics[0].Primary.End || !strings.Contains(result.Diagnostics[0].Message, "second") || strings.Contains(result.Diagnostics[0].Message, "first") {
					t.Fatalf("missing field anchor = %v", result.Diagnostics)
				}
			}
			if child == "stable-diagnostic-codes-and-spans" {
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "check.product_missing_fields" || !strings.Contains(result.Diagnostics[0].Message, "second") {
					t.Fatalf("missing field diagnostic = %+v", result.Diagnostics)
				}
				start := strings.LastIndex(source, "Pair {")
				if result.Diagnostics[0].Primary.Start != start || result.Diagnostics[0].Primary.End != start+len("Pair") {
					t.Fatalf("missing field primary=%+v, want constructor type token [%d:%d]", result.Diagnostics[0].Primary, start, start+len("Pair"))
				}
			}
			if child == "independent-causes-source-order" && len(result.Diagnostics) < 2 {
				t.Fatalf("expected independently ordered constructor causes, got %v", result.Diagnostics)
			}
			if child == "CRLF-and-unicode-spans" && len(result.Diagnostics) == 0 {
				t.Fatal("missing field diagnostic absent")
			}
			if child == "no-semantic-repairs" {
				for _, problem := range result.Diagnostics {
					if len(problem.Repairs) != 0 {
						t.Fatalf("semantic diagnostic gained repair authority: %#v", problem.Repairs)
					}
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("children=%d seen=%d", len(children), len(seen))
	}
}

func diagnosticCodes(diagnostics []diagnostic.Diagnostic) []string {
	codes := make([]string, len(diagnostics))
	for index, problem := range diagnostics {
		codes[index] = problem.Code
	}
	return codes
}
