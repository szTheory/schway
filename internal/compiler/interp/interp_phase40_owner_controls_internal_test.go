package interp

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
)

func TestPhase40ProductInterpreterOwnerControls(t *testing.T) {
	children := []string{
		"valid-route", "early-release", "double-release", "missing-release", "projection-after-release", "forged-product-identity",
		"forged-field-mapping", "wrong-view-owner", "authority-escape", "unsupported-interleaving", "pure-product-not-file-authority",
		"Unit-entry-refused", "product-parameter-refused", "route-guard-fault-reached", "concurrent-independent-file-runs",
	}
	fixture := phase40productfixture.NewPhase40ProductOwnerFixture(t)
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate interpreter product-owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "valid-route":
				function, ok := findFunction(fixture.Program, "main")
				if !ok {
					t.Fatal("fixture has no main entry")
				}
				if _, err := validateFileApplicationEntry(fixture.Program, function); err != nil {
					t.Fatalf("interpreter peer refused product-owner route: %v", err)
				}
			case "pure-product-not-file-authority":
				program := phase40productfixture.NewPhase40PureProductProgram(t)
				function, ok := findFunction(program, "main")
				if !ok {
					t.Fatal("pure product fixture has no main")
				}
				if _, err := validateFileApplicationEntry(program, function); err == nil {
					t.Fatal("pure product return acquired file-application authority")
				}
			case "route-guard-fault-reached":
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "forged-product-identity")
				function, _ := findFunction(program, "main")
				_, normalErr := validateFileApplicationEntry(program, function)
				if normalErr == nil {
					t.Fatal("unarmed interpreter route admitted forged product identity")
				}
				previous := disableFileBytesProductEntryRouteForTest
				disableFileBytesProductEntryRouteForTest = true
				defer func() { disableFileBytesProductEntryRouteForTest = previous }()
				if _, err := validateFileApplicationEntry(program, function); err != nil {
					t.Fatalf("armed direct interpreter route-fault control did not change result: %v", err)
				}
			case "concurrent-independent-file-runs":
				phase40AssertConcurrentProductFileRuns(t, fixture.Program)
			default:
				mutation := child
				if mutation == "Unit-entry-refused" {
					mutation = "Unit-entry"
				}
				if mutation == "product-parameter-refused" {
					mutation = "product-parameter"
				}
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, mutation)
				function, ok := findFunction(program, "main")
				if !ok {
					t.Fatal("mutated fixture has no main")
				}
				_, directErr := validateFileApplicationEntry(program, function)
				if directErr == nil {
					t.Fatalf("interpreter peer admitted forged %s route", child)
				}
				wantMessage := map[string]string{
					"early-release":             "file application must call one checked ByteView consumer",
					"double-release":            "file application trailing call does not match the checked U64-to-U64 shape",
					"missing-release":           "file application must call one checked ByteView-to-U64 consumer or imported-product consumer",
					"projection-after-release":  "file application must call one checked ByteView-to-U64 consumer or imported-product consumer",
					"forged-product-identity":   "file application product call and named U64 projection do not match the checked imported product",
					"forged-field-mapping":      "file application product call and named U64 projection do not match the checked imported product",
					"wrong-view-owner":          "file application borrow does not match the fixed FileBytes contract",
					"authority-escape":          "file application does not return the FileBytes consumer result",
					"unsupported-interleaving":  "file application requires the exact checked FileBytes entry shape",
					"Unit-entry-refused":        "file application requires the checked root PathToken-to-U64 main entry",
					"product-parameter-refused": "file application requires the checked root PathToken-to-U64 main entry",
				}[child]
				if directErr.Error() != wantMessage {
					t.Fatalf("interpreter refusal message=%q for %s, want %q", directErr.Error(), child, wantMessage)
				}
				reads := 0
				_, publicErr := runFileApplicationWithReader(program, "main", "unused", func(string) ([]byte, string) {
					reads++
					return []byte("must-not-be-read"), ""
				}, false)
				if publicErr == nil || reads != 0 {
					t.Fatalf("invalid %s reached read/application path: err=%v reads=%d", child, publicErr, reads)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("interpreter product-owner subjects=%d seen=%d", len(children), len(seen))
	}
}

type phase40ConcurrentRun struct {
	name       string
	wantOutput string
	bytes      []byte
}

func phase40AssertConcurrentProductFileRuns(t *testing.T, program core.Program) {
	t.Helper()
	inputs := []phase40ConcurrentRun{
		{name: "first", wantOutput: "3\n", bytes: []byte("abc")},
		{name: "second", wantOutput: "8\n", bytes: []byte("abcdefgh")},
	}
	type result struct {
		input phase40ConcurrentRun
		app   ApplicationResult
		err   error
		reads int
	}
	results := make(chan result, len(inputs))
	for _, input := range inputs {
		input := input
		go func() {
			reads := 0
			app, err := runFileApplicationWithReader(program, "main", input.name, func(path string) ([]byte, string) {
				reads++
				if path != input.name {
					return nil, "FileUnavailable"
				}
				return append([]byte(nil), input.bytes...), ""
			}, true)
			results <- result{input: input, app: app, err: err, reads: reads}
		}()
	}
	for range inputs {
		got := <-results
		if got.err != nil {
			t.Fatalf("concurrent run %s: %v", got.input.name, got.err)
		}
		if string(got.app.Output) != got.input.wantOutput || got.reads != 1 || len(got.app.Execution.LiveResources) != 0 {
			t.Fatalf("concurrent run %s output=%q reads=%d live=%v", got.input.name, got.app.Output, got.reads, got.app.Execution.LiveResources)
		}
		releases := 0
		for _, event := range got.app.Execution.Events {
			if event.Kind == "resource.released" {
				releases++
			}
		}
		if releases != 1 {
			t.Fatalf("concurrent run %s observed %d owner releases, want one", got.input.name, releases)
		}
	}
}
