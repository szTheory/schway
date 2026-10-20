package check

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

func TestPhase40ScalarProductTailComposition(t *testing.T) {
	const accepted = `module phase40.scalar_product_tail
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

	parsed := syntax.Parse([]byte(accepted))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("scalar loop followed by a complete product tail must parse: %+v", parsed.Diagnostics)
	}
	checked := Program(parsed.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("scalar loop followed by a complete product tail must check: %+v", checked.Diagnostics)
	}
	var function *core.Function
	for index := range checked.Program.Functions {
		if checked.Program.Functions[index].Name == "scan" {
			function = &checked.Program.Functions[index]
			break
		}
	}
	if function == nil || function.Linear == nil || len(function.Linear.Blocks) == 0 || len(function.Linear.Edges) == 0 {
		t.Fatalf("checked product tail must retain scalar CFG: function=%+v", function)
	}
	constructIndex, returnIndex := -1, -1
	for index, operation := range function.Linear.Operations {
		switch operation.Kind {
		case core.OpConstructProduct:
			constructIndex = index
		case core.OpReturn:
			returnIndex = index
		}
	}
	if constructIndex < 0 || returnIndex != constructIndex+1 || returnIndex >= len(function.Linear.Operations) {
		t.Fatalf("complete record construction must immediately precede return after scalar control flow: operations=%+v", function.Linear.Operations)
	}
	construct := function.Linear.Operations[constructIndex]
	returning := function.Linear.Operations[returnIndex]
	if construct.TargetID == "" || returning.SourceID != construct.TargetID || returning.TypeID != construct.TypeID {
		t.Fatalf("product tail must return the constructed nominal value: construct=%+v return=%+v", construct, returning)
	}
	blockByOperation := map[string]core.Block{}
	for _, block := range function.Linear.Blocks {
		for _, operationID := range block.OperationIDs {
			blockByOperation[operationID] = block
		}
	}
	constructBlock, ok := blockByOperation[construct.ID]
	returnBlock := blockByOperation[returning.ID]
	if !ok || constructBlock.ID != returnBlock.ID || len(constructBlock.Successors) != 0 || len(constructBlock.OperationIDs) != 2 {
		t.Fatalf("product construction and return must occupy the terminal post-loop block: construct=%+v return=%+v blocks=%+v", constructBlock, returnBlock, function.Linear.Blocks)
	}

	refused := []struct {
		name   string
		source string
	}{
		{
			name: "product loop carry remains refused",
			source: `module phase40.refused_loop_product
export {}
record Totals { scanned: U64 }
fn scan(bytes: ByteView) -> U64 {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    let totals = Totals { scanned: index }
    index = index + 1
  }
  index
}
`,
		},
		{
			name: "unbound product field remains refused",
			source: `module phase40.refused_unbound_field
export {}
record Totals { scanned: U64 }
fn scan(bytes: ByteView) -> Totals {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    index = index + 1
  }
  let totals = Totals { scanned: absent }
  totals
}
`,
		},
		{
			name: "mutable product snapshot remains refused",
			source: `module phase40.refused_mutable_product
export {}
record Totals { scanned: U64 }
fn scan(bytes: ByteView) -> Totals {
  var index = 0
  let length = byte_len(bytes)
  while index < length {
    index = index + 1
  }
  var totals = Totals { scanned: index }
  totals
}
`,
		},
	}
	for _, test := range refused {
		t.Run(test.name, func(t *testing.T) {
			parsed := syntax.Parse([]byte(test.source))
			if len(parsed.Diagnostics) == 0 {
				checked := Program(parsed.Program)
				if len(checked.Diagnostics) == 0 {
					t.Fatal("unsupported product-neighbor form unexpectedly checked")
				}
			}
		})
	}
}
