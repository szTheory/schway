package pathoracle_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/modload"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
)

func TestPhase41UnitFileOwnerPaths(t *testing.T) {
	children := []string{
		"clean", "forged-unit", "forged-product-identity", "forged-imported-type", "authority-bearing-result", "wrong-projection-source", "non-u64-projection",
		"wrong-owner", "wrong-view", "wrong-release-provenance", "early-release", "double-release",
		"missing-release", "post-release-view", "output-before-release", "implicit-unit-output", "extra-call",
		"missing-callee", "forged-result-identity", "entry-branch", "entry-loop",
		"hidden-direct-write", "hidden-transitive-write", "hidden-resource-effect/acquire",
		"hidden-resource-effect/borrow", "hidden-resource-effect/release", "hidden-untaken-branch/true-arm", "hidden-untaken-branch/false-arm",
		"closure-cycle", "closure-work-exact", "closure-work-over", "malformed-before-clone", "renamed-fields",
	}
	base := phase41PathUnitProgram(t)
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate path-owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "clean":
				if err := pathoracle.ValidateFileBytesOwnerPaths(base); err != nil {
					t.Fatalf("path peer refused clean Unit route: %v", err)
				}
			case "renamed-fields":
				program := phase41PathRenameProduct(t, base)
				if err := pathoracle.ValidateFileBytesOwnerPaths(program); err != nil {
					t.Fatalf("path peer privileged product/field spelling: %v", err)
				}
			case "closure-work-exact", "closure-work-over":
				if err := pathoracle.ValidateFileBytesOwnerPaths(base); err != nil {
					t.Fatalf("closure meter baseline refused: %v", err)
				}
				observed := pathoracle.Phase40ProductWorkObservedForTest()
				limit := observed
				if child == "closure-work-over" {
					limit--
				}
				restore := pathoracle.SetPhase40ProductWorkLimitForTest(limit)
				err := pathoracle.ValidateFileBytesOwnerPaths(base)
				restore()
				if child == "closure-work-exact" {
					if err != nil || pathoracle.Phase40ProductWorkObservedForTest() != observed {
						t.Fatalf("exact charged route work did not pass: err=%v observed=%d want=%d", err, pathoracle.Phase40ProductWorkObservedForTest(), observed)
					}
				} else if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") || pathoracle.Phase40ProductWorkObservedForTest() != observed-1 {
					t.Fatalf("one-under closure work did not stop at the reached guard: err=%v observed=%d want=%d", err, pathoracle.Phase40ProductWorkObservedForTest(), observed-1)
				}
			case "malformed-before-clone":
				program := phase41PathMalformedRaw(t, base)
				err := pathoracle.ValidateFileBytesOwnerPaths(program)
				if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") || pathoracle.Phase40ProductWorkObservedForTest() != 0 {
					t.Fatalf("oversized raw payload reached path work: err=%v observed=%d", err, pathoracle.Phase40ProductWorkObservedForTest())
				}
			default:
				program := phase41PathMutate(t, base, child)
				err := pathoracle.ValidateFileBytesOwnerPaths(program)
				if err == nil || !strings.HasPrefix(err.Error(), "pathoracle.") {
					t.Fatalf("path consumer admitted raw %s mutation: %v", child, err)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("path-owner subjects=%d, want %d", len(seen), len(children))
	}
}

func phase41PathUnitProgram(t *testing.T) core.Program {
	t.Helper()
	entrySource := strings.Replace(phase40productfixture.Phase40ProductOwnerEntry, "fn main(path: PathToken) -> U64 {", "fn main(path: PathToken) -> Unit {", 1)
	entrySource = strings.Replace(entrySource, "  let answer = stats.bytes\n", "  let answer = stats.bytes\n  let rows = stats.lines\n", 1)
	oldTail := "  answer\n}"
	newTail := "  write_u64(answer)\n  write_text(\" \")\n  write_u64(answer)\n  write_u64(rows)\n  write_newline()\n}"
	if strings.Count(entrySource, oldTail) != 1 {
		t.Fatal("Unit path fixture source anchor changed")
	}
	entrySource = strings.Replace(entrySource, oldTail, newTail, 1)
	librarySource := strings.Replace(phase40productfixture.Phase40ProductOwnerLibrary,
		"record ScanStats {\n  bytes: U64\n}", "record ScanStats {\n  bytes: U64\n  lines: U64\n}", 1)
	librarySource = strings.Replace(librarySource,
		"  let bytes = byte_len(view)\n  let stats = ScanStats { bytes: bytes }",
		"  let bytes = byte_len(view)\n  let lines = 0\n  let stats = ScanStats {\n    bytes: bytes\n    lines: lines\n  }", 1)
	root := t.TempDir()
	entry, library := filepath.Join(root, "main.schway"), filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{entry: entrySource, library: librarySource} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, diagnostics, err := modload.Load(entry)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("load Unit route fixture: diagnostics=%+v err=%v", diagnostics, err)
	}
	checked := check.Program(loaded.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("check Unit route fixture: %+v", checked.Diagnostics)
	}
	return checked.Program
}

func phase41PathMain(t *testing.T, p *core.Program) *core.Function {
	t.Helper()
	for i := range p.Functions {
		if p.Functions[i].Name == "main" && p.Functions[i].Module == "" {
			return &p.Functions[i]
		}
	}
	t.Fatal("Unit route has no root main")
	return nil
}

func phase41PathMutate(t *testing.T, program core.Program, child string) core.Program {
	t.Helper()
	p := phase40productfixture.ClonePhase40ProductOwnerProgram(t, program)
	main := phase41PathMain(t, &p)
	ops := main.Linear.Operations
	projection, release, write, call := -1, -1, -1, -1
	for i, op := range ops {
		if projection < 0 && op.Kind == core.OpProjectProduct {
			projection = i
		}
		if release < 0 && op.Kind == core.OpRelease {
			release = i
		}
		if write < 0 && (op.Kind == core.OpWriteU64 || op.Kind == core.OpWriteText || op.Kind == core.OpWriteNewline) {
			write = i
		}
		if call < 0 && op.Kind == core.OpCall {
			call = i
		}
	}
	if projection < 0 || release < 0 || write < 0 || call < 0 {
		t.Fatalf("Unit route operation anchors missing: %+v", ops)
	}
	switch child {
	case "forged-unit":
		main.ReturnType = "U64"
	case "forged-product-identity":
		main.Linear.Operations[projection].ProductID += ":forged"
	case "forged-imported-type":
		p.TypeImports[0].Module, p.TypeImports[0].TypeID = "lib.other", "s1:lib.other:record:ScanStats"
	case "authority-bearing-result":
		targetID := main.Linear.Operations[call].TargetID
		for i := range main.Linear.Places {
			if main.Linear.Places[i].ID == targetID {
				for j := range main.Linear.Types {
					if main.Linear.Types[j].ID == main.Linear.Places[i].TypeID {
						main.Linear.Types[j].Shape.Constructor = "FileBytes"
					}
				}
			}
		}
	case "wrong-projection-source":
		main.Linear.Operations[projection].SourceID = main.Parameter.ID
	case "non-u64-projection":
		placeID := main.Linear.Operations[projection].TargetID
		for i := range main.Linear.Places {
			if main.Linear.Places[i].ID == placeID {
				for _, fact := range main.Linear.Types {
					if fact.Shape.Constructor == "ByteView" {
						main.Linear.Places[i].TypeID = fact.ID
						break
					}
				}
			}
		}
	case "wrong-owner":
		main.Linear.Operations[0].SourceID = "forged-owner"
	case "wrong-view":
		main.Linear.Operations[1].SourceID = main.Parameter.ID
	case "wrong-release-provenance":
		main.Linear.Operations[release].ReleasesOperationID += ":forged"
	case "early-release":
		main.Linear.Operations = phase41PathMove(ops, release, projection)
	case "double-release":
		dup := ops[release]
		dup.ID += ":duplicate"
		dup.PointID += ":duplicate"
		main.Linear.Operations = append(append(append([]core.LinearOperation{}, ops[:release+1]...), dup), ops[release+1:]...)
	case "missing-release":
		main.Linear.Operations = append(append([]core.LinearOperation{}, ops[:release]...), ops[release+1:]...)
	case "post-release-view":
		view := ops[1]
		view.ID += ":after-release"
		view.PointID += ":after-release"
		main.Linear.Operations = append(append(append([]core.LinearOperation{}, ops[:release+1]...), view), ops[release+1:]...)
	case "output-before-release":
		main.Linear.Operations = phase41PathMove(ops, write, release)
	case "implicit-unit-output":
		ret := &main.Linear.Operations[len(main.Linear.Operations)-1]
		ret.SourceID = main.Linear.Operations[projection].TargetID
		for _, fact := range main.Linear.Types {
			if fact.Shape.Constructor == "U64" {
				ret.TypeID = fact.ID
				break
			}
		}
	case "extra-call", "missing-callee", "forged-result-identity":
		consumer := &p.Functions[0]
		for i := range p.Functions {
			if p.Functions[i].ID == ops[call].CalleeID {
				consumer = &p.Functions[i]
				break
			}
		}
		callee := ops[call].CalleeID
		if child == "missing-callee" {
			callee = "s1:missing:function:callee"
		}
		if child == "forged-result-identity" {
			main.Linear.Operations[call].CalleeID = "s1:missing:function:result"
		}
		newCall := core.LinearOperation{ID: main.ID + ":op:extra-call", Kind: core.OpCall, CalleeID: callee}
		consumer.Linear.Operations = append(consumer.Linear.Operations[:len(consumer.Linear.Operations)-1], append([]core.LinearOperation{newCall}, consumer.Linear.Operations[len(consumer.Linear.Operations)-1:]...)...)
	case "entry-branch":
		main.Linear.Blocks = []core.Block{{ID: main.ID + ":block:entry", PointID: main.ID + ":point:entry"}}
	case "entry-loop":
		block := main.ID + ":block:loop"
		main.Linear.Blocks = []core.Block{{ID: block, PointID: main.ID + ":point:loop"}}
		main.Linear.Edges = []core.Edge{{ID: main.ID + ":edge:loop", FromBlockID: block, ToBlockID: block}}
	case "hidden-direct-write":
		phase41PathConsumer(t, &p, ops[call].CalleeID).Linear.Operations = phase41PathInsertBeforeReturn(phase41PathConsumer(t, &p, ops[call].CalleeID).Linear.Operations, core.LinearOperation{ID: "hidden-write", Kind: core.OpWriteNewline})
	case "hidden-transitive-write", "hidden-resource-effect/acquire", "hidden-resource-effect/borrow", "hidden-resource-effect/release", "hidden-untaken-branch/true-arm", "hidden-untaken-branch/false-arm", "closure-cycle":
		consumer := phase41PathConsumer(t, &p, ops[call].CalleeID)
		effect := core.LinearOperation{ID: "hidden-effect", Kind: core.OpWriteText}
		if strings.HasPrefix(child, "hidden-resource-effect/") {
			effect = core.LinearOperation{ID: "hidden-resource-" + child, Kind: core.OpForeignCall, Foreign: &core.ForeignOperationContract{Symbol: "schway_hidden", Mode: strings.TrimPrefix(child, "hidden-resource-effect/")}}
			if strings.HasSuffix(child, "/release") {
				effect.Kind = core.OpRelease
			}
		}
		if child == "closure-cycle" {
			effect = core.LinearOperation{ID: "cycle", Kind: core.OpCall, CalleeID: "s1:lib.scan:function:hidden"}
		}
		helperID := "s1:lib.scan:function:hidden"
		helperOps := []core.LinearOperation{effect, {ID: "hidden-return", Kind: core.OpReturn}}
		helper := core.Function{ID: helperID, Name: "hidden", Module: "lib.scan", Parameter: core.Parameter{ID: "hidden-arg", Type: "ByteView"}, ReturnType: "Unit", Linear: &core.LinearBody{Operations: helperOps}}
		if child == "hidden-transitive-write" {
			leafID := helperID + ":leaf"
			helper.Linear.Operations = []core.LinearOperation{{ID: "call-leaf", Kind: core.OpCall, CalleeID: leafID}, {ID: "hidden-return", Kind: core.OpReturn}}
			p.Functions = append(p.Functions, core.Function{ID: leafID, Name: "leaf", Module: "lib.scan", Linear: &core.LinearBody{Operations: []core.LinearOperation{effect, {ID: "leaf-return", Kind: core.OpReturn}}}})
		}
		if strings.HasPrefix(child, "hidden-untaken-branch/") {
			arm := strings.TrimPrefix(child, "hidden-untaken-branch/")
			blockID := "false"
			if arm == "true-arm" {
				blockID = "true"
			}
			effect.PointID = blockID
			trueOps, falseOps := []string{}, []string{}
			if blockID == "true" {
				trueOps = []string{"hidden-effect"}
			} else {
				falseOps = []string{"hidden-effect"}
			}
			helper.Linear.Blocks = []core.Block{{ID: "entry", OperationIDs: []string{"branch"}, Successors: []string{"true", "false"}}, {ID: "true", OperationIDs: trueOps}, {ID: "false", OperationIDs: falseOps}}
			helper.Linear.Edges = []core.Edge{{ID: "true-edge", FromBlockID: "entry", ToBlockID: "true", Pattern: "true"}, {ID: "false-edge", FromBlockID: "entry", ToBlockID: "false", Pattern: "false"}}
			helper.Linear.Operations = []core.LinearOperation{{ID: "branch", Kind: core.OpBranch}, effect, {ID: "hidden-return", Kind: core.OpReturn}}
		}
		callHelper := core.LinearOperation{ID: "call-hidden", Kind: core.OpCall, CalleeID: helperID}
		consumer.Linear.Operations = phase41PathInsertBeforeReturn(consumer.Linear.Operations, callHelper)
		p.Functions = append(p.Functions, helper)
	case "closure-work-exact", "closure-work-over", "malformed-before-clone", "renamed-fields", "clean":
		// These controls are handled directly by the test table.
	default:
		t.Fatalf("unknown path Unit mutation %q", child)
	}
	return p
}

func phase41PathMove(ops []core.LinearOperation, from, to int) []core.LinearOperation {
	copyOps := append([]core.LinearOperation{}, ops...)
	item := copyOps[from]
	copyOps = append(copyOps[:from], copyOps[from+1:]...)
	if to > from {
		to--
	}
	copyOps = append(copyOps, core.LinearOperation{})
	copy(copyOps[to+1:], copyOps[to:])
	copyOps[to] = item
	return copyOps
}

func phase41PathInsertBeforeReturn(ops []core.LinearOperation, item core.LinearOperation) []core.LinearOperation {
	return append(append(append([]core.LinearOperation{}, ops[:len(ops)-1]...), item), ops[len(ops)-1])
}

func phase41PathConsumer(t *testing.T, p *core.Program, id string) *core.Function {
	t.Helper()
	for i := range p.Functions {
		if p.Functions[i].ID == id {
			return &p.Functions[i]
		}
	}
	t.Fatalf("consumer %q is absent", id)
	return nil
}

func phase41PathMalformedRaw(t *testing.T, program core.Program) core.Program {
	t.Helper()
	p := phase40productfixture.ClonePhase40ProductOwnerProgram(t, program)
	main := phase41PathMain(t, &p)
	main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{ID: "oversized", Kind: core.OpCopy, ProductID: "s1:attack:record:R", ProductFields: make([]core.ProductFieldValue, core.MaxProductRawCells+1)})
	return p
}

func phase41PathRenameProduct(t *testing.T, program core.Program) core.Program {
	t.Helper()
	p := phase40productfixture.ClonePhase40ProductOwnerProgram(t, program)
	oldID := p.ProductTypes[0].ID
	newID := "s1:lib.scan:record:Envelope"
	p.ProductTypes[0].ID, p.ProductTypes[0].Name = newID, "Envelope"
	p.ProductTypes[0].Fields[0].Name, p.ProductTypes[0].Fields[1].Name = "octets", "rows"
	for i := range p.TypeImports {
		if p.TypeImports[i].TypeID == oldID {
			p.TypeImports[i].TypeID = newID
			p.TypeImports[i].Name = "Envelope"
		}
	}
	for i := range p.Functions {
		fn := &p.Functions[i]
		if fn.ReturnType == oldID {
			fn.ReturnType = newID
		}
		if fn.Linear == nil {
			continue
		}
		for j := range fn.Linear.Types {
			if fn.Linear.Types[j].Shape.Constructor == oldID {
				fn.Linear.Types[j].Shape.Constructor = newID
			}
		}
		for j := range fn.Linear.Operations {
			if fn.Linear.Operations[j].ProductID == oldID {
				fn.Linear.Operations[j].ProductID = newID
			}
			if fn.Linear.Operations[j].ProductField == "bytes" {
				fn.Linear.Operations[j].ProductField = "octets"
			}
			if fn.Linear.Operations[j].ProductField == "lines" {
				fn.Linear.Operations[j].ProductField = "rows"
			}
		}
	}
	return p
}
