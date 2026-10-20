package pathoracle_test

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func phase40ScalarProductTailProgram(t *testing.T) core.Program {
	t.Helper()
	const source = `module phase40.scalar_product_tail_peers
export {}
record Totals { scanned: U64 }
fn scan(bytes: ByteView) -> Totals {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    let current = byte_at(bytes, index)
    index = index + 1
  }
  let totals = Totals { scanned: index }
  totals
}
`
	parsed := syntax.Parse([]byte(source))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("scalar product tail fixture parse: %+v", parsed.Diagnostics)
	}
	checked := check.Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("scalar product tail fixture check: %+v", checked.Diagnostics)
	}
	return checked.Program
}

func TestPhase40ScalarProductTailIndependentPeers(t *testing.T) {
	program := phase40ScalarProductTailProgram(t)
	if result := corevalidate.Validate(program); !result.Valid {
		t.Fatalf("core peer refused scalar loop followed by immutable product tail: %+v", result.Problems)
	}
	if problems := originvalidate.ValidatePublished(program); len(problems) != 0 {
		t.Fatalf("origin peer refused scalar loop followed by immutable product tail: %+v", problems)
	}
	if err := pathoracle.ValidateLocalOwnerPaths(program); err != nil {
		t.Fatalf("path peer refused scalar loop followed by immutable product tail: %v", err)
	}

	mutant := phase40ScalarProductTailProgram(t)
	for _, function := range mutant.Functions {
		if function.Name != "scan" || function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if operation.Kind != core.OpConstructProduct {
				continue
			}
			for placeIndex := range function.Linear.Places {
				if function.Linear.Places[placeIndex].ID == operation.TargetID {
					function.Linear.Places[placeIndex].Mutable = true
				}
			}
		}
	}
	if result := corevalidate.Validate(mutant); result.Valid {
		t.Fatal("core peer admitted mutable post-loop product result")
	}
	if problems := originvalidate.ValidatePublished(mutant); len(problems) == 0 {
		t.Fatal("origin peer admitted mutable post-loop product result")
	}
	if err := pathoracle.ValidateLocalOwnerPaths(mutant); err == nil {
		t.Fatal("path peer admitted mutable post-loop product result")
	}
}
