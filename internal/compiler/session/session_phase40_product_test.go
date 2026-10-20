package session_test

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
	"github.com/szTheory/schway/internal/compiler/session"
)

const phase40LocalProductTracerSource = `module phase40.local_product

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

func phase40CheckedLocalProduct(t *testing.T) session.CheckResult {
	t.Helper()
	checked := session.Check([]byte(phase40LocalProductTracerSource))
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("local product source should be admitted; got diagnostics: %+v", checked.Diagnostics)
	}
	return checked
}

func TestPhase40LocalProductTracer(t *testing.T) {
	want := []string{"interpreter", "core-peer", "origin-peer", "path-peer"}
	seen := make(map[string]bool, len(want))
	checkedCount := 0
	run := func(name string, test func(*testing.T)) {
		t.Run(name, test)
		if seen[name] {
			t.Errorf("duplicate tracer subject %q", name)
			return
		}
		seen[name] = true
		checkedCount++
	}
	run("interpreter", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		result, err := interp.Run(checked.Program, "main", "7")
		if err != nil || result.Outcome.Value != "7" {
			t.Fatalf("interpreter product projection = (%+v, %v), want 7", result.Outcome, err)
		}
	})
	run("core-peer", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		result := corevalidate.Validate(checked.Program)
		if !result.Valid {
			t.Fatalf("raw-core peer refused checked local product: %+v", result.Problems)
		}
	})
	run("origin-peer", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		if problems := originvalidate.ValidatePublished(checked.Program); len(problems) != 0 {
			t.Fatalf("origin peer refused checked local product: %+v", problems)
		}
	})
	run("path-peer", func(t *testing.T) {
		checked := phase40CheckedLocalProduct(t)
		if err := pathoracle.ValidateLocalOwnerPaths(checked.Program); err != nil {
			t.Fatalf("path peer refused checked local product: %v", err)
		}
	})
	if checkedCount != len(want) {
		t.Fatalf("tracer subject count = %d, want %d", checkedCount, len(want))
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing tracer subject %q", name)
		}
	}
}
