package syntax_test

import (
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/syntax"
)

func TestPhase40UnsupportedProductForms(t *testing.T) {
	children := []string{"expression-valued-field", "shorthand-field", "chained-projection"}
	cases := map[string]struct {
		body string
		form string
	}{
		"expression-valued-field": {body: "let count = Count { value: input + 1 } count", form: "+"},
		"shorthand-field":         {body: "let count = Count { value } count", form: "value"},
		"chained-projection":      {body: "let count = Count { value: input } let answer = count.value.value answer", form: ".value"},
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate refusal subject %q", child)
			}
			seen[child] = true
			fixture := cases[child]
			source := "module phase40.unsupported\nexport {}\nrecord Count { value: U64 }\nfn main(input: U64) -> U64 { " + fixture.body + " }\n"
			parsed := syntax.Parse([]byte(source))
			if len(parsed.Diagnostics) != 1 || parsed.Diagnostics[0].Code != "surface.unsupported_product_form" {
				t.Fatalf("diagnostics = %+v, want one surface.unsupported_product_form refusal", parsed.Diagnostics)
			}
			if !strings.Contains(parsed.Diagnostics[0].Message, "local") || !strings.Contains(parsed.Diagnostics[0].Message, "U64") {
				t.Fatalf("refusal is not actionable or overstates admission: %+v", parsed.Diagnostics[0])
			}
			start := strings.LastIndex(source, fixture.form)
			if start < 0 || parsed.Diagnostics[0].Primary.Start != start || parsed.Diagnostics[0].Primary.End <= start {
				t.Fatalf("refusal span = %+v, want offending form %q at byte %d", parsed.Diagnostics[0].Primary, fixture.form, start)
			}
			if len(parsed.Diagnostics[0].Repairs) != 0 {
				t.Fatalf("unsupported-form refusal gained repair authority: %+v", parsed.Diagnostics[0].Repairs)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("refusal subjects=%d seen=%d", len(children), len(seen))
	}
}
