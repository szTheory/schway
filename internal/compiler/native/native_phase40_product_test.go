package native_test

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/session"
)

func TestPhase40LocalProductNativeTracer(t *testing.T) {
	want := []string{"c17-O0"}
	seen := make(map[string]bool, len(want))
	for _, subject := range want {
		subject := subject
		t.Run(subject, func(t *testing.T) {
			checked := session.Check([]byte(phase40LocalProductSource))
			if len(checked.Diagnostics) != 0 {
				t.Fatalf("local product source should be admitted before C17 O0; got diagnostics: %+v", checked.Diagnostics)
			}
			artifact := filepath.Join(t.TempDir(), "product-tracer")
			_, diagnostics, err := session.BuildApplication(context.Background(), []byte(phase40LocalProductSource), artifact, native.DefaultRunner())
			if err != nil || len(diagnostics) != 0 {
				t.Fatalf("build local product C17 O0: diagnostics=%+v err=%v", diagnostics, err)
			}
			var stdout, stderr bytes.Buffer
			outcome, err := native.RunApplication(context.Background(), artifact, "7", &stdout, &stderr)
			if err != nil || outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout.String() != "7\n" || stderr.Len() != 0 {
				t.Fatalf("C17 O0 product projection = outcome=%+v stdout=%q stderr=%q err=%v; want 7\n", outcome, stdout.String(), stderr.String(), err)
			}
		})
		seen[subject] = true
	}
	if len(seen) != len(want) {
		t.Fatalf("native tracer subject count = %d, want %d", len(seen), len(want))
	}
	for _, subject := range want {
		if !seen[subject] {
			t.Errorf("missing native tracer subject %q", subject)
		}
	}
}

const phase40LocalProductSource = `module phase40.local_product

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
