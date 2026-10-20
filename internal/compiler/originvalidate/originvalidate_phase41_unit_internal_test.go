package originvalidate_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase41OriginUnitProgram(t *testing.T, renamed bool) core.Program {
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
				t.Fatalf("renamed origin fixture missing %q", pair[0])
			}
			library = strings.ReplaceAll(library, pair[0], pair[1])
		}
		for _, pair := range [][2]string{{"ScanStats", "Packet"}, {"stats.lines", "stats.first"}, {"stats.words", "stats.second"}, {"stats.bytes", "stats.third"}} {
			if !strings.Contains(entry, pair[0]) {
				t.Fatalf("renamed origin entry missing %q", pair[0])
			}
			entry = strings.ReplaceAll(entry, pair[0], pair[1])
		}
	}
	root := t.TempDir()
	entryPath, libraryPath := filepath.Join(root, "wc.schway"), filepath.Join(root, "lib", "scan.schway")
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
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check origin Unit fixture: err=%v diagnostics=%+v", err, checked.Diagnostics)
	}
	return checked.Program
}

func phase41OriginClone(t *testing.T, program core.Program) core.Program {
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

func phase41OriginFunction(program *core.Program, module, name string) *core.Function {
	for index := range program.Functions {
		if program.Functions[index].Module == module && program.Functions[index].Name == name {
			return &program.Functions[index]
		}
	}
	return nil
}

func phase41OriginShapeID(function *core.Function, shape string) string {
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

func phase41OriginFindOperation(function *core.Function, kind core.OperationKind, match func(core.LinearOperation) bool) int {
	if function == nil || function.Linear == nil {
		return -1
	}
	for index, operation := range function.Linear.Operations {
		if operation.Kind == kind && (match == nil || match(operation)) {
			return index
		}
	}
	return -1
}

func phase41OriginInsertBefore(t *testing.T, function *core.Function, beforeID string, operation core.LinearOperation) {
	t.Helper()
	index := -1
	for candidate, current := range function.Linear.Operations {
		if current.ID == beforeID {
			index = candidate
			break
		}
	}
	if index < 0 {
		t.Fatalf("origin insert anchor %q missing", beforeID)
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
		t.Fatalf("origin insert anchor %q has no owning block", beforeID)
	}
}

func phase41OriginInjectEffect(t *testing.T, program *core.Program, effect string, branch bool) {
	t.Helper()
	entry := phase41OriginFunction(program, "", "main")
	helper := phase41OriginFunction(program, "lib.scan", "scan")
	if entry == nil || helper == nil || helper.Linear == nil {
		t.Fatal("origin Unit fixture is missing main or scan")
	}
	var operation core.LinearOperation
	switch effect {
	case "write":
		unitType := phase41OriginShapeID(helper, "Unit")
		if unitType == "" {
			factID := phase41OriginShapeID(entry, "Unit")
			for _, fact := range entry.Linear.Types {
				if fact.ID == factID {
					fact.ID = helper.ID + ":type:phase41-unit"
					helper.Linear.Types = append(helper.Linear.Types, fact)
					break
				}
			}
			unitType = helper.ID + ":type:phase41-unit"
		}
		operation = core.LinearOperation{ID: helper.ID + ":op:phase41-hidden-write", PointID: helper.ID + ":point:phase41-hidden-write", Kind: core.OpWriteNewline, TypeID: unitType}
	case "acquire", "borrow", "release":
		kind := core.OpRelease
		if effect != "release" {
			kind = core.OpForeignCall
		}
		mainIndex := phase41OriginFindOperation(entry, kind, func(op core.LinearOperation) bool { return op.Foreign != nil && op.Foreign.Mode == effect })
		if mainIndex < 0 {
			t.Fatalf("origin entry has no %s operation", effect)
		}
		operation = entry.Linear.Operations[mainIndex]
		operation.ID = helper.ID + ":op:phase41-hidden-" + effect
		operation.PointID = helper.ID + ":point:phase41-hidden-" + effect
	default:
		t.Fatalf("unknown origin effect %q", effect)
	}
	anchor := ""
	if branch {
		for index := 1; index < len(helper.Linear.Blocks) && anchor == ""; index++ {
			for _, operationID := range helper.Linear.Blocks[index].OperationIDs {
				for _, candidate := range helper.Linear.Operations {
					if candidate.ID == operationID && (candidate.Kind == core.OpBranch || candidate.Kind == core.OpReturn || candidate.Kind == core.OpFail || candidate.Kind == core.OpDefect) {
						anchor = operationID
						break
					}
				}
				if anchor != "" {
					break
				}
			}
		}
	} else {
		for _, candidate := range helper.Linear.Operations {
			if candidate.Kind == core.OpBranch {
				anchor = candidate.ID
				break
			}
			if candidate.Kind == core.OpReturn {
				anchor = candidate.ID
			}
		}
	}
	if anchor == "" {
		t.Fatal("origin scanner has no helper effect insertion point")
	}
	phase41OriginInsertBefore(t, helper, anchor, operation)
}

func phase41OriginAddReachableHelper(t *testing.T, program *core.Program, effect string) {
	t.Helper()
	scan := phase41OriginFunction(program, "lib.scan", "scan")
	entry := phase41OriginFunction(program, "", "main")
	if scan == nil || scan.Linear == nil || entry == nil || entry.Linear == nil {
		t.Fatal("origin Unit fixture has no scanner or entry")
	}
	var byteView, u64, unit core.TypeFact
	for _, fact := range scan.Linear.Types {
		switch fact.Shape.Constructor {
		case "ByteView":
			byteView = fact
		case "U64":
			u64 = fact
		}
	}
	for _, fact := range entry.Linear.Types {
		if fact.Shape.Constructor == "Unit" {
			unit = fact
			break
		}
	}
	if byteView.ID == "" || u64.ID == "" || unit.ID == "" {
		t.Fatal("origin helper fixture lacks required types")
	}
	scanU64Type := u64.ID
	helperID := "s1:lib.scan:function:phase41_hidden"
	helperByteView, helperU64, helperUnit := helperID+":type:0", helperID+":type:1", helperID+":type:2"
	byteView.ID, u64.ID, unit.ID = helperByteView, helperU64, helperUnit
	parameter, result := helperID+":place:0", helperID+":place:1"
	operations := []core.LinearOperation{}
	helperTypes := []core.TypeFact{byteView, u64}
	helperPlaces := []core.Place{{ID: parameter, Name: "input", TypeID: helperByteView}, {ID: result, Name: "result", TypeID: helperU64}}
	switch effect {
	case "write":
		helperTypes = append(helperTypes, unit)
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:write", PointID: helperID + ":point:write", Kind: core.OpWriteNewline, TypeID: helperUnit})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:constant", PointID: helperID + ":point:constant", Kind: core.OpConst, TargetID: result, TypeID: helperU64, ConstU64: "0"})
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperU64})
	case "acquire", "borrow", "release":
		kind := core.OpForeignCall
		if effect == "release" {
			kind = core.OpRelease
		}
		index := phase41OriginFindOperation(entry, kind, func(op core.LinearOperation) bool {
			if effect == "release" {
				return true
			}
			return op.Foreign != nil && op.Foreign.Mode == effect
		})
		if index < 0 {
			t.Fatalf("origin entry has no %s resource operation", effect)
		}
		operation := entry.Linear.Operations[index]
		operation.ID, operation.PointID = helperID+":op:resource", helperID+":point:resource"
		operations = append(operations, operation, core.LinearOperation{ID: helperID + ":op:constant", PointID: helperID + ":point:constant", Kind: core.OpConst, TargetID: result, TypeID: helperU64, ConstU64: "0"}, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperU64})
	case "cycle":
		operations = append(operations, core.LinearOperation{ID: helperID + ":op:cycle", PointID: helperID + ":point:cycle", Kind: core.OpCall, SourceID: parameter, TargetID: result, TypeID: helperU64, CalleeID: helperID}, core.LinearOperation{ID: helperID + ":op:return", PointID: helperID + ":point:return", Kind: core.OpReturn, SourceID: result, TypeID: helperU64})
	default:
		t.Fatalf("unknown origin helper effect %q", effect)
	}
	helper := core.Function{ID: helperID, Module: "lib.scan", Name: "phase41_hidden", Parameter: core.Parameter{ID: parameter, Name: "input", Type: "ByteView"}, ReturnType: "U64", EntryPointID: helperID + ":point:entry", ReturnPointID: helperID + ":point:return", Linear: &core.LinearBody{ID: helperID + ":linear", Types: helperTypes, Places: helperPlaces, Operations: operations, Blocks: []core.Block{}, Edges: []core.Edge{}}}
	program.Functions = append(program.Functions, helper)
	target := scan.ID + ":place:phase41-hidden-result"
	scan.Linear.Places = append(scan.Linear.Places, core.Place{ID: target, Name: "hidden_result", TypeID: scanU64Type})
	call := core.LinearOperation{ID: scan.ID + ":op:phase41-hidden-call", PointID: scan.ID + ":point:phase41-hidden-call", Kind: core.OpCall, SourceID: scan.Parameter.ID, TargetID: target, TypeID: scanU64Type, CalleeID: helperID}
	anchor := ""
	for _, operation := range scan.Linear.Operations {
		if operation.Kind == core.OpBranch {
			anchor = operation.ID
			break
		}
		if operation.Kind == core.OpReturn {
			anchor = operation.ID
		}
	}
	if anchor == "" {
		t.Fatal("origin scanner has no return for helper call")
	}
	phase41OriginInsertBefore(t, scan, anchor, call)
}

func phase41OriginMutate(t *testing.T, base core.Program, name string) core.Program {
	t.Helper()
	program := phase41OriginClone(t, base)
	main := phase41OriginFunction(&program, "", "main")
	acquire := phase41OriginFindOperation(main, core.OpForeignCall, func(op core.LinearOperation) bool { return op.Foreign != nil && op.Foreign.Mode == "acquire" })
	borrow := phase41OriginFindOperation(main, core.OpForeignCall, func(op core.LinearOperation) bool { return op.Foreign != nil && op.Foreign.Mode == "borrow" })
	call := phase41OriginFindOperation(main, core.OpCall, nil)
	project := phase41OriginFindOperation(main, core.OpProjectProduct, nil)
	release := phase41OriginFindOperation(main, core.OpRelease, nil)
	write := phase41OriginFindOperation(main, core.OpWriteU64, nil)
	ret := phase41OriginFindOperation(main, core.OpReturn, nil)
	if acquire < 0 || borrow < 0 || call < 0 || project < 0 || release < 0 || ret < 0 {
		t.Fatal("origin Unit route role lookup failed")
	}
	switch name {
	case "forged-unit":
		main.Linear.Operations[ret].TypeID = phase41OriginShapeID(main, "U64")
	case "forged-product-identity":
		main.Linear.Operations[project].ProductID += ":forged"
	case "wrong-projection-source":
		main.Linear.Operations[project].SourceID = main.Parameter.ID
	case "non-u64-projection":
		for index := range main.Linear.Places {
			if main.Linear.Places[index].ID == main.Linear.Operations[project].TargetID {
				main.Linear.Places[index].TypeID = phase41OriginShapeID(main, "ByteView")
				main.Linear.Operations[project].TypeID = main.Linear.Places[index].TypeID
				break
			}
		}
	case "wrong-owner":
		main.Linear.Operations[release].SourceID = main.Linear.Operations[borrow].TargetID
	case "wrong-view":
		main.Linear.Operations[borrow].SourceID = main.Parameter.ID
	case "wrong-release-provenance":
		main.Linear.Operations[release].ReleasesOperationID += ":forged"
	case "early-release":
		moved := main.Linear.Operations[release]
		main.Linear.Operations = append(main.Linear.Operations[:release], main.Linear.Operations[release+1:]...)
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[project+1:], main.Linear.Operations[project:])
		main.Linear.Operations[project] = moved
	case "double-release":
		moved := main.Linear.Operations[release]
		moved.ID += ":duplicate"
		moved.PointID += ":duplicate"
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+1:], main.Linear.Operations[release:])
		main.Linear.Operations[release] = moved
	case "missing-release":
		main.Linear.Operations = append(main.Linear.Operations[:release], main.Linear.Operations[release+1:]...)
	case "post-release-view":
		moved := main.Linear.Operations[borrow]
		main.Linear.Operations = append(main.Linear.Operations[:borrow], main.Linear.Operations[borrow+1:]...)
		release = phase41OriginFindOperation(main, core.OpRelease, nil)
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+2:], main.Linear.Operations[release+1:])
		main.Linear.Operations[release+1] = moved
	case "output-before-release":
		moved := main.Linear.Operations[write]
		main.Linear.Operations = append(main.Linear.Operations[:write], main.Linear.Operations[write+1:]...)
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+1:], main.Linear.Operations[release:])
		main.Linear.Operations[release] = moved
	case "implicit-unit-output":
		main.ReturnType = "U64"
		main.Linear.Operations[ret].TypeID = phase41OriginShapeID(main, "U64")
	case "extra-call":
		moved := main.Linear.Operations[call]
		moved.ID += ":duplicate"
		moved.PointID += ":duplicate"
		main.Linear.Operations = append(main.Linear.Operations[:call+1], append([]core.LinearOperation{moved}, main.Linear.Operations[call+1:]...)...)
	case "entry-branch":
		main.Linear.Blocks = []core.Block{{ID: main.ID + ":block:fake-branch", PointID: main.ID + ":point:fake-branch", Successors: []string{main.ID + ":block:missing"}}}
	case "entry-loop":
		loop := main.ID + ":block:fake-loop"
		main.Linear.Blocks = []core.Block{{ID: loop, PointID: main.ID + ":point:fake-loop", Successors: []string{loop}}}
	case "hidden-direct-write":
		phase41OriginInjectEffect(t, &program, "write", false)
	case "hidden-untaken-branch":
		phase41OriginInjectEffect(t, &program, "write", true)
	case "hidden-transitive-write":
		phase41OriginAddReachableHelper(t, &program, "write")
	case "hidden-resource-effect":
		phase41OriginAddReachableHelper(t, &program, "release")
	case "closure-cycle":
		phase41OriginAddReachableHelper(t, &program, "cycle")
	case "clean", "legacy-u64", "renamed-fields", "closure-work-exact", "closure-work-over":
	case "malformed-before-clone":
	default:
		t.Fatalf("unknown origin Unit mutation %q", name)
	}
	return program
}

func TestPhase41UnitFileOwnerOriginControls(t *testing.T) {
	children := []string{"clean", "legacy-u64", "forged-unit", "forged-product-identity", "wrong-projection-source", "non-u64-projection", "wrong-owner", "wrong-view", "wrong-release-provenance", "early-release", "double-release", "missing-release", "post-release-view", "output-before-release", "implicit-unit-output", "extra-call", "entry-branch", "entry-loop", "hidden-direct-write", "hidden-transitive-write", "hidden-resource-effect", "hidden-untaken-branch", "closure-cycle", "closure-work-exact", "closure-work-over", "malformed-before-clone", "renamed-fields"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate Phase41 origin subject %q", child)
			}
			seen[child] = true
			if child == "malformed-before-clone" {
				fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
				program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields}}}}}}
				cells, code := originvalidate.RawProductCellsForTest(program)
				problems := originvalidate.ValidatePublished(program)
				if cells != 0 || code == "" || len(problems) == 0 || problems[0].Code != "origin.product_limit" || originvalidate.Phase40ProductWorkObservedForTest() != 0 {
					t.Fatalf("malformed origin facts reached index or escaped refusal: cells=%d code=%q observed=%d problems=%+v", cells, code, originvalidate.Phase40ProductWorkObservedForTest(), problems)
				}
				return
			}
			if child == "legacy-u64" {
				checked, err := session.CheckFile(testsupport.ProjectPath("examples", "longest_line", "longest_line.schway"))
				if err != nil || len(checked.Diagnostics) != 0 {
					t.Fatalf("check legacy route: %v %+v", err, checked.Diagnostics)
				}
				if problems := originvalidate.ValidatePublished(checked.Program); len(problems) != 0 {
					t.Fatalf("legacy U64 route refused: %+v", problems)
				}
				return
			}
			base := phase41OriginUnitProgram(t, child == "renamed-fields")
			program := phase41OriginMutate(t, base, child)
			if child == "closure-work-exact" || child == "closure-work-over" {
				problems := originvalidate.ValidatePublished(program)
				if len(problems) != 0 {
					t.Fatalf("baseline Unit origin route refused: %+v", problems)
				}
				observed := originvalidate.Phase40ProductWorkObservedForTest()
				if observed <= 0 {
					t.Fatalf("origin peer charged no closure work: %d", observed)
				}
				limit := observed
				if child == "closure-work-over" {
					limit--
				}
				restore := originvalidate.SetPhase40ProductWorkLimitForTest(limit)
				defer restore()
				problems = originvalidate.ValidatePublished(program)
				if child == "closure-work-exact" && (len(problems) != 0 || originvalidate.Phase40ProductWorkObservedForTest() != observed) {
					t.Fatalf("exact origin closure budget failed: observed=%d want=%d problems=%+v", originvalidate.Phase40ProductWorkObservedForTest(), observed, problems)
				}
				if child == "closure-work-over" && (len(problems) == 0 || problems[0].Code != "origin.product_limit" || originvalidate.Phase40ProductWorkObservedForTest() != observed-1) {
					t.Fatalf("one-less origin closure budget was not reached: observed=%d want=%d problems=%+v", originvalidate.Phase40ProductWorkObservedForTest(), observed-1, problems)
				}
				return
			}
			problems := originvalidate.ValidatePublished(program)
			if child == "clean" || child == "renamed-fields" {
				if len(problems) != 0 {
					t.Fatalf("clean origin Unit route refused: %+v", problems)
				}
				return
			}
			if len(problems) == 0 {
				t.Fatalf("origin peer accepted %s", child)
			}
			if child == "hidden-direct-write" || child == "hidden-transitive-write" || child == "hidden-resource-effect" || child == "hidden-untaken-branch" || child == "closure-cycle" {
				if problems[0].Code != "core.file_bytes_owner_origin" {
					t.Fatalf("origin closure control did not reach its own owner consumer: %+v", problems)
				}
				scan := phase41OriginFunction(&program, "lib.scan", "scan")
				if scan == nil || originvalidate.Phase41FileBytesUnitHelperClosureForTest(program, scan.ID) {
					t.Fatalf("origin peer helper closure accepted %s", child)
				}
				if child == "hidden-transitive-write" {
					missing := phase41OriginClone(t, program)
					missingScan := phase41OriginFunction(&missing, "lib.scan", "scan")
					for index := range missingScan.Linear.Operations {
						if missingScan.Linear.Operations[index].Kind == core.OpCall && missingScan.Linear.Operations[index].CalleeID != scan.ID {
							missingScan.Linear.Operations[index].CalleeID = "s1:lib.scan:function:missing"
							break
						}
					}
					if originvalidate.Phase41FileBytesUnitHelperClosureForTest(missing, missingScan.ID) {
						t.Fatal("origin peer silently dropped a missing helper identity")
					}
				}
				if child == "hidden-resource-effect" {
					for _, effect := range []string{"borrow", "acquire", "release"} {
						resourceProgram := phase41OriginClone(t, base)
						phase41OriginAddReachableHelper(t, &resourceProgram, effect)
						resourceScan := phase41OriginFunction(&resourceProgram, "lib.scan", "scan")
						if resourceScan == nil || originvalidate.Phase41FileBytesUnitHelperClosureForTest(resourceProgram, resourceScan.ID) {
							t.Fatalf("origin peer helper closure accepted hidden %s effect", effect)
						}
					}
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("Phase41 origin child count=%d seen=%d", len(children), len(seen))
	}
}
