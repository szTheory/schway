package cgen_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func TestPhase41UnitFileOutputLowering(t *testing.T) {
	wcPath := testsupport.ProjectPath("examples", "longest_line", "wc.schway")
	checked, err := session.CheckFile(wcPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("wc diagnostics: %+v", checked.Diagnostics)
	}
	restore := cgen.SetApplicationOutputLimitForTest(4)
	generated, err := cgen.EmitApplication(checked.Program)
	restore()
	if err != nil {
		t.Fatalf("EmitApplication(wc): %v", err)
	}
	for _, want := range []string{
		"#define SCHWAY_OUTPUT_LIMIT 4u",
		"static int schway_unit_write_bytes",
		"static int schway_unit_write_u64",
		"static void schway_unit_output_failure(int cap_failure)",
		"if (fflush(stdout) != 0)",
		"schway: application output limit exceeded\\n",
		"schway: unable to write application output\\n",
		"FileError.FileTooLarge",
		"FileError.FileUnavailable",
		"FileError.AllocFailed",
		"schway_unit_finish_output();",
	} {
		if !strings.Contains(generated, want) {
			t.Fatalf("generated Unit application omits %q", want)
		}
	}
	release := strings.Index(generated, "paired release:")
	write := strings.Index(generated, "explicit U64 output:")
	if release < 0 || write < 0 || release > write {
		t.Fatalf("generated release/output order = %d/%d, want release first", release, write)
	}
	if strings.Contains(generated, "schway_entry_output =") {
		t.Fatal("Unit application acquired an implicit return serializer")
	}
	if strings.Count(generated, "schway_unit_finish_output();") != 1 {
		t.Fatal("Unit application must check exactly one final stdout flush")
	}

	legacySource, err := os.ReadFile(testsupport.ProjectPath("examples", "fizzbuzz.schway"))
	if err != nil {
		t.Fatal(err)
	}
	legacy := session.Check(legacySource)
	if len(legacy.Diagnostics) != 0 {
		t.Fatalf("legacy FizzBuzz diagnostics: %+v", legacy.Diagnostics)
	}
	legacyC, err := cgen.EmitApplication(legacy.Program)
	if err != nil {
		t.Fatalf("EmitApplication(legacy U64): %v", err)
	}
	if strings.Contains(legacyC, "schway_unit_output_failure") || strings.Contains(legacyC, "schway_unit_finish_output") {
		t.Fatal("legacy U64 application gained Unit output error mapping")
	}
}

const phase41StdioFaultShim = `
#include <errno.h>
#include <stdlib.h>

static size_t phase41_fault_fwrite(const void *, size_t, size_t, FILE *);
static int phase41_fault_fflush(FILE *);
#define fwrite phase41_fault_fwrite
#define fflush phase41_fault_fflush
`

const phase41StdioFaultImplementations = `
#undef fwrite
#undef fflush
static const char *phase41_fault_mode(void) {
  const char *value = getenv("SCHWAY_PHASE41_STDIO_FAULT");
  return value == NULL ? "" : value;
}
static size_t phase41_fault_fwrite(const void *data, size_t size, size_t count, FILE *stream) {
  static int used;
  size_t length = size * count;
  const char *mode = phase41_fault_mode();
  if (!used && strcmp(mode, "failed-fwrite") == 0) { used = 1; errno = EIO; return 0u; }
  if (!used && strcmp(mode, "short-fwrite") == 0) {
    size_t accepted;
    used = 1;
    if (length <= 2u) return fwrite(data, size, count, stream);
    accepted = fwrite(data, 1u, 2u, stream);
    return accepted;
  }
  return fwrite(data, size, count, stream);
}
static int phase41_fault_fflush(FILE *stream) {
  static int used;
  const char *mode = phase41_fault_mode();
  if (!used && (strcmp(mode, "failed-final-fflush") == 0 || strcmp(mode, "cap-prefix-flush-fails") == 0)) {
    int status;
    used = 1;
    status = fflush(stream);
    if (status != 0) return status;
    errno = EIO;
    return EOF;
  }
  return fflush(stream);
}
`

func phase41BuildStdioFaultApplication(t *testing.T, limit int) string {
	t.Helper()
	wcPath := testsupport.ProjectPath("examples", "longest_line", "wc.schway")
	project := testsupport.ProjectPath("examples", "longest_line")
	root := t.TempDir()
	artifact := filepath.Join(t.TempDir(), fmt.Sprintf("wc-limit-%d", limit))
	checked, err := session.CheckFile(wcPath)
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("check wc fixture: diagnostics=%+v err=%v", checked.Diagnostics, err)
	}
	restoreLimit := cgen.SetApplicationOutputLimitForTest(limit)
	generated, err := cgen.EmitApplication(checked.Program)
	restoreLimit()
	if err != nil {
		t.Fatalf("emit wc application: %v", err)
	}
	anchor := "#include \"local/adapter.h\"\n\n"
	if strings.Count(generated, anchor) != 1 {
		t.Fatalf("generated C local adapter include anchor occurs %d times", strings.Count(generated, anchor))
	}
	generated = strings.Replace(generated, anchor, anchor+phase41StdioFaultShim, 1) + phase41StdioFaultImplementations
	generatedPath := filepath.Join(root, "generated.c")
	if err := os.WriteFile(generatedPath, []byte(generated), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"adapter.c", "adapter.h"} {
		data, err := os.ReadFile(filepath.Join(project, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "local"), 0o700); err != nil {
		t.Fatal(err)
	}
	adapterHeader, err := os.ReadFile(filepath.Join(root, "adapter.h"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "local", "adapter.h"), adapterHeader, 0o600); err != nil {
		t.Fatal(err)
	}
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Fatalf("required emitted-C transport lane unavailable: clang: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, clang, "-std=c17", "-Wall", "-Wextra", "-Werror", "-pedantic", "-O0", "-I", root, generatedPath, filepath.Join(root, "adapter.c"), "-o", artifact)
	if stdout, stderr, err := testsupport.RunBounded(command); err != nil {
		t.Fatalf("compile emitted C fault application: %v\n%s%s", err, stdout, stderr)
	}
	return artifact
}

func phase41RunStdioFaultApplication(t *testing.T, artifact string, input []byte, mode string) (string, string, int) {
	t.Helper()
	inputPath := filepath.Join(t.TempDir(), "input.bin")
	if err := os.WriteFile(inputPath, input, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SCHWAY_PHASE41_STDIO_FAULT", mode)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, artifact, inputPath)
	command.Env = append(os.Environ(), "SCHWAY_PHASE41_STDIO_FAULT="+mode)
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	code := 0
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			t.Fatalf("run generated C under %q: %v", mode, err)
		}
		code = exitError.ExitCode()
	}
	return stdout.String(), stderr.String(), code
}

func TestPhase41GeneratedCWriteAndFlushFailures(t *testing.T) {
	children := []string{"short-fwrite", "failed-fwrite", "failed-final-fflush", "cap-healthy-prefix", "cap-prefix-flush-fails", "exact-cap"}
	seen := make(map[string]bool, len(children))
	defaultArtifact := phase41BuildStdioFaultApplication(t, 65536)
	capArtifact := phase41BuildStdioFaultApplication(t, 4)
	exactArtifact := phase41BuildStdioFaultApplication(t, 6)
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate generated C transport subject %q", child)
			}
			seen[child] = true
			var input []byte
			artifact := defaultArtifact
			mode := child
			wantOut, wantErr, wantCode := "", "schway: unable to write application output\n", 3
			switch child {
			case "short-fwrite":
				input = bytes.Repeat([]byte{'\n'}, 65536)
				wantOut = "65"
			case "failed-fwrite":
				input = []byte("a b\n")
			case "failed-final-fflush":
				input = []byte("a b\n")
				wantOut = "1 2 4\n"
			case "cap-healthy-prefix":
				artifact = capArtifact
				input = []byte("a b\n")
				mode = ""
				wantOut, wantErr, wantCode = "1 2 ", "schway: application output limit exceeded\n", 65
			case "cap-prefix-flush-fails":
				artifact = capArtifact
				input = []byte("a b\n")
				wantOut = "1 2 "
			case "exact-cap":
				artifact = exactArtifact
				input = []byte("a b\n")
				mode = ""
				wantOut, wantErr, wantCode = "1 2 4\n", "", 0
			}
			stdout, stderr, code := phase41RunStdioFaultApplication(t, artifact, input, mode)
			if stdout != wantOut || stderr != wantErr || code != wantCode {
				t.Fatalf("generated C tuple=(%d,%q,%q), want (%d,%q,%q)", code, stdout, stderr, wantCode, wantOut, wantErr)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("generated C transport subjects=%d, want %d", len(seen), len(children))
	}
}
