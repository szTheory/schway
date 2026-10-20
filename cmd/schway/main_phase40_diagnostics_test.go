package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/exitcode"
)

func TestPhase40ProductDiagnosticGuidance(t *testing.T) {
	children := []string{"unknown-projection", "unsupported-constructor", "bound-local-correction", "unbound-local-control"}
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
			case "unsupported-constructor":
				source = `module phase40.literal_diagnostic
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let count = Count { value: 7 }
  count
}
`
			case "bound-local-correction":
				source = `module phase40.bound_correction
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let value = 7
  let count = Count { value: value }
  count
}
`
			case "unbound-local-control":
				source = `module phase40.unbound_control
export {}
record Count { value: U64 }
fn main(input: U64) -> Count {
  let count = Count { value: absent }
  count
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
			if child == "bound-local-correction" {
				if code != exitcode.Success || stderr != "" || !strings.Contains(stdout, "check pass") {
					t.Fatalf("bound-local correction = (%d,%q,%q), want a passing check", code, stdout, stderr)
				}
				return
			}
			if code != exitcode.Invalid || stdout != "" || stderr == "" {
				t.Fatalf("CLI check = (%d,%q,%q), want invalid source on stderr", code, stdout, stderr)
			}
			var wants []string
			var markerLine, markerToken string
			switch child {
			case "unknown-projection":
				wants = []string{"check.product_projection", `record "Count"`, `field "typo"`, "select a declared field"}
				markerLine, markerToken = "  let result = count.typo", "typo"
			case "unsupported-constructor":
				wants = []string{"surface.unsupported_product_form", "bound U64 locals", "Example:", "record Count { value: U64 }", "let value = 7", "let count = Count { value: value }"}
				markerLine, markerToken = "  let count = Count { value: 7 }", "7"
			case "unbound-local-control":
				wants = []string{"name.unknown", "constructor value must name an already-bound local"}
				markerLine, markerToken = "  let count = Count { value: absent }", "absent"
			}
			for _, want := range wants {
				if !strings.Contains(stderr, want) {
					t.Errorf("real CLI diagnostic omitted %q:\n%s", want, stderr)
				}
			}
			if child != "unbound-local-control" {
				phase40AssertHumanMarker(t, stderr, markerLine, markerToken)
			}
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
