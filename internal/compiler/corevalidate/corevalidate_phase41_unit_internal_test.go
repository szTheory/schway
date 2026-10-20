package corevalidate_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase41CoreUnitProgram(t *testing.T, renamed bool) core.Program {
	t.Helper()
	entryBytes, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "wc.schway"))
	if err != nil {
		t.Fatal(err)
	}
	libraryBytes, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway"))
	if err != nil {
		t.Fatal(err)
	}
	entry, library := string(entryBytes), string(libraryBytes)
	if renamed {
		for _, pair := range [][2]string{{"ScanStats", "Packet"}, {"longest_line_bytes", "fourth"}, {"lines", "first"}, {"words", "second"}, {"bytes", "third"}} {
			if !strings.Contains(library, pair[0]) {
				t.Fatalf("renamed Unit source is missing %q", pair[0])
			}
			library = strings.ReplaceAll(library, pair[0], pair[1])
		}
		for _, pair := range [][2]string{{"ScanStats", "Packet"}, {"stats.lines", "stats.first"}, {"stats.words", "stats.second"}, {"stats.bytes", "stats.third"}} {
			if !strings.Contains(entry, pair[0]) {
				t.Fatalf("renamed Unit entry is missing %q", pair[0])
			}
			entry = strings.ReplaceAll(entry, pair[0], pair[1])
		}
	}
	root := t.TempDir()
	entryPath := filepath.Join(root, "wc.schway")
	libraryPath := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(libraryPath), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, source := range map[string]string{entryPath: entry, libraryPath: library} {
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		data, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	checked, err := session.CheckFile(entryPath)
	if err != nil {
		t.Fatalf("load Phase41 Unit fixture: %v", err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("independent Unit fixture admission failed: %+v", checked.Diagnostics)
	}
	return checked.Program
}

func phase41CoreClone(t *testing.T, program core.Program) core.Program {
	t.Helper()
	data, err := json.Marshal(program)
	if err != nil {
		t.Fatal(err)
	}
	var clone core.Program
	if err := json.Unmarshal(data, &clone); err != nil {
		t.Fatal(err)
	}
	return clone
}

func phase41CoreFunction(program *core.Program, module, name string) *core.Function {
	for index := range program.Functions {
		if program.Functions[index].Module == module && program.Functions[index].Name == name {
			return &program.Functions[index]
		}
	}
	return nil
}

func phase41CoreShapeID(function *core.Function, shape string) string {
	if function == nil || function.Linear == nil {
		return ""
	}
	for _, fact := range function.Linear.Types {
		if fact.Shape.Constructor == shape {
			return fact.ID
		}
	}
	return ""
}

func phase41CoreOperationIndex(function *core.Function, kind core.OperationKind, predicate func(core.LinearOperation) bool) int {
	if function == nil || function.Linear == nil {
		return -1
	}
	for index, operation := range function.Linear.Operations {
		if operation.Kind == kind && (predicate == nil || predicate(operation)) {
			return index
		}
	}
	return -1
}

func phase41CoreInsertBefore(t *testing.T, function *core.Function, beforeID string, operation core.LinearOperation) {
	t.Helper()
	if function == nil || function.Linear == nil {
		t.Fatal("cannot insert into absent function body")
	}
	index := -1
	for candidate, current := range function.Linear.Operations {
		if current.ID == beforeID {
			index = candidate
			break
		}
	}
	if index < 0 {
		t.Fatalf("insert anchor %q is absent", beforeID)
	}
	function.Linear.Operations = append(function.Linear.Operations, core.LinearOperation{})
	copy(function.Linear.Operations[index+1:], function.Linear.Operations[index:])
	function.Linear.Operations[index] = operation
	for blockIndex := range function.Linear.Blocks {
		block := &function.Linear.Blocks[blockIndex]
		for opIndex, operationID := range block.OperationIDs {
			if operationID == beforeID {
				block.OperationIDs = append(block.OperationIDs, "")
				copy(block.OperationIDs[opIndex+1:], block.OperationIDs[opIndex:])
				block.OperationIDs[opIndex] = operation.ID
				return
			}
		}
	}
	if len(function.Linear.Blocks) != 0 {
		t.Fatalf("insert anchor %q has no owning block", beforeID)
	}
}

func phase41CoreInsertHiddenWrite(t *testing.T, program *core.Program, branch bool) {
	t.Helper()
	entry := phase41CoreFunction(program, "", "main")
	helper := phase41CoreFunction(program, "lib.scan", "scan")
	if entry == nil || helper == nil || helper.Linear == nil {
		t.Fatal("Unit fixture is missing main or scan")
	}
	unitType := phase41CoreShapeID(helper, "Unit")
	if unitType == "" {
		fact := core.TypeFact{}
		for _, candidate := range entry.Linear.Types {
			if candidate.Shape.Constructor == "Unit" {
				fact = candidate
				break
			}
		}
		if fact.ID == "" {
			t.Fatal("Unit route has no Unit type fact")
		}
		fact.ID = helper.ID + ":type:phase41-unit"
		helper.Linear.Types = append(helper.Linear.Types, fact)
		unitType = fact.ID
	}
	anchor := ""
	if !branch {
		for _, operation := range helper.Linear.Operations {
			if operation.Kind == core.OpReturn {
				anchor = operation.ID
			}
		}
	} else {
		for blockIndex := 1; blockIndex < len(helper.Linear.Blocks); blockIndex++ {
			block := helper.Linear.Blocks[blockIndex]
			if len(block.OperationIDs) == 0 {
				continue
			}
			for _, operationID := range block.OperationIDs {
				for _, operation := range helper.Linear.Operations {
					if operation.ID == operationID && (operation.Kind == core.OpBranch || operation.Kind == core.OpReturn || operation.Kind == core.OpFail || operation.Kind == core.OpDefect) {
						anchor = operationID
						break
					}
				}
				if anchor != "" {
					break
				}
			}
			if anchor != "" {
				break
			}
		}
	}
	if anchor == "" {
		t.Fatal("Unit scan fixture has no suitable helper effect insertion point")
	}
	write := core.LinearOperation{ID: helper.ID + ":op:phase41-hidden-write", PointID: helper.ID + ":point:phase41-hidden-write", Kind: core.OpWriteNewline, TypeID: unitType}
	phase41CoreInsertBefore(t, helper, anchor, write)
}

func phase41CoreAddReachableHelper(t *testing.T, program *core.Program, effect string) {
	t.Helper()
	scan := phase41CoreFunction(program, "lib.scan", "scan")
	entry := phase41CoreFunction(program, "", "main")
	if scan == nil || scan.Linear == nil || entry == nil || entry.Linear == nil {
		t.Fatal("Unit program has no scanner or entry")
	}
	var u64, unit core.TypeFact
	for _, fact := range scan.Linear.Types {
		if fact.Shape.Constructor == "U64" {
			u64 = fact
			break
		}
	}
	for _, fact := range entry.Linear.Types {
		if fact.Shape.Constructor == "Unit" {
			unit = fact
			break
		}
	}
	if u64.ID == "" || unit.ID == "" {
		t.Fatal("Unit helper fixture lacks scalar types")
	}
	scanU64Type := u64.ID
	helperID := "s1:lib.scan:function:phase41_hidden"
	helperType, helperUnit := helperID+":type:0", helperID+":type:1"
	parameter, result := helperID+":place:0", helperID+":place:1"
	u64.ID, unit.ID = helperType, helperUnit
	operations := []core.LinearOperation{}
	helperTypes := []core.TypeFact{u64}
	helperPlaces := []core.Place{{ID: parameter, Name: "input", TypeID: helperType}, {ID: result, Name: "result", TypeID: helperType}}
	switch effect {
	case "write":
		helperTypes = append(helperTypes, unit)
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:effect", PointID: helperID + ":point:effect", Kind: core.OpWriteNewline, TypeID: helperUnit})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:constant", PointID: helperID + ":point:constant", Kind: core.OpConst, TargetID: result, TypeID: helperType, ConstU64: "0"})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperType})
	case "release":
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:effect", PointID: helperID + ":point:effect", Kind: core.OpRelease, SourceID: parameter, ReleasesOperationID: "s1:lib.scan:function:phase41_hidden:op:acquire"})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:constant", PointID: helperID + ":point:constant", Kind: core.OpConst, TargetID: result, TypeID: helperType, ConstU64: "0"})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperType})
	case "acquire", "borrow":
		symbol, abi, mode := "phase41_resource_acquire", "phase41_resource_acquire_fn", "acquire"
		if effect == "borrow" {
			symbol, abi, mode = "phase41_resource_borrow", "phase41_resource_borrow_fn", "borrow"
		}
		contract := &core.ForeignOperationContract{Symbol: symbol, ABIType: abi, Mode: mode, ParameterType: "U64", ResultType: "U64", Unwind: "forbidden", NonlocalExit: "forbidden"}
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:effect", PointID: helperID + ":point:effect", Kind: core.OpForeignCall, SourceID: parameter, TargetID: result, TypeID: helperType, Foreign: contract})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperType})
	case "cycle":
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:cycle", PointID: helperID + ":point:cycle", Kind: core.OpCall, SourceID: parameter, TargetID: result, TypeID: helperType, CalleeID: helperID})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperType})
	default:
		t.Fatalf("unknown helper effect %q", effect)
	}
	helper := core.Function{ID: helperID, Module: "lib.scan", Name: "phase41_hidden", Parameter: core.Parameter{ID: parameter, Name: "input", Type: "U64"}, ReturnType: "U64", EntryPointID: helperID + ":point:entry", ReturnPointID: helperID + ":point:return", Linear: &core.LinearBody{ID: helperID + ":linear", Types: helperTypes, Places: helperPlaces, Operations: operations, Blocks: []core.Block{}, Edges: []core.Edge{}}}
	program.Functions = append(program.Functions, helper)
	var sourceID, anchor string
	for _, place := range scan.Linear.Places {
		if place.Name == "length" && place.TypeID != "" {
			sourceID = place.ID
			break
		}
	}
	for _, operation := range scan.Linear.Operations {
		if operation.Kind == core.OpBranch {
			anchor = operation.ID
			break
		}
		if operation.Kind == core.OpReturn {
			anchor = operation.ID
		}
	}
	if sourceID == "" || anchor == "" {
		t.Fatal("scanner has no initialized scalar source or call insertion point")
	}
	target := scan.ID + ":place:phase41-hidden-result"
	scan.Linear.Places = append(scan.Linear.Places, core.Place{ID: target, Name: "hidden_result", TypeID: scanU64Type})
	call := core.LinearOperation{ID: scan.ID + ":op:phase41-hidden-call", PointID: scan.ID + ":point:phase41-hidden-call", Kind: core.OpCall, SourceID: sourceID, TargetID: target, TypeID: scanU64Type, CalleeID: helperID}
	phase41CoreInsertBefore(t, scan, anchor, call)
}

func phase41CoreMutate(t *testing.T, base core.Program, name string) core.Program {
	t.Helper()
	program := phase41CoreClone(t, base)
	main := phase41CoreFunction(&program, "", "main")
	if main == nil || main.Linear == nil {
		t.Fatal("Unit route has no main function")
	}
	ops := main.Linear.Operations
	acquire := phase41CoreOperationIndex(main, core.OpForeignCall, func(operation core.LinearOperation) bool {
		return operation.Foreign != nil && operation.Foreign.Mode == "acquire"
	})
	borrow := phase41CoreOperationIndex(main, core.OpForeignCall, func(operation core.LinearOperation) bool {
		return operation.Foreign != nil && operation.Foreign.Mode == "borrow"
	})
	call := phase41CoreOperationIndex(main, core.OpCall, nil)
	release := phase41CoreOperationIndex(main, core.OpRelease, nil)
	ret := phase41CoreOperationIndex(main, core.OpReturn, nil)
	if acquire < 0 || borrow < 0 || call < 0 || release < 0 || ret < 0 {
		t.Fatalf("Unit route role indexes are incomplete: acquire=%d borrow=%d call=%d release=%d return=%d", acquire, borrow, call, release, ret)
	}
	project := phase41CoreOperationIndex(main, core.OpProjectProduct, nil)
	write := phase41CoreOperationIndex(main, core.OpWriteU64, nil)
	switch name {
	case "forged-unit":
		main.Linear.Operations[ret].TypeID = phase41CoreShapeID(main, "U64")
	case "forged-product-identity":
		main.Linear.Operations[project].ProductID += ":forged"
	case "wrong-projection-source":
		main.Linear.Operations[project].SourceID = main.Parameter.ID
	case "non-u64-projection":
		for index := range main.Linear.Places {
			if main.Linear.Places[index].ID == ops[project].TargetID {
				main.Linear.Places[index].TypeID = phase41CoreShapeID(main, "ByteView")
				main.Linear.Operations[project].TypeID = main.Linear.Places[index].TypeID
				break
			}
		}
	case "wrong-owner":
		main.Linear.Operations[release].SourceID = ops[borrow].TargetID
	case "wrong-view":
		main.Linear.Operations[borrow].SourceID = main.Parameter.ID
	case "wrong-release-provenance":
		main.Linear.Operations[release].ReleasesOperationID += ":forged"
	case "early-release":
		moved := main.Linear.Operations[release]
		main.Linear.Operations = append(main.Linear.Operations[:release], main.Linear.Operations[release+1:]...)
		at := project
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[at+1:], main.Linear.Operations[at:])
		main.Linear.Operations[at] = moved
	case "post-release-view":
		moved := main.Linear.Operations[borrow]
		main.Linear.Operations = append(main.Linear.Operations[:borrow], main.Linear.Operations[borrow+1:]...)
		release = phase41CoreOperationIndex(main, core.OpRelease, nil)
		at := release + 1
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[at+1:], main.Linear.Operations[at:])
		main.Linear.Operations[at] = moved
	case "double-release":
		moved := main.Linear.Operations[release]
		moved.ID += ":duplicate"
		moved.PointID += ":duplicate"
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+1:], main.Linear.Operations[release:])
		main.Linear.Operations[release] = moved
	case "missing-release":
		main.Linear.Operations = append(main.Linear.Operations[:release], main.Linear.Operations[release+1:]...)
	case "output-before-release":
		moved := main.Linear.Operations[write]
		main.Linear.Operations = append(main.Linear.Operations[:write], main.Linear.Operations[write+1:]...)
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+1:], main.Linear.Operations[release:])
		main.Linear.Operations[release] = moved
	case "implicit-unit-output":
		main.ReturnType = "U64"
		main.Linear.Operations[ret].TypeID = phase41CoreShapeID(main, "U64")
		if write >= 0 {
			main.Linear.Operations[ret].SourceID = main.Linear.Operations[write].SourceID
		}
	case "extra-call":
		moved := main.Linear.Operations[call]
		moved.ID += ":duplicate"
		moved.PointID += ":duplicate"
		main.Linear.Operations = append(main.Linear.Operations[:call+1], append([]core.LinearOperation{moved}, main.Linear.Operations[call+1:]...)...)
	case "entry-branch":
		main.Linear.Blocks = []core.Block{{ID: main.ID + ":block:forged-branch", PointID: main.ID + ":point:forged-branch", Successors: []string{main.ID + ":block:missing"}}}
	case "entry-loop":
		loop := main.ID + ":block:forged-loop"
		main.Linear.Blocks = []core.Block{{ID: loop, PointID: main.ID + ":point:forged-loop", Successors: []string{loop}}}
	case "hidden-direct-write":
		phase41CoreInsertHiddenWrite(t, &program, false)
	case "hidden-untaken-branch":
		phase41CoreInsertHiddenWrite(t, &program, true)
	case "hidden-transitive-write":
		phase41CoreAddReachableHelper(t, &program, "write")
	case "hidden-resource-effect":
		phase41CoreAddReachableHelper(t, &program, "release")
	case "closure-cycle":
		phase41CoreAddReachableHelper(t, &program, "cycle")
	case "clean", "renamed-fields", "closure-work-exact", "closure-work-over":
		return program
	default:
		t.Fatalf("unknown raw Unit mutation %q", name)
	}
	return program
}

func TestPhase41UnitFileOwnerLifecycle(t *testing.T) {
	children := []string{"clean", "legacy-u64", "forged-unit", "forged-product-identity", "wrong-projection-source", "non-u64-projection", "wrong-owner", "wrong-view", "wrong-release-provenance", "early-release", "double-release", "missing-release", "post-release-view", "output-before-release", "implicit-unit-output", "extra-call", "entry-branch", "entry-loop", "hidden-direct-write", "hidden-transitive-write", "hidden-resource-effect", "hidden-untaken-branch", "closure-cycle", "closure-work-exact", "closure-work-over", "malformed-before-clone", "renamed-fields"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate Phase41 core-validation subject %q", child)
			}
			seen[child] = true
			if child == "malformed-before-clone" {
				fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
				program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields}}}}}}
				result := corevalidate.Validate(program)
				if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_limit" || corevalidate.Phase40ProductCloneReachedForTest() {
					t.Fatalf("malformed raw product passed or reached clone: valid=%v clone=%v problems=%+v", result.Valid, corevalidate.Phase40ProductCloneReachedForTest(), result.Problems)
				}
				return
			}
			if child == "legacy-u64" {
				path := testsupport.ProjectPath("examples", "longest_line", "longest_line.schway")
				checked, err := session.CheckFile(path)
				if err != nil || len(checked.Diagnostics) != 0 {
					t.Fatalf("load legacy source: %v %+v", err, checked.Diagnostics)
				}
				if result := corevalidate.Validate(checked.Program); !result.Valid {
					t.Fatalf("legacy U64 route refused: %+v", result.Problems)
				}
				return
			}
			base := phase41CoreUnitProgram(t, child == "renamed-fields")
			program := phase41CoreMutate(t, base, child)
			if child == "closure-work-exact" || child == "closure-work-over" {
				baseline := corevalidate.Validate(program)
				if !baseline.Valid {
					t.Fatalf("baseline Unit route failed: %+v", baseline.Problems)
				}
				observed := corevalidate.Phase40ProductWorkObservedForTest(baseline)
				if observed <= 0 {
					t.Fatalf("Unit closure recorded no work: %d", observed)
				}
				limit := observed
				if child == "closure-work-over" {
					limit--
				}
				restore := corevalidate.SetPhase40ProductWorkLimitForTest(limit)
				defer restore()
				result := corevalidate.Validate(program)
				if child == "closure-work-exact" && (!result.Valid || corevalidate.Phase40ProductWorkObservedForTest(result) != observed) {
					t.Fatalf("exact Unit work budget refused: observed=%d want=%d problems=%+v", corevalidate.Phase40ProductWorkObservedForTest(result), observed, result.Problems)
				}
				if child == "closure-work-over" && (result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.file_bytes_owner_lifecycle" || corevalidate.Phase40ProductWorkObservedForTest(result) != observed-1) {
					t.Fatalf("one-less Unit work budget was not stopped at the bound: observed=%d want=%d problems=%+v", corevalidate.Phase40ProductWorkObservedForTest(result), observed-1, result.Problems)
				}
				return
			}
			result := corevalidate.Validate(program)
			if child == "clean" || child == "renamed-fields" {
				if !result.Valid {
					t.Fatalf("clean Unit route refused: %+v", result.Problems)
				}
				return
			}
			if child == "hidden-direct-write" || child == "hidden-untaken-branch" || child == "hidden-transitive-write" || child == "hidden-resource-effect" || child == "closure-cycle" {
				scan := phase41CoreFunction(&program, "lib.scan", "scan")
				if scan == nil || corevalidate.Phase41FileBytesUnitHelperClosureForTest(program, scan.ID) {
					t.Fatalf("core peer helper closure accepted %s", child)
				}
				if child == "hidden-resource-effect" {
					for _, effect := range []string{"borrow", "acquire", "release"} {
						resourceProgram := phase41CoreClone(t, base)
						phase41CoreAddReachableHelper(t, &resourceProgram, effect)
						resourceScan := phase41CoreFunction(&resourceProgram, "lib.scan", "scan")
						if resourceScan == nil || corevalidate.Phase41FileBytesUnitHelperClosureForTest(resourceProgram, resourceScan.ID) {
							t.Fatalf("core peer helper closure accepted hidden %s effect", effect)
						}
					}
				}
			}
			if result.Valid {
				t.Fatalf("raw-core validator admitted %s", child)
			}
			if len(result.Problems) == 0 {
				t.Fatalf("raw-core refusal for %s has no local evidence", child)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("Phase41 core-validation children=%d seen=%d", len(children), len(seen))
	}
}
