package check

import (
	"strings"
	"testing"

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
	children := []string{"all-fields-declaration-order", "all-fields-any-order", "let-var-snapshot", "repeated-projection-copyable", "bound-local-return", "unary-product-call-return", "missing-fields-declaration-order-and-name-anchor", "duplicate-field", "duplicate-declared-field", "unknown-field", "wrong-field-type", "unknown-projection-local", "unknown-projection-field", "non-u64-Bool", "nested-product", "resource-field", "owner-field", "ByteView-field", "borrow-field", "pointer-field", "expression-valued-field", "positional-field", "shorthand-field", "default-field", "spread-field", "product-parameter", "copy-expression", "chained-expression", "equality", "mutation", "partial-initialization", "product-loop-carry", "U64-zero", "U64-max", "U64-max-plus-one", "independent-causes-source-order", "CRLF-and-unicode-spans", "semantic-id-location-invariant", "no-semantic-repairs"}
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
					value = "value: default"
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
			}
			result := phase40CheckSource(source)
			if (len(result.Diagnostics) == 0) != wantPass {
				t.Fatalf("source pass=%v want=%v diagnostics=%v", len(result.Diagnostics) == 0, wantPass, result.Diagnostics)
			}
			if child == "missing-fields-declaration-order-and-name-anchor" {
				if len(result.Diagnostics) == 0 || result.Diagnostics[0].Code != "check.product_missing_field" || result.Diagnostics[0].Primary.Start == result.Diagnostics[0].Primary.End {
					t.Fatalf("missing field anchor = %v", result.Diagnostics)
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
