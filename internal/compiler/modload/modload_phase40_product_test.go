package modload

import (
	"fmt"
	"path"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

const phase40CountsModule = `module lib.counts

export {
  type Count
  fn make_count
}

record Count {
  value: U64
}

fn make_count(input: U64) -> Count {
  let count = Count { value: input }
  count
}
`

func phase40NormalizeImports(imports string) string {
	var normalized strings.Builder
	for _, line := range strings.Split(imports, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "import ") || !strings.Contains(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
			normalized.WriteString(line + "\n")
			continue
		}
		before, after, _ := strings.Cut(trimmed, "{")
		module := strings.TrimSpace(strings.TrimPrefix(before, "import "))
		items := strings.TrimSpace(strings.TrimSuffix(after, "}"))
		fmt.Fprintf(&normalized, "import %s {\n", module)
		fields := strings.Fields(items)
		for index := 0; index+1 < len(fields); index += 2 {
			fmt.Fprintf(&normalized, "  %s %s\n", fields[index], fields[index+1])
		}
		normalized.WriteString("}\n")
	}
	return normalized.String()
}

func phase40CountEntry(imports, body string) string {
	return "module app.main\n\n" + phase40NormalizeImports(imports) + "\nexport {\n  fn main\n}\n\nfn main(input: U64) -> U64 {\n" + body + "\n}\n"
}

func phase40Load(t *testing.T, entry string, files map[string]string) (Set, []diagnostic.Diagnostic) {
	t.Helper()
	fsys := newFakeFileSystem()
	index := 10
	for name, content := range files {
		parent := path.Dir(name)
		if parent != "." {
			current := ""
			for _, segment := range strings.Split(parent, "/") {
				if current == "" {
					current = segment
				} else {
					current += "/" + segment
				}
				if _, exists := fsys.entries[current]; !exists {
					fsys.addDir(current, index)
					index++
				}
			}
		}
		fsys.addFile(name, content, index)
		index++
	}
	parsed := syntax.Parse([]byte(entry))
	if len(parsed.Diagnostics) != 0 {
		t.Fatalf("entry fixture failed to parse: %+v\n%s", parsed.Diagnostics, entry)
	}
	entryModule := parsedModule{program: parsed.Program, tree: parsed.Tree, source: Source{Bytes: []byte(entry)}}
	set, diagnostics := loadGraph(entryModule, nil, newFakeResolver(fsys))
	return set, diagnostics
}

func phase40CheckSources(t *testing.T, entry string, files map[string]string) check.Result {
	t.Helper()
	set, diagnostics := phase40Load(t, entry, files)
	if len(diagnostics) != 0 {
		t.Fatalf("module load: %+v", diagnostics)
	}
	return check.Program(set.Program)
}

func phase40MergeBudgetFixture(t *testing.T, cells, declarations int) (string, map[string]string) {
	t.Helper()
	const moduleCount = 16
	var entry strings.Builder
	entry.WriteString("module app.main\n")
	files := make(map[string]string, moduleCount)
	cellRemaining, declarationRemaining := cells, declarations
	entry.WriteString("\n")
	for moduleIndex := 1; moduleIndex < moduleCount; moduleIndex++ {
		fmt.Fprintf(&entry, "import m%d {\n  fn unused%d\n}\n", moduleIndex, moduleIndex)
	}
	entry.WriteString("\nexport {}\n")
	totalRecords := declarations
	if cells > 0 {
		totalRecords = 1024
	}
	createdRecords := 0
	for moduleIndex := 0; moduleIndex < moduleCount; moduleIndex++ {
		var library strings.Builder
		if moduleIndex > 0 {
			fmt.Fprintf(&library, "module m%d\n\nexport {}\n", moduleIndex)
		}
		modulesLeft := moduleCount - moduleIndex
		remainingRecords := totalRecords - createdRecords
		moduleRecords := (remainingRecords + modulesLeft - 1) / modulesLeft
		for recordIndex := 0; recordIndex < moduleRecords; recordIndex++ {
			width := 1
			if cells > 0 {
				contribution := cellRemaining / remainingRecords
				if cellRemaining%remainingRecords > 0 {
					contribution++
				}
				width = contribution - 1
				cellRemaining -= contribution
			}
			recordName := fmt.Sprintf("R%d_%d", moduleIndex, recordIndex)
			fmt.Fprintf(&library, "\nrecord %s {", recordName)
			for field := 0; field < width; field++ {
				fmt.Fprintf(&library, " f%d: U64", field)
			}
			library.WriteString(" }\n")
			createdRecords++
			if cells == 0 {
				declarationRemaining--
			}
			remainingRecords--
		}
		if moduleIndex == 0 {
			entry.WriteString(library.String())
		} else {
			files[fmt.Sprintf("m%d.schway", moduleIndex)] = library.String()
		}
	}
	return entry.String(), files
}

func phase40Loaded(t *testing.T, entry string, files map[string]string) (Set, []string) {
	t.Helper()
	set, diagnostics := phase40Load(t, entry, files)
	var codes []string
	for _, diagnostic := range diagnostics {
		codes = append(codes, diagnostic.Code)
	}
	return set, codes
}

func TestPhase40ProductTypeImportIdentityAndMergedLimits(t *testing.T) {
	children := []string{
		"explicit-type-and-fn-import", "fn-only-missing-type", "type-only-construction", "type-only-function-refused",
		"type-not-exported", "exported-type-missing-declaration", "duplicate-import-collision", "duplicate-declaration",
		"local-import-collision", "same-name-equal-shape-distinct-module", "mismatched-definition-identity", "re-export-refused",
		"canonical-module-order", "independent-import-causes", "merged-cell-limit-N", "merged-cell-limit-N-plus-one",
		"merged-declaration-limit-N", "merged-declaration-limit-N-plus-one", "merged-off-by-one-mutant",
	}
	seen := map[string]bool{}
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate imported-type subject %q", name)
		}
		seen[name] = true
	}
	validEntry := "import lib.counts { type Count fn make_count }"
	validBody := "let made = make_count(input)\nlet answer = made.value\nanswer"
	files := map[string]string{"lib/counts.schway": phase40CountsModule}
	run("explicit-type-and-fn-import", func(t *testing.T) {
		got := phase40CheckSources(t, phase40CountEntry(validEntry, validBody), files)
		if len(got.Diagnostics) != 0 || len(got.Program.TypeImports) != 1 || got.Program.TypeImports[0].TypeID != "s1:lib.counts:record:Count" {
			t.Fatalf("explicit imports: TypeImports=%+v diagnostics=%+v", got.Program.TypeImports, got.Diagnostics)
		}
	})
	run("fn-only-missing-type", func(t *testing.T) {
		got := phase40CheckSources(t, phase40CountEntry("import lib.counts { fn make_count }", validBody), files)
		if !phase40CheckHasCode(got.Diagnostics, "module.product_type_import") {
			t.Fatalf("function-only product result diagnostics=%+v", got.Diagnostics)
		}
	})
	run("type-only-construction", func(t *testing.T) {
		got := phase40CheckSources(t, phase40CountEntry("import lib.counts { type Count }", "let item = Count { value: input }\nlet answer = item.value\nanswer"), files)
		if len(got.Diagnostics) != 0 || len(got.Program.Imports) != 0 || len(got.Program.TypeImports) != 1 {
			t.Fatalf("type-only construction: imports=%+v type_imports=%+v diagnostics=%+v", got.Program.Imports, got.Program.TypeImports, got.Diagnostics)
		}
	})
	run("type-only-function-refused", func(t *testing.T) {
		got := phase40CheckSources(t, phase40CountEntry("import lib.counts { type Count }", validBody), files)
		if !phase40CheckHasCode(got.Diagnostics, "check.call_target_unknown") {
			t.Fatalf("type-only function call diagnostics=%+v", got.Diagnostics)
		}
	})
	run("type-not-exported", func(t *testing.T) {
		library := strings.Replace(phase40CountsModule, "  type Count\n", "", 1)
		got := phase40CheckSources(t, phase40CountEntry("import lib.counts { type Count }", "let item = Count { value: input }\nlet answer = item.value\nanswer"), map[string]string{"lib/counts.schway": library})
		if !phase40CheckHasCode(got.Diagnostics, "module.not_exported") {
			t.Fatalf("hidden type diagnostics=%+v", got.Diagnostics)
		}
	})
	run("exported-type-missing-declaration", func(t *testing.T) {
		library := "module lib.counts\nexport { type Ghost }\nfn make_count(input: U64) -> U64 { input }\n"
		got := phase40CheckSources(t, phase40CountEntry("import lib.counts { type Ghost }", "input"), map[string]string{"lib/counts.schway": library})
		if !phase40CheckHasCode(got.Diagnostics, "module.product_type_import") {
			t.Fatalf("undeclared exported type diagnostics=%+v", got.Diagnostics)
		}
	})
	run("duplicate-import-collision", func(t *testing.T) {
		entry := "import alpha { type Count }\nimport beta { type Count }"
		files := map[string]string{
			"alpha.schway": "module alpha\nexport { type Count }\nrecord Count { value: U64 }\n",
			"beta.schway":  "module beta\nexport { type Count }\nrecord Count { value: U64 }\n",
		}
		got := phase40CheckSources(t, phase40CountEntry(entry, "let item = Count { value: input }\nlet answer = item.value\nanswer"), files)
		if !phase40CheckHasCode(got.Diagnostics, "module.product_type_collision") {
			t.Fatalf("ambiguous type diagnostics=%+v", got.Diagnostics)
		}
	})
	run("duplicate-declaration", func(t *testing.T) {
		library := "module lib.counts\nexport { type Count }\nrecord Count { value: U64 }\nrecord Count { other: U64 }\n"
		got := phase40CheckSources(t, phase40CountEntry("import lib.counts { type Count }", "input"), map[string]string{"lib/counts.schway": library})
		if !phase40CheckHasCode(got.Diagnostics, "check.product_identity") {
			t.Fatalf("duplicate declaration diagnostics=%+v", got.Diagnostics)
		}
	})
	run("local-import-collision", func(t *testing.T) {
		entry := "import lib.counts { type Count }"
		source := "module app.main\n" + entry + "\nexport { fn main }\nrecord Count { value: U64 }\nfn main(input: U64) -> U64 { input }\n"
		got := phase40CheckSources(t, source, map[string]string{"lib/counts.schway": phase40CountsModule})
		if !phase40CheckHasCode(got.Diagnostics, "module.product_type_collision") {
			t.Fatalf("local type/import collision diagnostics=%+v", got.Diagnostics)
		}
	})
	run("same-name-equal-shape-distinct-module", func(t *testing.T) {
		one := phase40CheckSources(t, phase40CountEntry("import alpha { type Count }", "let item = Count { value: input }\nlet answer = item.value\nanswer"), map[string]string{"alpha.schway": "module alpha\nexport { type Count }\nrecord Count { value: U64 }\n"})
		two := phase40CheckSources(t, phase40CountEntry("import beta { type Count }", "let item = Count { value: input }\nlet answer = item.value\nanswer"), map[string]string{"beta.schway": "module beta\nexport { type Count }\nrecord Count { value: U64 }\n"})
		if len(one.Diagnostics) != 0 || len(two.Diagnostics) != 0 || one.Program.ProductTypes[0].ID == two.Program.ProductTypes[0].ID {
			t.Fatalf("same shape identities one=%+v two=%+v diagnostics=%+v/%+v", one.Program.ProductTypes, two.Program.ProductTypes, one.Diagnostics, two.Diagnostics)
		}
	})
	run("mismatched-definition-identity", func(t *testing.T) {
		entry := "import alpha { type Count }\nimport beta { fn make_count }"
		files := map[string]string{
			"alpha.schway": "module alpha\nexport { type Count }\nrecord Count { value: U64 }\n",
			"beta.schway":  strings.Replace(phase40CountsModule, "module lib.counts", "module beta", 1),
		}
		got := phase40CheckSources(t, phase40CountEntry(entry, validBody), files)
		if !phase40CheckHasCode(got.Diagnostics, "module.product_type_identity") {
			t.Fatalf("mismatched nominal call diagnostics=%+v", got.Diagnostics)
		}
	})
	run("re-export-refused", func(t *testing.T) {
		entry := "import relay { type Count }"
		files := map[string]string{
			"relay.schway":      "module relay\nimport lib.counts { type Count }\nexport { type Count }\nfn unused(input: U64) -> U64 { input }\n",
			"lib/counts.schway": phase40CountsModule,
		}
		got := phase40CheckSources(t, phase40CountEntry(entry, "let item = Count { value: input }\nlet answer = item.value\nanswer"), files)
		if !phase40CheckHasCode(got.Diagnostics, "module.product_type_import") {
			t.Fatalf("type re-export diagnostics=%+v", got.Diagnostics)
		}
	})
	run("canonical-module-order", func(t *testing.T) {
		entry := "import beta { type B }\nimport alpha { type A }"
		files := map[string]string{"alpha.schway": "module alpha\nexport { type A }\nrecord A { value: U64 }\n", "beta.schway": "module beta\nexport { type B }\nrecord B { value: U64 }\n"}
		set, codes := phase40Loaded(t, "module app.main\n\n"+phase40NormalizeImports(entry)+"\nexport {}\n", files)
		if len(codes) != 0 || len(set.Program.Records) != 2 || set.Program.Records[0].Module != "alpha" || set.Program.Records[1].Module != "beta" {
			t.Fatalf("canonical merged records=%+v diagnostics=%v", set.Program.Records, codes)
		}
	})
	run("independent-import-causes", func(t *testing.T) {
		entry := "import lib.counts { type Ghost fn missing }"
		library := "module lib.counts\n\nexport {\n  type Ghost\n  fn make_count\n}\n\nrecord Count { value: U64 }\n\nfn make_count(input: U64) -> U64 {\n  input\n}\n"
		got := phase40CheckSources(t, phase40CountEntry(entry, "input"), map[string]string{"lib/counts.schway": library})
		if !phase40CheckHasCode(got.Diagnostics, "module.not_exported") || !phase40CheckHasCode(got.Diagnostics, "module.product_type_import") || len(got.Diagnostics) < 2 {
			t.Fatalf("independent import causes=%+v", got.Diagnostics)
		}
	})
	run("merged-cell-limit-N", func(t *testing.T) {
		entry, files := phase40MergeBudgetFixture(t, 65536, 0)
		_, codes := phase40Loaded(t, entry, files)
		if phase40HasCode(codes, "module.product_cell_limit") {
			t.Fatalf("exact merged product-cell limit refused: %v", codes)
		}
	})
	run("merged-cell-limit-N-plus-one", func(t *testing.T) {
		entry, files := phase40MergeBudgetFixture(t, 65537, 0)
		_, codes := phase40Loaded(t, entry, files)
		if !phase40HasCode(codes, "module.product_cell_limit") {
			t.Fatalf("over-limit merged product cells were not refused: %v", codes)
		}
	})
	run("merged-declaration-limit-N", func(t *testing.T) {
		entry, files := phase40MergeBudgetFixture(t, 0, 4096)
		_, codes := phase40Loaded(t, entry, files)
		if phase40HasCode(codes, "module.program_limit") {
			t.Fatalf("exact merged declaration limit refused: %v", codes)
		}
	})
	run("merged-declaration-limit-N-plus-one", func(t *testing.T) {
		entry, files := phase40MergeBudgetFixture(t, 0, 4097)
		_, codes := phase40Loaded(t, entry, files)
		if !phase40HasCode(codes, "module.program_limit") {
			t.Fatalf("over-limit merged declarations not refused: %v", codes)
		}
	})
	run("merged-off-by-one-mutant", func(t *testing.T) {
		entry, files := phase40MergeBudgetFixture(t, 65536, 0)
		mergeProductCellLimitOffByOneForTest = true
		defer func() { mergeProductCellLimitOffByOneForTest = false }()
		_, codes := phase40Loaded(t, entry, files)
		if !phase40HasCode(codes, "module.product_cell_limit") {
			t.Fatalf("mutant did not refuse exact merged-cell N: %v", codes)
		}
	})
	if len(seen) != len(children) {
		t.Fatalf("children executed=%d want=%d", len(seen), len(children))
	}
	for _, name := range children {
		if !seen[name] {
			t.Errorf("missing imported-type subject %q", name)
		}
	}
}

func TestPhase40ProductVisibleTypeNamespace(t *testing.T) {
	children := []string{
		"record-before-data-match-body", "data-before-record-product-body", "imported-product-collides-with-local-data",
		"same-name-in-distinct-modules-not-simultaneously-visible",
		"reserved-Byte", "reserved-U64", "reserved-Bool", "reserved-PathToken", "reserved-Unit", "reserved-Buffer",
		"reserved-ByteView", "reserved-FileByteOwner", "reserved-FixtureBytes", "reserved-FileBytes",
		"structural-Box-name-remains-available", "structural-Pair-name-remains-available",
	}
	seen := map[string]bool{}
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate visible-type namespace subject %q", name)
		}
		seen[name] = true
	}
	assertLocalCollision := func(t *testing.T, source string) {
		t.Helper()
		result := phase40CheckSources(t, source, nil)
		if len(result.Diagnostics) != 1 {
			t.Fatalf("record/data collision diagnostics=%+v, want exactly one refusal", result.Diagnostics)
		}
		problem := result.Diagnostics[0]
		start := strings.Index(source, "record Count") + len("record ")
		if problem.Code != "check.product_identity" || problem.Primary.Start != start || problem.Primary.End != start+len("Count") || problem.Unit != "app.main" {
			t.Fatalf("record/data collision diagnostic=%+v, want stable check.product_identity at record name [%d:%d] in app.main", problem, start, start+len("Count"))
		}
		if !strings.Contains(problem.Message, "Count") || !strings.Contains(problem.Message, "data") || len(problem.Repairs) != 0 {
			t.Fatalf("record/data diagnostic must identify the conflicting type without a semantic repair: %+v", problem)
		}
	}
	for _, child := range children {
		child := child
		run(child, func(t *testing.T) {
			switch child {
			case "record-before-data-match-body":
				assertLocalCollision(t, "module app.main\nexport {}\nrecord Count { value: U64 }\ndata Count =\n  | Off\n  | On\nfn toggle(value: Count) -> Count {\n  match value {\n    Off => On\n    On => Off\n  }\n}\n")
			case "data-before-record-product-body":
				assertLocalCollision(t, "module app.main\nexport {}\ndata Count =\n  | Off\n  | On\nrecord Count { value: U64 }\nfn make(input: U64) -> Count { let count = Count { value: input } count }\n")
			case "imported-product-collides-with-local-data":
				source := "module app.main\nimport lib.counts { type Count }\nexport {}\ndata Count =\n  | Off\n  | On\nfn main(input: U64) -> U64 { input }\n"
				result := phase40CheckSources(t, source, map[string]string{
					"lib/counts.schway": "module lib.counts\nexport { type Count }\nrecord Count { value: U64 }\n",
				})
				if len(result.Diagnostics) != 1 {
					t.Fatalf("import/local-data collision diagnostics=%+v, want one refusal", result.Diagnostics)
				}
				problem := result.Diagnostics[0]
				parsed := syntax.Parse([]byte(source))
				if len(parsed.Diagnostics) != 0 || len(parsed.Program.Imports) != 1 || len(parsed.Program.Imports[0].Items) != 1 {
					t.Fatalf("import collision span fixture parse: %+v", parsed.Diagnostics)
				}
				itemSpan := parsed.Program.Imports[0].Items[0].Span
				if problem.Code != "module.product_type_collision" || problem.Primary != itemSpan || problem.Unit != "" {
					t.Fatalf("import/local-data diagnostic=%+v, want module.product_type_collision at import item %+v in the entry unit", problem, itemSpan)
				}
				if !strings.Contains(problem.Message, "Count") || len(problem.Repairs) != 0 {
					t.Fatalf("import/local-data diagnostic lacks its visible type or adds a semantic repair: %+v", problem)
				}
			case "same-name-in-distinct-modules-not-simultaneously-visible":
				source := "module app.main\nimport alpha { type Count }\nimport beta { fn helper }\nexport { fn main }\nfn main(input: U64) -> U64 { let item = Count { value: input } let value = item.value let answer = helper(value) answer }\n"
				result := phase40CheckSources(t, source, map[string]string{
					"alpha.schway": "module alpha\nexport { type Count }\nrecord Count { value: U64 }\n",
					"beta.schway":  "module beta\nexport { fn helper }\nrecord Count { amount: U64 }\nfn helper(input: U64) -> U64 { input }\n",
				})
				if len(result.Diagnostics) != 0 || len(result.Program.ProductTypes) != 2 || len(result.Program.TypeImports) != 1 {
					t.Fatalf("separate-unit same-name products: types=%+v imports=%+v diagnostics=%+v", result.Program.ProductTypes, result.Program.TypeImports, result.Diagnostics)
				}
				if result.Program.TypeImports[0].Module != "alpha" || result.Program.TypeImports[0].Name != "Count" {
					t.Fatalf("entry visible type import=%+v, want only alpha.Count", result.Program.TypeImports)
				}
				if result.Program.ProductTypes[0].ID == result.Program.ProductTypes[1].ID {
					t.Fatalf("same-spelled product declarations lost defining-module identity: %+v", result.Program.ProductTypes)
				}
			case "structural-Box-name-remains-available", "structural-Pair-name-remains-available":
				name := strings.TrimPrefix(child, "structural-")
				name = strings.TrimSuffix(name, "-name-remains-available")
				source := "module phase40.structural_names\nexport {}\nrecord " + name + " { value: U64 }\nfn main(input: U64) -> U64 { input }\n"
				result := phase40CheckSources(t, source, nil)
				if len(result.Diagnostics) != 0 || len(result.Program.ProductTypes) != 1 || result.Program.ProductTypes[0].Name != name {
					t.Fatalf("structural helper spelling %q was incorrectly reserved as a record name: types=%+v diagnostics=%+v", name, result.Program.ProductTypes, result.Diagnostics)
				}
			default:
				name := strings.TrimPrefix(child, "reserved-")
				source := "module phase40.reserved\nexport {}\nrecord " + name + " { value: U64 }\nfn main(input: U64) -> U64 { input }\n"
				parsed := syntax.Parse([]byte(source))
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("reserved-name source parse: %+v", parsed.Diagnostics)
				}
				result := check.Program(parsed.Program)
				if len(result.Diagnostics) != 1 {
					t.Fatalf("reserved type name %q diagnostics=%+v, want one refusal", name, result.Diagnostics)
				}
				problem := result.Diagnostics[0]
				start := strings.Index(source, "record "+name) + len("record ")
				if problem.Code != "check.product_identity" || problem.Primary.Start != start || problem.Primary.End != start+len(name) {
					t.Fatalf("reserved type name %q diagnostic=%+v, want stable product-identity refusal at declaration name [%d:%d]", name, problem, start, start+len(name))
				}
				if !strings.Contains(problem.Message, name) || !strings.Contains(problem.Message, "reserved") || len(problem.Repairs) != 0 {
					t.Fatalf("reserved type name %q diagnostic lacks its reason or adds a semantic repair: %+v", name, problem)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("visible-type namespace subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40CheckHasCode(diagnostics []diagnostic.Diagnostic, wanted string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == wanted {
			return true
		}
	}
	return false
}

func phase40HasCode(codes []string, wanted string) bool {
	for _, code := range codes {
		if code == wanted {
			return true
		}
	}
	return false
}
