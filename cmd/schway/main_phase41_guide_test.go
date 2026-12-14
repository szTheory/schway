package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/exitcode"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase41WCGuidanceBlock struct {
	Kind     string
	Attrs    map[string]string
	Commands []string
}

type phase41WCGuidance struct {
	Text   string
	Blocks []phase41WCGuidanceBlock
}

type phase41WCTuple struct {
	Exit           int
	Stdout, Stderr string
}

type phase41WCCase struct {
	Name, Path  string
	WC, Longest phase41WCTuple
}

type phase41WCCommandSpec struct {
	Kind    string
	Attrs   map[string]string
	Command string
}

var phase41WCFenceRE = regexp.MustCompile("^```sh doc-test=([a-z-]+)((?: [a-z0-9_-]+=[a-z0-9_-]+)*)$")

func phase41WCGuidanceRead(t testing.TB) (string, phase41WCGuidance) {
	t.Helper()
	path := testsupport.ProjectPath("examples", "longest_line", "README.md")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("tracked wc guide is required: %v", err)
	}
	guide, err := phase41WCParseGuidance(string(content))
	if err != nil {
		t.Fatalf("parse marked wc guide commands: %v", err)
	}
	return string(content), guide
}

func phase41WCParseGuidance(content string) (phase41WCGuidance, error) {
	guide := phase41WCGuidance{Text: content}
	lines := strings.Split(content, "\n")
	seen := map[string]bool{}
	for index := 0; index < len(lines); index++ {
		if !strings.Contains(lines[index], "doc-test=") {
			continue
		}
		match := phase41WCFenceRE.FindStringSubmatch(lines[index])
		if match == nil {
			return guide, fmt.Errorf("malformed marked fence at line %d", index+1)
		}
		block := phase41WCGuidanceBlock{Kind: match[1], Attrs: map[string]string{}}
		for _, attr := range strings.Fields(match[2]) {
			key, value, ok := strings.Cut(attr, "=")
			if !ok || key == "" || value == "" {
				return guide, fmt.Errorf("malformed fence attribute %q", attr)
			}
			if _, duplicate := block.Attrs[key]; duplicate {
				return guide, fmt.Errorf("duplicate fence attribute %q", key)
			}
			block.Attrs[key] = value
		}
		key := phase41WCBlockKey(block)
		if seen[key] {
			return guide, fmt.Errorf("duplicate marked command %q", key)
		}
		seen[key] = true
		closed, pending := false, ""
		for index++; index < len(lines); index++ {
			if lines[index] == "```" {
				closed = true
				break
			}
			if strings.Contains(lines[index], "doc-test=") {
				return guide, fmt.Errorf("nested or unclosed marked fence at line %d", index+1)
			}
			line := lines[index]
			if strings.HasSuffix(line, "\\") {
				pending += strings.TrimSpace(strings.TrimSuffix(line, "\\")) + " "
				continue
			}
			command := strings.TrimSpace(pending + strings.TrimSpace(line))
			pending = ""
			if command != "" {
				block.Commands = append(block.Commands, command)
			}
		}
		if !closed || pending != "" {
			return guide, fmt.Errorf("unterminated command fence %q", key)
		}
		guide.Blocks = append(guide.Blocks, block)
	}
	return guide, nil
}

func phase41WCBlockKey(block phase41WCGuidanceBlock) string {
	switch block.Kind {
	case "setup":
		return "setup|" + block.Attrs["name"]
	case "build":
		return "build|" + block.Attrs["app"]
	case "run":
		return "run|" + block.Attrs["app"] + "|" + block.Attrs["engine"]
	case "check":
		return "check|" + block.Attrs["example"]
	default:
		return block.Kind + "|" + fmt.Sprint(block.Attrs)
	}
}

func phase41WCExpectedCommands() []phase41WCCommandSpec {
	return []phase41WCCommandSpec{
		{Kind: "setup", Attrs: map[string]string{"name": "cli"}, Command: "GOCACHE=/tmp/ai-lang-verification-gocache go build -o ./schway ./cmd/schway"},
		{Kind: "setup", Attrs: map[string]string{"name": "directory"}, Command: "mkdir -p .schway/longest-line/inputs .schway/longest-line/lib"},
		{Kind: "setup", Attrs: map[string]string{"name": "input"}, Command: "printf 'a b\\n' > .schway/longest-line/inputs/input.bin"},
		{Kind: "setup", Attrs: map[string]string{"name": "empty"}, Command: ": > .schway/longest-line/inputs/empty.bin"},
		{Kind: "setup", Attrs: map[string]string{"name": "over-cap"}, Command: "dd if=/dev/zero of=.schway/longest-line/inputs/over-cap.bin bs=65537 count=1"},
		{Kind: "setup", Attrs: map[string]string{"name": "consumer"}, Command: "cp examples/longest_line/lib/scan.schway .schway/longest-line/lib/scan.schway"},
		{Kind: "setup", Attrs: map[string]string{"name": "refused-source"}, Command: "sed 's/stats.bytes/stats.missing/' examples/longest_line/wc.schway > .schway/longest-line/wc-refused.schway"},
		{Kind: "setup", Attrs: map[string]string{"name": "corrected-source"}, Command: "sed 's/stats.missing/stats.bytes/' .schway/longest-line/wc-refused.schway > .schway/longest-line/wc-corrected.schway"},
		{Kind: "build", Attrs: map[string]string{"app": "wc"}, Command: "./schway build examples/longest_line/wc.schway --manifest examples/longest_line/file_bytes.bindings.json --output .schway/longest-line/wc"},
		{Kind: "build", Attrs: map[string]string{"app": "longest_line"}, Command: "./schway build examples/longest_line/longest_line.schway --manifest examples/longest_line/file_bytes.bindings.json --output .schway/longest-line/longest_line"},
		{Kind: "run", Attrs: map[string]string{"app": "wc", "engine": "interpreter"}, Command: "./schway run --engine=interpreter examples/longest_line/wc.schway -- PATH"},
		{Kind: "run", Attrs: map[string]string{"app": "wc", "engine": "native"}, Command: "./schway app run .schway/longest-line/wc -- PATH"},
		{Kind: "run", Attrs: map[string]string{"app": "longest_line", "engine": "interpreter"}, Command: "./schway run --engine=interpreter examples/longest_line/longest_line.schway -- PATH"},
		{Kind: "run", Attrs: map[string]string{"app": "longest_line", "engine": "native"}, Command: "./schway app run .schway/longest-line/longest_line -- PATH"},
		{Kind: "check", Attrs: map[string]string{"example": "accepted"}, Command: "./schway check examples/longest_line/wc.schway"},
		{Kind: "check", Attrs: map[string]string{"example": "refused"}, Command: "./schway check .schway/longest-line/wc-refused.schway"},
		{Kind: "check", Attrs: map[string]string{"example": "corrected"}, Command: "./schway check .schway/longest-line/wc-corrected.schway"},
	}
}

func phase41WCGuidanceStructureError(content string) error {
	if err := phase41WCScannerResultSourceFactsError(); err != nil {
		return err
	}
	guide, err := phase41WCParseGuidance(content)
	if err != nil {
		return err
	}
	expected := phase41WCExpectedCommands()
	wantByKey := make(map[string]phase41WCCommandSpec, len(expected))
	for _, want := range expected {
		block := phase41WCGuidanceBlock{Kind: want.Kind, Attrs: want.Attrs}
		wantByKey[phase41WCBlockKey(block)] = want
	}
	seen := map[string]bool{}
	for _, block := range guide.Blocks {
		key := phase41WCBlockKey(block)
		want, ok := wantByKey[key]
		if !ok {
			return fmt.Errorf("unregistered guide command %q", key)
		}
		if seen[key] {
			return fmt.Errorf("duplicate guide command %q", key)
		}
		seen[key] = true
		if len(block.Attrs) != len(want.Attrs) || len(block.Commands) != 1 || block.Commands[0] != want.Command {
			return fmt.Errorf("guide command %q differs from its fixed invocation", key)
		}
		for name, value := range want.Attrs {
			if block.Attrs[name] != value {
				return fmt.Errorf("guide command %q has wrong %s attribute", key, name)
			}
		}
	}
	if len(seen) != len(wantByKey) {
		return fmt.Errorf("guide commands=%d, want exact inventory %d", len(seen), len(wantByKey))
	}
	for key := range wantByKey {
		if !seen[key] {
			return fmt.Errorf("guide omits marked command %q", key)
		}
	}
	for _, row := range phase41WCExpectedRows() {
		if !strings.Contains(content, row) {
			return fmt.Errorf("guide omits an independent exact tuple row: %s", row)
		}
	}
	normalized := strings.Join(strings.Fields(content), " ")
	for _, phrase := range []string{
		"one shared `lib.scan` module",
		"returns the flat `ScanStats` product with fields `lines`, `words`, `bytes`, and `longest_line_bytes`",
		"The `wc` entry imports the defining `ScanStats` type",
		"`longest_line` selects `longest_line_bytes`",
		"actual `ScanStats.bytes` projection",
		"ASCII bytes 9–13 and 32",
		"only LF bytes count lines",
		"raw bytes, including NUL and non-ASCII values",
		"binding-specific 65,536-byte input cap",
		"conservative bound of at most 18 bytes",
		"65,536-byte application-output cap",
		"compiler-generated release happens before output",
		"U64 values retain the legacy implicit decimal-plus-LF output",
		"`Unit` values have no implicit output or LF",
		"already accepted stdout bytes are not rolled back",
		"the application does not replay the effect",
		"its final flush and reports a flush failure",
		"no transactional stdout guarantee",
		"does not promise cleanup on arbitrary abort-like defects",
		"A direct generated native child with SIGPIPE ignored observes EPIPE, exits 3",
		"With the default disposition, the native child terminates by SIGPIPE",
		"raw child signal is distinct from the capture wrapper's 125",
		"Go 1.24 public CLI resets an inherited ignored SIGPIPE",
		"both default and ignored public-CLI cases therefore exit normally with status 141 and no new application diagnostic",
		"not the final macOS/Linux host matrix",
	} {
		if !strings.Contains(normalized, phrase) {
			return fmt.Errorf("guide omits required boundary statement %q", phrase)
		}
	}
	for _, command := range []string{"git check-ignore", "--manifest examples/longest_line/file_bytes.bindings.json"} {
		if !strings.Contains(content, command) {
			return fmt.Errorf("guide omits required command or flag %q", command)
		}
	}
	return nil
}

func phase41WCScannerResultSourceFactsError() error {
	scanner, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway"))
	if err != nil {
		return fmt.Errorf("read tracked scanner declaration: %w", err)
	}
	wc, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "wc.schway"))
	if err != nil {
		return fmt.Errorf("read tracked wc entry: %w", err)
	}
	longest, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "longest_line.schway"))
	if err != nil {
		return fmt.Errorf("read tracked longest_line entry: %w", err)
	}
	// These are fixed independent expectations. Keep them literal so an
	// implementation or passing test log cannot teach the guide validator its
	// expected names.
	expected := []struct {
		name   string
		source []byte
		fact   string
	}{
		{"scanner ScanStats declaration and fields", scanner, "record ScanStats {\n  lines: U64\n  words: U64\n  bytes: U64\n  longest_line_bytes: U64\n}"},
		{"wc ScanStats import", wc, "import lib.scan {\n  type ScanStats\n  fn scan\n}"},
		{"wc bytes projection", wc, "let bytes = stats.bytes"},
		{"longest_line projection", longest, "let result = stats.longest_line_bytes"},
	}
	for _, item := range expected {
		if !strings.Contains(string(item.source), item.fact) {
			return fmt.Errorf("tracked example source no longer matches fixed %s expectation", item.name)
		}
	}
	return nil
}

func phase41WCExpectedRows() []string {
	return []string{
		"| `input` | `.schway/longest-line/inputs/input.bin` | `(0, \"1 2 4\\n\", \"\")` | `(0, \"3\\n\", \"\")` |",
		"| `empty` | `.schway/longest-line/inputs/empty.bin` | `(0, \"0 0 0\\n\", \"\")` | `(0, \"0\\n\", \"\")` |",
		"| `missing-file` | `.schway/longest-line/inputs/missing.bin` | `(65, \"\", \"FileError.FileUnavailable\\n\")` | `(65, \"\", \"FileError.FileUnavailable\\n\")` |",
		"| `over-cap` | `.schway/longest-line/inputs/over-cap.bin` | `(65, \"\", \"FileError.FileTooLarge\\n\")` | `(65, \"\", \"FileError.FileTooLarge\\n\")` |",
	}
}

func phase41WCGuidanceBlockIndex(guide phase41WCGuidance) map[string]phase41WCGuidanceBlock {
	blocks := make(map[string]phase41WCGuidanceBlock, len(guide.Blocks))
	for _, block := range guide.Blocks {
		blocks[phase41WCBlockKey(block)] = block
	}
	return blocks
}

func phase41WCExpectedCases() []phase41WCCase {
	return []phase41WCCase{
		{Name: "input", Path: ".schway/longest-line/inputs/input.bin", WC: phase41WCTuple{Exit: 0, Stdout: "1 2 4\n"}, Longest: phase41WCTuple{Exit: 0, Stdout: "3\n"}},
		{Name: "empty", Path: ".schway/longest-line/inputs/empty.bin", WC: phase41WCTuple{Exit: 0, Stdout: "0 0 0\n"}, Longest: phase41WCTuple{Exit: 0, Stdout: "0\n"}},
		{Name: "missing-file", Path: ".schway/longest-line/inputs/missing.bin", WC: phase41WCTuple{Exit: 65, Stderr: "FileError.FileUnavailable\n"}, Longest: phase41WCTuple{Exit: 65, Stderr: "FileError.FileUnavailable\n"}},
		{Name: "over-cap", Path: ".schway/longest-line/inputs/over-cap.bin", WC: phase41WCTuple{Exit: 65, Stderr: "FileError.FileTooLarge\n"}, Longest: phase41WCTuple{Exit: 65, Stderr: "FileError.FileTooLarge\n"}},
	}
}

func TestPhase41WCCleanCheckoutGuide(t *testing.T) {
	content, guide := phase41WCGuidanceRead(t)
	if err := phase41WCGuidanceStructureError(content); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("clang"); err != nil {
		t.Fatalf("Clang is required by the marked native guide builds: %v", err)
	}
	root := testsupport.ProjectPath()
	copyDir := t.TempDir()
	count, manifestHash, tracked, err := phase37GuideCopyTracked(root, copyDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"examples/longest_line/README.md",
		"cmd/schway/main_phase41_guide_test.go",
		"examples/longest_line/wc.schway",
		"examples/longest_line/longest_line.schway",
		"examples/longest_line/lib/scan.schway",
		"examples/longest_line/file_bytes.bindings.json",
	} {
		if _, ok := tracked[required]; !ok {
			t.Fatalf("git ls-files omitted required tracked input %s", required)
		}
	}
	copyGuide, err := os.ReadFile(filepath.Join(copyDir, "examples", "longest_line", "README.md"))
	if err != nil || string(copyGuide) != content {
		t.Fatalf("clean tracked guide differs from source: err=%v", err)
	}
	for _, absent := range []string{".planning/milestone.lock", ".planning/research/.cache"} {
		if _, ok := tracked[absent]; ok {
			t.Fatalf("untracked source %s appeared in the clean inventory", absent)
		}
		if _, err := os.Lstat(filepath.Join(copyDir, filepath.FromSlash(absent))); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("untracked path %s was copied: %v", absent, err)
		}
	}
	for rel := range tracked {
		if rel == ".schway" || strings.HasPrefix(rel, ".schway/") || rel == "schway" {
			t.Fatalf("ignored build or input output %q appeared in git ls-files", rel)
		}
	}
	blocks := phase41WCGuidanceBlockIndex(guide)
	seen := map[string]bool{}
	run := func(name string, check func(*testing.T)) bool {
		t.Run(name, func(t *testing.T) {
			if seen[name] {
				t.Fatalf("duplicate clean-checkout guide subject %q", name)
			}
			seen[name] = true
			check(t)
		})
		return true
	}
	if !run("setup-cli", func(t *testing.T) {
		got := phase37GuideCommand(t, copyDir, blocks["setup|cli"].Commands[0])
		if got.Exit != 0 {
			t.Fatalf("build public CLI tuple=(%d,%q,%q)", got.Exit, got.Stdout, got.Stderr)
		}
		info, err := os.Stat(filepath.Join(copyDir, "schway"))
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
			t.Fatalf("setup did not produce executable CLI: info=%v err=%v", info, err)
		}
	}) {
		t.Fatal("CLI setup failed")
	}
	if !run("setup-fixtures", func(t *testing.T) {
		for _, setup := range []string{"directory", "input", "empty", "over-cap", "consumer", "refused-source", "corrected-source"} {
			block := blocks["setup|"+setup]
			got := phase37GuideCommand(t, copyDir, block.Commands[0])
			if got.Exit != 0 {
				t.Fatalf("setup %s tuple=(%d,%q,%q)", setup, got.Exit, got.Stdout, got.Stderr)
			}
		}
		input, err := os.ReadFile(filepath.Join(copyDir, filepath.FromSlash(phase41WCExpectedCases()[0].Path)))
		if err != nil || !bytes.Equal(input, []byte("a b\n")) {
			t.Fatalf("normal fixture bytes=%q err=%v, want literal a SPACE b LF", input, err)
		}
		empty, err := os.ReadFile(filepath.Join(copyDir, filepath.FromSlash(phase41WCExpectedCases()[1].Path)))
		if err != nil || len(empty) != 0 {
			t.Fatalf("empty fixture bytes=%q err=%v", empty, err)
		}
		overCap, err := os.ReadFile(filepath.Join(copyDir, filepath.FromSlash(phase41WCExpectedCases()[3].Path)))
		if err != nil || len(overCap) != 65537 || !bytes.Equal(overCap, make([]byte, 65537)) {
			t.Fatalf("over-cap fixture length=%d err=%v, want 65,537 zero bytes", len(overCap), err)
		}
		if _, err := os.Lstat(filepath.Join(copyDir, filepath.FromSlash(phase41WCExpectedCases()[2].Path))); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("missing fixture unexpectedly exists: %v", err)
		}
	}) {
		t.Fatal("fixture setup failed")
	}
	for _, app := range []string{"wc", "longest_line"} {
		app := app
		name := "build-" + app
		if !run(name, func(t *testing.T) {
			block := blocks["build|"+app]
			got := phase37GuideCommand(t, copyDir, block.Commands[0])
			wantStdout := "built .schway/longest-line/" + app + "\n"
			if got.Exit != 0 || got.Stdout != wantStdout || got.Stderr != "" {
				t.Fatalf("native build %s tuple=(%d,%q,%q)", app, got.Exit, got.Stdout, got.Stderr)
			}
			artifact := filepath.Join(copyDir, ".schway", "longest-line", app)
			info, err := os.Stat(artifact)
			if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
				t.Fatalf("native artifact %s is absent or not executable: info=%v err=%v", app, info, err)
			}
		}) {
			t.Fatal("native build failed")
		}
	}
	for _, route := range []struct{ app, engine string }{
		{app: "wc", engine: "interpreter"},
		{app: "wc", engine: "native"},
		{app: "longest_line", engine: "interpreter"},
		{app: "longest_line", engine: "native"},
	} {
		route := route
		name := route.app + "-" + route.engine
		run(name, func(t *testing.T) {
			block := blocks["run|"+route.app+"|"+route.engine]
			for _, fixture := range phase41WCExpectedCases() {
				fixture := fixture
				t.Run(fixture.Name, func(t *testing.T) {
					command, err := phase37GuideSubstitute(block.Commands[0], "PATH", fixture.Path)
					if err != nil {
						t.Fatal(err)
					}
					got := phase37GuideRunCommand(t, copyDir, t.TempDir(), command)
					want := fixture.WC
					if route.app == "longest_line" {
						want = fixture.Longest
					}
					if got.Exit != want.Exit || got.Stdout != want.Stdout || got.Stderr != want.Stderr {
						t.Fatalf("%s/%s/%s tuple=(%d,%q,%q), want (%d,%q,%q)", route.app, route.engine, fixture.Name, got.Exit, got.Stdout, got.Stderr, want.Exit, want.Stdout, want.Stderr)
					}
				})
			}
		})
	}
	if !run("accepted-correction", func(t *testing.T) {
		for _, example := range []string{"accepted", "corrected"} {
			got := phase37GuideCommand(t, copyDir, blocks["check|"+example].Commands[0])
			if got.Exit != 0 || got.Stderr != "" || !strings.Contains(got.Stdout, "check pass") {
				t.Fatalf("%s check tuple=(%d,%q,%q), want check pass", example, got.Exit, got.Stdout, got.Stderr)
			}
		}
	}) {
		t.Fatal("accepted examples failed")
	}
	if !run("refused-product", func(t *testing.T) {
		command := blocks["check|refused"].Commands[0]
		got := phase37GuideCommand(t, copyDir, command)
		if got.Exit != exitcode.Invalid || got.Stdout != "" || got.Stderr == "" {
			t.Fatalf("refused product check=(%d,%q,%q), want invalid source", got.Exit, got.Stdout, got.Stderr)
		}
		refusedPath := filepath.Join(copyDir, ".schway", "longest-line", "wc-refused.schway")
		source, err := os.ReadFile(refusedPath)
		if err != nil {
			t.Fatal(err)
		}
		line, token := "  let bytes = stats.missing", "missing"
		start := strings.LastIndex(string(source), token)
		if start < 0 || len(phase41DiagnosticFacts(t, got.Stderr)) != 1 {
			t.Fatalf("refused source or diagnostic inventory is incomplete: source=%q stderr=%q", source, got.Stderr)
		}
		facts := phase41DiagnosticFacts(t, got.Stderr)
		if facts[0] != (phase40DiagnosticFact{Code: "check.file_bytes_owner_product_projection", Start: start, End: start + len(token)}) {
			t.Fatalf("refused product diagnostic=%+v, want exact `missing` field span", facts[0])
		}
		phase40AssertHumanMarker(t, got.Stderr, line, token)
	}) {
		t.Fatal("refused product control failed")
	}
	if !run("missing-command-control", func(t *testing.T) {
		mutated := phase41WCRemoveCommandBlock(content, "```sh doc-test=run app=wc engine=interpreter")
		if mutated == content || phase41WCGuidanceStructureError(mutated) == nil {
			t.Fatal("removing a required interpreter command did not fail the independent structure control")
		}
	}) {
		t.Fatal("missing command control failed")
	}
	if !run("wrong-output-control", func(t *testing.T) {
		mutated := strings.Replace(content, `(0, "1 2 4\n", "")`, `(0, "1 2 5\n", "")`, 1)
		if mutated == content || phase41WCGuidanceStructureError(mutated) == nil {
			t.Fatal("wrong literal output did not fail the independent table control")
		}
	}) {
		t.Fatal("wrong output control failed")
	}
	if !run("tracked-artifact-control", func(t *testing.T) {
		mutated := strings.Replace(content, "--output .schway/longest-line/wc", "--output examples/longest_line/wc-native", 1)
		if mutated == content || phase41WCGuidanceStructureError(mutated) == nil {
			t.Fatal("tracked-source output mutation did not fail the independent artifact control")
		}
	}) {
		t.Fatal("tracked artifact control failed")
	}
	if !run("signal-status-conflation-control", func(t *testing.T) {
		correct := "both default and ignored public-CLI cases therefore exit normally with status 141 and no new application diagnostic"
		conflated := "both default and ignored public-CLI cases therefore terminate by signal 13 (status 141) without an application diagnostic"
		normalized := strings.Join(strings.Fields(content), " ")
		mutated := strings.Replace(normalized, correct, conflated, 1)
		if mutated == normalized || phase41WCGuidanceStructureError(mutated) == nil {
			t.Fatal("native SIGPIPE/public exit141 conflation passed the independent guide wording control")
		}
	}) {
		t.Fatal("signal wording control failed")
	}
	if !run("scanner-result-drift-control", func(t *testing.T) {
		for _, scenario := range []struct {
			name  string
			old   string
			wrong string
		}{
			{name: "type", old: "`ScanStats` product", wrong: "`Stats` product"},
			{name: "longest-field", old: "`longest_line_bytes`", wrong: "`longest`"},
			{name: "repair-projection", old: "actual `ScanStats.bytes` projection", wrong: "actual `Stats.bytes` projection"},
		} {
			mutated := strings.Replace(content, scenario.old, scenario.wrong, 1)
			if mutated == content || phase41WCGuidanceStructureError(mutated) == nil {
				t.Fatalf("stale scanner %s description passed the independent guide/source facts", scenario.name)
			}
		}
	}) {
		t.Fatal("scanner result drift control failed")
	}
	if !run("ignored-artifacts", func(t *testing.T) {
		for _, rel := range []string{
			"schway",
			".schway/longest-line/wc",
			".schway/longest-line/longest_line",
			".schway/longest-line/inputs/input.bin",
			".schway/longest-line/inputs/empty.bin",
			".schway/longest-line/inputs/over-cap.bin",
			".schway/longest-line/wc-refused.schway",
			".schway/longest-line/wc-corrected.schway",
			".schway/longest-line/lib/scan.schway",
		} {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "git", "-C", root, "check-ignore", "-q", rel)
			if stdout, stderr, err := testsupport.RunBounded(cmd); err != nil {
				t.Fatalf("git check-ignore rejected %s: %v %s%s", rel, err, stdout, stderr)
			}
			if _, trackedPath := tracked[rel]; trackedPath {
				t.Fatalf("generated artifact %s was tracked", rel)
			}
		}
		for _, rel := range []string{"schway", ".schway/longest-line/wc", ".schway/longest-line/longest_line"} {
			if _, err := os.Stat(filepath.Join(copyDir, filepath.FromSlash(rel))); err != nil {
				t.Fatalf("expected generated ignored artifact %s: %v", rel, err)
			}
		}
	}) {
		t.Fatal("ignored artifact checks failed")
	}
	if !run("tracked-source-hashes", func(t *testing.T) {
		verifyDir := t.TempDir()
		countAfter, hashAfter, _, err := phase37GuideCopyTracked(root, verifyDir)
		if err != nil || countAfter != count || hashAfter != manifestHash {
			t.Fatalf("source inventory changed: before=(%d,%s) after=(%d,%s) err=%v", count, manifestHash, countAfter, hashAfter, err)
		}
	}) {
		t.Fatal("tracked source hash verification failed")
	}
	wantChildren := []string{
		"setup-cli", "setup-fixtures", "build-wc", "build-longest_line",
		"wc-interpreter", "wc-native", "longest_line-interpreter", "longest_line-native",
		"accepted-correction", "refused-product", "missing-command-control",
		"wrong-output-control", "tracked-artifact-control", "signal-status-conflation-control", "scanner-result-drift-control", "ignored-artifacts", "tracked-source-hashes",
	}
	if len(seen) != len(wantChildren) {
		t.Fatalf("clean guide subjects=%d, want exact inventory %v (seen=%v)", len(seen), wantChildren, seen)
	}
	for _, child := range wantChildren {
		if !seen[child] {
			t.Errorf("required clean guide subject %q did not execute", child)
		}
	}
}

func phase41WCRemoveCommandBlock(content, header string) string {
	lines := strings.Split(content, "\n")
	output := make([]string, 0, len(lines))
	skipping, removed := false, false
	for _, line := range lines {
		if !skipping && line == header {
			skipping, removed = true, true
			continue
		}
		if skipping {
			if line == "```" {
				skipping = false
			}
			continue
		}
		output = append(output, line)
	}
	if !removed || skipping {
		return content
	}
	return strings.Join(output, "\n")
}
