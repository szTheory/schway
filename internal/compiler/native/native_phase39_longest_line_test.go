package native_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

const phase39LongestLineObserverHooks = "#include <stddef.h>\n#include <sys/stat.h>\n#include <sys/types.h>\n\n" +
	"int phase31_observer_open(const char *, int);\n" +
	"int phase31_observer_fstat(int, struct stat *);\n" +
	"ssize_t phase31_observer_read(int, void *, size_t);\n" +
	"void *phase31_observer_malloc(size_t);\n" +
	"void *phase31_observer_realloc(void *, size_t);\n" +
	"void phase31_observer_free(void *);\n" +
	"int phase31_observer_close(int);\n\n" +
	"#define SCHWAY_FILE_BYTES_OPEN phase31_observer_open\n" +
	"#define SCHWAY_FILE_BYTES_FSTAT phase31_observer_fstat\n" +
	"#define SCHWAY_FILE_BYTES_READ phase31_observer_read\n" +
	"#define SCHWAY_FILE_BYTES_MALLOC phase31_observer_malloc\n" +
	"#define SCHWAY_FILE_BYTES_REALLOC phase31_observer_realloc\n" +
	"#define SCHWAY_FILE_BYTES_FREE phase31_observer_free\n" +
	"#define SCHWAY_FILE_BYTES_CLOSE phase31_observer_close\n\n"

type phase39LongestLineReceipt struct {
	Allocations int
	Frees       int
	Doubles     int
	BytesRead   int
	Opens       int
	Closes      int
	ReadCalls   int
	MaxRequest  int
}

type phase39LongestLineRunResult struct {
	Outcome native.RunOutcome
	Stdout  string
	Stderr  string
	Receipt phase39LongestLineReceipt
}

func phase39LongestLineReplaceOnce(t *testing.T, source, anchor, replacement string) string {
	t.Helper()
	if count := strings.Count(source, anchor); count != 1 {
		t.Fatalf("Phase39 adapter anchor %q occurs %d times, want exactly one", anchor, count)
	}
	return strings.Replace(source, anchor, replacement, 1)
}

func phase39LongestLineTrackedSnapshot(t *testing.T) map[string][]byte {
	t.Helper()
	root := testsupport.ProjectPath("examples", "longest_line")
	paths := []string{
		filepath.Join(root, "adapter.c"),
		filepath.Join(root, "adapter.h"),
		filepath.Join(root, "longest_line.schway"),
		filepath.Join(root, "file_bytes.bindings.json"),
		filepath.Join(root, "lib", "longest_line.schway"),
		filepath.Join(root, "lib", "scan.schway"),
		testsupport.ProjectPath("internal", "compiler", "native", "testdata", "phase31_observer.c"),
	}
	snapshot := make(map[string][]byte, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		snapshot[path] = data
	}
	return snapshot
}

func phase39LongestLineAssertSnapshot(t *testing.T, snapshot map[string][]byte) {
	t.Helper()
	for path, original := range snapshot {
		current, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(current, original) {
			t.Errorf("private Phase39 control changed tracked bytes: %s (read error: %v)", path, err)
		}
	}
}

func phase39LongestLineCopy(t *testing.T, mutate func(string) string) (root, artifact string) {
	return phase39LongestLineCopyWithProjection(t, mutate, "longest_line_bytes", nil)
}

func phase39LongestLineCopyWithProjection(t *testing.T, mutate func(string) string, projection string, flags []string) (root, artifact string) {
	t.Helper()
	phase29RequireClang(t)
	if projection != "lines" && projection != "words" && projection != "bytes" && projection != "longest_line_bytes" {
		t.Fatalf("unsupported shared-scan projection %q", projection)
	}
	sourceRoot := testsupport.ProjectPath("examples", "longest_line")
	root = t.TempDir()
	for _, relative := range []string{"adapter.c", "adapter.h", "longest_line.schway", "file_bytes.bindings.json", "lib/longest_line.schway", "lib/scan.schway"} {
		data, err := os.ReadFile(filepath.Join(sourceRoot, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatal(err)
		}
		if relative == "longest_line.schway" && projection != "longest_line_bytes" {
			const anchor = "stats.longest_line_bytes"
			if strings.Count(string(data), anchor) != 1 {
				t.Fatalf("shared-scan entry projection anchor occurs %d times, want one", strings.Count(string(data), anchor))
			}
			data = []byte(strings.Replace(string(data), anchor, "stats."+projection, 1))
		}
		destination := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	adapterPath := filepath.Join(root, "adapter.c")
	adapterBytes, err := os.ReadFile(adapterPath)
	if err != nil {
		t.Fatal(err)
	}
	adapter := phase39LongestLineReplaceOnce(t, string(adapterBytes), "#include \"adapter.h\"\n", phase39LongestLineObserverHooks+"#include \"adapter.h\"\n")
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
	observerPath := filepath.Join(root, "phase31_observer.c")
	if err := os.WriteFile(observerPath, []byte(observed), 0o600); err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		adapter = mutate(adapter)
	}
	if err := os.WriteFile(adapterPath, []byte(adapter), 0o600); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(root, "file_bytes.bindings.json")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var manifest native.BindingManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatal(err)
	}
	manifest.Sources = append(manifest.Sources, "phase31_observer.c")
	manifestBytes, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	captured := ""
	restore := native.SetApplicationCSourceMutationForTest(func(source string) string {
		captured = source
		return source
	})
	defer restore()
	artifact = filepath.Join(t.TempDir(), "longest_line")
	entry := filepath.Join(root, "longest_line.schway")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if len(flags) > 0 {
		restoreFlags := native.SetApplicationFlagsForTest(flags)
		defer restoreFlags()
	}
	_, diagnostics, err := session.BuildApplicationFile(ctx, entry, artifact, native.DefaultRunner(), manifestPath)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build copied Phase39 application: diagnostics=%+v err=%v", diagnostics, err)
	}
	if captured == "" {
		t.Fatal("native build did not expose the generated Phase39 consumer source")
	}
	return root, artifact
}

func phase39LongestLineInput(t *testing.T, data []byte) (string, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "phase39-private-native-path-marker")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "phase39-private-native-basename")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, filepath.Base(dir) + " " + filepath.Base(path)
}

func phase39LongestLineExecute(t *testing.T, artifact, path, fault string) phase39LongestLineRunResult {
	t.Helper()
	receiptPath := filepath.Join(t.TempDir(), "receipt")
	t.Setenv("SCHWAY_PHASE31_FAULT", fault)
	t.Setenv("SCHWAY_PHASE31_RECEIPT", receiptPath)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	outcome, err := native.RunApplication(ctx, artifact, path, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run Phase39 artifact under %q: %v", fault, err)
	}
	data, err := os.ReadFile(receiptPath)
	if err != nil {
		t.Fatalf("read Phase39 physical receipt: %v", err)
	}
	var receipt phase39LongestLineReceipt
	count, err := fmt.Sscanf(string(data), "allocations=%d frees=%d doubles=%d bytes_read=%d opens=%d closes=%d read_calls=%d max_request=%d", &receipt.Allocations, &receipt.Frees, &receipt.Doubles, &receipt.BytesRead, &receipt.Opens, &receipt.Closes, &receipt.ReadCalls, &receipt.MaxRequest)
	if err != nil || count != 8 {
		t.Fatalf("parse malformed Phase39 physical receipt %q: fields=%d err=%v", data, count, err)
	}
	return phase39LongestLineRunResult{Outcome: outcome, Stdout: stdout.String(), Stderr: stderr.String(), Receipt: receipt}
}

func phase39LongestLineAssertPhysical(t *testing.T, receipt phase39LongestLineReceipt, want phase39LongestLineReceipt) {
	t.Helper()
	if receipt != want {
		t.Fatalf("physical receipt=%+v, want %+v", receipt, want)
	}
}

func phase39LongestLineAssertSuccess(t *testing.T, run phase39LongestLineRunResult, output string) {
	t.Helper()
	if run.Outcome.Kind != native.RunExited || run.Outcome.ExitCode != 0 || run.Stdout != output || run.Stderr != "" {
		t.Fatalf("Phase39 native outcome=%+v stdout=%q stderr=%q, want exit 0 and %q", run.Outcome, run.Stdout, run.Stderr, output)
	}
}

func phase39LongestLineAssertTyped(t *testing.T, run phase39LongestLineRunResult, alternative, privatePath string) {
	t.Helper()
	want := "FileError." + alternative + "\n"
	if run.Outcome.Kind != native.RunExited || run.Outcome.ExitCode != 65 || run.Stdout != "" || run.Stderr != want {
		t.Fatalf("Phase39 native outcome=%+v stdout=%q stderr=%q, want exit 65 and %q", run.Outcome, run.Stdout, run.Stderr, want)
	}
	for _, marker := range strings.Fields(privatePath) {
		if strings.Contains(run.Stdout, marker) || strings.Contains(run.Stderr, marker) {
			t.Fatalf("private path marker %q leaked from Phase39 failure: stdout=%q stderr=%q", marker, run.Stdout, run.Stderr)
		}
	}
}

func TestPhase39LongestLinePhysicalCleanup(t *testing.T) {
	snapshot := phase39LongestLineTrackedSnapshot(t)
	t.Cleanup(func() { phase39LongestLineAssertSnapshot(t, snapshot) })
	_, faithful := phase39LongestLineCopy(t, nil)
	smallPath, smallPrivate := phase39LongestLineInput(t, []byte("x\nlast"))
	capPath, _ := phase39LongestLineInput(t, bytes.Repeat([]byte{'x'}, 65536))
	overPath, overPrivate := phase39LongestLineInput(t, bytes.Repeat([]byte{'x'}, 65537))

	t.Run("success-and-consumer-release", func(t *testing.T) {
		run := phase39LongestLineExecute(t, faithful, smallPath, "none")
		phase39LongestLineAssertSuccess(t, run, "4\n")
		phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{
			Allocations: 1, Frees: 1, Doubles: 0, BytesRead: 6, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537,
		})
	})

	t.Run("cap-and-cap-plus-one", func(t *testing.T) {
		capRun := phase39LongestLineExecute(t, faithful, capPath, "none")
		phase39LongestLineAssertSuccess(t, capRun, "65536\n")
		phase39LongestLineAssertPhysical(t, capRun.Receipt, phase39LongestLineReceipt{
			Allocations: 1, Frees: 1, Doubles: 0, BytesRead: 65536, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65537,
		})
		overRun := phase39LongestLineExecute(t, faithful, overPath, "none")
		phase39LongestLineAssertTyped(t, overRun, "FileTooLarge", overPrivate)
		phase39LongestLineAssertPhysical(t, overRun.Receipt, phase39LongestLineReceipt{
			Allocations: 1, Frees: 1, Doubles: 0, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537,
		})
	})

	t.Run("read-eio", func(t *testing.T) {
		run := phase39LongestLineExecute(t, faithful, smallPath, "read-eio")
		phase39LongestLineAssertTyped(t, run, "FileUnavailable", smallPrivate)
		phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{
			Allocations: 1, Frees: 1, Doubles: 0, BytesRead: 0, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537,
		})
	})

	t.Run("malloc-null", func(t *testing.T) {
		run := phase39LongestLineExecute(t, faithful, smallPath, "malloc-null")
		phase39LongestLineAssertTyped(t, run, "AllocFailed", smallPrivate)
		phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{
			Allocations: 0, Frees: 0, Doubles: 0, BytesRead: 0, Opens: 1, Closes: 1, ReadCalls: 0, MaxRequest: 0,
		})
	})

	t.Run("missing-free-mutant", func(t *testing.T) {
		_, mutant := phase39LongestLineCopy(t, func(adapter string) string {
			return phase39LongestLineReplaceOnce(t, adapter, "if (data != NULL) SCHWAY_FILE_BYTES_FREE(data);", "if (data != NULL) (void)data;")
		})
		run := phase39LongestLineExecute(t, mutant, overPath, "none")
		phase39LongestLineAssertTyped(t, run, "FileTooLarge", overPrivate)
		want := phase39LongestLineReceipt{Allocations: 1, Frees: 0, Doubles: 0, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537}
		if run.Receipt == (phase39LongestLineReceipt{Allocations: 1, Frees: 1, Doubles: 0, BytesRead: 65537, Opens: 1, Closes: 1, ReadCalls: 1, MaxRequest: 65537}) {
			t.Fatalf("missing-free mutant survived physical free assertion: %+v", run.Receipt)
		}
		phase39LongestLineAssertPhysical(t, run.Receipt, want)
		t.Logf("reached missing-free mutant after typed FileTooLarge outcome: %+v", run.Receipt)
	})

	t.Run("short-read-mutant", func(t *testing.T) {
		_, mutant := phase39LongestLineCopy(t, func(adapter string) string {
			return phase39LongestLineReplaceOnce(t, adapter,
				"(size_t)SCHWAY_FILE_BYTES_LIMIT + 1u - received);",
				"(size_t)SCHWAY_FILE_BYTES_LIMIT - received);")
		})
		run := phase39LongestLineExecute(t, mutant, overPath, "none")
		phase39LongestLineAssertSuccess(t, run, "65536\n")
		phase39LongestLineAssertPhysical(t, run.Receipt, phase39LongestLineReceipt{
			Allocations: 1, Frees: 1, Doubles: 0, BytesRead: 65536, Opens: 1, Closes: 1, ReadCalls: 2, MaxRequest: 65536,
		})
		t.Logf("reached short-read mutant and observed truncated success after %d physical bytes", run.Receipt.BytesRead)
	})
}
