package session_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// Phase 31 D-01: the Adler-32 library and the Phase 30 CLI moved into
// examples/checksum/. These pins keep the moved bytes from drifting.

const phase31LibrarySHA256 = "317ac13972a53eccd04a7ab84cc914aff755e77b881db6fcaf77fa5240ebcb4b"

const (
	phase31LibrarySuccessorRevision = "669ec2722cc27e256cf37912d1f96deebf79ed6b^"
	phase31LibrarySuccessorSHA256   = "16490db4e53cb9db287727a8e5918745aa412659e799dd2fd53b38805bb3bef1"
)

func phase31MoveDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func phase31LibrarySuccessorProblems(original, current []byte) []string {
	var problems []string
	if got := phase31MoveDigest(original); got != phase31LibrarySHA256 {
		problems = append(problems, "historical source hash does not match the original Phase31 pin")
	}
	if got := phase31MoveDigest(current); got != phase31LibrarySuccessorSHA256 {
		problems = append(problems, "current source hash does not match the recorded Phase35-08 successor")
	}

	oldBlock := []byte("  var r = b\n" + strings.Repeat("  r = r + r\n", 16))
	newBlock := []byte("  var r = b << 16\n")
	if got := bytes.Count(original, oldBlock); got != 1 {
		problems = append(problems, fmt.Sprintf("historical sixteen-doubling source block occurs %d times, want exactly 1", got))
	}
	if got := bytes.Count(current, newBlock); got != 1 {
		problems = append(problems, fmt.Sprintf("successor shift source block occurs %d times, want exactly 1", got))
	}
	if bytes.Count(original, oldBlock) == 1 {
		want := bytes.Replace(original, oldBlock, newBlock, 1)
		if !bytes.Equal(want, current) {
			problems = append(problems, "current source differs from the unique exact sixteen-doubling-to-shift transformation")
		}
	}
	return problems
}

func phase31HistoricalLibrary(t *testing.T) []byte {
	t.Helper()
	spec := phase31LibrarySuccessorRevision + ":examples/checksum/adler32.schway"
	result, err := testsupport.RunCLIErr(context.Background(), "git", nil, "-C", testsupport.ProjectPath(), "show", spec)
	if err != nil {
		t.Fatalf("read historical moved library %s: %v\nstdout=%q\nstderr=%q", spec, err, result.Stdout, result.Stderr)
	}
	if result.Exit != 0 {
		t.Fatalf("read historical moved library %s: exit=%d\nstdout=%q\nstderr=%q", spec, result.Exit, result.Stdout, result.Stderr)
	}
	return result.Stdout
}

func TestPhase31MovedLibraryIdentity(t *testing.T) {
	lib, err := os.ReadFile(testsupport.ProjectPath("examples", "checksum", "adler32.schway"))
	if err != nil {
		t.Fatalf("read moved library: %v", err)
	}
	original := phase31HistoricalLibrary(t)
	if problems := phase31LibrarySuccessorProblems(original, lib); len(problems) != 0 {
		t.Fatalf("moved library is not the exact Phase35-08 successor:\n%s", strings.Join(problems, "\n"))
	}

	cli, err := os.ReadFile(testsupport.ProjectPath("examples", "checksum", "adler32_cli.schway"))
	if err != nil {
		t.Fatalf("read moved CLI: %v", err)
	}
	header := ""
	for _, line := range strings.Split(string(cli), "\n") {
		if strings.HasPrefix(line, "module ") {
			header = line
			break
		}
	}
	if header != "module examples.checksum.adler32_cli" {
		t.Fatalf("moved CLI header = %q", header)
	}

	if _, err := os.Stat(testsupport.ProjectPath("examples", "phase30")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("old examples/phase30 directory must not exist, stat err = %v", err)
	}

	t.Run("non-inert", func(t *testing.T) {
		mutated := append([]byte(nil), lib...)
		mutated[len(mutated)/2] ^= 0x01
		if phase31MoveDigest(mutated) == phase31LibrarySHA256 {
			t.Fatal("a flipped byte did not change the digest; the control is inert")
		}
	})

	t.Run("source-successor-negative-controls", func(t *testing.T) {
		for _, shift := range []string{"15", "17"} {
			t.Run("wrong-shift-"+shift, func(t *testing.T) {
				wrong := bytes.Replace(lib, []byte("var r = b << 16"), []byte("var r = b << "+shift), 1)
				if problems := phase31LibrarySuccessorProblems(original, wrong); len(problems) == 0 {
					t.Fatalf("wrong shift %s was accepted", shift)
				}
			})
		}
		t.Run("unrelated-byte", func(t *testing.T) {
			unrelated := append([]byte(nil), lib...)
			unrelated[len(unrelated)/2] ^= 0x01
			if problems := phase31LibrarySuccessorProblems(original, unrelated); len(problems) == 0 {
				t.Fatal("unrelated byte change was accepted")
			}
		})
		t.Run("ambiguous-old-anchor", func(t *testing.T) {
			oldBlock := []byte("  var r = b\n" + strings.Repeat("  r = r + r\n", 16))
			ambiguous := append(append([]byte(nil), original...), oldBlock...)
			if problems := phase31LibrarySuccessorProblems(ambiguous, lib); len(problems) == 0 {
				t.Fatal("ambiguous historical source anchor was accepted")
			}
		})
		t.Run("missing-old-anchor", func(t *testing.T) {
			missing := bytes.Replace(original, []byte("  r = r + r\n"), nil, 1)
			if problems := phase31LibrarySuccessorProblems(missing, lib); len(problems) == 0 {
				t.Fatal("missing historical source anchor was accepted")
			}
		})
	})
}
