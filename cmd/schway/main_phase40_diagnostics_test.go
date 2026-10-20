package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/exitcode"
)

func TestPhase40ProductDiagnosticGuidance(t *testing.T) {
	children := []string{"unknown-projection"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate diagnostic sample %q", child)
			}
			seen[child] = true
			var source string
			switch child {
			case "unknown-projection":
				source = `module phase40.diagnostic_cli
export {}
record Count { value: U64 }
fn main(input: U64) -> U64 {
  let count = Count { value: input }
  let result = count.typo
  result
}
`
			default:
				t.Fatalf("unregistered diagnostic sample %q", child)
			}
			path := filepath.Join(t.TempDir(), "main.schway")
			if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := captureLangRun(t, []string{"check", path})
			if code != exitcode.Invalid || stdout != "" || stderr == "" {
				t.Fatalf("CLI check = (%d,%q,%q), want invalid source on stderr", code, stdout, stderr)
			}
			for _, want := range []string{"check.product_projection", `record "Count"`, `field "typo"`, "select a declared field"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("real CLI diagnostic omitted %q:\n%s", want, stderr)
				}
			}
			phase40AssertHumanMarker(t, stderr, "  let result = count.typo", "typo")
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("diagnostic samples executed=%d, want exact inventory %v (seen=%v)", len(seen), children, seen)
	}
}

func phase40AssertHumanMarker(t *testing.T, output, sourceLine, token string) {
	t.Helper()
	lines := strings.Split(output, "\n")
	for index, line := range lines {
		if line != sourceLine {
			continue
		}
		if index+1 >= len(lines) {
			t.Fatalf("human output ended after source line %q: %q", sourceLine, output)
		}
		want := strings.Index(sourceLine, token)
		got := strings.Index(lines[index+1], "^")
		if want < 0 || got != want {
			t.Fatalf("marker column=%d, want token %q at column %d; source=%q marker=%q", got, token, want, sourceLine, lines[index+1])
		}
		return
	}
	t.Fatalf("human output omitted source line %q: %q", sourceLine, output)
}
