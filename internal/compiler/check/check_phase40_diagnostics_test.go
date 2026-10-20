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

func TestPhase40NamedProductFieldDiagnostics(t *testing.T) {
	t.Run("escaped-unicode-context", func(t *testing.T) {
		source := "module phase40.unicode_fields\nexport {}\nrecord Count { 一: U64 二: U64 三: U64 四: U64 五: U64 }\n" +
			"fn build(input: U64) -> Count { let count = Count { typo: input } count }\n"
		parsed := syntax.Parse([]byte(source))
		if len(parsed.Diagnostics) != 0 {
			t.Fatalf("Unicode record parse diagnostics: %+v", parsed.Diagnostics)
		}
		for _, problem := range Program(parsed.Program).Diagnostics {
			if problem.Code != "check.product_unknown_field" {
				continue
			}
			// The human presenter renders each of these names as eight ASCII
			// columns (\\u{4E00}, etc.), so only three fit with the prefix,
			// separators and omission marker in the 48-column context budget.
			if !strings.Contains(problem.Message, "fields: 一, 二, 三 ...") || strings.Contains(problem.Message, "四") {
				t.Fatalf("Unicode field context exceeds its escaped display budget: %q", problem.Message)
			}
			return
		}
		t.Fatal("missing unknown-field diagnostic for Unicode record")
	})
	const fields = `record Count {
  zeta: U64
  alpha: U64
  beta: U64
  gamma: U64
  delta: U64
  this_field_name_is_far_longer_than_forty_eight_columns: U64
}`
	checkSource := func(t *testing.T, source string) []diagnostic.Diagnostic {
		t.Helper()
		parsed := syntax.Parse([]byte(source))
		if len(parsed.Diagnostics) != 0 {
			t.Fatalf("fixture parse diagnostics: %+v", parsed.Diagnostics)
		}
		return Program(parsed.Program).Diagnostics
	}
	findCode := func(t *testing.T, problems []diagnostic.Diagnostic, code string) diagnostic.Diagnostic {
		t.Helper()
		for _, problem := range problems {
			if problem.Code == code {
				return problem
			}
		}
		t.Fatalf("diagnostic code %q missing from %+v", code, problems)
		return diagnostic.Diagnostic{}
	}
	assertNamed := func(t *testing.T, problem diagnostic.Diagnostic, source, record, field string) {
		t.Helper()
		start := strings.Index(source, field)
		if start < 0 || problem.Primary.Start != start || problem.Primary.End != start+len(field) {
			t.Fatalf("%s span = %+v, want offending field %q at [%d:%d]", problem.Code, problem.Primary, field, start, start+len(field))
		}
		for _, want := range []string{record, field, "select a declared field", "fields: zeta, alpha, beta, gamma ..."} {
			if !strings.Contains(problem.Message, want) {
				t.Errorf("%s message %q does not contain %q", problem.Code, problem.Message, want)
			}
		}
		contextStart := strings.Index(problem.Message, "fields: ")
		contextEnd := -1
		if contextStart >= 0 {
			contextEnd = strings.Index(problem.Message[contextStart:], ")")
		}
		if contextStart < 0 || contextEnd < 0 || len(problem.Message[contextStart:contextStart+contextEnd]) > 48 {
			t.Errorf("%s valid-field context is not bounded to 48 ASCII columns: %q", problem.Code, problem.Message)
		}
		if strings.Contains(problem.Message, "this_field_name_is_far_longer") || strings.Contains(problem.Message, "delta") {
			t.Errorf("%s suggestion context included an omitted name: %q", problem.Code, problem.Message)
		}
		if len(problem.Repairs) != 0 {
			t.Errorf("%s acquired repair authority: %+v", problem.Code, problem.Repairs)
		}
	}

	t.Run("unknown-projection", func(t *testing.T) {
		source := "module phase40.named_projection\nexport {}\nrecord Count { value: U64 }\n" +
			"fn read(input: U64) -> U64 { let count = Count { value: input } let result = count.typo result }\n"
		problems := checkSource(t, source)
		problem := findCode(t, problems, "check.product_projection")
		if len(problems) != 1 {
			t.Fatalf("projection diagnostics = %+v, want only the projection refusal", problems)
		}
		start := strings.Index(source, "typo")
		if problem.Primary.Start != start || problem.Primary.End != start+len("typo") ||
			!strings.Contains(problem.Message, `"Count"`) || !strings.Contains(problem.Message, `"typo"`) ||
			!strings.Contains(problem.Message, "select a declared field") || len(problem.Repairs) != 0 {
			t.Fatalf("projection diagnostic = %+v, want named Count/typo guidance at [%d:%d] without repairs", problem, start, start+len("typo"))
		}
	})

	ordinarySource := "module phase40.named_constructor\nexport {}\n" + fields + "\n" +
		"fn build(input: U64) -> Count { let count = Count { typo: input } count }\n"
	ordinary := checkSource(t, ordinarySource)
	ordinaryProblem := findCode(t, ordinary, "check.product_unknown_field")
	assertNamed(t, ordinaryProblem, ordinarySource, `"Count"`, "typo")
	if len(ordinary) < 2 || ordinary[0].Code != "check.product_missing_fields" || ordinary[0].Primary.Start >= ordinaryProblem.Primary.Start {
		t.Fatalf("ordinary constructor causes are not in source order: %+v", ordinary)
	}

	scalarSource := "module phase40.named_scalar_tail\nexport {}\n" + fields + `
fn scan(bytes: ByteView) -> Count {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    let current = byte_at(bytes, index)
    index = index + 1
  }
  let count = Count { typo: index }
  count
}
`
	scalar := checkSource(t, scalarSource)
	scalarProblem := findCode(t, scalar, "check.product_unknown_field")
	assertNamed(t, scalarProblem, scalarSource, `"Count"`, "typo")
	if ordinaryProblem.Message != scalarProblem.Message {
		t.Fatalf("constructor guidance differs by route: ordinary=%q scalar-tail=%q", ordinaryProblem.Message, scalarProblem.Message)
	}
}
