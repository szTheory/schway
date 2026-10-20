package originvalidate_test

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
)

func TestPhase40ProductOriginAndOwnerControls(t *testing.T) {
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
				t.Fatalf("duplicate origin owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "valid-route":
				if problems := originvalidate.ValidatePublished(fixture.Program); len(problems) != 0 {
					t.Fatalf("origin peer refused product owner route: %+v", problems)
				}
			case "pure-product-not-file-authority":
				program := phase40productfixture.NewPhase40PureProductProgram(t)
				if problems := originvalidate.ValidatePublished(program); len(problems) != 0 {
					t.Fatalf("pure product route was refused: problems=%+v", problems)
				}
			case "route-guard-fault-reached":
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "unsupported-interleaving")
				normal := originvalidate.ValidatePublished(program)
				if !phase40OriginHasCode(normal, "core.file_bytes_owner_origin") {
					t.Fatalf("unarmed origin matcher did not reject interleaving with its code: %+v", normal)
				}
				restore := originvalidate.SetDisableFileBytesProductOriginRouteForTest(true)
				defer restore()
				armed := originvalidate.ValidatePublished(program)
				if len(armed) != 0 {
					t.Fatalf("armed direct origin route-fault control did not change the result: %+v", armed)
				}
			default:
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, child)
				problems := originvalidate.ValidatePublished(program)
				if len(problems) == 0 {
					t.Fatalf("origin peer admitted forged %s product-owner route", child)
				}
				wantCode := map[string]string{
					"early-release": "core.file_bytes_owner_origin", "double-release": "core.file_bytes_owner_origin",
					"missing-release": "core.file_bytes_owner_origin", "projection-after-release": "core.file_bytes_owner_origin",
					"forged-product-identity": "origin.product_invalid", "forged-field-mapping": "origin.product_invalid",
					"wrong-view-owner": "core.file_bytes_owner_origin", "authority-escape": "core.file_bytes_owner_origin",
					"unsupported-interleaving": "core.file_bytes_owner_origin", "Unit-entry-refused": "core.file_bytes_owner_origin",
					"product-parameter-refused": "origin.product_invalid",
				}[child]
				if problems[0].Code != wantCode {
					codes := make([]string, len(problems))
					for index, problem := range problems {
						codes[index] = problem.Code
					}
					t.Fatalf("origin refusal codes=%v for %s, want first %s", codes, child, wantCode)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("origin owner subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40OriginHasCode(problems []originvalidate.Problem, code string) bool {
	for _, problem := range problems {
		if problem.Code == code {
			return true
		}
	}
	return false
}
