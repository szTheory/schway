package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/modload"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

const phase40OwnerEntrySource = `module phase40.product_owner_entry

import lib.scan {
  type ScanStats
  fn scan
}

export {
  fn main
}

foreign C {
  fn schway_file_bytes_acquire(path: PathToken) -> FileBytes {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "acquire"
    abi: schway_file_bytes_acquire_fn
    allocator: "libc_malloc"
    release: "schway_file_bytes_release"
    fails: FileError
  }

  fn schway_file_bytes_view(owner: FileBytes) -> ByteView {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "borrow"
    abi: schway_file_bytes_view_fn
  }

  fn schway_file_bytes_release(owner: FileBytes) -> Unit {
    unwind: forbidden
    nonlocal_exit: forbidden
    mode: "consume"
    abi: schway_file_bytes_release_fn
    allocator: "libc_malloc"
  }
}

data FileError =
  | FileTooLarge
  | FileUnavailable
  | AllocFailed

fn main(path: PathToken) -> U64 {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let stats = scan(view)
  let answer = stats.bytes
  answer
}
`

const phase40OwnerLibrarySource = `module lib.scan

export {
  type ScanStats
  fn scan
}

record ScanStats {
  bytes: U64
}

fn scan(view: ByteView) -> ScanStats {
  let bytes = byte_len(view)
  let stats = ScanStats { bytes: bytes }
  stats
}
`

func TestPhase40ProductFileOwnerRoute(t *testing.T) {
	children := []string{
		"valid-route", "early-release", "double-release", "missing-release", "projection-after-release", "forged-product-identity",
		"forged-field-mapping", "wrong-view-owner", "authority-escape", "unsupported-interleaving", "pure-product-not-file-authority",
		"Unit-entry-refused", "product-parameter-refused",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate checker product-owner subject %q", child)
			}
			seen[child] = true
			if child == "pure-product-not-file-authority" {
				parsed := syntax.Parse([]byte("module phase40.pure_product\nexport {}\nrecord Count { value: U64 }\nfn make(input: U64) -> Count { let count = Count { value: input } count }\nfn main(input: U64) -> U64 { let count = make(input) let answer = count.value answer }\n"))
				if len(parsed.Diagnostics) != 0 {
					t.Fatalf("parse pure-product source: %+v", parsed.Diagnostics)
				}
				result := Program(parsed.Program)
				if len(result.Diagnostics) != 0 {
					t.Fatalf("pure product source refused: %+v", result.Diagnostics)
				}
				for _, function := range result.Program.Functions {
					for _, operation := range function.Linear.Operations {
						if operation.Foreign != nil && operation.Foreign.Mode == "acquire" && operation.Foreign.ResultType == "FileBytes" {
							t.Fatal("ordinary returned product granted file-owner authority")
						}
					}
				}
				return
			}
			entry, library := phase40OwnerEntrySource, phase40OwnerLibrarySource
			switch child {
			case "early-release":
				entry = strings.Replace(entry, "  let stats = scan(view)\n", "  let premature = schway_file_bytes_release(owner)\n  let stats = scan(view)\n", 1)
			case "double-release":
				entry = strings.Replace(entry, "  let stats = scan(view)\n", "  let first_release = schway_file_bytes_release(owner)\n  let second_release = schway_file_bytes_release(owner)\n  let stats = scan(view)\n", 1)
			case "missing-release":
				entry = strings.Replace(entry, "  let answer = stats.bytes\n  answer\n", "  stats\n", 1)
			case "projection-after-release":
				entry = strings.Replace(entry, "  let answer = stats.bytes\n", "  let premature = schway_file_bytes_release(owner)\n  let answer = stats.bytes\n", 1)
			case "forged-product-identity":
				library = strings.ReplaceAll(library, "ScanStats", "OtherStats")
			case "forged-field-mapping":
				entry = strings.Replace(entry, "stats.bytes", "stats.unknown", 1)
			case "wrong-view-owner":
				entry = strings.Replace(entry, "let stats = scan(view)", "let stats = scan(owner)", 1)
			case "authority-escape":
				entry = strings.Replace(entry, "  answer\n}\n", "  view\n}\n", 1)
			case "unsupported-interleaving":
				entry = strings.Replace(entry, "  let answer = stats.bytes\n", "  let interleave = 0\n  let answer = stats.bytes\n", 1)
			case "Unit-entry-refused":
				entry = strings.Replace(entry, "fn main(path: PathToken) -> U64", "fn main(path: PathToken) -> Unit", 1)
			case "product-parameter-refused":
				entry = strings.Replace(entry, "fn main(path: PathToken)", "fn main(path: ScanStats)", 1)
			}
			result := phase40CheckOwnerSource(t, entry, library)
			if child == "valid-route" {
				if len(result.Diagnostics) != 0 {
					t.Fatalf("checker refused exact source product-owner route: %+v", result.Diagnostics)
				}
				function, found := checkerPhase40Entry(result.Program)
				if !found || len(function.Linear.Operations) != 6 || function.Linear.Operations[3].Kind != core.OpProjectProduct || function.Linear.Operations[4].Kind != core.OpRelease {
					t.Fatalf("checked operations do not project before exactly one owner release: %+v", function.Linear)
				}
				return
			}
			if len(result.Diagnostics) == 0 {
				t.Fatalf("checker admitted invalid %s source route", child)
			}
			for _, problem := range result.Diagnostics {
				if len(problem.Repairs) != 0 {
					t.Fatalf("%s source refusal gained semantic repairs: %+v", child, problem.Repairs)
				}
			}
			wantCode := map[string]string{
				"early-release": "check.file_bytes_owner_shape_unsupported", "double-release": "check.file_bytes_owner_shape_unsupported",
				"missing-release": "check.call_return_type_unrepresentable", "projection-after-release": "check.file_bytes_owner_shape_unsupported",
				"forged-product-identity": "module.not_exported", "forged-field-mapping": "check.file_bytes_owner_product_projection",
				"wrong-view-owner": "check.file_bytes_owner_shape_unsupported", "authority-escape": "check.file_bytes_owner_shape_unsupported",
				"unsupported-interleaving": "check.file_bytes_owner_shape_unsupported", "Unit-entry-refused": "check.file_bytes_owner_shape_unsupported",
				"product-parameter-refused": "check.file_bytes_owner_shape_unsupported",
			}[child]
			if got := diagnosticCodes(result.Diagnostics); len(got) != 1 || got[0] != wantCode {
				t.Fatalf("checker source refusal codes=%v for %s, want [%s]", got, child, wantCode)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("checker product-owner subjects=%d seen=%d", len(children), len(seen))
	}

	t.Run("route-guard-fault-reached", func(t *testing.T) {
		result := phase40CheckOwnerSource(t, phase40OwnerEntrySource, phase40OwnerLibrarySource)
		function, found := checkerPhase40Entry(result.Program)
		if !found {
			t.Fatalf("checked fixture diagnostics=%+v; no file-owner entry", result.Diagnostics)
		}
		for index := range function.Linear.Operations {
			if function.Linear.Operations[index].Kind == core.OpProjectProduct {
				function.Linear.Operations[index].ProductID = ""
				break
			}
		}
		normal := checkFileBytesOwnerPostAssembly(function)
		if len(normal) == 0 || normal[0].Code != "check.file_bytes_owner_shape_unsupported" {
			t.Fatalf("unarmed direct post-assembly guard codes=%v", diagnosticCodes(normal))
		}
		previous := disableFileBytesProductOwnerRouteForTest
		disableFileBytesProductOwnerRouteForTest = true
		defer func() { disableFileBytesProductOwnerRouteForTest = previous }()
		if armed := checkFileBytesOwnerPostAssembly(function); len(armed) != 0 {
			t.Fatalf("armed direct route-fault control did not change post-assembly result: %+v", armed)
		}
	})
}

func phase40CheckOwnerSource(t *testing.T, entrySource, librarySource string) Result {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, source := range map[string]string{entry: entrySource, library: librarySource} {
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, diagnostics, err := modload.Load(entry)
	if err != nil {
		t.Fatalf("load source fixture: diagnostics=%+v err=%v", diagnostics, err)
	}
	if len(diagnostics) != 0 {
		return Result{Diagnostics: diagnostics}
	}
	return Program(loaded.Program)
}

func checkerPhase40Entry(program core.Program) (core.Function, bool) {
	for _, function := range program.Functions {
		if function.Name == "main" && function.Module == "" {
			return function, true
		}
	}
	return core.Function{}, false
}
