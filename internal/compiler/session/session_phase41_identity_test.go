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
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

const phase41ScanMutationAnchor = "index = index + 1"

func phase41IdentityDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func phase41ValidateSourceRoles(entry, helper, scan string) error {
	if !strings.Contains(scan, "module lib.scan") || !strings.Contains(scan, "fn scan(") {
		return fmt.Errorf("shared scanner module/function is absent")
	}
	if strings.Count(scan, "while index < length {") != 1 || strings.Count(scan, "byte_at(") != 1 {
		return fmt.Errorf("shared scanner must have exactly one scalar byte loop and read")
	}
	for name, source := range map[string]string{"longest_line": entry, "compatibility_helper": helper} {
		if !strings.Contains(source, "import lib.scan {") {
			return fmt.Errorf("%s does not import lib.scan", name)
		}
		if strings.Contains(source, "while ") || strings.Contains(source, "byte_at(") {
			return fmt.Errorf("%s contains a copied scanner or entry-local byte loop", name)
		}
	}
	if !strings.Contains(entry, "let stats = scan(view)") || !strings.Contains(entry, "stats.longest_line_bytes") {
		return fmt.Errorf("longest_line does not directly consume the shared scan result")
	}
	if !strings.Contains(helper, "let stats = scan(bytes)") || !strings.Contains(helper, "stats.longest_line_bytes") {
		return fmt.Errorf("compatibility helper does not delegate to the shared scan result")
	}
	return nil
}

type phase41ConsumerReceipt struct {
	Name        string
	EntryModule string
	EntryPath   string
	Receipt     native.BuildReceipt
}

func phase41ValidateConsumerReceipts(consumers []phase41ConsumerReceipt, wantScanDigest string) error {
	want := map[string]struct {
		module string
		path   string
	}{
		"longest_line": {module: "examples.longest_line.longest_line", path: "longest_line.schway"},
		"wc":           {module: "examples.longest_line.wc", path: "wc.schway"},
	}
	if len(consumers) != len(want) {
		return fmt.Errorf("consumer count=%d, want %d", len(consumers), len(want))
	}
	seen := make(map[string]bool, len(consumers))
	scanDigest := ""
	for _, consumer := range consumers {
		expected, ok := want[consumer.Name]
		if !ok || seen[consumer.Name] {
			return fmt.Errorf("unexpected or duplicate consumer %q", consumer.Name)
		}
		seen[consumer.Name] = true
		if consumer.EntryModule != expected.module || consumer.EntryPath != expected.path {
			return fmt.Errorf("consumer %s entry identity=(%s,%s), want (%s,%s)", consumer.Name, consumer.EntryModule, consumer.EntryPath, expected.module, expected.path)
		}
		if len(consumer.Receipt.Modules) != 2 {
			return fmt.Errorf("consumer %s module closure has %d rows, want entry plus shared scanner", consumer.Name, len(consumer.Receipt.Modules))
		}
		rows := make(map[string]native.ModuleDigest, len(consumer.Receipt.Modules))
		for _, row := range consumer.Receipt.Modules {
			if row.Module == "" || rows[row.Module].Module != "" {
				return fmt.Errorf("consumer %s has an empty or duplicate module row", consumer.Name)
			}
			rows[row.Module] = row
		}
		entry, ok := rows[expected.module]
		if !ok || entry.Path != expected.path || entry.Digest != consumer.Receipt.SourceDigest {
			return fmt.Errorf("consumer %s entry row does not match its checked source: %+v", consumer.Name, entry)
		}
		scan, ok := rows["lib.scan"]
		if !ok || scan.Path != "lib/scan.schway" || scan.Digest != wantScanDigest {
			return fmt.Errorf("consumer %s shared scan row=%+v, want path lib/scan.schway and digest %s", consumer.Name, scan, wantScanDigest)
		}
		if scanDigest == "" {
			scanDigest = scan.Digest
		} else if scanDigest != scan.Digest {
			return fmt.Errorf("consumers resolve different shared scan digests: %s and %s", scanDigest, scan.Digest)
		}
	}
	for name := range want {
		if !seen[name] {
			return fmt.Errorf("missing consumer %s", name)
		}
	}
	return nil
}

func phase41TrackedLongestLineSources(t *testing.T) []string {
	t.Helper()
	root := testsupport.ProjectPath()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "--", "examples/longest_line")
	output, stderr, err := testsupport.RunBounded(command)
	if err != nil {
		t.Fatalf("enumerate tracked longest_line sources: %v: %s", err, stderr)
	}
	var got []string
	for _, name := range strings.Fields(string(output)) {
		if strings.HasSuffix(name, ".schway") {
			got = append(got, filepath.ToSlash(name))
		}
	}
	sort.Strings(got)
	return got
}

func phase41ReadExample(t *testing.T, relative string) []byte {
	t.Helper()
	data, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", filepath.FromSlash(relative)))
	if err != nil {
		t.Fatalf("read longest_line source %s: %v", relative, err)
	}
	return data
}

type phase41ConsumerRun struct {
	name    string
	receipt native.BuildReceipt
	interp  []byte
	native  []byte
}

func phase41RunConsumer(t *testing.T, root, name, inputPath, want string) phase41ConsumerRun {
	t.Helper()
	entryPath := filepath.Join(root, name+".schway")
	artifact := filepath.Join(t.TempDir(), "phase41_"+name)
	manifest := filepath.Join(root, "file_bytes.bindings.json")
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	receipt, diagnostics, err := session.BuildApplicationFile(ctx, entryPath, artifact, native.DefaultRunner(), manifest)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("build %s from cloned shared source: diagnostics=%+v err=%v", name, diagnostics, err)
	}
	interpreter, interpreterDiagnostics, err := session.RunInterpreterFileApplication(entryPath, inputPath)
	if err != nil || len(interpreterDiagnostics) != 0 || !bytes.Equal(interpreter.Output, []byte(want)) {
		t.Fatalf("interpreter %s: output=%q diagnostics=%+v err=%v, want %q", name, interpreter.Output, interpreterDiagnostics, err, want)
	}
	runCtx, runCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer runCancel()
	var stdout, stderr bytes.Buffer
	outcome, err := native.RunApplication(runCtx, artifact, inputPath, &stdout, &stderr)
	if err != nil || outcome.Kind != native.RunExited || outcome.ExitCode != 0 || stdout.String() != want || stderr.Len() != 0 {
		t.Fatalf("native %s: outcome=%+v stdout=%q stderr=%q err=%v, want %q", name, outcome, stdout.String(), stderr.String(), err, want)
	}
	return phase41ConsumerRun{name: name, receipt: receipt, interp: append([]byte(nil), interpreter.Output...), native: append([]byte(nil), stdout.Bytes()...)}
}

func phase41ReceiptForRun(run phase41ConsumerRun) phase41ConsumerReceipt {
	entry := map[string]struct{ module, path string }{
		"longest_line": {module: "examples.longest_line.longest_line", path: "longest_line.schway"},
		"wc":           {module: "examples.longest_line.wc", path: "wc.schway"},
	}[run.name]
	return phase41ConsumerReceipt{Name: run.name, EntryModule: entry.module, EntryPath: entry.path, Receipt: run.receipt}
}

func TestPhase41WCSharedScanIdentity(t *testing.T) {
	t.Run("tracked-four-source-census", func(t *testing.T) {
		want := []string{
			"examples/longest_line/lib/longest_line.schway",
			"examples/longest_line/lib/scan.schway",
			"examples/longest_line/longest_line.schway",
			"examples/longest_line/wc.schway",
		}
		got := phase41TrackedLongestLineSources(t)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("tracked longest_line source closure=%v, want exactly %v", got, want)
		}
	})

	t.Run("entry-delegation-only", func(t *testing.T) {
		entry := string(phase41ReadExample(t, "longest_line.schway"))
		helper := string(phase41ReadExample(t, "lib/longest_line.schway"))
		scan := string(phase41ReadExample(t, "lib/scan.schway"))
		t.Run("clean", func(t *testing.T) {
			if err := phase41ValidateSourceRoles(entry, helper, scan); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("copied-scanner", func(t *testing.T) {
			copied := entry + "\nfn copied_scan(bytes: ByteView) -> U64 { while index < length { let item = byte_at(bytes, index) } 0 }\n"
			if err := phase41ValidateSourceRoles(copied, helper, scan); err == nil {
				t.Fatal("entry-local copied scanner passed the source-role control")
			}
		})
		t.Run("entry-local-loop", func(t *testing.T) {
			withLoop := entry + "\nwhile index < length { }\n"
			if err := phase41ValidateSourceRoles(withLoop, helper, scan); err == nil {
				t.Fatal("entry-local loop passed the source-role control")
			}
		})
		t.Run("compatibility-helper-local-loop", func(t *testing.T) {
			withLoop := helper + "\nwhile index < length { let item = byte_at(bytes, index) }\n"
			if err := phase41ValidateSourceRoles(entry, withLoop, scan); err == nil {
				t.Fatal("compatibility helper's second loop passed the source-role control")
			}
		})
	})

	t.Run("shared-scan-module-identity", func(t *testing.T) {
		entryDigest := strings.Repeat("1", 64)
		scanDigest := strings.Repeat("2", 64)
		clean := []phase41ConsumerReceipt{
			{Name: "longest_line", EntryModule: "examples.longest_line.longest_line", EntryPath: "longest_line.schway", Receipt: native.BuildReceipt{SourceDigest: entryDigest, Modules: []native.ModuleDigest{{Module: "examples.longest_line.longest_line", Path: "longest_line.schway", Digest: entryDigest}, {Module: "lib.scan", Path: "lib/scan.schway", Digest: scanDigest}}}},
			{Name: "wc", EntryModule: "examples.longest_line.wc", EntryPath: "wc.schway", Receipt: native.BuildReceipt{SourceDigest: entryDigest, Modules: []native.ModuleDigest{{Module: "examples.longest_line.wc", Path: "wc.schway", Digest: entryDigest}, {Module: "lib.scan", Path: "lib/scan.schway", Digest: scanDigest}}}},
		}
		t.Run("clean", func(t *testing.T) {
			if err := phase41ValidateConsumerReceipts(clean, scanDigest); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("alternate-module-root", func(t *testing.T) {
			alternate := append([]phase41ConsumerReceipt(nil), clean...)
			alternate[1].Receipt.Modules = append([]native.ModuleDigest(nil), clean[1].Receipt.Modules...)
			alternate[1].Receipt.Modules[1].Path = "copies/lib/scan.schway"
			if err := phase41ValidateConsumerReceipts(alternate, scanDigest); err == nil {
				t.Fatal("alternate module root passed the shared-source identity control")
			}
		})
		t.Run("stale-identity", func(t *testing.T) {
			stale := append([]phase41ConsumerReceipt(nil), clean...)
			stale[0].Receipt.Modules = append([]native.ModuleDigest(nil), clean[0].Receipt.Modules...)
			stale[0].Receipt.Modules[1].Digest = strings.Repeat("3", 64)
			if err := phase41ValidateConsumerReceipts(stale, scanDigest); err == nil {
				t.Fatal("stale shared-source identity passed the digest control")
			}
		})
		t.Run("missing-consumer", func(t *testing.T) {
			if err := phase41ValidateConsumerReceipts(clean[:1], scanDigest); err == nil {
				t.Fatal("missing wc consumer passed the shared-source identity control")
			}
		})
	})

	t.Run("shared-scan-mutates-both-consumers", func(t *testing.T) {
		projectRoot := testsupport.ProjectPath("examples", "longest_line")
		root := t.TempDir()
		for _, relative := range []string{
			"adapter.c", "adapter.h", "file_bytes.bindings.json", "longest_line.schway", "wc.schway",
			"lib/longest_line.schway", "lib/scan.schway",
		} {
			data, err := os.ReadFile(filepath.Join(projectRoot, filepath.FromSlash(relative)))
			if err != nil {
				t.Fatalf("read source closure file %s: %v", relative, err)
			}
			destination := filepath.Join(root, filepath.FromSlash(relative))
			if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(destination, data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		inputPath := filepath.Join(root, "input.bin")
		if err := os.WriteFile(inputPath, []byte("ab\ncd\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		scanPath := filepath.Join(root, "lib", "scan.schway")
		baselineScan, err := os.ReadFile(scanPath)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(baselineScan), phase41ScanMutationAnchor) != 1 {
			t.Fatalf("shared scanner mutation anchor count=%d, want exactly one", strings.Count(string(baselineScan), phase41ScanMutationAnchor))
		}
		baselineDigest := phase41IdentityDigest(baselineScan)
		baseline := make(map[string]phase41ConsumerRun, 2)
		for _, consumer := range []struct{ name, want string }{{"longest_line", "2\n"}, {"wc", "2 2 6\n"}} {
			run := phase41RunConsumer(t, root, consumer.name, inputPath, consumer.want)
			baseline[consumer.name] = run
		}
		baselineRows := []phase41ConsumerReceipt{phase41ReceiptForRun(baseline["longest_line"]), phase41ReceiptForRun(baseline["wc"])}
		if err := phase41ValidateConsumerReceipts(baselineRows, baselineDigest); err != nil {
			t.Fatalf("baseline consumer module closures: %v", err)
		}

		mutatedScan := strings.Replace(string(baselineScan), phase41ScanMutationAnchor, "index = index + 2", 1)
		if err := os.WriteFile(scanPath, []byte(mutatedScan), 0o600); err != nil {
			t.Fatalf("mutate the one cloned shared scan source: %v", err)
		}
		mutatedBytes, err := os.ReadFile(scanPath)
		if err != nil {
			t.Fatal(err)
		}
		mutatedDigest := phase41IdentityDigest(mutatedBytes)
		if mutatedDigest == baselineDigest {
			t.Fatal("shared scanner source mutation did not change its digest")
		}
		mutated := make(map[string]phase41ConsumerRun, 2)
		for _, consumer := range []struct{ name, want string }{{"longest_line", "1\n"}, {"wc", "1 2 6\n"}} {
			run := phase41RunConsumer(t, root, consumer.name, inputPath, consumer.want)
			mutated[consumer.name] = run
		}
		mutatedRows := []phase41ConsumerReceipt{phase41ReceiptForRun(mutated["longest_line"]), phase41ReceiptForRun(mutated["wc"])}
		if err := phase41ValidateConsumerReceipts(mutatedRows, mutatedDigest); err != nil {
			t.Fatalf("mutated consumer module closures: %v", err)
		}
		for _, name := range []string{"longest_line", "wc"} {
			before, after := baseline[name], mutated[name]
			if before.receipt.InputID == after.receipt.InputID || before.receipt.BuildID == after.receipt.BuildID {
				t.Fatalf("%s dependency identities did not both change: input=%s/%s build=%s/%s", name, before.receipt.InputID, after.receipt.InputID, before.receipt.BuildID, after.receipt.BuildID)
			}
			if bytes.Equal(before.interp, after.interp) || bytes.Equal(before.native, after.native) {
				t.Fatalf("%s did not behaviorally reach shared scanner mutation: interpreter=%q/%q native=%q/%q", name, before.interp, after.interp, before.native, after.native)
			}
			if !bytes.Equal(before.interp, before.native) || !bytes.Equal(after.interp, after.native) {
				t.Fatalf("%s public interpreter/native outputs differ: baseline=%q/%q mutated=%q/%q", name, before.interp, before.native, after.interp, after.native)
			}
		}
		trackedScan, err := os.ReadFile(testsupport.ProjectPath("examples", "longest_line", "lib", "scan.schway"))
		if err != nil || !bytes.Equal(trackedScan, baselineScan) {
			t.Fatalf("tracked scanner changed during temporary mutation: err=%v", err)
		}
		t.Logf("shared scan source digest %s -> %s; both consumer InputID/BuildID and interpreter/native outputs changed", baselineDigest, mutatedDigest)
	})
}

type phase41TerminalEvent struct {
	Test   string `json:"test"`
	Action string `json:"action"`
}

type phase41RunRecord struct {
	Schema            string                 `json:"schema"`
	Task              string                 `json:"task"`
	Command           string                 `json:"command"`
	Package           string                 `json:"package"`
	ImportPath        string                 `json:"import_path"`
	ExpectedRoots     []string               `json:"expected_roots"`
	ExpectedCompleted []string               `json:"expected_completed_tests"`
	ActualCompleted   []string               `json:"actual_completed_tests"`
	TerminalEvents    []phase41TerminalEvent `json:"actual_terminal_events"`
	GoExitCode        int                    `json:"go_exit_code"`
	SourceFiles       []string               `json:"source_files"`
	SourceHashes      map[string]string      `json:"source_hashes"`
	RawLog            string                 `json:"raw_log"`
	RawLogSHA256      string                 `json:"raw_log_sha256"`
	RunDirectory      string                 `json:"run_directory"`
	Status            string                 `json:"status"`
	Errors            []string               `json:"errors"`
}

type phase41ReceiptValidationResponse struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors"`
}

func phase41ValidateSyntheticReceipt(t *testing.T, record phase41RunRecord, currentHashes map[string]string) phase41ReceiptValidationResponse {
	t.Helper()
	request, err := json.Marshal(struct {
		Receipt             phase41RunRecord  `json:"receipt"`
		CurrentSourceHashes map[string]string `json:"current_source_hashes"`
	}{Receipt: record, CurrentSourceHashes: currentHashes})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "node", testsupport.ProjectPath("scripts", "phase41-receipt-validator.js"))
	command.Stdin = bytes.NewReader(request)
	output, stderr, err := testsupport.RunBounded(command)
	if err != nil {
		t.Fatalf("run shared receipt validator: %v\n%s", err, stderr)
	}
	var response phase41ReceiptValidationResponse
	if err := json.Unmarshal(output, &response); err != nil {
		t.Fatalf("decode receipt validator response %q: %v", output, err)
	}
	return response
}

func phase41CleanSyntheticReceipt() (phase41RunRecord, map[string]string) {
	root := "TestSynthetic"
	completed := []string{root, root + "/native"}
	hash := strings.Repeat("a", 40)
	record := phase41RunRecord{
		Schema: "schway.phase41.task-run/1", Task: "41-03-03", Command: "go test -run '^TestSynthetic$' ./internal/compiler/session",
		Package: "./internal/compiler/session", ImportPath: "github.com/szTheory/schway/internal/compiler/session",
		ExpectedRoots: []string{root}, ExpectedCompleted: completed, ActualCompleted: append([]string(nil), completed...),
		TerminalEvents: []phase41TerminalEvent{{Test: root, Action: "pass"}, {Test: root + "/native", Action: "pass"}},
		GoExitCode:     0, SourceFiles: []string{"probe.schway"}, SourceHashes: map[string]string{"probe.schway": hash},
		RawLog: "/tmp/phase41-synthetic.jsonl", RawLogSHA256: strings.Repeat("b", 64), RunDirectory: "/tmp/phase41-synthetic",
		Status: "pass", Errors: []string{},
	}
	return record, map[string]string{"probe.schway": hash}
}

func TestPhase41ControlInventoryIntegrity(t *testing.T) {
	base, current := phase41CleanSyntheticReceipt()
	check := func(record phase41RunRecord, hashes map[string]string, wantValid bool) {
		t.Helper()
		response := phase41ValidateSyntheticReceipt(t, record, hashes)
		if response.Valid != wantValid {
			t.Fatalf("receipt valid=%v errors=%v, want valid=%v", response.Valid, response.Errors, wantValid)
		}
	}
	t.Run("clean", func(t *testing.T) { check(base, current, true) })
	t.Run("missing-name", func(t *testing.T) {
		missing := base
		missing.ActualCompleted = []string{base.ExpectedCompleted[0]}
		missing.TerminalEvents = []phase41TerminalEvent{{Test: base.ExpectedCompleted[0], Action: "pass"}}
		check(missing, current, false)
	})
	t.Run("extra-name", func(t *testing.T) {
		unexpected := base
		unexpected.ActualCompleted = append(append([]string(nil), base.ActualCompleted...), "TestSynthetic/unexpected")
		unexpected.TerminalEvents = append(append([]phase41TerminalEvent(nil), base.TerminalEvents...), phase41TerminalEvent{Test: "TestSynthetic/unexpected", Action: "pass"})
		check(unexpected, current, false)
	})
	t.Run("duplicate-name", func(t *testing.T) {
		duplicate := base
		duplicate.ActualCompleted = append(append([]string(nil), base.ActualCompleted...), base.ActualCompleted[0])
		duplicate.TerminalEvents = append(append([]phase41TerminalEvent(nil), base.TerminalEvents...), base.TerminalEvents[0])
		check(duplicate, current, false)
	})
	t.Run("skipped-native", func(t *testing.T) {
		skipped := base
		skipped.TerminalEvents = append([]phase41TerminalEvent(nil), base.TerminalEvents...)
		skipped.TerminalEvents[1].Action = "skip"
		check(skipped, current, false)
	})
	t.Run("zero-roots", func(t *testing.T) {
		empty := base
		empty.ExpectedRoots = []string{}
		check(empty, current, false)
	})
	t.Run("malformed-completion", func(t *testing.T) {
		malformed := base
		malformed.TerminalEvents = []phase41TerminalEvent{{Test: "", Action: "pass"}, {Test: base.ExpectedCompleted[1], Action: "done"}}
		check(malformed, current, false)
	})
	t.Run("stale-hash", func(t *testing.T) {
		stale := base
		check(stale, map[string]string{"probe.schway": strings.Repeat("c", 40)}, false)
	})
	t.Run("runner-uses-shared-validator", func(t *testing.T) {
		data, err := os.ReadFile(testsupport.ProjectPath("scripts", "verify-phase41.sh"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "phase41-receipt-validator.js") || !strings.Contains(string(data), "validateReceipt(receipt, sourceHashes)") {
			t.Fatal("fixed Phase41 runner does not call the validator exercised by synthetic receipt controls")
		}
	})
}
