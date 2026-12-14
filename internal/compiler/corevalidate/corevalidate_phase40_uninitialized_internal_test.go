package corevalidate

import (
	"fmt"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

const Phase40ScalarLoopTailSource = `module phase40.scalar_product_tail
export {}
record Totals { scanned: U64 }
fn scan(bytes: ByteView) -> Totals {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    let current = byte_at(bytes, index)
    index = index + 1
  }
  var maximum = 0
  if index < length {
    maximum = index
  } else {
    maximum = length
  }
  let totals = Totals { scanned: index }
  totals
}
`

// Validate reaches the fixed point first, so a whole-program control cannot
// tell which CFG check refused. Call each one on the same forged operand.
func TestPhase40ProductUninitializedFieldEachCFGCheck(t *testing.T) {
	checks := map[string]func(*validator, *core.Function, map[string]core.TypeFact, map[string]core.Place) bool{
		"scalar fixed point": (*validator).validateScalarFixedPoint,
		"block replay":       (*validator).replayBlocks,
	}
	for name, run := range checks {
		t.Run(name, func(t *testing.T) {
			for _, forged := range []bool{false, true} {
				parsed := syntax.Parse([]byte(Phase40ScalarLoopTailSource))
				checked := check.Program(parsed.Program)
				if len(parsed.Diagnostics) != 0 || len(checked.Diagnostics) != 0 {
					t.Fatalf("fixture refused: %+v %+v", parsed.Diagnostics, checked.Diagnostics)
				}
				program := checked.Program
				var function *core.Function
				for index := range program.Functions {
					linear := program.Functions[index].Linear
					for _, operation := range linear.Operations {
						if operation.Kind == core.OpConstructProduct {
							function = &program.Functions[index]
						}
					}
				}
				if function == nil {
					t.Fatal("fixture constructs no product")
				}
				linear := function.Linear
				if forged {
					for index := range linear.Operations {
						operation := &linear.Operations[index]
						if operation.Kind != core.OpConstructProduct {
							continue
						}
						for _, place := range linear.Places {
							if place.ID == operation.ProductFields[0].PlaceID {
								place.ID = fmt.Sprintf("%s:place:%d", function.ID, len(linear.Places))
								linear.Places = append(linear.Places, place)
								operation.ProductFields[0].PlaceID = place.ID
								break
							}
						}
					}
				}
				places := map[string]core.Place{}
				for _, place := range linear.Places {
					places[place.ID] = place
				}
				types := map[string]core.TypeFact{}
				for _, fact := range linear.Types {
					types[fact.ID] = fact
				}
				v := &validator{program: program}
				accepted := run(v, function, types, places)
				if !forged {
					if !accepted {
						t.Fatalf("unforged function refused: %+v", v.problems)
					}
					continue
				}
				if accepted || len(v.problems) == 0 || v.problems[0].Code != "core.place_uninitialized" {
					t.Fatalf("uninitialized field: accepted=%v problems=%+v", accepted, v.problems)
				}
			}
		})
	}
}
