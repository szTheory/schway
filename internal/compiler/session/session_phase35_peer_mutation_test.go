package session_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// TestPhase35PeerTransferMutationControls changes the arithmetic in temporary
// implementation copies, then runs each value-deriving peer's named behavioral
// sink under Go's source overlay. A passing no-op overlay for every peer proves
// the child commands and selectors are live before the 15 wrong-result runs.
func TestPhase35PeerTransferMutationControls(t *testing.T) {
	const childSelector = "^TestPhase35ScalarTransferMutants$"
	peers := []phase35TransferPeer{
		{
			name: "check", packagePath: "./internal/compiler/check",
			sourcePath: "internal/compiler/check/scalar.go", transferSiteCount: 1,
			failureText: "did not derive expected",
			tests: []phase35TransferMutationCase{
				{name: "xor", childName: "xor_high-bit_pattern", before: "source.u64 ^ right.u64", after: "source.u64 & right.u64"},
				{name: "and", childName: "and_high-bits_to_all-zero", before: "source.u64 & right.u64", after: "source.u64 | right.u64"},
				{name: "or", childName: "or_overlapping_high-bit", before: "source.u64 | right.u64", after: "source.u64 ^ right.u64"},
				{name: "shift-left", childName: "left_shift_all-zero", before: "source.u64 << uint(amount)", after: "source.u64 >> uint(amount)"},
				{name: "shift-right", childName: "right_shift_high-bit", before: "source.u64 >> uint(amount)", after: "source.u64 << uint(amount)"},
			},
		},
		{
			name: "corevalidate", packagePath: "./internal/compiler/corevalidate",
			sourcePath: "internal/compiler/corevalidate/corevalidate.go", transferSiteCount: 2,
			failureText: "transfer failed to reach the static zero-remainder sink",
			tests: []phase35TransferMutationCase{
				{name: "xor", childName: "xor_zero", before: "source.u64 ^ right.u64", after: "source.u64 & right.u64"},
				{name: "and", childName: "and_zero", before: "source.u64 & right.u64", after: "source.u64 | right.u64"},
				{name: "or", childName: "or_overlapping_bit", before: "source.u64 | right.u64", after: "source.u64 ^ right.u64"},
				{name: "shift-left", childName: "shift_left_zero", before: "source.u64 << amount", after: "source.u64 >> amount"},
				{name: "shift-right", childName: "shift_right_one", before: "source.u64 >> amount", after: "source.u64 << amount"},
			},
		},
		{
			name: "originvalidate", packagePath: "./internal/compiler/originvalidate",
			sourcePath: "internal/compiler/originvalidate/originvalidate.go", transferSiteCount: 1,
			failureText: "transfer missed its static zero-remainder sink",
			tests: []phase35TransferMutationCase{
				{name: "xor", childName: "xor_zero", before: "source.u64 ^ right.u64", after: "source.u64 & right.u64"},
				{name: "and", childName: "and_zero", before: "source.u64 & right.u64", after: "source.u64 | right.u64"},
				{name: "or", childName: "or_overlapping_bit", before: "source.u64 | right.u64", after: "source.u64 ^ right.u64"},
				{name: "shift-left", childName: "shift_left_zero", before: "source.u64 << amount", after: "source.u64 >> amount"},
				{name: "shift-right", childName: "shift_right_one", before: "source.u64 >> amount", after: "source.u64 << amount"},
			},
		},
	}

	root := testsupport.ProjectPath()
	for _, peer := range peers {
		peer := peer
		t.Run(peer.name, func(t *testing.T) {
			implementationPath := testsupport.ProjectPath(peer.sourcePath)
			original, err := os.ReadFile(implementationPath)
			if err != nil {
				t.Fatalf("read %s implementation: %v", peer.name, err)
			}
			sourceHash := sha256.Sum256(original)
			hashText := hex.EncodeToString(sourceHash[:])

			t.Run("no-op-overlay", func(t *testing.T) {
				result, err := phase35RunTransferChild(t, root, peer, implementationPath, original, childSelector)
				if err != nil {
					t.Fatalf("no-op overlay child infrastructure failed: %v\nstdout=%q\nstderr=%q", err, result.Stdout, result.Stderr)
				}
				phase35RequireTransferChildRun(t, result, peer.tests, "PASS")
				t.Logf("no-op overlay PASS peer=%s source_sha256=%s selector=%s", peer.name, hashText, childSelector)
			})

			for _, mutation := range peer.tests {
				mutation := mutation
				t.Run(mutation.name, func(t *testing.T) {
					mutated, count := phase35ReplaceTransferLaw(string(original), mutation.before, mutation.after)
					if count != peer.transferSiteCount {
						t.Fatalf("%s %s mutation matched %d transfer sites, want %d; needle=%q", peer.name, mutation.name, count, peer.transferSiteCount, mutation.before)
					}
					if mutated == string(original) {
						t.Fatalf("%s %s mutation did not change its implementation copy", peer.name, mutation.name)
					}

					result, err := phase35RunTransferChild(t, root, peer, implementationPath, []byte(mutated), childSelector)
					if err != nil {
						t.Fatalf("%s %s transfer child infrastructure failed (not a mutant kill): %v\nstdout=%q\nstderr=%q", peer.name, mutation.name, err, result.Stdout, result.Stderr)
					}
					if result.Exit == 0 {
						t.Fatalf("%s %s wrong-result transfer mutant survived the named test\nstdout=%q\nstderr=%q", peer.name, mutation.name, result.Stdout, result.Stderr)
					}
					childName := "TestPhase35ScalarTransferMutants/" + mutation.childName
					output := phase35TransferChildOutput(result)
					if !strings.Contains(output, "=== RUN   "+childName) || !strings.Contains(output, "--- FAIL: "+childName) || !strings.Contains(output, peer.failureText) || strings.Contains(output, "[build failed]") || strings.Contains(output, "setup failed") || strings.Contains(output, "cannot find package") {
						t.Fatalf("%s %s child failed outside its reached behavioral assertion; wanted run/fail for %q and %q\nstdout=%q\nstderr=%q", peer.name, mutation.name, childName, peer.failureText, result.Stdout, result.Stderr)
					}
					t.Logf("mutant KILLED peer=%s operator=%s sites=%d source_sha256=%s named_failure=%s", peer.name, mutation.name, count, hashText, childName)
				})
			}
		})
	}
}

type phase35TransferPeer struct {
	name              string
	packagePath       string
	sourcePath        string
	transferSiteCount int
	failureText       string
	tests             []phase35TransferMutationCase
}

type phase35TransferMutationCase struct {
	name      string
	childName string
	before    string
	after     string
}

func phase35RunTransferChild(t *testing.T, root string, peer phase35TransferPeer, implementationPath string, source []byte, selector string) (testsupport.CLIResult, error) {
	t.Helper()
	overlayDir := t.TempDir()
	overlaySource := filepath.Join(overlayDir, filepath.Base(implementationPath))
	if err := os.WriteFile(overlaySource, source, 0o600); err != nil {
		return testsupport.CLIResult{}, fmt.Errorf("write overlay source: %w", err)
	}
	overlayPath := filepath.Join(overlayDir, "overlay.json")
	overlay := struct {
		Replace map[string]string `json:"Replace"`
	}{Replace: map[string]string{implementationPath: overlaySource}}
	encoded, err := json.Marshal(overlay)
	if err != nil {
		return testsupport.CLIResult{}, fmt.Errorf("encode overlay: %w", err)
	}
	if err := os.WriteFile(overlayPath, encoded, 0o600); err != nil {
		return testsupport.CLIResult{}, fmt.Errorf("write overlay: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 610*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "test", "-overlay="+overlayPath, peer.packagePath,
		"-run="+selector, "-count=1", "-v", "-timeout=600s")
	command.Dir = root
	command.Env = phase35TransferGoEnv(os.Environ())
	var stdout, stderr phase35TransferWriter
	command.Stdout, command.Stderr = &stdout, &stderr
	runErr := command.Run()
	result := testsupport.CLIResult{Stdout: stdout.bytes(), Stderr: stderr.bytes()}
	if ctx.Err() != nil {
		return result, fmt.Errorf("Phase35 transfer child timed out: %w", ctx.Err())
	}
	if stdout.overflowed() {
		return result, fmt.Errorf("Phase35 transfer child stdout exceeded %d bytes", testsupport.MaxCLIStreamBytes)
	}
	if stderr.overflowed() {
		return result, fmt.Errorf("Phase35 transfer child stderr exceeded %d bytes", testsupport.MaxCLIStreamBytes)
	}
	if runErr != nil {
		exitError, ok := runErr.(*exec.ExitError)
		if !ok || exitError.ExitCode() < 0 {
			return result, fmt.Errorf("start or reap Phase35 transfer child: %w", runErr)
		}
		result.Exit = exitError.ExitCode()
	}
	return result, nil
}

type phase35TransferWriter struct {
	buffer bytes.Buffer
	total  int
}

func (writer *phase35TransferWriter) Write(data []byte) (int, error) {
	writer.total += len(data)
	remaining := testsupport.MaxCLIStreamBytes + 1 - writer.buffer.Len()
	if remaining > len(data) {
		remaining = len(data)
	}
	if remaining > 0 {
		_, _ = writer.buffer.Write(data[:remaining])
	}
	return len(data), nil
}

func (writer *phase35TransferWriter) bytes() []byte { return bytes.Clone(writer.buffer.Bytes()) }

func (writer *phase35TransferWriter) overflowed() bool {
	return writer.total > testsupport.MaxCLIStreamBytes
}

func phase35TransferChildOutput(result testsupport.CLIResult) string {
	return string(result.Stdout) + string(result.Stderr)
}

func phase35TransferGoEnv(environment []string) []string {
	filtered := make([]string, 0, len(environment)+2)
	for _, entry := range environment {
		if !strings.HasPrefix(entry, "GOCACHE=") && !strings.HasPrefix(entry, "GOTOOLCHAIN=") {
			filtered = append(filtered, entry)
		}
	}
	return append(filtered, "GOCACHE=/tmp/ai-lang-verification-gocache", "GOTOOLCHAIN=local")
}

func phase35RequireTransferChildRun(t *testing.T, result testsupport.CLIResult, cases []phase35TransferMutationCase, status string) {
	t.Helper()
	output := phase35TransferChildOutput(result)
	wantExit := 0
	if status == "FAIL" {
		wantExit = -1
	}
	if (wantExit == 0 && result.Exit != 0) || (wantExit != 0 && result.Exit == 0) {
		t.Fatalf("child exit=%d, want status %s\nstdout=%q\nstderr=%q", result.Exit, status, result.Stdout, result.Stderr)
	}
	if !strings.Contains(output, "=== RUN   TestPhase35ScalarTransferMutants") || !strings.Contains(output, "--- "+status+": TestPhase35ScalarTransferMutants") {
		t.Fatalf("child output did not prove the named transfer test ran and ended %s:\nstdout=%q\nstderr=%q", status, result.Stdout, result.Stderr)
	}
	for _, mutation := range cases {
		name := "TestPhase35ScalarTransferMutants/" + mutation.childName
		if !strings.Contains(output, "=== RUN   "+name) || !strings.Contains(output, "--- "+status+": "+name) {
			t.Fatalf("child output did not prove operator subtest %q ran and ended %s:\nstdout=%q\nstderr=%q", name, status, result.Stdout, result.Stderr)
		}
	}
}

func phase35ReplaceTransferLaw(source, needle, replacement string) (string, int) {
	count := strings.Count(source, needle)
	return strings.ReplaceAll(source, needle, replacement), count
}
