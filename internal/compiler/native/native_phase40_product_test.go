package native_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/phase40productfixture"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func TestPhase40LocalProductNativeTracer(t *testing.T) {
	const subject = "c17-O0"
	t.Run(subject, func(t *testing.T) {
		checked := session.Check([]byte(phase40LocalProductNativeSource))
		if len(checked.Diagnostics) != 0 {
			t.Fatalf("local product source should be admitted before C17 O0; got diagnostics: %+v", checked.Diagnostics)
		}
		artifact := filepath.Join(t.TempDir(), "product-tracer")
		_, diagnostics, err := session.BuildApplication(context.Background(), []byte(phase40LocalProductNativeSource), artifact, native.DefaultRunner())
		if err != nil || len(diagnostics) != 0 {
			t.Fatalf("build local product C17 O0: diagnostics=%+v err=%v", diagnostics, err)
		}
		var stdout, stderr bytes.Buffer
		outcome, err := native.RunApplication(context.Background(), artifact, "7", &stdout, &stderr)
		if err != nil || outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout.String() != "7\n" || stderr.Len() != 0 {
			t.Fatalf("C17 O0 product projection = outcome=%+v stdout=%q stderr=%q err=%v; want 7\n", outcome, stdout.String(), stderr.String(), err)
		}
	})
}

const phase40LocalProductNativeSource = `module phase40.local_product

export {
  type Count
  fn make_count
  fn main
}

record Count {
  value: U64
}

fn make_count(input: U64) -> Count {
  let count = Count { value: input }
  count
}

fn main(input: U64) -> U64 {
  let count = make_count(input)
  let answer = count.value
  answer
}
`

type phase40ProductBuild struct {
	artifact   string
	generatedC string
}

func phase40ProductBuildOwner(t *testing.T, flags []string, projection string, instrument bool, adapterMutation func(string) string, cMutation func(string) string) phase40ProductBuild {
	t.Helper()
	if projection != "bytes" && projection != "lines" && projection != "marker" && projection != "tail" {
		t.Fatalf("unsupported Phase40 owner product projection %q", projection)
	}
	root := t.TempDir()
	for _, relative := range []string{"adapter.c", "adapter.h"} {
		data, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", relative))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, relative), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "lib"), 0o700); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "scan.schway")
	entrySource := strings.Replace(phase40productfixture.Phase40ProductOwnerEntry, "let answer = stats.bytes", "let answer = stats."+projection, 1)
	if entrySource == phase40productfixture.Phase40ProductOwnerEntry && projection != "bytes" {
		t.Fatal("Phase40 owner entry projection anchor is absent")
	}
	for path, source := range map[string]string{
		entry:   entrySource,
		library: phase40productfixture.Phase40FourFieldProductOwnerLibrary,
	} {
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	adapterPath := filepath.Join(root, "adapter.c")
	adapterBytes, err := os.ReadFile(adapterPath)
	if err != nil {
		t.Fatal(err)
	}
	adapter := string(adapterBytes)
	if instrument {
		adapter = phase39LongestLineReplaceOnce(t, adapter, "#include \"adapter.h\"\n", phase39LongestLineObserverHooks+"#include \"adapter.h\"\n")
	}
	if adapterMutation != nil {
		adapter = adapterMutation(adapter)
	}
	if err := os.WriteFile(adapterPath, []byte(adapter), 0o600); err != nil {
		t.Fatal(err)
	}

	manifestBytes, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "file_bytes.bindings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest native.BindingManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatal(err)
	}
	if instrument {
		observer, err := os.ReadFile(testsupport.ProjectPath("internal", "compiler", "native", "testdata", "phase31_observer.c"))
		if err != nil {
			t.Fatal(err)
		}
		observed := string(observer)
		observed = phase39LongestLineReplaceOnce(t, observed, "static unsigned long read_calls;", "static unsigned long read_calls;\nstatic unsigned long opens;\nstatic unsigned long closes;\nstatic unsigned long max_request;")
		observed = phase39LongestLineReplaceOnce(t, observed,
			"allocations=%lu frees=%lu doubles=%lu bytes_read=%lu\\n\", allocations, frees, doubles, bytes_read)",
			"allocations=%lu frees=%lu doubles=%lu bytes_read=%lu opens=%lu closes=%lu read_calls=%lu max_request=%lu\\n\", allocations, frees, doubles, bytes_read, opens, closes, read_calls, max_request)")
		observed = phase39LongestLineReplaceOnce(t, observed, "int phase31_observer_open(const char *path, int flags) {\n  ensure();", "int phase31_observer_open(const char *path, int flags) {\n  ensure();\n  opens++;")
		observed = phase39LongestLineReplaceOnce(t, observed, "  read_calls++;\n  if (first", "  read_calls++;\n  if ((unsigned long)count > max_request) max_request = (unsigned long)count;\n  if (first")
		observed = phase39LongestLineReplaceOnce(t, observed, "int phase31_observer_close(int descriptor) {\n  int status = close(descriptor);", "int phase31_observer_close(int descriptor) {\n  int status;\n  closes++;\n  status = close(descriptor);")
		observed = phase39LongestLineReplaceOnce(t, observed, "  opens++;\n  if (path != NULL)", "  opens++;\n  if (is(\"open-eacces\")) { errno = EACCES; return -1; }\n  if (path != NULL)")
		if err := os.WriteFile(filepath.Join(root, "phase31_observer.c"), []byte(observed), 0o600); err != nil {
			t.Fatal(err)
		}
		manifest.Sources = append(manifest.Sources, "phase31_observer.c")
	}
	manifestPath := filepath.Join(root, "file_bytes.bindings.json")
	manifestBytes, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	artifact := filepath.Join(t.TempDir(), "phase40_product_owner")
	generated := ""
	restoreFlags := native.SetApplicationFlagsForTest(flags)
	defer restoreFlags()
	if cMutation != nil {
		restoreMutation := native.SetApplicationCSourceMutationForTest(func(source string) string {
			generated = cMutation(source)
			return generated
		})
		defer restoreMutation()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	_, diagnostics, err := session.BuildApplicationFile(ctx, entry, artifact, native.DefaultRunner(), manifestPath)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build Phase40 product-owner application with %v: diagnostics=%+v err=%v", flags, diagnostics, err)
	}
	if cMutation != nil && generated == "" {
		t.Fatal("native build did not expose generated C for the private sanitizer control")
	}
	return phase40ProductBuild{artifact: artifact, generatedC: generated}
}

func phase40ProductProjectionProgram(t *testing.T, field string) string {
	t.Helper()
	if field != "first" && field != "second" && field != "third" && field != "fourth" {
		t.Fatalf("unsupported Phase40 product projection %q", field)
	}
	source := phase40productfixture.Phase40FourFieldProductProgram
	anchor := "fn main(selector: U64) -> U64 {"
	index := strings.LastIndex(source, anchor)
	if index < 0 {
		t.Fatal("Phase40 product fixture main anchor is absent")
	}
	return source[:index] + fmt.Sprintf("fn main(selector: U64) -> U64 {\n  let value = make_quad(selector)\n  let answer = value.%s\n  answer\n}\n", field)
}

func phase40ProductBuildPure(t *testing.T, flags []string, field string) string {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(root, "main.schway")
	if err := os.WriteFile(source, []byte(phase40ProductProjectionProgram(t, field)), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(t.TempDir(), "phase40_four_field_product")
	restore := native.SetApplicationFlagsForTest(flags)
	defer restore()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	_, diagnostics, err := session.BuildApplicationFile(ctx, source, artifact, native.DefaultRunner())
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build Phase40 pure four-field application with %v: diagnostics=%+v err=%v", flags, diagnostics, err)
	}
	return artifact
}

func phase40ProductAssertOutput(t *testing.T, artifact, input, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	outcome, err := native.RunApplication(ctx, artifact, input, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run Phase40 application with input %q: %v", input, err)
	}
	if outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout.String() != want || stderr.Len() != 0 {
		t.Fatalf("Phase40 application input=%q outcome=%+v stdout=%q stderr=%q, want %q", input, outcome, stdout.String(), stderr.String(), want)
	}
}

func TestPhase40ProductNativeLowering(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Fatalf("required native optimization lanes unavailable: clang: %v", err)
	}
	lanes := phase29Lanes()
	if len(lanes) != 3 || lanes[0].name != "O0" || lanes[1].name != "O3" || lanes[2].name != "O3-LTO" {
		t.Fatalf("native optimization lane inventory=%+v, want O0, O3, O3-LTO", lanes)
	}
	for _, lane := range lanes {
		lane := lane
		t.Run(lane.name, func(t *testing.T) {
			for fieldIndex, field := range []string{"first", "second", "third", "fourth"} {
				field, want := field, fmt.Sprint(fieldIndex+1)+"\n"
				t.Run("pure-projection-"+field, func(t *testing.T) {
					pure := phase40ProductBuildPure(t, lane.flags, field)
					phase40ProductAssertOutput(t, pure, "1", want)
				})
			}
			input := phase40ProductInput(t, "owner-input", []byte("x\nlast"), true)
			for _, projection := range []struct{ field, want string }{{"bytes", "6\n"}, {"lines", "2\n"}, {"marker", "3\n"}, {"tail", "4\n"}} {
				projection := projection
				t.Run("owner-projection-"+projection.field, func(t *testing.T) {
					owner := phase40ProductBuildOwner(t, lane.flags, projection.field, false, nil, nil)
					phase40ProductAssertOutput(t, owner.artifact, input.path, projection.want)
				})
			}
			t.Logf("executed pure four-field projections and imported product-owner route under %s", lane.name)
		})
		t.Run(lane.name+"/shared-scan", func(t *testing.T) {
			input, _ := phase39LongestLineInput(t, []byte("x\nlast"))
			fields := []struct{ name, want string }{
				{name: "lines", want: "1\n"},
				{name: "words", want: "2\n"},
				{name: "bytes", want: "6\n"},
				{name: "longest_line_bytes", want: "4\n"},
			}
			if len(fields) != 4 {
				t.Fatalf("shared source native projections=%d, want all four fields", len(fields))
			}
			for _, field := range fields {
				field := field
				t.Run(field.name, func(t *testing.T) {
					_, artifact := phase39LongestLineCopyWithProjection(t, nil, field.name, lane.flags)
					run := phase39LongestLineExecute(t, artifact, input, "none")
					phase39LongestLineAssertSuccess(t, run, field.want)
				})
			}
			t.Logf("executed all shared scanner field projections under %s", lane.name)
		})
	}
}

type phase40ProductInputPath struct {
	path    string
	private string
}

func phase40ProductInput(t *testing.T, name string, data []byte, create bool) phase40ProductInputPath {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "phase40-private-native-path-marker")
	if create {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, name+"-private-file-marker")
	if create {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return phase40ProductInputPath{path: path, private: filepath.Base(dir) + " " + filepath.Base(path)}
}

func phase40ProductExecutePhysical(t *testing.T, artifact, path, fault string) phase39LongestLineRunResult {
	t.Helper()
	return phase39LongestLineExecute(t, artifact, path, fault)
}

func phase40ProductAssertTyped(t *testing.T, run phase39LongestLineRunResult, alternative, private string) {
	t.Helper()
	phase39LongestLineAssertTyped(t, run, alternative, private)
}

func phase40ProductAssertPhysical(t *testing.T, run phase39LongestLineRunResult, want phase39LongestLineReceipt) {
	t.Helper()
	phase39LongestLineAssertPhysical(t, run.Receipt, want)
}

func TestPhase40ProductNativeOwnerCleanup(t *testing.T) {
	snapshot := phase39LongestLineTrackedSnapshot(t)
	t.Cleanup(func() { phase39LongestLineAssertSnapshot(t, snapshot) })
	faithful := phase40ProductBuildOwner(t, phase29Lanes()[0].flags, "bytes", true, nil, nil)
	small := phase40ProductInput(t, "small", []byte("x\nlast"), true)
	capPath := phase40ProductInput(t, "cap", bytes.Repeat([]byte{'x'}, 65536), true)
	over := phase40ProductInput(t, "cap-plus-one", bytes.Repeat([]byte{'x'}, 65537), true)
	missing := phase40ProductInput(t, "missing", nil, false)

	children := []string{
		"success-one-release", "cap-65536", "cap-plus-one-65537", "missing-file", "unreadable-file",
		"read-eio", "malloc-null", "early-release-core-refusal", "physical-missing-free-mutant-reached", "short-read-mutant-reached",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate Phase40 physical owner subject %q", child)
			}
			seen[child] = true
			switch child {
			case "success-one-release":
				run := phase40ProductExecutePhysical(t, faithful.artifact, small.path, "none")
				phase39LongestLineAssertSuccess(t, run, "6\n")
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 6, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537})
				closeFailure := phase40ProductExecutePhysical(t, faithful.artifact, small.path, "close-fail")
				phase40ProductAssertTyped(t, closeFailure, "FileUnavailable", small.private)
				phase40ProductAssertPhysical(t, closeFailure, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 6, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537})
				t.Log("close-failure precedence preserved: the acquired buffer is freed and FileUnavailable is path-private")
			case "cap-65536":
				run := phase40ProductExecutePhysical(t, faithful.artifact, capPath.path, "none")
				phase39LongestLineAssertSuccess(t, run, "65536\n")
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 65536, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537})
			case "cap-plus-one-65537":
				run := phase40ProductExecutePhysical(t, faithful.artifact, over.path, "none")
				phase40ProductAssertTyped(t, run, "FileTooLarge", over.private)
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537})
			case "missing-file":
				run := phase40ProductExecutePhysical(t, faithful.artifact, missing.path, "none")
				phase40ProductAssertTyped(t, run, "FileUnavailable", missing.private)
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Opens: 1})
			case "unreadable-file":
				run := phase40ProductExecutePhysical(t, faithful.artifact, small.path, "open-eacces")
				phase40ProductAssertTyped(t, run, "FileUnavailable", small.private)
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Opens: 1})
			case "read-eio":
				run := phase40ProductExecutePhysical(t, faithful.artifact, small.path, "read-eio")
				phase40ProductAssertTyped(t, run, "FileUnavailable", small.private)
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Allocations: 1, Frees: 1, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537})
			case "malloc-null":
				run := phase40ProductExecutePhysical(t, faithful.artifact, small.path, "malloc-null")
				phase40ProductAssertTyped(t, run, "AllocFailed", small.private)
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Opens: 1, Closes: 1})
			case "early-release-core-refusal":
				fixture := phase40productfixture.NewPhase40ProductOwnerFixture(t)
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "early-release")
				result := corevalidate.Validate(program)
				if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.operation_order" {
					t.Fatalf("raw-core early-release refusal=%+v, want core.operation_order", result)
				}
				t.Logf("reached early-release core refusal with %s", result.Problems[0].Code)
			case "physical-missing-free-mutant-reached":
				mutant := phase40ProductBuildOwner(t, phase29Lanes()[0].flags, "bytes", true, func(adapter string) string {
					return phase39LongestLineReplaceOnce(t, adapter, "if (data != NULL) SCHWAY_FILE_BYTES_FREE(data);", "if (data != NULL) (void)data;")
				}, nil)
				run := phase40ProductExecutePhysical(t, mutant.artifact, over.path, "none")
				phase40ProductAssertTyped(t, run, "FileTooLarge", over.private)
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Allocations: 1, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537})
				t.Logf("reached physical missing-free mutant with frees=%d", run.Receipt.Frees)
			case "short-read-mutant-reached":
				mutant := phase40ProductBuildOwner(t, phase29Lanes()[0].flags, "bytes", true, func(adapter string) string {
					return phase39LongestLineReplaceOnce(t, adapter, "(size_t)SCHWAY_FILE_BYTES_LIMIT + 1u - received);", "(size_t)SCHWAY_FILE_BYTES_LIMIT - received);")
				}, nil)
				run := phase40ProductExecutePhysical(t, mutant.artifact, over.path, "none")
				phase39LongestLineAssertSuccess(t, run, "65536\n")
				phase40ProductAssertPhysical(t, run, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 65536, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65536})
				t.Logf("reached short-read mutant with truncated success after %d physical bytes", run.Receipt.BytesRead)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("Phase40 physical owner subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40ProductInjectOOB(source string) string {
	const productField = "schway_value_field_bytes"
	fieldAt := strings.Index(source, "  uint64_t "+productField+";\n")
	if fieldAt < 0 {
		return source
	}
	typeStart := strings.LastIndex(source[:fieldAt], "typedef struct ") + len("typedef struct ")
	if typeStart < len("typedef struct ") {
		return source
	}
	typeEnd := strings.Index(source[typeStart:fieldAt], " {\n")
	if typeEnd < 0 {
		return source
	}
	productType := source[typeStart : typeStart+typeEnd]
	main := strings.Index(source, "int main(")
	if main < 0 {
		return source
	}
	brace := strings.IndexByte(source[main:], '{')
	if brace < 0 {
		return source
	}
	brace += main + 1
	injection := fmt.Sprintf("\n  %s phase40_oob_product = {0};\n  volatile uint64_t *phase40_oob_slot = &phase40_oob_product.%s;\n  volatile uint64_t phase40_oob_read = phase40_oob_slot[4];\n  (void)phase40_oob_read;\n", productType, productField)
	return source[:brace] + injection + source[brace:]
}

func TestPhase40ProductOwnerSanitizer(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Fatalf("required product-owner sanitizer lane unavailable: clang: %v", err)
	}
	flags := append(append([]string(nil), phase29BaseFlags...), "-O1", "-g", "-fno-omit-frame-pointer", "-fsanitize=address,undefined")
	owner := phase40ProductBuildOwner(t, flags, "bytes", false, nil, nil)
	input := phase40ProductInput(t, "sanitizer-input", []byte("abc\n"), true)
	t.Run("valid-product-owner", func(t *testing.T) {
		t.Setenv("ASAN_OPTIONS", phase29LeakOption(1)+":abort_on_error=1")
		t.Setenv("UBSAN_OPTIONS", "halt_on_error=1:print_stacktrace=1")
		phase40ProductAssertOutput(t, owner.artifact, input.path, "4\n")
		t.Log("faithful four-field product construction, projection and owner release were clean under ASan/UBSan")
	})

	mutant := phase40ProductBuildOwner(t, flags, "bytes", false, nil, phase40ProductInjectOOB)
	if !strings.Contains(mutant.generatedC, "phase40_oob_slot[4]") || !strings.Contains(mutant.generatedC, "schway_value_field_bytes") {
		t.Fatalf("private sanitizer control did not arm a product-slot out-of-bounds read in generated C")
	}
	t.Run("injected-product-oob-control", func(t *testing.T) {
		t.Setenv("ASAN_OPTIONS", phase29LeakOption(1)+":abort_on_error=1")
		t.Setenv("UBSAN_OPTIONS", "halt_on_error=1:print_stacktrace=1")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var stdout, stderr bytes.Buffer
		outcome, err := native.RunApplication(ctx, mutant.artifact, input.path, &stdout, &stderr)
		if err != nil {
			t.Fatalf("run injected product-slot control: %v", err)
		}
		if outcome.Kind == native.RunExited && outcome.ExitCode == 0 {
			t.Fatalf("injected product-slot OOB control survived: stdout=%q stderr=%q", stdout.String(), stderr.String())
		}
		if !strings.Contains(stderr.String(), "AddressSanitizer: stack-buffer-overflow") {
			t.Fatalf("injected product-slot control outcome=%+v stdout=%q stderr=%q, want AddressSanitizer stack-buffer-overflow", outcome, stdout.String(), stderr.String())
		}
		t.Logf("reached injected product-slot memory control: outcome=%+v report=AddressSanitizer: stack-buffer-overflow", outcome)
	})
}

func TestPhase40SharedScanPhysicalCleanup(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Fatalf("required shared-scan physical native lane unavailable: clang: %v", err)
	}
	snapshot := phase39LongestLineTrackedSnapshot(t)
	t.Cleanup(func() { phase39LongestLineAssertSnapshot(t, snapshot) })
	_, faithful := phase39LongestLineCopyWithProjection(t, nil, "longest_line_bytes", nil)
	small := phase40ProductInput(t, "shared-small", []byte("x\nlast"), true)
	capPath := phase40ProductInput(t, "shared-cap", bytes.Repeat([]byte{'x'}, 65536), true)
	over := phase40ProductInput(t, "shared-cap-plus-one", bytes.Repeat([]byte{'x'}, 65537), true)
	missing := phase40ProductInput(t, "shared-missing", nil, false)
	children := []string{
		"success-one-release", "cap-65536", "cap-plus-one-65537", "missing-file", "unreadable-file",
		"read-eio", "malloc-null", "early-release-core-refusal", "physical-missing-free-mutant-reached", "short-read-mutant-reached",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate shared-scan physical subject %q", child)
			}
			seen[child] = true
			switch child {
			case "success-one-release":
				run := phase39LongestLineExecute(t, faithful, small.path, "none")
				phase39LongestLineAssertSuccess(t, run, "4\n")
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 6, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537})
				closeFailure := phase39LongestLineExecute(t, faithful, small.path, "close-fail")
				phase39LongestLineAssertTyped(t, closeFailure, "FileUnavailable", small.private)
				phase39LongestLineAssertPhysical(t, closeFailure.Receipt, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 6, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537})
			case "cap-65536":
				run := phase39LongestLineExecute(t, faithful, capPath.path, "none")
				phase39LongestLineAssertSuccess(t, run, "65536\n")
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 65536, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537})
			case "cap-plus-one-65537":
				run := phase39LongestLineExecute(t, faithful, over.path, "none")
				phase39LongestLineAssertTyped(t, run, "FileTooLarge", over.private)
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537})
			case "missing-file":
				run := phase39LongestLineExecute(t, faithful, missing.path, "none")
				phase39LongestLineAssertTyped(t, run, "FileUnavailable", missing.private)
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Opens: 1})
			case "unreadable-file":
				run := phase39LongestLineExecute(t, faithful, small.path, "open-eacces")
				phase39LongestLineAssertTyped(t, run, "FileUnavailable", small.private)
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Opens: 1})
			case "read-eio":
				run := phase39LongestLineExecute(t, faithful, small.path, "read-eio")
				phase39LongestLineAssertTyped(t, run, "FileUnavailable", small.private)
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Allocations: 1, Frees: 1, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537})
			case "malloc-null":
				run := phase39LongestLineExecute(t, faithful, small.path, "malloc-null")
				phase39LongestLineAssertTyped(t, run, "AllocFailed", small.private)
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Opens: 1, Closes: 1})
			case "early-release-core-refusal":
				fixture := phase40productfixture.NewPhase40ProductOwnerFixture(t)
				program := phase40productfixture.MutatePhase40ProductOwnerProgram(t, fixture.Program, "early-release")
				result := corevalidate.Validate(program)
				if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.operation_order" {
					t.Fatalf("raw-core early-release refusal=%+v, want core.operation_order", result)
				}
			case "physical-missing-free-mutant-reached":
				_, mutant := phase39LongestLineCopyWithProjection(t, func(adapter string) string {
					return phase39LongestLineReplaceOnce(t, adapter, "if (data != NULL) SCHWAY_FILE_BYTES_FREE(data);", "if (data != NULL) (void)data;")
				}, "longest_line_bytes", nil)
				run := phase39LongestLineExecute(t, mutant, over.path, "none")
				phase39LongestLineAssertTyped(t, run, "FileTooLarge", over.private)
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Allocations: 1, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537})
			case "short-read-mutant-reached":
				_, mutant := phase39LongestLineCopyWithProjection(t, func(adapter string) string {
					return phase39LongestLineReplaceOnce(t, adapter, "(size_t)SCHWAY_FILE_BYTES_LIMIT + 1u - received);", "(size_t)SCHWAY_FILE_BYTES_LIMIT - received);")
				}, "longest_line_bytes", nil)
				run := phase39LongestLineExecute(t, mutant, over.path, "none")
				phase39LongestLineAssertSuccess(t, run, "65536\n")
				phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{Allocations: 1, Frees: 1, BytesRead: 65536, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65536})
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("shared-scan physical subjects=%d, want %d", len(seen), len(children))
	}
	t.Logf("observed all %d shared-source physical cleanup subjects", len(seen))
}
