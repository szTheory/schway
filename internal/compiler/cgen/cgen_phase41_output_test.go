package cgen_test

import (
	"os"
	"strings"
	"testing"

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
