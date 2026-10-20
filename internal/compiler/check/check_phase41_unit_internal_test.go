package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/ast"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/modload"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase41CheckUnitFixture(t *testing.T, renamed bool) (ast.Program, core.Program) {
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
			library = strings.ReplaceAll(library, pair[0], pair[1])
		}
		for _, pair := range [][2]string{{"ScanStats", "Packet"}, {"stats.lines", "stats.first"}, {"stats.words", "stats.second"}, {"stats.bytes", "stats.third"}} {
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
	loaded, diagnostics, err := modload.Load(entryPath)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("load checker Unit fixture: err=%v diagnostics=%+v", err, diagnostics)
	}
	checked := Program(loaded.Program)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("checker refused its Unit fixture: %+v", checked.Diagnostics)
	}
	return loaded.Program, checked.Program
}

func phase41CheckClone(t *testing.T, program core.Program) core.Program {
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

func phase41CheckEntry(program *core.Program) *core.Function {
	for index := range program.Functions {
		if program.Functions[index].Module == "" && program.Functions[index].Name == "main" {
			return &program.Functions[index]
		}
	}
	return nil
}

func phase41CheckShape(function *core.Function, name string) string {
	for _, fact := range function.Linear.Types {
		if fact.Shape.Constructor == name {
			return fact.ID
		}
	}
	return ""
}

func phase41CheckOp(function *core.Function, kind core.OperationKind, predicate func(core.LinearOperation) bool) int {
	for index, operation := range function.Linear.Operations {
		if operation.Kind == kind && (predicate == nil || predicate(operation)) {
			return index
		}
	}
	return -1
}

func phase41CheckMutate(t *testing.T, base core.Program, name string) core.Function {
	t.Helper()
	program := phase41CheckClone(t, base)
	main := phase41CheckEntry(&program)
	if main == nil || main.Linear == nil {
		t.Fatal("checked Unit route has no linear main")
	}
	ops := main.Linear.Operations
	acquire := phase41CheckOp(main, core.OpForeignCall, func(op core.LinearOperation) bool { return op.Foreign != nil && op.Foreign.Mode == "acquire" })
	borrow := phase41CheckOp(main, core.OpForeignCall, func(op core.LinearOperation) bool { return op.Foreign != nil && op.Foreign.Mode == "borrow" })
	call := phase41CheckOp(main, core.OpCall, nil)
	release := phase41CheckOp(main, core.OpRelease, nil)
	ret := phase41CheckOp(main, core.OpReturn, nil)
	project := phase41CheckOp(main, core.OpProjectProduct, nil)
	write := phase41CheckOp(main, core.OpWriteU64, nil)
	if acquire < 0 || borrow < 0 || call < 0 || release < 0 || ret < 0 || project < 0 || write < 0 {
		t.Fatalf("checked Unit roles missing: acquire=%d borrow=%d call=%d release=%d ret=%d project=%d write=%d", acquire, borrow, call, release, ret, project, write)
	}
	switch name {
	case "forged-unit":
		main.ReturnType = "U64"
	case "forged-product-identity":
		main.Linear.Operations[project].ProductID += ":forged"
	case "wrong-projection-source":
		main.Linear.Operations[project].SourceID = main.Parameter.ID
	case "non-u64-projection":
		for index := range main.Linear.Places {
			if main.Linear.Places[index].ID == ops[project].TargetID {
				main.Linear.Places[index].TypeID = phase41CheckShape(main, "ByteView")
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
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[project+1:], main.Linear.Operations[project:])
		main.Linear.Operations[project] = moved
	case "output-before-release":
		moved := main.Linear.Operations[write]
		main.Linear.Operations = append(main.Linear.Operations[:write], main.Linear.Operations[write+1:]...)
		release = phase41CheckOp(main, core.OpRelease, nil)
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+1:], main.Linear.Operations[release:])
		main.Linear.Operations[release] = moved
	case "double-release":
		duplicate := main.Linear.Operations[release]
		duplicate.ID += ":duplicate"
		duplicate.PointID += ":duplicate"
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[release+1:], main.Linear.Operations[release:])
		main.Linear.Operations[release] = duplicate
	case "missing-release":
		main.Linear.Operations = append(main.Linear.Operations[:release], main.Linear.Operations[release+1:]...)
	case "post-release-view":
		moved := main.Linear.Operations[borrow]
		main.Linear.Operations = append(main.Linear.Operations[:borrow], main.Linear.Operations[borrow+1:]...)
		release = phase41CheckOp(main, core.OpRelease, nil)
		insert := release + 1
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[insert+1:], main.Linear.Operations[insert:])
		main.Linear.Operations[insert] = moved
	case "implicit-unit-output":
		main.Linear.Operations[ret].SourceID = ops[project].TargetID
		main.Linear.Operations[ret].TypeID = phase41CheckShape(main, "U64")
	case "extra-call":
		duplicate := main.Linear.Operations[call]
		duplicate.ID += ":duplicate"
		duplicate.PointID += ":duplicate"
		main.Linear.Operations = append(main.Linear.Operations, core.LinearOperation{})
		copy(main.Linear.Operations[call+1:], main.Linear.Operations[call:])
		main.Linear.Operations[call+1] = duplicate
	case "entry-branch":
		main.Linear.Blocks = []core.Block{{ID: main.ID + ":branch", Successors: []string{main.ID + ":missing"}}}
	case "entry-loop":
		loop := main.ID + ":loop"
		main.Linear.Blocks = []core.Block{{ID: loop, Successors: []string{loop}}}
	case "clean", "hidden-direct-write", "hidden-transitive-write", "hidden-resource-effect", "hidden-untaken-branch", "closure-cycle", "closure-work-exact", "closure-work-over", "malformed-before-clone", "renamed-fields":
	default:
		t.Fatalf("unknown checker Unit mutation %q", name)
	}
	return *main
}

func phase41CheckClosureProgram(t *testing.T, name string) (ast.Program, int, string) {
	t.Helper()
	program, _ := phase41CheckUnitFixture(t, false)
	scanIndex := -1
	for index := range program.Funcs {
		if program.Funcs[index].Module == "lib.scan" && program.Funcs[index].Name == "scan" {
			scanIndex = index
			break
		}
	}
	if scanIndex < 0 || program.Funcs[scanIndex].Body.Linear == nil {
		t.Fatal("loaded source has no linear scanner")
	}
	function := &program.Funcs[scanIndex]
	unit := ast.FuncDecl{Module: "lib.scan", Name: "phase41_hidden", Parameter: ast.Parameter{Name: "input", Type: ast.TypeRef{Constructor: "U64"}}, ReturnType: ast.TypeRef{Constructor: "U64"}, Body: ast.Body{Linear: &ast.LinearBody{Result: "input"}}}
	callHidden := func() {
		program.Funcs[scanIndex].Body.Linear.Bindings = append(program.Funcs[scanIndex].Body.Linear.Bindings, ast.Binding{Name: "hidden_result", RHS: ast.RHS{Kind: "call", Callee: unit.Name}})
	}
	switch name {
	case "hidden-direct-write":
		function.Body.Linear.Statements = append(function.Body.Linear.Statements, ast.Statement{Kind: "write_newline"})
	case "hidden-transitive-write":
		unit.Body.Linear.Statements = []ast.Statement{{Kind: "write_newline"}}
		program.Funcs = append(program.Funcs, unit)
		callHidden()
		// An unresolved reachable edge is refused independently of the
		// hidden effect above; no call name may disappear from the walk.
		unresolved := program
		unresolved.Funcs[scanIndex].Body.Linear.Bindings = append(append([]ast.Binding(nil), function.Body.Linear.Bindings...), ast.Binding{RHS: ast.RHS{Kind: "call", Callee: "phase41_missing"}})
		if _, missing := checkPreReleaseHelperClosure(unresolved, buildScopedCalleeContracts(unresolved), "", semanticID("lib.scan", "fn", "scan")); missing == "" {
			t.Fatal("missing reachable helper was silently dropped")
		}
	case "hidden-resource-effect":
		for _, kind := range []string{"take", "borrow", "borrow_mut", "try_call"} {
			mutated := program
			mutated.Funcs[scanIndex].Body.Linear.Bindings = append(append([]ast.Binding(nil), function.Body.Linear.Bindings...), ast.Binding{RHS: ast.RHS{Kind: kind}})
			scopes := buildScopedCalleeContracts(mutated)
			_, problem := checkPreReleaseHelperClosure(mutated, scopes, "", semanticID("lib.scan", "fn", "scan"))
			if problem == "" {
				t.Fatalf("reachable %s resource operation escaped checker closure", kind)
			}
		}
		return program, 0, ""
	case "hidden-untaken-branch":
		function.Body.Linear.Statements = append(function.Body.Linear.Statements, ast.Statement{Kind: "if", Expr: &ast.Expr{Kind: "number", Value: "0"}, Then: []ast.Statement{{Kind: "write_text"}}})
	case "closure-cycle":
		unit.Body.Linear.Bindings = []ast.Binding{{RHS: ast.RHS{Kind: "call", Callee: unit.Name}}}
		program.Funcs = append(program.Funcs, unit)
		callHidden()
	case "closure-work-exact", "closure-work-over", "clean":
	case "malformed-before-clone":
		program = ast.Program{Module: "phase41.malformed", Records: []ast.RecordDecl{{Module: "phase41.malformed", Name: "Oversized", Fields: make([]ast.RecordField, core.MaxProductSourceCells+1)}}}
		return program, 0, ""
	default:
		t.Fatalf("unknown checker closure child %q", name)
	}
	scopes := buildScopedCalleeContracts(program)
	work, problem := checkPreReleaseHelperClosure(program, scopes, "", semanticID("lib.scan", "fn", "scan"))
	if name == "clean" {
		if problem != "" || work <= 0 {
			t.Fatalf("checker clean closure refused or uncharged: work=%d problem=%q", work, problem)
		}
	}
	if name != "clean" && name != "closure-work-exact" && name != "closure-work-over" && problem == "" {
		t.Fatalf("checker closure accepted hidden effect %q", name)
	}
	return program, work, problem
}

func TestPhase41UnitFileOwnerRoute(t *testing.T) {
	children := []string{"clean", "legacy-u64", "forged-unit", "forged-product-identity", "wrong-projection-source", "non-u64-projection", "wrong-owner", "wrong-view", "wrong-release-provenance", "early-release", "double-release", "missing-release", "post-release-view", "output-before-release", "implicit-unit-output", "extra-call", "entry-branch", "entry-loop", "hidden-direct-write", "hidden-transitive-write", "hidden-resource-effect", "hidden-untaken-branch", "closure-cycle", "closure-work-exact", "closure-work-over", "malformed-before-clone", "renamed-fields"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate checker Unit child %q", child)
			}
			seen[child] = true
			if child == "legacy-u64" {
				loaded, diagnostics, err := modload.Load(testsupport.ProjectPath("examples", "longest_line", "longest_line.schway"))
				if err != nil || len(diagnostics) != 0 || len(Program(loaded.Program).Diagnostics) != 0 {
					t.Fatalf("legacy U64 source refused: err=%v load=%+v check=%+v", err, diagnostics, Program(loaded.Program).Diagnostics)
				}
				return
			}
			if child == "malformed-before-clone" {
				program, _, _ := phase41CheckClosureProgram(t, child)
				result := Program(program)
				if len(result.Diagnostics) == 0 || result.Diagnostics[0].Code != "check.product_limit" {
					t.Fatalf("oversized raw source cells escaped the checker's preflight: %+v", result.Diagnostics)
				}
				return
			}
			if child == "closure-work-exact" || child == "closure-work-over" || strings.HasPrefix(child, "hidden-") || child == "closure-cycle" {
				program, work, problem := phase41CheckClosureProgram(t, child)
				if child == "closure-work-exact" || child == "closure-work-over" {
					if work <= 0 || problem != "" {
						t.Fatalf("clean closure baseline failed: work=%d problem=%q", work, problem)
					}
					limit := work
					if child == "closure-work-over" {
						limit--
					}
					previousLimit := phase41PreReleaseClosureWorkLimitForTest
					phase41PreReleaseClosureWorkLimitForTest = limit
					t.Cleanup(func() { phase41PreReleaseClosureWorkLimitForTest = previousLimit })
					observed, boundedProblem := checkPreReleaseHelperClosure(program, buildScopedCalleeContracts(program), "", semanticID("lib.scan", "fn", "scan"))
					phase41PreReleaseClosureWorkLimitForTest = previousLimit
					if child == "closure-work-exact" && (boundedProblem != "" || observed != work) {
						t.Fatalf("exact closure budget failed: observed=%d want=%d problem=%q", observed, work, boundedProblem)
					}
					if child == "closure-work-over" && (boundedProblem == "" || observed != work-1) {
						t.Fatalf("one-less closure budget did not stop before the next operation: observed=%d want=%d problem=%q", observed, work-1, boundedProblem)
					}
					return
				}
				return
			}
			_, program := phase41CheckUnitFixture(t, child == "renamed-fields")
			function := phase41CheckMutate(t, program, child)
			diagnostics := checkFileBytesOwnerPostAssembly(function)
			if child == "clean" || child == "renamed-fields" {
				if len(diagnostics) != 0 {
					t.Fatalf("checker local clean route failed: %+v", diagnostics)
				}
				return
			}
			if len(diagnostics) == 0 || !strings.HasPrefix(diagnostics[0].Code, "check.file_bytes_owner_") && diagnostics[0].Code != "check.release_while_view_live" {
				t.Fatalf("checker local refusal evidence absent for %s: %+v", child, diagnostics)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("checker Unit children=%d seen=%d", len(children), len(seen))
	}

	t.Run("projection-write-work-exact", func(t *testing.T) {
		loaded, _ := phase41CheckUnitFixture(t, false)
		main := loaded.Funcs[0]
		for _, function := range loaded.Funcs {
			if function.Module == "" && function.Name == "main" {
				main = function
			}
		}
		count := len(main.Body.Linear.Bindings) + len(main.Body.Linear.Statements)
		previous := phase41UnitEntryWorkLimitForTest
		phase41UnitEntryWorkLimitForTest = count
		exact := Program(loaded)
		phase41UnitEntryWorkLimitForTest = count - 1
		over := Program(loaded)
		phase41UnitEntryWorkLimitForTest = previous
		if len(exact.Diagnostics) != 0 || len(over.Diagnostics) == 0 || over.Diagnostics[0].Code != "check.scalar_analysis_limit" {
			t.Fatalf("checker projection/write boundary mismatch: exact=%+v over=%+v count=%d", exact.Diagnostics, over.Diagnostics, count)
		}
	})
}
