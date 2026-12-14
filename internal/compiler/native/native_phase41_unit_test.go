package native_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase41PhysicalReceipt struct {
	Allocations int
	Frees       int
	Doubles     int
	BytesRead   int
	Opens       int
	Closes      int
}

type phase41PhysicalRun struct {
	Outcome native.RunOutcome
	Stdout  string
	Stderr  string
	Receipt phase41PhysicalReceipt
	Order   string
}

const phase41OutputHooks = `
#include <errno.h>
void phase41_order_note(char);
static size_t phase41_output_fwrite(const void *, size_t, size_t, FILE *);
static int phase41_output_fflush(FILE *);
#define fwrite phase41_output_fwrite
#define fflush phase41_output_fflush
`

const phase41OutputImplementations = `
#undef fwrite
#undef fflush
static const char *phase41_output_fault(void) {
  const char *value = getenv("SCHWAY_PHASE41_OUTPUT_FAULT");
  return value == NULL ? "" : value;
}
static size_t phase41_output_fwrite(const void *data, size_t size, size_t count, FILE *stream) {
  static int first = 1;
  size_t length = size * count;
  const char *fault = phase41_output_fault();
  if (first) { first = 0; phase41_order_note('O'); }
  if (strcmp(fault, "failed-fwrite") == 0) { errno = EIO; return 0u; }
  if (strcmp(fault, "short-fwrite") == 0 && length > 2u) return fwrite(data, 1u, 2u, stream);
  return fwrite(data, size, count, stream);
}
static int phase41_output_fflush(FILE *stream) {
  static int failed;
  const char *fault = phase41_output_fault();
  if (!failed && (strcmp(fault, "flush-failure") == 0 || strcmp(fault, "cap-prefix-flush-fails") == 0)) {
    int status;
    failed = 1;
    status = fflush(stream);
    if (status != 0) return status;
    errno = EIO;
    return EOF;
  }
  return fflush(stream);
}
`

const phase41SignalLauncherSource = `
#define _POSIX_C_SOURCE 200809L
#include <fcntl.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
int main(int argc, char **argv) {
  struct sigaction action;
  struct sigaction observed;
  const char *witness_path;
  if (argc < 4) return 100;
  memset(&action, 0, sizeof action);
  action.sa_handler = strcmp(argv[1], "ignored") == 0 ? SIG_IGN : SIG_DFL;
  if (sigemptyset(&action.sa_mask) != 0 || sigaction(SIGPIPE, &action, NULL) != 0) return 101;
  if (sigaction(SIGPIPE, NULL, &observed) != 0) return 102;
  if (observed.sa_handler != action.sa_handler) return 103;
  witness_path = getenv("SCHWAY_PHASE41_LAUNCHER_WITNESS_PATH");
  if (witness_path != NULL && witness_path[0] != '\0') {
    const char *witness = observed.sa_handler == SIG_IGN ? "ignored\n" : "default\n";
    size_t length = strlen(witness);
    int descriptor = open(witness_path, O_WRONLY | O_CREAT | O_TRUNC, 0600);
    if (descriptor < 0) return 104;
    if (write(descriptor, witness, length) != (ssize_t)length) return 105;
    if (close(descriptor) != 0) return 106;
  }
  execv(argv[2], &argv[2]);
  (void)fprintf(stderr, "launcher exec failed\n");
  return 107;
}
`

func phase41LauncherWitnessPath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "launcher-disposition")
	t.Setenv("SCHWAY_PHASE41_LAUNCHER_WITNESS_PATH", path)
	return path
}

func phase41AssertLauncherDisposition(t *testing.T, path, want string) {
	t.Helper()
	witness, err := os.ReadFile(path)
	if err != nil || string(witness) != want+"\n" {
		t.Fatalf("signal launcher witness=%q err=%v, want %q", witness, err, want)
	}
}

func phase41PhysicalCopy(t *testing.T) (string, string, string) {
	t.Helper()
	phase29RequireClang(t)
	project := testsupport.ProjectPath("examples", "longest_line")
	root := t.TempDir()
	for _, relative := range []string{"wc.schway", "lib/scan.schway", "adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		data, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatalf("read shared wc closure %s: %v", relative, err)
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
	if err := os.WriteFile(adapterPath, []byte(adapter), 0o600); err != nil {
		t.Fatal(err)
	}
	observer, err := os.ReadFile(testsupport.ProjectPath("internal", "compiler", "native", "testdata", "phase31_observer.c"))
	if err != nil {
		t.Fatal(err)
	}
	observed := string(observer)
	observed = phase39LongestLineReplaceOnce(t, observed,
		"static unsigned long bytes_read;\nstatic unsigned long read_calls;",
		"static unsigned long bytes_read;\nstatic unsigned long read_calls;\nstatic unsigned long opens;\nstatic unsigned long closes;\n\nstatic void order_note(char mark) {\n  const char *path = getenv(\"SCHWAY_PHASE41_ORDER_PATH\");\n  int descriptor;\n  if (path == NULL || path[0] == '\\0') return;\n  descriptor = open(path, O_WRONLY | O_APPEND | O_CREAT, 0600);\n  if (descriptor >= 0) { (void)write(descriptor, &mark, 1u); (void)close(descriptor); }\n}\nvoid phase41_order_note(char mark) { order_note(mark); }")
	observed = phase39LongestLineReplaceOnce(t, observed,
		"allocations=%lu frees=%lu doubles=%lu bytes_read=%lu\\n\", allocations, frees, doubles, bytes_read)",
		"allocations=%lu frees=%lu doubles=%lu bytes_read=%lu opens=%lu closes=%lu\\n\", allocations, frees, doubles, bytes_read, opens, closes)")
	observed = phase39LongestLineReplaceOnce(t, observed, "int phase31_observer_open(const char *path, int flags) {\n  ensure();", "int phase31_observer_open(const char *path, int flags) {\n  ensure();\n  opens++;")
	observed = phase39LongestLineReplaceOnce(t, observed, "  if (amount > 0) bytes_read += (unsigned long)amount;", "  if (amount > 0) bytes_read += (unsigned long)amount;")
	observed = phase39LongestLineReplaceOnce(t, observed, "    allocations++;\n    track(pointer);", "    allocations++;\n    track(pointer);\n    order_note('A');")
	observed = phase39LongestLineReplaceOnce(t, observed, "  frees++;\n  free(pointer);", "  frees++;\n  order_note('F');\n  free(pointer);")
	observed = phase39LongestLineReplaceOnce(t, observed, "int phase31_observer_close(int descriptor) {\n  int status = close(descriptor);", "int phase31_observer_close(int descriptor) {\n  int status;\n  status = close(descriptor);\n  closes++;\n  order_note('C');")
	observerPath := filepath.Join(root, "phase31_observer.c")
	if err := os.WriteFile(observerPath, []byte(observed), 0o600); err != nil {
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
	return root, filepath.Join(root, "wc.schway"), manifestPath
}

func phase41BuildPhysical(t *testing.T, entry, manifest string, limit int) string {
	return phase41BuildPhysicalMutant(t, entry, manifest, limit, "")
}

func phase41BuildPhysicalMutant(t *testing.T, entry, manifest string, limit int, mutant string) string {
	t.Helper()
	artifact := filepath.Join(t.TempDir(), fmt.Sprintf("wc-physical-%d", limit))
	restoreLimit := cgen.SetApplicationOutputLimitForTest(limit)
	restoreMutation := native.SetApplicationCSourceMutationForTest(func(source string) string {
		anchor := "#include \"local/adapter.h\"\n\n"
		if strings.Count(source, anchor) != 1 {
			t.Fatalf("generated wc C adapter include anchor count=%d", strings.Count(source, anchor))
		}
		source = strings.Replace(source, anchor, anchor+phase41OutputHooks, 1)
		if mutant != "" {
			source = phase41MutatePhysicalRelease(t, source, mutant)
		}
		return source + phase41OutputImplementations
	})
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	_, diagnostics, err := session.BuildApplicationFile(ctx, entry, artifact, native.DefaultRunner(), manifest)
	restoreMutation()
	restoreLimit()
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build physical wc C: diagnostics=%+v err=%v", diagnostics, err)
	}
	return artifact
}

func phase41MutatePhysicalRelease(t *testing.T, source, mutant string) string {
	t.Helper()
	const marker = "  schway_file_bytes_release("
	if strings.Count(source, marker) != 1 {
		t.Fatalf("generated wc C release call count=%d, want one paired release", strings.Count(source, marker))
	}
	start := strings.Index(source, marker)
	lineEnd := strings.IndexByte(source[start:], '\n')
	if lineEnd < 0 {
		t.Fatal("generated wc C paired release has no line ending")
	}
	lineEnd += start
	line := source[start:lineEnd]
	if !strings.Contains(line, "/* paired release:") {
		t.Fatalf("generated wc C release line is not the paired owner discharge: %q", line)
	}
	call := strings.TrimSpace(strings.SplitN(line, ";", 2)[0]) + ";"
	removed := "  /* phase41 physical mutant removed the paired release */"
	source = source[:start] + removed + source[lineEnd:]
	switch mutant {
	case "missing-free":
		return source
	case "release-after-output":
		const returned = "  if (!schway_record_event(\"function.returned\""
		index := strings.Index(source[start:], returned)
		if index < 0 {
			t.Fatal("generated wc C return event not found after the paired release")
		}
		index += start
		return source[:index] + "  " + call + " /* phase41 physical mutant delayed release */\n" + source[index:]
	default:
		t.Fatalf("unknown physical release mutant %q", mutant)
		return source
	}
}

func phase41WriteInput(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.bin")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func phase41ParsePhysicalReceipt(t *testing.T, path string) phase41PhysicalReceipt {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read physical observer receipt: %v", err)
	}
	var receipt phase41PhysicalReceipt
	count, err := fmt.Sscanf(string(data), "allocations=%d frees=%d doubles=%d bytes_read=%d opens=%d closes=%d", &receipt.Allocations, &receipt.Frees, &receipt.Doubles, &receipt.BytesRead, &receipt.Opens, &receipt.Closes)
	if err != nil || count != 6 {
		t.Fatalf("parse physical receipt %q: fields=%d err=%v", data, count, err)
	}
	return receipt
}

func phase41RunPhysical(t *testing.T, artifact, input, adapterFault, outputFault string) phase41PhysicalRun {
	t.Helper()
	receiptPath := filepath.Join(t.TempDir(), "physical-receipt")
	orderPath := filepath.Join(t.TempDir(), "physical-order")
	t.Setenv("SCHWAY_PHASE31_FAULT", adapterFault)
	t.Setenv("SCHWAY_PHASE31_RECEIPT", receiptPath)
	t.Setenv("SCHWAY_PHASE41_ORDER_PATH", orderPath)
	t.Setenv("SCHWAY_PHASE41_OUTPUT_FAULT", outputFault)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	outcome, err := native.RunApplication(ctx, artifact, input, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run physical wc under adapter fault %q/output fault %q: %v", adapterFault, outputFault, err)
	}
	order, err := os.ReadFile(orderPath)
	if errors.Is(err, os.ErrNotExist) {
		order = nil
	} else if err != nil {
		t.Fatal(err)
	}
	return phase41PhysicalRun{Outcome: outcome, Stdout: stdout.String(), Stderr: stderr.String(), Receipt: phase41ParsePhysicalReceipt(t, receiptPath), Order: string(order)}
}

func phase41PhysicalSemanticResult(run phase41PhysicalRun, code int, stdout, stderr string) error {
	if run.Outcome.Kind != native.RunExited || run.Outcome.ExitCode != code || run.Stdout != stdout || run.Stderr != stderr {
		return fmt.Errorf("native tuple=(%+v,%q,%q), want exit %d, %q, %q", run.Outcome, run.Stdout, run.Stderr, code, stdout, stderr)
	}
	return nil
}

func phase41PhysicalAcceptance(run phase41PhysicalRun, code int, stdout, stderr, order string, receipt phase41PhysicalReceipt) error {
	if err := phase41PhysicalSemanticResult(run, code, stdout, stderr); err != nil {
		return err
	}
	if run.Order != order || run.Receipt != receipt {
		return fmt.Errorf("physical order/receipt=(%q,%+v), want (%q,%+v)", run.Order, run.Receipt, order, receipt)
	}
	return nil
}

func phase41AssertPhase41Run(t *testing.T, run phase41PhysicalRun, code int, stdout, stderr, order string, receipt phase41PhysicalReceipt) {
	t.Helper()
	if err := phase41PhysicalAcceptance(run, code, stdout, stderr, order, receipt); err != nil {
		t.Fatal(err)
	}
}

func phase41CompileSignalLauncher(t *testing.T) string {
	t.Helper()
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Fatalf("required signal launcher lane unavailable: clang: %v", err)
	}
	root := t.TempDir()
	source := filepath.Join(root, "signal-launcher.c")
	binary := filepath.Join(root, "signal-launcher")
	if err := os.WriteFile(source, []byte(phase41SignalLauncherSource), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, clang, "-std=c17", "-Wall", "-Wextra", "-Werror", "-pedantic", source, "-o", binary)
	if stdout, stderr, err := testsupport.RunBounded(command); err != nil {
		t.Fatalf("compile signal launcher: %v\n%s%s", err, stdout, stderr)
	}
	return binary
}

type phase41ClosedPipeRun struct {
	status syscall.WaitStatus
	stderr string
}

func phase41RunClosedPipe(t *testing.T, launcher, disposition, executable string, args ...string) phase41ClosedPipeRun {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	commandArgs := append([]string{disposition, executable}, args...)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, launcher, commandArgs...)
	command.Stdout = writer
	var stderr bytes.Buffer
	command.Stderr = &stderr
	runErr := command.Run()
	if command.ProcessState == nil {
		t.Fatalf("closed-pipe launcher did not produce a process state: %v", runErr)
	}
	wait, ok := command.ProcessState.Sys().(syscall.WaitStatus)
	if !ok {
		t.Fatalf("closed-pipe launcher status has unexpected type %T", command.ProcessState.Sys())
	}
	if ctx.Err() != nil {
		t.Fatalf("closed-pipe launcher timed out: %v", ctx.Err())
	}
	if runErr != nil {
		var exitError *exec.ExitError
		if !errors.As(runErr, &exitError) {
			t.Fatalf("closed-pipe launcher failed to run: %v", runErr)
		}
	}
	return phase41ClosedPipeRun{status: wait, stderr: stderr.String()}
}

func phase41WriteOrderEnvironment(t *testing.T, orderPath, receiptPath, fault string) {
	t.Helper()
	t.Setenv("SCHWAY_PHASE31_FAULT", "none")
	t.Setenv("SCHWAY_PHASE31_RECEIPT", receiptPath)
	t.Setenv("SCHWAY_PHASE41_ORDER_PATH", orderPath)
	t.Setenv("SCHWAY_PHASE41_OUTPUT_FAULT", fault)
}

func TestPhase41UnitFilePhysicalCleanup(t *testing.T) {
	root, entry, manifest := phase41PhysicalCopy(t)
	faithful := phase41BuildPhysical(t, entry, manifest, 65536)
	capArtifact := phase41BuildPhysical(t, entry, manifest, 4)
	small := phase41WriteInput(t, []byte("a b\n"))
	over := phase41WriteInput(t, bytes.Repeat([]byte{'x'}, 65537))
	missing := filepath.Join(t.TempDir(), "missing-input")
	children := []string{"success", "cap", "short-write", "flush-failure", "default-sigpipe", "ignored-sigpipe", "file-unavailable", "file-too-large", "alloc-failed", "physical-missing-free-mutant-reached", "physical-release-after-output-mutant-reached"}
	seen := make(map[string]bool, len(children))
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate physical cleanup subject %q", child)
			}
			seen[child] = true
			switch child {
			case "success":
				run := phase41RunPhysical(t, faithful, small, "none", "")
				phase41AssertPhase41Run(t, run, 0, "1 2 4\n", "", "ACFO", phase41PhysicalReceipt{Allocations: 1, Frees: 1, BytesRead: 4, Opens: 1, Closes: 1})
			case "cap":
				run := phase41RunPhysical(t, capArtifact, small, "none", "")
				phase41AssertPhase41Run(t, run, 65, "1 2 ", "schway: application output limit exceeded\n", "ACFO", phase41PhysicalReceipt{Allocations: 1, Frees: 1, BytesRead: 4, Opens: 1, Closes: 1})
			case "short-write":
				long := phase41WriteInput(t, bytes.Repeat([]byte{'\n'}, 65536))
				run := phase41RunPhysical(t, faithful, long, "none", "short-fwrite")
				if run.Outcome.Kind != native.RunExited || run.Outcome.ExitCode != 3 || run.Stdout != "65" || run.Stderr != "schway: unable to write application output\n" || run.Order != "ACFO" || run.Receipt != (phase41PhysicalReceipt{Allocations: 1, Frees: 1, BytesRead: 65536, Opens: 1, Closes: 1}) {
					t.Fatalf("short-write physical result=%+v, want retained 65/status3/ACFO/one release", run)
				}
			case "flush-failure":
				run := phase41RunPhysical(t, faithful, small, "none", "flush-failure")
				phase41AssertPhase41Run(t, run, 3, "1 2 4\n", "schway: unable to write application output\n", "ACFO", phase41PhysicalReceipt{Allocations: 1, Frees: 1, BytesRead: 4, Opens: 1, Closes: 1})
			case "default-sigpipe", "ignored-sigpipe":
				launcher := phase41CompileSignalLauncher(t)
				orderPath := filepath.Join(t.TempDir(), "order")
				receiptPath := filepath.Join(t.TempDir(), "receipt")
				witnessPath := phase41LauncherWitnessPath(t)
				phase41WriteOrderEnvironment(t, orderPath, receiptPath, "")
				disposition := "default"
				if child == "ignored-sigpipe" {
					disposition = "ignored"
				}
				result := phase41RunClosedPipe(t, launcher, disposition, faithful, small)
				phase41AssertLauncherDisposition(t, witnessPath, disposition)
				order, err := os.ReadFile(orderPath)
				if err != nil || string(order) != "ACFO" {
					t.Fatalf("broken-pipe owner order=%q err=%v, want release before output", order, err)
				}
				if child == "default-sigpipe" {
					if !result.status.Signaled() || result.status.Signal() != syscall.SIGPIPE || result.stderr != "" {
						t.Fatalf("default broken pipe status=%v stderr=%q, want raw SIGPIPE and no application diagnostic", result.status, result.stderr)
					}
				} else if !result.status.Exited() || result.status.ExitStatus() != 3 || result.stderr != "schway: unable to write application output\n" {
					t.Fatalf("ignored broken pipe status=%v stderr=%q, want EPIPE transport exit 3", result.status, result.stderr)
				}
			case "file-unavailable":
				run := phase41RunPhysical(t, faithful, missing, "none", "")
				phase41AssertPhase41Run(t, run, 65, "", "FileError.FileUnavailable\n", "", phase41PhysicalReceipt{Opens: 1})
			case "file-too-large":
				run := phase41RunPhysical(t, faithful, over, "none", "")
				phase41AssertPhase41Run(t, run, 65, "", "FileError.FileTooLarge\n", "AFC", phase41PhysicalReceipt{Allocations: 1, Frees: 1, BytesRead: 65537, Opens: 1, Closes: 1})
			case "alloc-failed":
				run := phase41RunPhysical(t, faithful, small, "malloc-null", "")
				phase41AssertPhase41Run(t, run, 65, "", "FileError.AllocFailed\n", "C", phase41PhysicalReceipt{BytesRead: 0, Opens: 1, Closes: 1})
			case "physical-missing-free-mutant-reached", "physical-release-after-output-mutant-reached":
				mutant := "missing-free"
				if child == "physical-release-after-output-mutant-reached" {
					mutant = "release-after-output"
				}
				cases := []struct {
					artifact string
					input    string
					code     int
					stdout   string
					stderr   string
				}{
					{artifact: faithful, input: small, code: 0, stdout: "1 2 4\n"},
					{artifact: capArtifact, input: small, code: 65, stdout: "1 2 ", stderr: "schway: application output limit exceeded\n"},
				}
				for _, scenario := range cases {
					wantReceipt := phase41PhysicalReceipt{Allocations: 1, Frees: 1, BytesRead: 4, Opens: 1, Closes: 1}
					for _, baseline := range []string{"before", "after"} {
						run := phase41RunPhysical(t, scenario.artifact, scenario.input, "none", "")
						if err := phase41PhysicalAcceptance(run, scenario.code, scenario.stdout, scenario.stderr, "ACFO", wantReceipt); err != nil {
							t.Fatalf("faithful %s baseline failed: %v", baseline, err)
						}
						if baseline == "before" {
							mutated := phase41BuildPhysicalMutant(t, entry, manifest, 65536, mutant)
							if scenario.code == 65 {
								mutated = phase41BuildPhysicalMutant(t, entry, manifest, 4, mutant)
							}
							run = phase41RunPhysical(t, mutated, scenario.input, "none", "")
							if err := phase41PhysicalSemanticResult(run, scenario.code, scenario.stdout, scenario.stderr); err != nil {
								t.Fatalf("%s mutant changed the admitted result instead of physical cleanup: %v", mutant, err)
							}
							wantBadOrder := "ACO"
							wantBadReceipt := phase41PhysicalReceipt{Allocations: 1, BytesRead: 4, Opens: 1, Closes: 1}
							if mutant == "release-after-output" && scenario.code == 0 {
								wantBadOrder = "ACOF"
								wantBadReceipt.Frees = 1
							}
							if run.Order != wantBadOrder || run.Receipt != wantBadReceipt {
								t.Fatalf("%s mutant physical observation=(%q,%+v), want (%q,%+v)", mutant, run.Order, run.Receipt, wantBadOrder, wantBadReceipt)
							}
							if err := phase41PhysicalAcceptance(run, scenario.code, scenario.stdout, scenario.stderr, "ACFO", wantReceipt); err == nil {
								t.Fatalf("%s mutant passed physical order/receipt acceptance: %+v", mutant, run)
							}
						}
					}
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("physical cleanup subjects=%d, want %d (fixture %s)", len(seen), len(children), root)
	}
}

func phase41BuildCLI(t *testing.T) string {
	t.Helper()
	root := testsupport.ProjectPath()
	cli := filepath.Join(t.TempDir(), "schway")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "build", "-o", cli, "./cmd/schway")
	command.Dir = root
	command.Env = append(os.Environ(), "GOCACHE=/tmp/ai-lang-verification-gocache")
	if stdout, stderr, err := testsupport.RunBounded(command); err != nil {
		t.Fatalf("build public CLI: %v\n%s%s", err, stdout, stderr)
	}
	return cli
}

func TestPhase41UnitFileBrokenPipeOutcomes(t *testing.T) {
	root, entry, manifest := phase41PhysicalCopy(t)
	artifact := phase41BuildPhysical(t, entry, manifest, 65536)
	input := phase41WriteInput(t, []byte("a b\n"))
	launcher := phase41CompileSignalLauncher(t)
	cli := phase41BuildCLI(t)
	children := []string{"default-direct", "default-public", "ignored-direct", "ignored-public", "evidence-raw-signal-wrapper125"}
	seen := make(map[string]bool, len(children))
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate broken-pipe process subject %q", child)
			}
			seen[child] = true
			var result phase41ClosedPipeRun
			switch child {
			case "default-direct", "ignored-direct":
				disposition := "default"
				if child == "ignored-direct" {
					disposition = "ignored"
				}
				witnessPath := phase41LauncherWitnessPath(t)
				result = phase41RunClosedPipe(t, launcher, disposition, artifact, input)
				phase41AssertLauncherDisposition(t, witnessPath, disposition)
				if child == "default-direct" {
					if !result.status.Signaled() || result.status.Signal() != syscall.SIGPIPE || result.stderr != "" {
						t.Fatalf("default direct process=(%v,%q), want raw SIGPIPE", result.status, result.stderr)
					}
				} else if !result.status.Exited() || result.status.ExitStatus() != 3 || result.stderr != "schway: unable to write application output\n" {
					t.Fatalf("ignored direct process=(%v,%q), want exit3 EPIPE diagnostic", result.status, result.stderr)
				}
			case "default-public", "ignored-public":
				disposition := "default"
				if child == "ignored-public" {
					disposition = "ignored"
				}
				witnessPath := phase41LauncherWitnessPath(t)
				args := []string{"run", "--engine=native", testsupport.ProjectPath("examples", "longest_line", "wc.schway"), "--manifest", testsupport.ProjectPath("examples", "longest_line", "file_bytes.bindings.json"), "--", input}
				result = phase41RunClosedPipe(t, launcher, disposition, cli, args...)
				phase41AssertLauncherDisposition(t, witnessPath, disposition)
				if child == "default-public" {
					if !result.status.Exited() || result.status.ExitStatus() != 141 || result.stderr != "" {
						t.Fatalf("default public CLI=(%v,%q), want normalized141 without app diagnostic", result.status, result.stderr)
					}
				} else if !result.status.Exited() || result.status.ExitStatus() != 141 || result.stderr != "" {
					t.Fatalf("ignored public CLI=(%v,%q), want Go-reset native SIGPIPE normalized141 without app diagnostic", result.status, result.stderr)
				}
			case "evidence-raw-signal-wrapper125":
				witnessPath := phase41LauncherWitnessPath(t)
				reportPath := filepath.Join(t.TempDir(), "evidence-report.json")
				args := []string{"app", "run", artifact, "--report", reportPath, "--evidence=events", "--", input}
				// The same run with a readable pipe must be complete, or the
				// 125 below would prove nothing about the broken pipe.
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				if stdout, stderr, err := testsupport.RunBounded(exec.CommandContext(ctx, cli, args...)); err != nil {
					t.Fatalf("healthy evidence run: %v\n%s%s", err, stdout, stderr)
				}
				healthyData, err := os.ReadFile(reportPath)
				if err != nil {
					t.Fatalf("read healthy evidence report: %v", err)
				}
				var healthyReport native.ApplicationEvidenceReport
				if err := json.Unmarshal(healthyData, &healthyReport); err != nil {
					t.Fatalf("decode healthy evidence report: %v", err)
				}
				if healthyReport.CaptureStatus != native.EvidenceStatusComplete {
					t.Fatalf("healthy evidence report capture=%s", healthyReport.CaptureStatus)
				}
				result = phase41RunClosedPipe(t, launcher, "default", cli, args...)
				phase41AssertLauncherDisposition(t, witnessPath, "default")
				if !result.status.Exited() || result.status.ExitStatus() != 125 || !strings.Contains(result.stderr, "native.evidence_incomplete") {
					t.Fatalf("evidence wrapper=(%v,%q), want capture/tool status125", result.status, result.stderr)
				}
				data, err := os.ReadFile(reportPath)
				if err != nil {
					t.Fatalf("read raw-signal evidence report: %v", err)
				}
				var report native.ApplicationEvidenceReport
				if err := json.Unmarshal(data, &report); err != nil {
					t.Fatalf("decode evidence report: %v", err)
				}
				if report.ProcessOutcome.Kind != native.RunSignaled || report.ProcessOutcome.SignalNumber != int(syscall.SIGPIPE) || report.CaptureStatus != native.EvidenceStatusIncomplete || report.Verified {
					t.Fatalf("evidence report raw process/capture=%+v/%s verified=%t, want signal SIGPIPE, incomplete capture, unverified", report.ProcessOutcome, report.CaptureStatus, report.Verified)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("broken-pipe process subjects=%d, want %d (fixture %s)", len(seen), len(children), root)
	}
}
