package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// phase43CaseCount is the number of case rows the frozen receipt manifest
// holds. A manifest with any other count is refused rather than judged on what
// it happens to contain.
const phase43CaseCount = 39

// phase43Case is one "# case" row of testdata/receipts/M006.manifest.
type phase43Case struct {
	Program, Key string
	Exit         int
	Stdout       string
	Stderr       string
}

// phase43Program names how one replayed program is built.
type phase43Program struct {
	Source   string
	Manifest string
	File     bool // argument is a materialized input file path, not the key
}

var phase43Programs = map[string]phase43Program{
	"checksum":        {"examples/checksum/checksum.schway", "examples/checksum/file_bytes.bindings.json", true},
	"adler_low":       {"examples/checksum/adler_low.schway", "examples/checksum/file_bytes.bindings.json", true},
	"adler32_cli":     {"examples/checksum/adler32_cli.schway", "examples/phase29/fixture_bytes.bindings.json", false},
	"adler32_fixture": {"examples/phase29/adler32_fixture.schway", "examples/phase29/fixture_bytes.bindings.json", false},
	"byte_index_oob":  {"examples/phase29/byte_index_oob.schway", "examples/phase29/fixture_bytes.bindings.json", false},
	"sum_to_n":        {"examples/sum_to_n.schway", "", false},
	"fizzbuzz":        {"examples/fizzbuzz.schway", "", false},
}

// phase43ReceiptCases parses every "# case " line. It refuses a malformed row,
// an unknown program, a repeated (program, key) pair and any row count other
// than phase43CaseCount.
func phase43ReceiptCases(manifest string) ([]phase43Case, error) {
	var cases []phase43Case
	seen := map[string]bool{}
	for _, line := range strings.Split(manifest, "\n") {
		rest, ok := strings.CutPrefix(line, "# case ")
		if !ok {
			continue
		}
		fields := strings.SplitN(rest, " ", 5)
		if len(fields) != 5 {
			return nil, fmt.Errorf("malformed case line %q", line)
		}
		if _, known := phase43Programs[fields[0]]; !known {
			return nil, fmt.Errorf("case line %q: unknown program %q", line, fields[0])
		}
		code, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, fmt.Errorf("case line %q: %v", line, err)
		}
		id := fields[0] + "/" + fields[1]
		if seen[id] {
			return nil, fmt.Errorf("case %s appears twice", id)
		}
		seen[id] = true
		cases = append(cases, phase43Case{fields[0], fields[1], code, fields[3], fields[4]})
	}
	if len(cases) != phase43CaseCount {
		return nil, fmt.Errorf("manifest holds %d case rows, want exactly %d", len(cases), phase43CaseCount)
	}
	return cases, nil
}

// phase43Want resolves one expected stream: "-" is empty, "@path" is that
// repository file's bytes, anything else gets a trailing newline.
func phase43Want(value string) (string, error) {
	switch {
	case value == "-":
		return "", nil
	case strings.HasPrefix(value, "@"):
		data, err := os.ReadFile(testsupport.ProjectPath(strings.TrimPrefix(value, "@")))
		return string(data), err
	default:
		return value + "\n", nil
	}
}

// phase43CaseProblem returns "" when the run matches the row exactly, else a
// description of every difference.
func phase43CaseProblem(c phase43Case, exit int, stdout, stderr []byte) string {
	var problems []string
	if exit != c.Exit {
		problems = append(problems, fmt.Sprintf("exit=%d want %d", exit, c.Exit))
	}
	for _, stream := range []struct {
		name, want string
		got        []byte
	}{{"stdout", c.Stdout, stdout}, {"stderr", c.Stderr, stderr}} {
		want, err := phase43Want(stream.want)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s expectation %q: %v", stream.name, stream.want, err))
			continue
		}
		if string(stream.got) != want {
			problems = append(problems, fmt.Sprintf("%s=%q want %q", stream.name, stream.got, want))
		}
	}
	return strings.Join(problems, "; ")
}

func phase43ManifestText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(testsupport.ProjectPath("testdata", "receipts", "M006.manifest"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestPhase43ReceiptCaseTable runs every case row of the frozen receipt
// manifest through a built schway binary, in manifest order and then in
// reverse order, replacing the binary cases the CI replay steps ran.
func TestPhase43ReceiptCaseTable(t *testing.T) {
	manifest := phase43ManifestText(t)

	t.Run("controls", func(t *testing.T) {
		lines := strings.Split(manifest, "\n")
		var caseIdx []int
		for i, l := range lines {
			if strings.HasPrefix(l, "# case ") {
				caseIdx = append(caseIdx, i)
			}
		}
		if len(caseIdx) != phase43CaseCount {
			t.Fatalf("manifest has %d case lines, want %d", len(caseIdx), phase43CaseCount)
		}
		removed := append([]string{}, lines[:caseIdx[0]]...)
		removed = append(removed, lines[caseIdx[0]+1:]...)
		if _, err := phase43ReceiptCases(strings.Join(removed, "\n")); err == nil {
			t.Fatal("a 38-row manifest was accepted")
		}
		dup := append([]string{}, lines...)
		dup = append(dup, lines[caseIdx[0]])
		if _, err := phase43ReceiptCases(strings.Join(dup, "\n")); err == nil {
			t.Fatal("a 40-row manifest with a repeated row was accepted")
		}
		// Same count, repeated pair: replace the last row by a copy of the first.
		swapped := append([]string{}, lines...)
		swapped[caseIdx[len(caseIdx)-1]] = lines[caseIdx[0]]
		if _, err := phase43ReceiptCases(strings.Join(swapped, "\n")); err == nil || !strings.Contains(err.Error(), "twice") {
			t.Fatalf("a repeated (program, key) pair was not refused by name: %v", err)
		}
		if _, err := phase43ReceiptCases("no case rows here\n"); err == nil {
			t.Fatal("a manifest with no case rows was accepted")
		}
		if _, err := phase43ReceiptCases(strings.Replace(manifest, "# case sum_to_n 15", "# case no_such_program 15", 1)); err == nil {
			t.Fatal("an unknown program was accepted")
		}
		if _, err := phase43ReceiptCases(strings.Replace(manifest, "# case sum_to_n 15 0 120 -", "# case sum_to_n 15 0 120", 1)); err == nil {
			t.Fatal("a malformed row was accepted")
		}
		good := phase43Case{"sum_to_n", "15", 0, "120", "-"}
		if p := phase43CaseProblem(good, 0, []byte("120\n"), nil); p != "" {
			t.Fatalf("matching run reported a problem: %s", p)
		}
		for name, got := range map[string]struct {
			exit   int
			out    string
			errOut string
		}{
			"exit":   {1, "120\n", ""},
			"stdout": {0, "121\n", ""},
			"stderr": {0, "120\n", "x\n"},
		} {
			if p := phase43CaseProblem(good, got.exit, []byte(got.out), []byte(got.errOut)); p == "" {
				t.Fatalf("altered %s was not reported", name)
			}
		}
	})

	cases, err := phase43ReceiptCases(manifest)
	if err != nil {
		t.Fatal(err)
	}

	if _, clangErr := exec.LookPath("clang"); clangErr != nil {
		if phase32NativePolicy(clangErr, os.Getenv) {
			t.Fatalf("clang is required on this host: %v", clangErr)
		}
		t.Skip("env:clang toolchain unavailable on this host")
	}

	schway := testsupport.BuildCLI(t)
	work := t.TempDir()
	artifacts := map[string]string{}
	for _, name := range []string{"checksum", "adler_low", "adler32_cli", "adler32_fixture", "byte_index_oob", "sum_to_n", "fizzbuzz"} {
		p := phase43Programs[name]
		artifact := filepath.Join(work, name)
		args := []string{"build", testsupport.ProjectPath(p.Source)}
		if p.Manifest != "" {
			args = append(args, "--manifest", testsupport.ProjectPath(p.Manifest))
		}
		args = append(args, "--output", artifact)
		result := testsupport.RunCLI(t, schway, nil, args...)
		if result.Exit != 0 {
			t.Fatalf("build %s: exit=%d stdout=%q stderr=%q", name, result.Exit, result.Stdout, result.Stderr)
		}
		artifacts[name] = artifact
	}

	matrix := map[string]testsupport.ChecksumCase{}
	for _, c := range testsupport.ChecksumCaseMatrix() {
		matrix[c.Name] = c
	}

	run := func(t *testing.T, c phase43Case, inputs string) {
		arg := c.Key
		if phase43Programs[c.Program].File {
			input, ok := matrix[c.Key]
			if !ok {
				t.Fatalf("no checksum input for key %q", c.Key)
			}
			arg = testsupport.MaterializeChecksumCase(t, filepath.Join(inputs, c.Program), input)
		}
		result := testsupport.RunCLI(t, schway, nil, "app", "run", artifacts[c.Program], "--", arg)
		if problem := phase43CaseProblem(c, result.Exit, result.Stdout, result.Stderr); problem != "" {
			t.Fatalf("%s/%s: %s", c.Program, c.Key, problem)
		}
	}

	forward := t.TempDir()
	for _, c := range cases {
		t.Run(c.Program+"/"+c.Key, func(t *testing.T) { run(t, c, forward) })
	}
	backward := t.TempDir()
	for i := len(cases) - 1; i >= 0; i-- {
		c := cases[i]
		t.Run("reversed/"+c.Program+"/"+c.Key, func(t *testing.T) { run(t, c, backward) })
	}
}
