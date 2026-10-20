package corevalidate

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
)

func TestPhase40ProductCoreOwnerLifecycle(t *testing.T) {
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
				t.Fatalf("duplicate raw-core owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "valid-route":
				result := Validate(fixture.Program)
				if !result.Valid {
					t.Fatalf("raw core refused product owner route: %+v", result.Problems)
				}
			case "pure-product-not-file-authority":
				program := phase40productfixture.NewPhase40PureProductProgram(t)
				result := Validate(program)
				if !result.Valid || fileBytesOwnerPresentInTest(program) {
					t.Fatalf("pure product acquired file-route authority: valid=%v problems=%+v", result.Valid, result.Problems)
				}
			case "route-guard-fault-reached":
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "unsupported-interleaving")
				normal := Validate(program)
				if normal.Valid || !phase40CoreHasCode(normal.Problems, "core.file_bytes_owner_lifecycle") {
					t.Fatalf("unarmed route guard did not reject interleaving with its code: %+v", normal.Problems)
				}
				previous := disableFileBytesProductRoutePeerForTest
				disableFileBytesProductRoutePeerForTest = true
				defer func() { disableFileBytesProductRoutePeerForTest = previous }()
				armed := Validate(program)
				if !armed.Valid {
					t.Fatalf("armed local route-fault control did not change the direct raw-core result: %+v", armed.Problems)
				}
			default:
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, child)
				result := Validate(program)
				if result.Valid {
					t.Fatalf("raw core admitted forged %s product-owner route", child)
				}
				wantCode := map[string]string{
					"early-release": "core.operation_order", "double-release": "core.operation_order", "missing-release": "core.operation_order",
					"projection-after-release": "core.operation_order", "forged-product-identity": "core.product_project_invalid",
					"forged-field-mapping": "core.product_project_invalid", "wrong-view-owner": "foreign.operation_parameter_mismatch",
					"authority-escape": "core.release_while_view_live", "unsupported-interleaving": "core.file_bytes_owner_lifecycle",
					"Unit-entry-refused": "core.source_kind_exclusive", "product-parameter-refused": "foreign.operation_parameter_mismatch",
				}[child]
				if len(result.Problems) == 0 || result.Problems[0].Code != wantCode {
					t.Fatalf("raw core refusal code=%v for %s, want %s", phase40CoreCodes(result.Problems), child, wantCode)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("raw-core owner subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40CoreCodes(problems []Problem) []string {
	codes := make([]string, len(problems))
	for index, problem := range problems {
		codes[index] = problem.Code
	}
	return codes
}

func phase40CoreHasCode(problems []Problem, code string) bool {
	for _, problem := range problems {
		if problem.Code == code {
			return true
		}
	}
	return false
}

func fileBytesOwnerPresentInTest(program core.Program) bool {
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if operation.Foreign != nil && (operation.Foreign.ResultType == "FileBytes" || operation.Foreign.ParameterType == "FileBytes") {
				return true
			}
		}
	}
	return false
}
