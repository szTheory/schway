package session_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// Phase 43 shard controls. The shard script and the completeness checker are
// run on a synthetic module with real go test JSON events, so a checker that
// accepts everything (or a script that loses a test) fails here before any
// hosted job depends on it.

const (
	phase43Module     = "example.test/shardfix"
	phase43SessionPkg = phase43Module + "/internal/compiler/session"
	phase43OtherPkg   = phase43Module + "/internal/other"
)

type phase43Result struct {
	exit           int
	stdout, stderr string
}

func phase43Env() []string {
	// A non-nil environment replaces the inherited one, so extend it.
	// SHARD_PINS, SHARD_WEIGHTS and SHARD_PLAN_ONLY are emptied so the caller's
	// environment cannot steer the assignment; controls set them on purpose.
	return append(os.Environ(), "GOWORK=off", "SHARD_PINS=", "SHARD_WEIGHTS=", "SHARD_PLAN_ONLY=")
}

func phase43Sh(t *testing.T, dir string, args ...string) phase43Result {
	t.Helper()
	full := append([]string{"-c", `cd "$0" && exec "$@"`, dir}, args...)
	result, err := testsupport.RunCLIErr(context.Background(), "sh", phase43Env(), full...)
	if err != nil && result.Exit == 0 {
		t.Fatalf("spawn %v: %v", args, err)
	}
	return phase43Result{result.Exit, string(result.Stdout), string(result.Stderr)}
}

func phase43Host(t *testing.T) (host, runner string) {
	t.Helper()
	switch runtime.GOOS {
	case "darwin":
		return "macos", "macos-latest"
	case "linux":
		return "linux", "ubuntu-latest"
	}
	t.Fatalf("the shard fixture supports linux and darwin only, not %s", runtime.GOOS)
	return "", ""
}

func phase43Write(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// phase43Fixture builds the synthetic module with copies of the two real scripts.
func phase43Fixture(t *testing.T) string {
	t.Helper()
	mod := filepath.Join(t.TempDir(), "module")
	phase43Write(t, mod, "go.mod", "module "+phase43Module+"\n\ngo 1.24\n")
	phase43Write(t, mod, "internal/compiler/session/session.go", "package session\n")
	phase43Write(t, mod, "internal/compiler/session/session_test.go", `package session

import "testing"

func TestA(t *testing.T) {}

func TestB(t *testing.T) {
	t.Run("one", func(t *testing.T) {})
	t.Run("two", func(t *testing.T) {})
}

func TestC(t *testing.T) {
	t.Skip("env:clang absent in the synthetic module")
}
`)
	phase43Write(t, mod, "cmd/schway/main.go", "package main\n\nfunc main() {}\n")
	phase43Write(t, mod, "cmd/schway/main_test.go", "package main\n\nimport \"testing\"\n\nfunc TestSchway(t *testing.T) {}\n")
	phase43Write(t, mod, "internal/other/other.go", "package other\n")
	phase43Write(t, mod, "internal/other/other_test.go", "package other\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) {}\n")
	phase43Write(t, mod, "internal/empty/empty.go", "package empty\n")
	for _, mode := range []string{"test", "race"} {
		phase43Write(t, mod, "scripts/ci/shard-weights-"+mode+".txt", "default test 3\ndefault package 1\n")
	}
	for _, name := range []string{"scripts/shard-go-tests.sh", "scripts/check-go-shards.sh"} {
		data, err := os.ReadFile(testsupport.ProjectPath(filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		phase43Write(t, mod, name, string(data))
	}
	return mod
}

// phase43RunShards runs the real shard script for every index into
// ART/suite-RUNNER-MODE-INDEX and returns the artifact directory.
func phase43RunShards(t *testing.T, mod, runner, mode string, count int) string {
	t.Helper()
	art := filepath.Join(t.TempDir(), "artifacts")
	for index := 1; index <= count; index++ {
		dir := filepath.Join(art, fmt.Sprintf("suite-%s-%s-%d", runner, mode, index))
		result := phase43Sh(t, mod, "sh", "scripts/shard-go-tests.sh", mode, fmt.Sprint(index), fmt.Sprint(count), dir)
		if result.exit != 0 {
			t.Fatalf("shard %d/%d exit %d\nstdout:\n%s\nstderr:\n%s", index, count, result.exit, result.stdout, result.stderr)
		}
	}
	return art
}

func phase43Copy(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// phase43Snapshot fingerprints every file under dirs, so a mutation can be
// shown to have changed something before its refusal is believed.
func phase43Snapshot(t *testing.T, paths ...string) string {
	t.Helper()
	sum := sha256.New()
	for _, root := range paths {
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			fmt.Fprintf(sum, "%s\n", path)
			if !entry.IsDir() {
				data, _ := os.ReadFile(path)
				sum.Write(data)
			}
			return nil
		})
	}
	return fmt.Sprintf("%x", sum.Sum(nil))
}

// phase43EditEvents rewrites a JSON events file; keep returning false drops the event.
func phase43EditEvents(t *testing.T, path string, edit func(event map[string]any) bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for _, line := range bytes.Split(data, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var event map[string]any
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatalf("fixture event: %v: %s", err, line)
		}
		if !edit(event) {
			continue
		}
		encoded, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(encoded)
		out.WriteByte('\n')
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func phase43Append(t *testing.T, path, text string) {
	t.Helper()
	handle, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	if _, err := handle.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func phase43Meta(t *testing.T, dir string, edit func(meta map[string]any)) {
	t.Helper()
	path := filepath.Join(dir, "meta.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var meta map[string]any
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatal(err)
	}
	edit(meta)
	encoded, err := json.Marshal(meta)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func phase43Lines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

var phase43ReasonPattern = regexp.MustCompile(`reason=([a-z_]+)`)

func phase43Reasons(stderr string) []string {
	seen := map[string]bool{}
	for _, match := range phase43ReasonPattern.FindAllStringSubmatch(stderr, -1) {
		seen[match[1]] = true
	}
	var reasons []string
	for reason := range seen {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)
	return reasons
}

func phase43IsTest(event map[string]any, name string) bool {
	test, _ := event["Test"].(string)
	return test == name || strings.HasPrefix(test, name+"/")
}

const phase43SkipLine = "./internal/compiler/session TestC\n"

func phase43SkipFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "expected-skips.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPhase43ShardCheckEndToEnd(t *testing.T) {
	host, runner := phase43Host(t)
	mod := phase43Fixture(t)
	art := phase43RunShards(t, mod, runner, "test", 2)
	skips := phase43SkipFile(t, phase43SkipLine)

	// Disjoint assignment whose union is the discovered list.
	list := phase43Lines(t, filepath.Join(art, "suite-"+runner+"-test-1", "list.txt"))
	if strings.Join(list, ",") != "TestA,TestB,TestC" {
		t.Fatalf("list %v", list)
	}
	union := map[string]int{}
	for index := 1; index <= 2; index++ {
		for _, name := range phase43Lines(t, filepath.Join(art, fmt.Sprintf("suite-%s-test-%d", runner, index), "assigned.txt")) {
			union[name]++
		}
	}
	for _, name := range list {
		if union[name] != 1 {
			t.Fatalf("%s assigned %d times: %v", name, union[name], union)
		}
	}
	if len(union) != len(list) {
		t.Fatalf("assigned %v, listed %v", union, list)
	}

	check := func(artdir string) phase43Result {
		return phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "pair", artdir, host, "test", "2", skips)
	}
	clean := check(art)
	if clean.exit != 0 || !strings.Contains(clean.stdout, "shard check: status=pass os="+host+" mode=test shards=2 tests=3 packages=4 skips=1") {
		t.Fatalf("clean run refused: exit %d\nstdout:\n%s\nstderr:\n%s", clean.exit, clean.stdout, clean.stderr)
	}

	// One seeded loss: remove a name and its events from the shard that owns it.
	lossy := filepath.Join(t.TempDir(), "lossy")
	phase43Copy(t, art, lossy)
	before := phase43Snapshot(t, lossy)
	shard := filepath.Join(lossy, "suite-"+runner+"-test-2")
	assigned := phase43Lines(t, filepath.Join(shard, "assigned.txt"))
	if len(assigned) == 0 {
		t.Fatal("shard 2 has no assigned test")
	}
	dropped := assigned[0]
	if err := os.WriteFile(filepath.Join(shard, "assigned.txt"), []byte(strings.Join(assigned[1:], "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	phase43EditEvents(t, filepath.Join(shard, "session.jsonl"), func(event map[string]any) bool { return !phase43IsTest(event, dropped) })
	if phase43Snapshot(t, lossy) == before {
		t.Fatal("seeded loss changed nothing")
	}
	refused := check(lossy)
	if refused.exit != 1 || strings.Join(phase43Reasons(refused.stderr), ",") != "dropped_test" {
		t.Fatalf("dropped %s: exit %d reasons %v\n%s", dropped, refused.exit, phase43Reasons(refused.stderr), refused.stderr)
	}

	// Three shards: every test and package lands on exactly one shard.
	art3 := phase43RunShards(t, mod, runner, "test", 3)
	seen := map[string]int{}
	for index := 1; index <= 3; index++ {
		dir := filepath.Join(art3, fmt.Sprintf("suite-%s-test-%d", runner, index))
		for _, name := range phase43Lines(t, filepath.Join(dir, "assigned.txt")) {
			seen[name]++
		}
		for _, name := range phase43Lines(t, filepath.Join(dir, "packages.txt")) {
			seen["pkg "+name]++
		}
	}
	for _, name := range list {
		if seen[name] != 1 {
			t.Fatalf("count 3: %s assigned %d times: %v", name, seen[name], seen)
		}
	}
	allPackages := phase43Lines(t, filepath.Join(art3, "suite-"+runner+"-test-1", "all-packages.txt"))
	for _, pkg := range allPackages {
		if pkg != phase43SessionPkg && seen["pkg "+pkg] != 1 {
			t.Fatalf("count 3: package %s dealt %d times: %v", pkg, seen["pkg "+pkg], seen)
		}
	}
	if len(seen) != len(list)+len(allPackages)-1 {
		t.Fatalf("count 3: dealt %v, listed %v and %v", seen, list, allPackages)
	}
	three := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "pair", art3, host, "test", "3", skips)
	if three.exit != 0 || !strings.Contains(three.stdout, "mode=test shards=3 tests=3 packages=4 skips=1") {
		t.Fatalf("count 3 refused: exit %d\nstdout:\n%s\nstderr:\n%s", three.exit, three.stdout, three.stderr)
	}

	// The artifact directory must not sit inside the repository.
	inside := phase43Sh(t, mod, "sh", "scripts/shard-go-tests.sh", "test", "1", "2", filepath.Join(mod, "out"))
	if inside.exit != 1 || !strings.Contains(inside.stderr, "reason=outdir_inside_repo") {
		t.Fatalf("outdir inside repo: exit %d\n%s", inside.exit, inside.stderr)
	}
}

func TestPhase43ShardCheckRefusals(t *testing.T) {
	host, runner := phase43Host(t)
	mod := phase43Fixture(t)
	clean := phase43RunShards(t, mod, runner, "test", 2)
	cleanSkips := phase43SkipFile(t, phase43SkipLine)

	shardName := func(index int) string { return fmt.Sprintf("suite-%s-test-%d", runner, index) }
	sessionEvents := func(art string, index int) string { return filepath.Join(art, shardName(index), "session.jsonl") }
	packageEvents := func(art string, index int) string { return filepath.Join(art, shardName(index), "packages.jsonl") }
	// At the fixture weights every non-session package is dealt to shard 2, and shard 1 holds none.
	const otherShard, otherSibling = 2, 1

	type row struct {
		reason string
		sha    string // extra SHA argument
		mutate func(t *testing.T, art, skips string)
	}
	rows := []row{
		{reason: "duplicate_test", mutate: func(t *testing.T, art, skips string) {
			name := phase43Lines(t, filepath.Join(art, shardName(1), "assigned.txt"))[0]
			phase43Append(t, filepath.Join(art, shardName(2), "assigned.txt"), name+"\n")
			var lifted []string
			phase43EditEvents(t, sessionEvents(art, 1), func(event map[string]any) bool {
				if phase43IsTest(event, name) {
					encoded, _ := json.Marshal(event)
					lifted = append(lifted, string(encoded))
				}
				return true
			})
			phase43Append(t, sessionEvents(art, 2), strings.Join(lifted, "\n")+"\n")
		}},
		{reason: "missing_shard", mutate: func(t *testing.T, art, skips string) {
			if err := os.RemoveAll(filepath.Join(art, shardName(2))); err != nil {
				t.Fatal(err)
			}
		}},
		{reason: "unexpected_shard", mutate: func(t *testing.T, art, skips string) {
			phase43Copy(t, filepath.Join(art, shardName(1)), filepath.Join(art, fmt.Sprintf("suite-%s-test-3", runner)))
		}},
		{reason: "empty_events", mutate: func(t *testing.T, art, skips string) {
			if err := os.WriteFile(sessionEvents(art, 1), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{reason: "bad_event", mutate: func(t *testing.T, art, skips string) {
			phase43Append(t, sessionEvents(art, 1), "this is not json\n")
		}},
		{reason: "meta_mismatch", mutate: func(t *testing.T, art, skips string) {
			other := "linux"
			if host == "linux" {
				other = "macos"
			}
			phase43Meta(t, filepath.Join(art, shardName(1)), func(m map[string]any) { m["os"] = other })
		}},
		{reason: "meta_mismatch", mutate: func(t *testing.T, art, skips string) {
			phase43Meta(t, filepath.Join(art, shardName(1)), func(m map[string]any) { m["mode"] = "race" })
		}},
		{reason: "meta_mismatch", mutate: func(t *testing.T, art, skips string) {
			phase43Meta(t, filepath.Join(art, shardName(1)), func(m map[string]any) { m["index"] = 2 })
		}},
		{reason: "meta_mismatch", mutate: func(t *testing.T, art, skips string) {
			phase43Meta(t, filepath.Join(art, shardName(1)), func(m map[string]any) { m["count"] = 3 })
		}},
		{reason: "meta_mismatch", mutate: func(t *testing.T, art, skips string) {
			phase43Meta(t, filepath.Join(art, shardName(1)), func(m map[string]any) { m["sha"] = "deadbeef" })
		}},
		{reason: "meta_mismatch", sha: "0123456789abcdef0123456789abcdef01234567", mutate: func(t *testing.T, art, skips string) {
			// The SHA argument alone differs from what the shards recorded.
			phase43Meta(t, filepath.Join(art, shardName(1)), func(m map[string]any) { m["note"] = "sha argument row" })
		}},
		{reason: "list_mismatch", mutate: func(t *testing.T, art, skips string) {
			phase43Append(t, filepath.Join(art, shardName(2), "list.txt"), "TestZ\n")
		}},
		{reason: "package_list_mismatch", mutate: func(t *testing.T, art, skips string) {
			phase43Append(t, filepath.Join(art, shardName(2), "all-packages.txt"), phase43Module+"/internal/zzz\n")
		}},
		{reason: "not_run", mutate: func(t *testing.T, art, skips string) {
			phase43EditEvents(t, sessionEvents(art, 2), func(event map[string]any) bool { return !phase43IsTest(event, "TestB") })
		}},
		{reason: "not_run", mutate: func(t *testing.T, art, skips string) {
			// run event present, final event gone
			phase43EditEvents(t, sessionEvents(art, 1), func(event map[string]any) bool {
				return !(event["Test"] == "TestA" && event["Action"] == "pass")
			})
		}},
		{reason: "unexpected_test", mutate: func(t *testing.T, art, skips string) {
			phase43Append(t, sessionEvents(art, 2), fmt.Sprintf(`{"Action":"run","Package":%q,"Test":"TestX"}`+"\n"+`{"Action":"pass","Package":%q,"Test":"TestX"}`+"\n", phase43SessionPkg, phase43SessionPkg))
		}},
		{reason: "unlisted_skip", mutate: func(t *testing.T, art, skips string) {
			if err := os.WriteFile(skips, []byte("# nothing is allowed\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{reason: "unlisted_skip", mutate: func(t *testing.T, art, skips string) {
			// a subtest turns into a skip
			phase43EditEvents(t, sessionEvents(art, 2), func(event map[string]any) bool {
				if event["Test"] == "TestB/one" && event["Action"] == "pass" {
					event["Action"] = "skip"
				}
				return true
			})
		}},
		{reason: "unlisted_skip", mutate: func(t *testing.T, art, skips string) {
			// a non-session package test turns into a skip
			phase43EditEvents(t, packageEvents(art, otherShard), func(event map[string]any) bool {
				if event["Test"] == "TestOther" && event["Action"] == "pass" {
					event["Action"] = "skip"
				}
				return true
			})
		}},
		{reason: "unlisted_skip", mutate: func(t *testing.T, art, skips string) {
			// the allowlist entry is limited to the other mode
			if err := os.WriteFile(skips, []byte("./internal/compiler/session TestC race\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{reason: "package_missing", mutate: func(t *testing.T, art, skips string) {
			phase43EditEvents(t, packageEvents(art, otherShard), func(event map[string]any) bool {
				return !(event["Package"] == phase43OtherPkg && event["Action"] == "pass" && event["Test"] == nil)
			})
		}},
		{reason: "package_twice", mutate: func(t *testing.T, art, skips string) {
			phase43Append(t, packageEvents(art, otherSibling), fmt.Sprintf(`{"Action":"pass","Package":%q}`+"\n", phase43OtherPkg))
		}},
		{reason: "session_incomplete", mutate: func(t *testing.T, art, skips string) {
			phase43EditEvents(t, sessionEvents(art, 1), func(event map[string]any) bool {
				return !(event["Package"] == phase43SessionPkg && event["Action"] == "pass" && event["Test"] == nil)
			})
		}},
		{reason: "failed_test", mutate: func(t *testing.T, art, skips string) {
			phase43EditEvents(t, sessionEvents(art, 1), func(event map[string]any) bool {
				if event["Test"] == "TestA" && event["Action"] == "pass" {
					event["Action"] = "fail"
				}
				return true
			})
		}},
		{reason: "shard_failed", mutate: func(t *testing.T, art, skips string) {
			phase43Meta(t, filepath.Join(art, shardName(2)), func(m map[string]any) { m["session_exit"] = 1 })
		}},
		{reason: "skip_file_missing", mutate: func(t *testing.T, art, skips string) {
			if err := os.Remove(skips); err != nil {
				t.Fatal(err)
			}
		}},
	}

	runPair := func(art, skips, sha string) phase43Result {
		args := []string{"sh", "scripts/check-go-shards.sh", "pair", art, host, "test", "2", skips}
		if sha != "" {
			args = append(args, sha)
		}
		return phase43Sh(t, mod, args...)
	}
	if ok := runPair(clean, cleanSkips, ""); ok.exit != 0 || !strings.Contains(ok.stdout, "status=pass") {
		t.Fatalf("clean fixture refused: %d\n%s\n%s", ok.exit, ok.stdout, ok.stderr)
	}
	for number, current := range rows {
		current := current
		t.Run(fmt.Sprintf("%02d-%s", number, current.reason), func(t *testing.T) {
			art := filepath.Join(t.TempDir(), "artifacts")
			phase43Copy(t, clean, art)
			skips := phase43SkipFile(t, phase43SkipLine)
			before := phase43Snapshot(t, art, skips)
			current.mutate(t, art, skips)
			if phase43Snapshot(t, art, skips) == before {
				t.Fatal("mutation changed nothing, so the refusal would prove nothing")
			}
			result := runPair(art, skips, current.sha)
			reasons := phase43Reasons(result.stderr)
			if result.exit != 1 || strings.Join(reasons, ",") != current.reason {
				t.Fatalf("want exit 1 with only reason %s; got exit %d reasons %v\n%s", current.reason, result.exit, reasons, result.stderr)
			}
		})
	}

	t.Run("all", func(t *testing.T) {
		// Build the four pairs from the host pair, rewriting meta.json.
		art := filepath.Join(t.TempDir(), "artifacts")
		for hostName, runnerName := range map[string]string{"linux": "ubuntu-latest", "macos": "macos-latest"} {
			for _, mode := range []string{"test", "race"} {
				for index := 1; index <= 2; index++ {
					dir := filepath.Join(art, fmt.Sprintf("suite-%s-%s-%d", runnerName, mode, index))
					phase43Copy(t, filepath.Join(clean, shardName(index)), dir)
					phase43Meta(t, dir, func(m map[string]any) { m["os"] = hostName; m["mode"] = mode })
				}
			}
		}
		phase43Write(t, mod, "scripts/ci/expected-skips-linux.txt", phase43SkipLine)
		phase43Write(t, mod, "scripts/ci/expected-skips-macos.txt", phase43SkipLine)
		ok := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", art, "2")
		if ok.exit != 0 || strings.Count(ok.stdout, "status=pass") != 4 {
			t.Fatalf("all refused a clean set: %d\n%s\n%s", ok.exit, ok.stdout, ok.stderr)
		}
		for index := 1; index <= 2; index++ {
			if err := os.RemoveAll(filepath.Join(art, fmt.Sprintf("suite-macos-latest-race-%d", index))); err != nil {
				t.Fatal(err)
			}
		}
		refused := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", art, "2")
		if refused.exit != 1 || strings.Join(phase43Reasons(refused.stderr), ",") != "missing_shard" {
			t.Fatalf("all accepted a missing pair: %d reasons %v\n%s", refused.exit, phase43Reasons(refused.stderr), refused.stderr)
		}

		// Per-mode counts: test legs at 2 shards, race legs at 3.
		clean3 := phase43RunShards(t, mod, runner, "test", 3)
		mixed := filepath.Join(t.TempDir(), "mixed")
		for hostName, runnerName := range map[string]string{"linux": "ubuntu-latest", "macos": "macos-latest"} {
			for _, mode := range []string{"test", "race"} {
				source, count := clean, 2
				if mode == "race" {
					source, count = clean3, 3
				}
				for index := 1; index <= count; index++ {
					dir := filepath.Join(mixed, fmt.Sprintf("suite-%s-%s-%d", runnerName, mode, index))
					phase43Copy(t, filepath.Join(source, fmt.Sprintf("suite-%s-test-%d", runner, index)), dir)
					phase43Meta(t, dir, func(m map[string]any) { m["os"] = hostName; m["mode"] = mode })
				}
			}
		}
		perMode := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", mixed, "test=2,race=3")
		if perMode.exit != 0 || strings.Count(perMode.stdout, "status=pass") != 4 || !strings.Contains(perMode.stdout, "mode=race shards=3") || !strings.Contains(perMode.stdout, "mode=test shards=2") {
			t.Fatalf("all refused per-mode counts: %d\n%s\n%s", perMode.exit, perMode.stdout, perMode.stderr)
		}
		if wrong := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", mixed, "2"); wrong.exit != 1 {
			t.Fatalf("all accepted race legs of 3 shards at a count of 2: %d\n%s", wrong.exit, wrong.stdout)
		}
		if err := os.RemoveAll(filepath.Join(mixed, "suite-macos-latest-race-3")); err != nil {
			t.Fatal(err)
		}
		short := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", mixed, "test=2,race=3")
		if short.exit != 1 || strings.Join(phase43Reasons(short.stderr), ",") != "missing_shard" {
			t.Fatalf("missing race shard 3: %d reasons %v\n%s", short.exit, phase43Reasons(short.stderr), short.stderr)
		}
		phase43Copy(t, filepath.Join(clean3, "suite-"+runner+"-test-3"), filepath.Join(mixed, "suite-macos-latest-race-3"))
		phase43Meta(t, filepath.Join(mixed, "suite-macos-latest-race-3"), func(m map[string]any) { m["os"] = "macos"; m["mode"] = "race" })
		phase43Copy(t, filepath.Join(clean, "suite-"+runner+"-test-1"), filepath.Join(mixed, "suite-ubuntu-latest-test-3"))
		extra := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", mixed, "test=2,race=3")
		if extra.exit != 1 || strings.Join(phase43Reasons(extra.stderr), ",") != "unexpected_shard" {
			t.Fatalf("extra test-3 directory: %d reasons %v\n%s", extra.exit, phase43Reasons(extra.stderr), extra.stderr)
		}
		for _, spec := range []string{"0", "x", "test=2", "race=3", "test=2,foo=3", "test=2,test=3", "test=0,race=3", "test=a,race=3", "test=2,race=3,test=4", ""} {
			bad := phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "all", mixed, spec)
			if bad.exit != 2 || strings.Join(phase43Reasons(bad.stderr), ",") != "bad_usage" {
				t.Fatalf("spec %q: exit %d reasons %v\n%s", spec, bad.exit, phase43Reasons(bad.stderr), bad.stderr)
			}
		}
	})
}

func TestPhase43ShardCompareAndRequire(t *testing.T) {
	host, runner := phase43Host(t)
	mod := phase43Fixture(t)
	clean := phase43RunShards(t, mod, runner, "test", 2)

	// The reference is the plain unsharded command, never the shard script, so
	// a discovery bug cannot agree with itself.
	refdir := filepath.Join(t.TempDir(), "reference")
	if err := os.MkdirAll(refdir, 0o755); err != nil {
		t.Fatal(err)
	}
	ref := phase43Sh(t, mod, "sh", "-c", `go test -json -count=1 ./... >"$0"`, filepath.Join(refdir, "events.jsonl"))
	if ref.exit != 0 {
		t.Fatalf("reference run: %d\n%s", ref.exit, ref.stderr)
	}
	shardName := func(index int) string { return fmt.Sprintf("suite-%s-test-%d", runner, index) }
	compare := func(refdir, art string) phase43Result {
		return phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "compare", refdir, art, host, "test", "2")
	}
	mutated := func(edit func(art string)) string {
		art := filepath.Join(t.TempDir(), "artifacts")
		phase43Copy(t, clean, art)
		before := phase43Snapshot(t, art)
		edit(art)
		if phase43Snapshot(t, art) == before {
			t.Fatal("mutation changed nothing")
		}
		return art
	}

	pass := compare(refdir, clean)
	if pass.exit != 0 || !strings.Contains(pass.stdout, "shard compare: status=pass entries=") {
		t.Fatalf("compare of equal sets: %d\n%s\n%s", pass.exit, pass.stdout, pass.stderr)
	}

	onlyRef := compare(refdir, mutated(func(art string) {
		phase43EditEvents(t, filepath.Join(art, shardName(2), "session.jsonl"), func(event map[string]any) bool { return !phase43IsTest(event, "TestB") })
	}))
	if onlyRef.exit != 1 || !strings.Contains(onlyRef.stderr, "only_reference "+phase43SessionPkg+" TestB ") || strings.Contains(onlyRef.stderr, "only_shards "+phase43Module) {
		t.Fatalf("test only in reference: %d\n%s", onlyRef.exit, onlyRef.stderr)
	}
	onlyShards := compare(refdir, mutated(func(art string) {
		phase43Append(t, filepath.Join(art, shardName(1), "session.jsonl"), fmt.Sprintf(`{"Action":"run","Package":%q,"Test":"TestExtra"}`+"\n"+`{"Action":"pass","Package":%q,"Test":"TestExtra"}`+"\n", phase43SessionPkg, phase43SessionPkg))
	}))
	if onlyShards.exit != 1 || !strings.Contains(onlyShards.stderr, "only_shards "+phase43SessionPkg+" TestExtra ") || strings.Contains(onlyShards.stderr, "only_reference "+phase43Module) {
		t.Fatalf("test only in shards: %d\n%s", onlyShards.exit, onlyShards.stderr)
	}
	different := compare(refdir, mutated(func(art string) {
		phase43EditEvents(t, filepath.Join(art, shardName(1), "session.jsonl"), func(event map[string]any) bool {
			if event["Test"] == "TestA" && event["Action"] == "pass" {
				event["Action"] = "fail"
			}
			return true
		})
	}))
	if different.exit != 1 || !strings.Contains(different.stderr, "only_reference "+phase43SessionPkg+" TestA pass") || !strings.Contains(different.stderr, "only_shards "+phase43SessionPkg+" TestA fail") {
		t.Fatalf("different final action: %d\n%s", different.exit, different.stderr)
	}
	emptyRef := filepath.Join(t.TempDir(), "empty")
	if err := os.MkdirAll(emptyRef, 0o755); err != nil {
		t.Fatal(err)
	}
	missing := compare(emptyRef, clean)
	if missing.exit != 1 || strings.Join(phase43Reasons(missing.stderr), ",") != "empty_events" {
		t.Fatalf("missing reference: %d\n%s", missing.exit, missing.stderr)
	}
	if err := os.WriteFile(filepath.Join(emptyRef, "events.jsonl"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	empty := compare(emptyRef, clean)
	if empty.exit != 1 || strings.Join(phase43Reasons(empty.stderr), ",") != "empty_events" {
		t.Fatalf("empty reference: %d\n%s", empty.exit, empty.stderr)
	}

	// skips
	events := []string{
		filepath.Join(clean, shardName(1), "session.jsonl"), filepath.Join(clean, shardName(2), "session.jsonl"),
		filepath.Join(clean, shardName(2), "packages.jsonl"), // shard 1 deals no package at the fixture weights
	}
	skipRun := func(files ...string) phase43Result {
		return phase43Sh(t, mod, append([]string{"sh", "scripts/check-go-shards.sh", "skips"}, files...)...)
	}
	listed := skipRun(events...)
	if listed.exit != 0 || listed.stdout != phase43SessionPkg+" TestC\n" {
		t.Fatalf("skips of the clean run: %d %q\n%s", listed.exit, listed.stdout, listed.stderr)
	}
	art := mutated(func(art string) {
		phase43EditEvents(t, filepath.Join(art, shardName(2), "session.jsonl"), func(event map[string]any) bool {
			if event["Test"] == "TestB/one" && event["Action"] == "pass" {
				event["Action"] = "skip"
			}
			return true
		})
	})
	sub := skipRun(filepath.Join(art, shardName(1), "session.jsonl"), filepath.Join(art, shardName(2), "session.jsonl"))
	if sub.exit != 0 || sub.stdout != phase43SessionPkg+" TestB/one\n"+phase43SessionPkg+" TestC\n" {
		t.Fatalf("skips with a skipped subtest: %d %q\n%s", sub.exit, sub.stdout, sub.stderr)
	}
	noEvents := filepath.Join(t.TempDir(), "none.jsonl")
	if err := os.WriteFile(noEvents, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if bad := skipRun(noEvents); bad.exit != 1 || strings.Join(phase43Reasons(bad.stderr), ",") != "empty_events" {
		t.Fatalf("skips of an empty file: %d\n%s", bad.exit, bad.stderr)
	}

	// require
	require := func(art, content string) phase43Result {
		list := phase43SkipFile(t, content)
		return phase43Sh(t, mod, "sh", "scripts/check-go-shards.sh", "require", art, host, "test", "2", list)
	}
	ok := require(clean, "# comment\n./internal/compiler/session TestA\n"+phase43OtherPkg+" TestOther\n./internal/compiler/session TestB/two\n")
	if ok.exit != 0 || !strings.Contains(ok.stdout, "shard require: status=pass") {
		t.Fatalf("require of present names: %d\n%s\n%s", ok.exit, ok.stdout, ok.stderr)
	}
	absent := require(clean, "./internal/compiler/session TestA\n./internal/compiler/session TestNope\n")
	if absent.exit != 1 || strings.Join(phase43Reasons(absent.stderr), ",") != "required_test_missing" || !strings.Contains(absent.stderr, "TestNope") {
		t.Fatalf("require of an absent name: %d\n%s", absent.exit, absent.stderr)
	}
	skipped := require(clean, "./internal/compiler/session TestC\n")
	if skipped.exit != 1 || strings.Join(phase43Reasons(skipped.stderr), ",") != "required_test_missing" {
		t.Fatalf("require of a skipped name: %d\n%s", skipped.exit, skipped.stderr)
	}
	for _, content := range []string{"", "# only a comment\n\n"} {
		if refused := require(clean, content); refused.exit != 1 || strings.Join(phase43Reasons(refused.stderr), ",") != "empty_require_list" {
			t.Fatalf("require with an empty list %q: %d\n%s", content, refused.exit, refused.stderr)
		}
	}

	// weights: measured from the fixture artifacts.
	weights := func(minimum string, arts ...string) phase43Result {
		args := append([]string{"sh", "scripts/check-go-shards.sh", "weights", minimum, host, "test", "2"}, arts...)
		return phase43Sh(t, mod, args...)
	}
	made := weights("0", clean)
	if made.exit != 0 {
		t.Fatalf("weights: %d\n%s", made.exit, made.stderr)
	}
	madeLines := strings.Split(strings.TrimRight(made.stdout, "\n"), "\n")
	if len(madeLines) < 8 || madeLines[0] != "package_factor 0.6" || madeLines[1] != "default test 0.20" || !strings.HasPrefix(madeLines[2], "default package ") {
		t.Fatalf("weights header:\n%s", made.stdout)
	}
	for _, want := range []string{"test TestA ", "test TestB ", "test TestC ", "package internal/other ", "package cmd/schway "} {
		if !strings.Contains(made.stdout, "\n"+want) {
			t.Fatalf("weights output lacks %q:\n%s", want, made.stdout)
		}
	}
	if strings.Index(made.stdout, "test TestA") > strings.Index(made.stdout, "test TestB") {
		t.Fatalf("equal tests are not ordered by name:\n%s", made.stdout)
	}
	if strings.Contains(made.stdout, "package internal/compiler/session") || strings.Contains(made.stdout, "TestB/") {
		t.Fatalf("weights lists the session package or a subtest:\n%s", made.stdout)
	}
	if high := weights("1000", clean); high.exit != 0 || strings.Contains(high.stdout, "\ntest ") {
		t.Fatalf("a high floor still lists tests: %d\n%s", high.exit, high.stdout)
	}
	if two := weights("0", clean, clean); two.exit != 0 || two.stdout != made.stdout {
		t.Fatalf("mean of two identical runs differs: %d\n%s", two.exit, two.stdout)
	}
	broken := func(edit func(art string)) string {
		art := filepath.Join(t.TempDir(), "artifacts")
		phase43Copy(t, clean, art)
		edit(art)
		return art
	}
	for reason, art := range map[string]string{
		"missing_shard": broken(func(art string) { _ = os.RemoveAll(filepath.Join(art, shardName(2))) }),
		"empty_events":  broken(func(art string) { _ = os.WriteFile(filepath.Join(art, shardName(1), "session.jsonl"), nil, 0o644) }),
		"bad_event":     broken(func(art string) { phase43Append(t, filepath.Join(art, shardName(1), "session.jsonl"), "not json\n") }),
	} {
		if refused := weights("0", art); refused.exit != 1 || !strings.Contains(strings.Join(phase43Reasons(refused.stderr), ","), reason) {
			t.Fatalf("weights over %s: exit %d reasons %v\n%s", reason, refused.exit, phase43Reasons(refused.stderr), refused.stderr)
		}
	}

	// balance: hand-made shard directories whose seconds are computable by eye.
	wfile := phase43SkipFile(t, "test TestA 5\ntest TestB 2.5\npackage pa 1\npackage pb 1\ndefault package 1\n")
	shardDir := func(tests, packages string) string {
		dir := t.TempDir()
		phase43Write(t, dir, "assigned.txt", tests)
		phase43Write(t, dir, "packages.txt", packages)
		phase43Write(t, dir, "all-packages.txt", phase43SessionPkg+"\n"+phase43Module+"/pa\n"+phase43Module+"/pb\n")
		return dir
	}
	one, two := shardDir("TestA\n", ""), shardDir("TestB\n", "")
	balance := func(file, ratio string, dirs ...string) phase43Result {
		return phase43Sh(t, mod, append([]string{"sh", "scripts/check-go-shards.sh", "balance", file, ratio}, dirs...)...)
	}
	if fail := balance(wfile, "1.5", one, two); fail.exit != 1 || !strings.Contains(fail.stdout, "balance: status=fail ratio=2.00") ||
		!strings.Contains(fail.stdout, "shard 1 session=5.0 packages=0.0 predicted=5.0") || !strings.Contains(fail.stdout, "shard 2 session=2.5 packages=0.0 predicted=2.5") {
		t.Fatalf("balance at 1.5: %d\n%s\n%s", fail.exit, fail.stdout, fail.stderr)
	}
	if pass := balance(wfile, "2.5", one, two); pass.exit != 0 || !strings.Contains(pass.stdout, "balance: status=pass ratio=2.00") {
		t.Fatalf("balance at 2.5: %d\n%s\n%s", pass.exit, pass.stdout, pass.stderr)
	}
	shared := shardDir("TestB\n", phase43Module+"/pa\n"+phase43Module+"/pb\n")
	if got := balance(wfile, "10", shared); got.exit != 0 || !strings.Contains(got.stdout, "session=2.5 packages=1.2 predicted=3.7") {
		t.Fatalf("shared-core package estimate: %d\n%s\n%s", got.exit, got.stdout, got.stderr)
	}
	if bad := balance(phase43SkipFile(t, "test TestA\n"), "2", one, two); bad.exit != 1 || strings.Join(phase43Reasons(bad.stderr), ",") != "bad_weights" {
		t.Fatalf("balance with a bad weights file: %d\n%s", bad.exit, bad.stderr)
	}
}
