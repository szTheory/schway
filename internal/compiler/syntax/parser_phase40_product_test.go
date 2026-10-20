package syntax

import (
	"fmt"
	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"strings"
	"testing"
)

func phase40RecordSource(fields int) string {
	var source strings.Builder
	source.WriteString("module phase40.syntax\nexport {}\nrecord Count {\n")
	for index := 0; index < fields; index++ {
		fmt.Fprintf(&source, " field_%d: U64\n", index)
	}
	source.WriteString("}\n")
	return source.String()
}

func phase40Parse(source []byte) ParseResult {
	text := string(source)
	if newline := strings.IndexByte(text, '\n'); newline >= 0 && !strings.Contains(text, "\nexport") {
		text = text[:newline+1] + "export {}\n" + text[newline+1:]
	}
	return Parse([]byte(text))
}

func TestPhase40ProductSyntaxAndBounds(t *testing.T) {
	children := []string{"record-declaration", "whitespace-fields-no-commas", "written-order-and-comment-attachment", "formatting-idempotence", "recovery-gate-prevents-checking", "empty-record-refused", "one-field-record", "per-record-field-limit-N", "per-record-field-limit-N-plus-one", "source-cell-limit-N", "source-cell-limit-N-plus-one", "type-node-limit-N", "type-node-limit-N-plus-one", "diagnostic-truncation-20", "diagnostic-truncation-21"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			switch child {
			case "record-declaration":
				parsed := phase40Parse([]byte("module phase40.syntax\nrecord Count { value: U64 }\n"))
				if len(parsed.Diagnostics) != 0 || len(parsed.Program.Records) != 1 || parsed.Program.Records[0].Name != "Count" {
					t.Fatalf("record parse = %#v diagnostics=%v", parsed.Program.Records, parsed.Diagnostics)
				}
			case "whitespace-fields-no-commas":
				parsed := phase40Parse([]byte("module phase40.syntax\nrecord Pair { left: U64\nright: U64 }\n"))
				if len(parsed.Diagnostics) != 0 || len(parsed.Program.Records) != 1 || len(parsed.Program.Records[0].Fields) != 2 {
					t.Fatalf("whitespace field parse = %#v diagnostics=%v", parsed.Program.Records, parsed.Diagnostics)
				}
			case "written-order-and-comment-attachment":
				source := []byte("module phase40.syntax\nrecord Pair {\n right: U64 // right comment\n left: U64\n}\n")
				parsed := phase40Parse(source)
				if len(parsed.Diagnostics) != 0 || len(parsed.Program.Records) != 1 || len(parsed.Program.Records[0].Fields) != 2 || parsed.Program.Records[0].Fields[0].Name != "right" || !strings.Contains(string(Format(parsed.Tree)), "// right comment") {
					t.Fatalf("field order/comment lost: records=%#v diagnostics=%v formatted=%s", parsed.Program.Records, parsed.Diagnostics, Format(parsed.Tree))
				}
			case "formatting-idempotence":
				first := Format(phase40Parse([]byte("module phase40.syntax\nrecord Pair { right: U64\nleft: U64 }\n")).Tree)
				second := Format(phase40Parse(first).Tree)
				if string(first) != string(second) {
					t.Fatalf("format is not idempotent:\n%s\n%s", first, second)
				}
			case "recovery-gate-prevents-checking":
				parsed := phase40Parse([]byte("module phase40.syntax\nrecord Broken { value U64 }\nfn main(input: U64) -> U64 { input }\n"))
				if len(parsed.Diagnostics) == 0 {
					t.Fatal("malformed product declaration passed the parser gate")
				}
			case "empty-record-refused":
				parsed := phase40Parse([]byte("module phase40.syntax\nrecord Empty {}\n"))
				if !hasCode(parsed.Diagnostics, "check.product_empty") {
					t.Fatalf("empty record diagnostics = %v", parsed.Diagnostics)
				}
			case "one-field-record":
				parsed := phase40Parse([]byte(phase40RecordSource(1)))
				if len(parsed.Diagnostics) != 0 || len(parsed.Program.Records) != 1 || len(parsed.Program.Records[0].Fields) != 1 {
					t.Fatalf("one-field record rejected: %v", parsed.Diagnostics)
				}
			case "per-record-field-limit-N":
				parsed := phase40Parse([]byte(phase40RecordSource(64)))
				if len(parsed.Diagnostics) != 0 || len(parsed.Program.Records) != 1 || len(parsed.Program.Records[0].Fields) != 64 {
					t.Fatalf("64-field record rejected: %v", parsed.Diagnostics)
				}
			case "per-record-field-limit-N-plus-one":
				parsed := phase40Parse([]byte(phase40RecordSource(65)))
				if !hasCode(parsed.Diagnostics, "syntax.product_field_limit") {
					t.Fatalf("65-field record was not refused by parser: %v", parsed.Diagnostics)
				}
			case "source-cell-limit-N", "source-cell-limit-N-plus-one":
				projections := 69 // 65 declaration cells + 250*65 constructor cells.
				wantRefusal := child == "source-cell-limit-N-plus-one"
				if wantRefusal {
					projections++
				}
				source := phase40WideSource(projections)
				parsed := phase40Parse([]byte(source))
				refused := hasCode(parsed.Diagnostics, "syntax.product_source_limit")
				if refused != wantRefusal {
					cells := 65 + 250*65 + projections
					t.Fatalf("product source cells=%d refused=%v diagnostics=%v", cells, refused, parsed.Diagnostics)
				}
			case "type-node-limit-N", "type-node-limit-N-plus-one":
				fields := 4094
				wantRefusal := false
				if child == "type-node-limit-N-plus-one" {
					fields++
					wantRefusal = true
				}
				var source strings.Builder
				source.WriteString("module phase40.syntax\nexport {}\n")
				remaining := fields
				for record := 0; remaining > 0; record++ {
					width := remaining
					if width > 64 {
						width = 64
					}
					fmt.Fprintf(&source, "record R%d {\n", record)
					for field := 0; field < width; field++ {
						fmt.Fprintf(&source, " f%d_%d: U64\n", record, field)
					}
					source.WriteString("}\n")
					remaining -= width
				}
				source.WriteString("fn main(input: U64) -> U64 { input }\n")
				parsed := phase40Parse([]byte(source.String()))
				refused := hasCode(parsed.Diagnostics, "syntax.type_limit")
				if refused != wantRefusal {
					t.Fatalf("type nodes=%d refused=%v diagnostics=%v", fields+2, refused, parsed.Diagnostics)
				}
			case "diagnostic-truncation-20", "diagnostic-truncation-21":
				count := 20
				wantTruncated := false
				if child == "diagnostic-truncation-21" {
					count++
					wantTruncated = true
				}
				var source strings.Builder
				source.WriteString("module phase40.syntax\nexport {}\n")
				for index := 0; index < count; index++ {
					fmt.Fprintf(&source, "record Empty%d {}\n", index)
				}
				parsed := phase40Parse([]byte(source.String()))
				truncated := hasCode(parsed.Diagnostics, "syntax.too_many_errors")
				if truncated != wantTruncated {
					t.Fatalf("diagnostics=%d truncated=%v", count, truncated)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("children=%d seen=%d", len(children), len(seen))
	}
}

func phase40WideSource(projections int) string {
	var source strings.Builder
	source.WriteString("module phase40.syntax\nexport {}\nrecord Wide {\n")
	for field := 0; field < 64; field++ {
		fmt.Fprintf(&source, " f%d: U64\n", field)
	}
	source.WriteString("}\nfn main(input: U64) -> U64 {\n")
	for index := 0; index < 250; index++ {
		fmt.Fprintf(&source, " let product_%d = Wide {\n", index)
		for field := 0; field < 64; field++ {
			fmt.Fprintf(&source, " f%d: input\n", field)
		}
		source.WriteString(" }\n")
	}
	for index := 0; index < projections; index++ {
		fmt.Fprintf(&source, " let answer_%d = product_0.f0\n", index)
	}
	fmt.Fprintf(&source, " answer_%d\n}\n", projections-1)
	return source.String()
}

func hasCode(problems []diagnostic.Diagnostic, code string) bool {
	for _, problem := range problems {
		if problem.Code == code {
			return true
		}
	}
	return false
}
