package interp_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/execution"
	"github.com/szTheory/schway/internal/compiler/interp"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

const phase41WCSuffix = "  write_u64(lines)\n  write_text(\" \")\n  write_u64(words)\n  write_text(\" \")\n  write_u64(bytes)\n  write_newline()\n}"

func phase41InterpreterFixture(t *testing.T, suffix string, mutateScan func(string) string) (string, string) {
	t.Helper()
	root := t.TempDir()
	canonical := testsupport.ProjectPath("examples", "longest_line", "wc.schway")
	entryBytes, err := os.ReadFile(canonical)
	if err != nil {
		t.Fatal(err)
	}
	scanPath := testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway")
	scanBytes, err := os.ReadFile(scanPath)
	if err != nil {
		t.Fatal(err)
	}
	entry := string(entryBytes)
	if suffix != "" {
		if strings.Count(entry, phase41WCSuffix) != 1 {
			t.Fatal("canonical wc output suffix anchor changed")
		}
		entry = strings.Replace(entry, phase41WCSuffix, suffix, 1)
	}
	scan := string(scanBytes)
	if mutateScan != nil {
		scan = mutateScan(scan)
	}
	entryPath := filepath.Join(root, "wc.schway")
	libPath := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(libPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entryPath, []byte(entry), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(libPath, []byte(scan), 0o600); err != nil {
		t.Fatal(err)
	}
	return entryPath, root
}

func phase41CheckedProgram(t *testing.T, entryPath string) session.CheckResult {
	t.Helper()
	checked, err := session.CheckFile(entryPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("Phase41 fixture diagnostics: %+v", checked.Diagnostics)
	}
	return checked
}

func phase41RunInterpreter(t *testing.T, programPath, root string, input []byte, limit int) interp.ApplicationResult {
	t.Helper()
	program := phase41CheckedProgram(t, programPath).Program
	inputPath := filepath.Join(root, "input.bin")
	if err := os.WriteFile(inputPath, input, 0o600); err != nil {
		t.Fatal(err)
	}
	restore := interp.SetApplicationOutputLimitForTest(limit)
	defer restore()
	result, err := interp.RunFileApplication(program, "main", inputPath)
	if err != nil {
		t.Fatalf("RunFileApplication: %v", err)
	}
	return result
}

func TestPhase41UnitFileApplicationTracer(t *testing.T) {
	t.Run("zero-write", func(t *testing.T) {
		path, root := phase41InterpreterFixture(t, "}", nil)
		result := phase41RunInterpreter(t, path, root, []byte("ignored"), -1)
		if result.Execution.Outcome.Kind != execution.OutcomeReturned || len(result.Output) != 0 || result.OutputLimitExceeded {
			t.Fatalf("zero-write Unit result=%+v, want returned with no bytes", result)
		}
	})
	t.Run("empty-text-and-LF", func(t *testing.T) {
		path, root := phase41InterpreterFixture(t, "  write_text(\"\")\n  write_newline()\n}", nil)
		result := phase41RunInterpreter(t, path, root, []byte("ignored"), -1)
		if result.Execution.Outcome.Kind != execution.OutcomeReturned || !bytes.Equal(result.Output, []byte("\n")) {
			t.Fatalf("empty-text Unit output=%q outcome=%+v, want one explicit LF", result.Output, result.Execution.Outcome)
		}
	})
	t.Run("maximum-U64-decimal", func(t *testing.T) {
		path, root := phase41InterpreterFixture(t, "  write_u64(lines)\n  write_newline()\n}", func(source string) string {
			anchor := "  var lines = 0"
			if strings.Count(source, anchor) != 1 {
				t.Fatal("scan line counter anchor changed")
			}
			return strings.Replace(source, anchor, "  var lines = 18446744073709551615", 1)
		})
		result := phase41RunInterpreter(t, path, root, []byte(""), -1)
		if result.Execution.Outcome.Kind != execution.OutcomeReturned || string(result.Output) != "18446744073709551615\n" {
			t.Fatalf("maximum-U64 output=%q outcome=%+v", result.Output, result.Execution.Outcome)
		}
	})
	t.Run("renamed-product-fields", func(t *testing.T) {
		path, root := phase41InterpreterFixture(t, "", func(source string) string {
			for _, pair := range [][2]string{{"  lines: U64", "  row_total: U64"}, {"  words: U64", "  token_total: U64"}, {"  bytes: U64", "  byte_total: U64"}, {"  longest_line_bytes: U64", "  widest_row: U64"}, {"    lines: lines", "    row_total: lines"}, {"    words: words", "    token_total: words"}, {"    bytes: length", "    byte_total: length"}, {"    longest_line_bytes: maximum", "    widest_row: maximum"}} {
				if strings.Count(source, pair[0]) != 1 {
					t.Fatalf("scan field anchor count for %q changed", pair[0])
				}
				source = strings.Replace(source, pair[0], pair[1], 1)
			}
			return source
		})
		entry, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]string{{"stats.lines", "stats.row_total"}, {"stats.words", "stats.token_total"}, {"stats.bytes", "stats.byte_total"}} {
			entry = []byte(strings.Replace(string(entry), pair[0], pair[1], 1))
		}
		if err := os.WriteFile(path, entry, 0o600); err != nil {
			t.Fatal(err)
		}
		result := phase41RunInterpreter(t, path, root, []byte("a b\n"), -1)
		if result.Execution.Outcome.Kind != execution.OutcomeReturned || string(result.Output) != "1 2 4\n" {
			t.Fatalf("renamed product result=%+v output=%q", result.Execution.Outcome, result.Output)
		}
	})
}

func TestPhase41UnitFileApplicationOutputCap(t *testing.T) {
	const limit = 4
	cases := []struct {
		name, suffix, want string
		exceeded           bool
	}{
		{name: "cap-minus-one", suffix: "  write_text(\"abc\")\n", want: "abc"},
		{name: "cap-exact", suffix: "  write_text(\"abcd\")\n", want: "abcd"},
		{name: "cap-plus-one", suffix: "  write_text(\"abcde\")\n", want: "", exceeded: true},
		{name: "whole-crossing-chunk", suffix: "  write_text(\"abc\")\n  write_text(\"de\")\n", want: "abc", exceeded: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			path, root := phase41InterpreterFixture(t, test.suffix+"}", nil)
			result := phase41RunInterpreter(t, path, root, []byte(""), limit)
			if string(result.Output) != test.want || result.OutputLimitExceeded != test.exceeded {
				t.Fatalf("output=%q limitExceeded=%t outcome=%+v, want %q/%t", result.Output, result.OutputLimitExceeded, result.Execution.Outcome, test.want, test.exceeded)
			}
			if test.exceeded && result.Execution.Outcome.Kind != execution.OutcomeDefect {
				t.Fatalf("crossing result outcome=%+v, want defect", result.Execution.Outcome)
			}
			if !test.exceeded && result.Execution.Outcome.Kind != execution.OutcomeReturned {
				t.Fatalf("accepted result outcome=%+v, want returned", result.Execution.Outcome)
			}
		})
	}
}

func TestPhase41UnitFileSinkTransportControls(t *testing.T) {
	children := []string{"zero-writes", "exact-cap", "rejected-crossing-chunk", "retained-prefix", "no-effect-replay"}
	seen := make(map[string]bool, len(children))
	run := func(name, suffix string, input []byte, limit int, want string, exceeded bool) interp.ApplicationResult {
		t.Helper()
		path, root := phase41InterpreterFixture(t, suffix, nil)
		result := phase41RunInterpreter(t, path, root, input, limit)
		if string(result.Output) != want || result.OutputLimitExceeded != exceeded {
			t.Fatalf("%s sink output=%q exceeded=%t outcome=%+v, want %q/%t", name, result.Output, result.OutputLimitExceeded, result.Execution.Outcome, want, exceeded)
		}
		if exceeded && result.Execution.Outcome.Kind != execution.OutcomeDefect {
			t.Fatalf("%s sink outcome=%+v, want output-limit defect", name, result.Execution.Outcome)
		}
		if !exceeded && result.Execution.Outcome.Kind != execution.OutcomeReturned {
			t.Fatalf("%s sink outcome=%+v, want returned", name, result.Execution.Outcome)
		}
		if len(result.Execution.LiveResources) != 0 {
			t.Fatalf("%s sink left resources live: %v", name, result.Execution.LiveResources)
		}
		return result
	}
	for _, name := range children {
		name := name
		t.Run(name, func(t *testing.T) {
			if seen[name] {
				t.Fatalf("duplicate sink subject %q", name)
			}
			seen[name] = true
			switch name {
			case "zero-writes":
				run(name, "}", []byte("ignored"), 0, "", false)
			case "exact-cap":
				run(name, "  write_text(\"abcd\")\n}", []byte("ignored"), 4, "abcd", false)
			case "rejected-crossing-chunk":
				run(name, "  write_text(\"ab\")\n  write_text(\"cde\")\n}", []byte("ignored"), 4, "ab", true)
			case "retained-prefix":
				run(name, "  write_text(\"ab\")\n  write_text(\"cd\")\n  write_text(\"ef\")\n}", []byte("ignored"), 4, "abcd", true)
			case "no-effect-replay":
				path, root := phase41InterpreterFixture(t, "  write_text(\"ab\")\n  write_text(\"cde\")\n}", nil)
				checked := phase41CheckedProgram(t, path)
				scanID := ""
				for _, function := range checked.Program.Functions {
					if function.Name == "scan" {
						scanID = function.ID
					}
				}
				if scanID == "" {
					t.Fatal("checked program omitted the shared scan function")
				}
				inputPath := filepath.Join(root, "input.bin")
				if err := os.WriteFile(inputPath, []byte("a b\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				restore := interp.SetApplicationOutputLimitForTest(4)
				result, err := interp.RunFileApplicationWithEvidenceForTest(checked.Program, "main", inputPath)
				restore()
				if err != nil {
					t.Fatalf("RunFileApplication on retained-prefix case: %v", err)
				}
				calls := 0
				for _, event := range result.Execution.Events {
					if event.Kind == "function.called" && event.CalleeFunctionID == scanID {
						calls++
					}
				}
				if string(result.Output) != "ab" || !result.OutputLimitExceeded || result.Execution.Outcome.Kind != execution.OutcomeDefect || calls != 1 || len(result.Execution.LiveResources) != 0 {
					t.Fatalf("no-replay result output=%q exceeded=%t outcome=%+v scan_calls=%d live=%v, want one scan call, prefix ab, defect, discharged owner", result.Output, result.OutputLimitExceeded, result.Execution.Outcome, calls, result.Execution.LiveResources)
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("sink subjects=%d, want %d", len(seen), len(children))
	}
}
