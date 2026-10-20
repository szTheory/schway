package session_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

const phase41GenericPacketLibrary = `module lib.packet

export {
  type Packet
  fn measure
}

record Packet {
  third: U64
  first: U64
  second: U64
}

fn measure(view: ByteView) -> Packet {
  var index = 0
  let length = byte_len(view)
  var lines = 0
  var words = 0
  var in_word = 0
  while index < length {
    let current_byte = byte_at(view, index)
    if current_byte == 10 {
      lines = lines + 1
      in_word = 0
    } else {
      if current_byte == 32 {
        in_word = 0
      } else {
        if in_word < 1 {
          words = words + 1
        } else {
          let retained_words = words
          words = retained_words
        }
        in_word = 1
      }
    }
    index = index + 1
  }
  let packet = Packet {
    third: length
    first: lines
    second: words
  }
  packet
}
`

// phase41GenericRouteSource returns a temporary entry source for the named
// route shape. The spelling and projection order deliberately carry no wc,
// ScanStats, metric, or field-order signal to the compiler.
func phase41GenericRouteSource(kind string) []byte {
	writes := `  write_u64(first_copy)
  write_text(" ")
  write_u64(second_copy)
  write_text(" ")
  write_u64(third_copy)
  write_newline()
`
	if kind == "zero-writes" {
		writes = ""
	}
	if kind != "generic" && kind != "zero-writes" && kind != "pre-release-defect" {
		panic("unsupported Phase41 generic route source kind: " + kind)
	}
	source := `module examples.unit_route

import lib.packet {
  type Packet
  fn measure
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

fn main(path: PathToken) -> Unit {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let packet = measure(view)
  let second_copy = packet.second
  let third_copy = packet.third
  let first_copy = packet.first
` + writes + `}
`
	return []byte(source)
}

type phase41GenericRouteData struct {
	checked  session.CheckResult
	entry    string
	manifest string
	input    string
	root     string
}

func phase41GenericRouteFixture(t *testing.T, kind string) phase41GenericRouteData {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.schway")
	library := filepath.Join(root, "lib", "packet.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	librarySource := phase41GenericPacketLibrary
	if kind == "pre-release-defect" {
		old := "let current_byte = byte_at(view, index)"
		new := "var next_index = index\n    next_index = next_index + 1\n    let current_byte = byte_at(view, next_index)"
		if strings.Count(librarySource, old) != 1 {
			t.Fatal("Phase41 pre-release defect anchor must match exactly once")
		}
		librarySource = strings.Replace(librarySource, old, new, 1)
	}
	for path, source := range map[string][]byte{
		entry:   phase41GenericRouteSource(kind),
		library: []byte(librarySource),
	} {
		if err := os.WriteFile(path, source, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		original := testsupport.ProjectPath("examples", "longest_line", name)
		data, err := os.ReadFile(original)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	input := filepath.Join(root, "input.bin")
	if err := os.WriteFile(input, []byte("A B\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	checked, err := session.CheckFile(entry)
	if err != nil {
		t.Fatalf("load temporary generic Unit route: %v", err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("temporary generic Unit route should be admitted: %+v", checked.Diagnostics)
	}
	return phase41GenericRouteData{
		checked: checked, entry: entry,
		manifest: filepath.Join(root, "file_bytes.bindings.json"),
		input:    input, root: root,
	}
}

func phase41AssertRequiredSubjects(t *testing.T, want []string, seen map[string]bool) {
	t.Helper()
	if len(seen) != len(want) {
		t.Errorf("Phase41 reached subject count=%d, want %d: %v", len(seen), len(want), seen)
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("Phase41 required subject %q was not reached", name)
		}
	}
}

func phase41FindFunction(program core.Program, module, name string) (core.Function, bool) {
	for _, function := range program.Functions {
		if function.Name == name && (module == "" || function.Module == module) {
			return function, true
		}
	}
	return core.Function{}, false
}

func phase41AssertGenericCoreOrder(t *testing.T, program core.Program) {
	t.Helper()
	entry, ok := phase41FindFunction(program, "", "main")
	if !ok || entry.Linear == nil {
		t.Fatalf("generic Unit entry is absent from checked core")
	}
	measureID := ""
	for _, function := range program.Functions {
		if function.Name == "measure" {
			measureID = function.ID
		}
	}
	if measureID == "" {
		t.Fatal("generic module omitted its measure function identity")
	}
	var projectionOrder []string
	callCount, releaseIndex, firstWrite := 0, -1, -1
	for index, operation := range entry.Linear.Operations {
		switch operation.Kind {
		case core.OpCall:
			if operation.CalleeID == measureID {
				callCount++
			}
		case core.OpProjectProduct:
			projectionOrder = append(projectionOrder, operation.ProductField)
		case core.OpRelease:
			releaseIndex = index
		case core.OpWriteText, core.OpWriteU64, core.OpWriteNewline:
			if firstWrite == -1 {
				firstWrite = index
			}
		}
	}
	if callCount != 1 {
		t.Fatalf("generic route core has %d measure calls, want exactly one", callCount)
	}
	if strings.Join(projectionOrder, ",") != "second,third,first" {
		t.Fatalf("generic projection order=%v, want second,third,first", projectionOrder)
	}
	if releaseIndex < 0 || firstWrite <= releaseIndex {
		t.Fatalf("generated release index=%d, first output index=%d; release must precede output", releaseIndex, firstWrite)
	}
}

func phase41RunNative(t *testing.T, fixture phase41GenericRouteData) (native.RunOutcome, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	artifact := filepath.Join(t.TempDir(), "phase41-generic-route")
	_, diagnostics, err := session.BuildApplicationFile(ctx, fixture.entry, artifact, native.DefaultRunner(), fixture.manifest)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build copied generic Unit application: diagnostics=%+v err=%v", diagnostics, err)
	}
	var stdout, stderr bytes.Buffer
	outcome, err := native.RunApplication(ctx, artifact, fixture.input, &stdout, &stderr)
	if err != nil {
		t.Fatalf("execute copied generic Unit application: outcome=%+v err=%v", outcome, err)
	}
	return outcome, stdout.String(), stderr.String()
}

func phase41InstrumentDefectAdapter(t *testing.T, fixture phase41GenericRouteData) {
	t.Helper()
	path := filepath.Join(fixture.root, "adapter.c")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	replace := func(old, next string) {
		t.Helper()
		if strings.Count(source, old) != 1 {
			t.Fatalf("Phase41 adapter observer anchor must match once: %q", old)
		}
		source = strings.Replace(source, old, next, 1)
	}
	replace("#include <stdlib.h>\n", "#include <stdlib.h>\n#include <stdio.h>\n")
	replace("#define SCHWAY_FILE_BYTES_LIMIT 65536u\n", `#define SCHWAY_FILE_BYTES_LIMIT 65536u

static void phase41_mark(char value) {
  const char *path = getenv("SCHWAY_PHASE41_OWNER_MARKER");
  FILE *marker;
  if (path == NULL) return;
  marker = fopen(path, "ab");
  if (marker == NULL) return;
  (void)fputc(value, marker);
  (void)fclose(marker);
}
`)
	replace("result.owner.length = (uint64_t)received;\n  return result;", "result.owner.length = (uint64_t)received;\n  phase41_mark('A');\n  return result;")
	replace("result.length = owner.length;\n  return result;", "result.length = owner.length;\n  phase41_mark('V');\n  return result;")
	replace("void schway_file_bytes_release(schway_file_bytes_owner owner) {\n  SCHWAY_FILE_BYTES_FREE(owner.data);", "void schway_file_bytes_release(schway_file_bytes_owner owner) {\n  phase41_mark('R');\n  SCHWAY_FILE_BYTES_FREE(owner.data);")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPhase41UnitGenericRouteTracer(t *testing.T) {
	want := []string{"generic-interpreter", "generic-native", "zero-writes-interpreter", "zero-writes-native"}
	seen := map[string]bool{}
	run := func(name string, test func(*testing.T)) {
		if seen[name] {
			t.Errorf("duplicate generic-route subject %q", name)
			return
		}
		seen[name] = true
		t.Run(name, test)
	}
	run("generic-interpreter", func(t *testing.T) {
		fixture := phase41GenericRouteFixture(t, "generic")
		if strings.Contains(string(phase41GenericRouteSource("generic")), "wc") || strings.Contains(string(phase41GenericRouteSource("generic")), "ScanStats") {
			t.Fatal("generic source accidentally contains utility-specific compiler spellings")
		}
		if !corevalidate.Validate(fixture.checked.Program).Valid {
			t.Fatal("raw-core peer refused the renamed generic Unit route")
		}
		if problems := originvalidate.ValidatePublished(fixture.checked.Program); len(problems) != 0 {
			t.Fatalf("origin peer refused the renamed generic Unit route: %+v", problems)
		}
		if err := pathoracle.ValidateFileBytesOwnerPaths(fixture.checked.Program); err != nil {
			t.Fatalf("path peer refused the renamed generic Unit route: %v", err)
		}
		phase41AssertGenericCoreOrder(t, fixture.checked.Program)
		result, err := interp.RunFileApplication(fixture.checked.Program, "main", fixture.input)
		if err != nil || result.Execution.Outcome.Kind != "returned" || string(result.Output) != "1 2 4\n" || !result.ExplicitOutput {
			t.Fatalf("interpreter generic Unit result=(outcome=%+v output=%q explicit=%t err=%v), want explicit 1 2 4 LF", result.Execution.Outcome, result.Output, result.ExplicitOutput, err)
		}
		if _, ok := phase41FindFunction(fixture.checked.Program, "lib.packet", "measure"); !ok {
			t.Fatal("interpreter generic route lost its imported measure helper")
		}
		if len(result.Execution.LiveResources) != 0 {
			t.Fatalf("interpreter successful route retained logical owners: %v", result.Execution.LiveResources)
		}
	})
	run("generic-native", func(t *testing.T) {
		fixture := phase41GenericRouteFixture(t, "generic")
		phase41AssertGenericCoreOrder(t, fixture.checked.Program)
		outcome, stdout, stderr := phase41RunNative(t, fixture)
		if outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout != "1 2 4\n" || stderr != "" {
			t.Fatalf("native generic Unit result=(%+v stdout=%q stderr=%q), want exit 0, explicit 1 2 4 LF", outcome, stdout, stderr)
		}
	})
	run("zero-writes-interpreter", func(t *testing.T) {
		fixture := phase41GenericRouteFixture(t, "zero-writes")
		result, err := interp.RunFileApplication(fixture.checked.Program, "main", fixture.input)
		if err != nil || result.Execution.Outcome.Kind != "returned" || len(result.Output) != 0 || !result.ExplicitOutput {
			t.Fatalf("zero-write interpreter result=(outcome=%+v output=%q explicit=%t err=%v), want empty explicit Unit output", result.Execution.Outcome, result.Output, result.ExplicitOutput, err)
		}
	})
	run("zero-writes-native", func(t *testing.T) {
		fixture := phase41GenericRouteFixture(t, "zero-writes")
		outcome, stdout, stderr := phase41RunNative(t, fixture)
		if outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout != "" || stderr != "" {
			t.Fatalf("zero-write native result=(%+v stdout=%q stderr=%q), want exit 0 and no implicit bytes", outcome, stdout, stderr)
		}
	})
	phase41AssertRequiredSubjects(t, want, seen)
}

func TestPhase41PreReleaseDefectLimit(t *testing.T) {
	want := []string{"pre-release-defect-interpreter", "pre-release-defect-native"}
	seen := map[string]bool{}
	run := func(name string, test func(*testing.T)) {
		if seen[name] {
			t.Errorf("duplicate pre-release defect subject %q", name)
			return
		}
		seen[name] = true
		t.Run(name, test)
	}
	run("pre-release-defect-interpreter", func(t *testing.T) {
		fixture := phase41GenericRouteFixture(t, "pre-release-defect")
		result, err := interp.RunFileApplication(fixture.checked.Program, "main", fixture.input)
		if err != nil || result.Execution.Outcome.Kind != "defect" || len(result.Output) != 0 || len(result.Execution.LiveResources) != 1 {
			t.Fatalf("interpreter pre-release checked defect=(outcome=%+v output=%q logical-live=%v err=%v), want terminal defect, no writes and one logical owner", result.Execution.Outcome, result.Output, result.Execution.LiveResources, err)
		}
		phase41AssertGenericCoreOrder(t, fixture.checked.Program)
		measure, measureOK := phase41FindFunction(fixture.checked.Program, "lib.packet", "measure")
		if !measureOK {
			t.Fatal("interpreter defect fixture lost its imported product helper")
		}
		helperHasByteAt := false
		for _, operation := range measure.Linear.Operations {
			if operation.Kind == core.OpBytesAt {
				helperHasByteAt = true
			}
		}
		if !helperHasByteAt {
			t.Fatal("pre-release measure helper has no checked byte-index operation")
		}
	})
	run("pre-release-defect-native", func(t *testing.T) {
		fixture := phase41GenericRouteFixture(t, "pre-release-defect")
		phase41InstrumentDefectAdapter(t, fixture)
		marker := filepath.Join(t.TempDir(), "native-owner-events")
		t.Setenv("SCHWAY_PHASE41_OWNER_MARKER", marker)
		outcome, stdout, stderr := phase41RunNative(t, fixture)
		if outcome.Kind != native.RunExited || outcome.ExitCode == 0 || stdout != "" {
			t.Fatalf("native pre-release defect=(%+v stdout=%q stderr=%q), want reached failing process without Unit output", outcome, stdout, stderr)
		}
		observed, err := os.ReadFile(marker)
		if err != nil {
			t.Fatalf("read native physical owner observations: %v", err)
		}
		if string(observed) != "AV" {
			t.Fatalf("native physical owner events=%q, want successful acquire and view with no release on inherited pre-release defect", observed)
		}
	})
	phase41AssertRequiredSubjects(t, want, seen)
}
