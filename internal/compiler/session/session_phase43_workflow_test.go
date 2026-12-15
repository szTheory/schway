package session_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// phase43JobKey matches a job key: two-space indent, a name, a colon, nothing else.
var phase43JobKey = regexp.MustCompile(`^  ([A-Za-z0-9_][A-Za-z0-9_-]*):[ \t]*$`)

// phase43Jobs splits the jobs: section of a workflow into one block per job,
// keyed by job name, and returns the names in declaration order. The text of a
// job runs from its key line up to the next job key or the end of the section.
// There is no YAML parser here on purpose: only the layout the workflow uses.
func phase43Jobs(workflow string) ([]string, map[string]string) {
	lines := strings.SplitAfter(workflow, "\n")
	var names []string
	blocks := map[string]string{}
	in, current := false, ""
	for _, line := range lines {
		bare := strings.TrimRight(line, "\r\n")
		switch {
		case !in:
			in = bare == "jobs:"
			continue
		case bare != "" && bare[0] != ' ' && bare[0] != '#':
			// A new top-level key ends the jobs section.
			in, current = false, ""
			continue
		}
		if m := phase43JobKey.FindStringSubmatch(bare); m != nil {
			current = m[1]
			names = append(names, current)
		}
		if current != "" {
			blocks[current] += line
		}
	}
	return names, blocks
}

// Jobs that are allowed to run without SCHWAY_REQUIRE_NATIVE.
const (
	phase43DispatchOnlyIf = "\n    if: github.event_name == 'workflow_dispatch' && "
)

var (
	// phase43DispatchOnlyJobs run only on manual dispatch and need no native pin.
	phase43DispatchOnlyJobs = map[string]bool{
		"phase26-focused":           true,
		"validation-corpus-receipt": true,
	}
	// phase43NonSuiteJobs run no go test command at all.
	phase43NonSuiteJobs = map[string]bool{"shard-completeness": true}
	phase43RequiredJobs = []string{"checks", "evidence-aggregate"}
)

// phase43JobHeader is the job text before its steps: where job-level env lives.
func phase43JobHeader(block string) string {
	header, _, _ := strings.Cut(block, "\n    steps:\n")
	return header
}

// phase43NativeEnvProblems reports every way the jobs break the rule that a
// suite job must set SCHWAY_REQUIRE_NATIVE to "1", independent of job order.
func phase43NativeEnvProblems(workflow string) []string {
	names, blocks := phase43Jobs(workflow)
	if len(names) == 0 {
		return []string{"no jobs found"}
	}
	var problems []string
	for _, required := range phase43RequiredJobs {
		if _, ok := blocks[required]; !ok {
			problems = append(problems, required+" job is missing")
		}
	}
	for _, name := range names {
		block := blocks[name]
		if strings.Contains(block, "continue-on-error") {
			problems = append(problems, name+" uses continue-on-error")
		}
		switch {
		case phase43NonSuiteJobs[name]:
			if strings.Contains(block, "go test") {
				problems = append(problems, name+" is a non-suite exception but runs go test")
			}
		case phase43DispatchOnlyJobs[name]:
			if !strings.Contains(block, phase43DispatchOnlyIf) {
				problems = append(problems, name+" is a named exception but is not dispatch-only")
			}
		default:
			header := phase43JobHeader(block)
			if !strings.Contains(header, "\n    env:\n") || !strings.Contains(header, "\n      SCHWAY_REQUIRE_NATIVE: \"1\"\n") {
				problems = append(problems, name+" lacks SCHWAY_REQUIRE_NATIVE: \"1\"")
			}
		}
	}
	return problems
}

func TestPhase43WorkflowControls(t *testing.T) {
	workflow := string(mustRead(t, testsupport.ProjectPath(".github", "workflows", "ci.yml")))
	if problems := phase43NativeEnvProblems(workflow); len(problems) != 0 {
		t.Fatalf("workflow job problems: %v", problems)
	}
	names, blocks := phase43Jobs(workflow)
	const envLine = "      SCHWAY_REQUIRE_NATIVE: \"1\"\n"

	problemsText := func(mutated string) string {
		t.Helper()
		if mutated == workflow {
			t.Fatal("control did not mutate the workflow")
		}
		return strings.Join(phase43NativeEnvProblems(mutated), ";")
	}

	for _, name := range names {
		if phase43DispatchOnlyJobs[name] || phase43NonSuiteJobs[name] {
			continue
		}
		t.Run("armed-remove-env-"+name, func(t *testing.T) {
			block := blocks[name]
			mutatedBlock := strings.Replace(block, envLine, "", 1)
			mutated := strings.Replace(workflow, block, mutatedBlock, 1)
			// The neighbouring jobs still set it; only this job must be named.
			if got := problemsText(mutated); !strings.Contains(got, name+" lacks SCHWAY_REQUIRE_NATIVE") {
				t.Fatalf("armed control not detected for %s: %q", name, got)
			}
		})
	}

	t.Run("armed-new-job-without-env", func(t *testing.T) {
		mutated := workflow + "\n  extra-suite:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n"
		if got := problemsText(mutated); !strings.Contains(got, "extra-suite lacks SCHWAY_REQUIRE_NATIVE") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})

	t.Run("armed-exception-not-dispatch-only", func(t *testing.T) {
		mutated := strings.Replace(workflow, "    if: github.event_name == 'workflow_dispatch' && inputs.phase26_focused\n", "    if: true\n", 1)
		if got := problemsText(mutated); !strings.Contains(got, "phase26-focused is a named exception but is not dispatch-only") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})

	t.Run("reorder-keeps-verdict", func(t *testing.T) {
		a, b := blocks["checks"], blocks["evidence-aggregate"]
		if a == "" || b == "" {
			t.Fatal("checks or evidence-aggregate block not found")
		}
		mutated := strings.Replace(workflow, a+b, b+a, 1)
		if mutated == workflow {
			t.Fatal("control did not reorder the jobs")
		}
		if problems := phase43NativeEnvProblems(mutated); len(problems) != 0 {
			t.Fatalf("reordering jobs changed the verdict: %v", problems)
		}
		reordered, _ := phase43Jobs(mutated)
		if reordered[0] == names[0] {
			t.Fatalf("job order did not change: %v", reordered)
		}
	})

	t.Run("armed-no-jobs", func(t *testing.T) {
		before, _, _ := strings.Cut(workflow, "\njobs:\n")
		if got := problemsText(before + "\n"); !strings.Contains(got, "no jobs found") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})

	for _, name := range phase43RequiredJobs {
		t.Run("armed-missing-"+name, func(t *testing.T) {
			mutated := strings.Replace(workflow, blocks[name], "", 1)
			if got := problemsText(mutated); !strings.Contains(got, name+" job is missing") {
				t.Fatalf("armed control not detected for %s: %q", name, got)
			}
		})
	}

	t.Run("armed-continue-on-error", func(t *testing.T) {
		mutated := strings.Replace(workflow, "    runs-on: ${{ matrix.os }}\n    timeout-minutes: 60\n", "    runs-on: ${{ matrix.os }}\n    continue-on-error: true\n    timeout-minutes: 60\n", 1)
		if got := problemsText(mutated); !strings.Contains(got, "evidence-aggregate uses continue-on-error") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})
}

const (
	phase43CountExpr  = "${{ matrix.mode == 'race' && 3 || 2 }}"
	phase43CountEnv   = "          SHARD_COUNT: " + phase43CountExpr + "\n"
	phase43NameCount  = "${{ matrix.shard }}/" + phase43CountExpr + ")\n"
	phase43Exclusion  = "        exclude:\n          - mode: test\n            shard: 3\n"
	phase43CountSpec  = "test=2,race=3"
	phase43ShardRun   = `run: sh scripts/shard-go-tests.sh "$SHARD_MODE" "$SHARD_INDEX" "$SHARD_COUNT" "$RUNNER_TEMP/suite"`
	phase43ResultStep = "      - name: every suite leg passed\n        if: always()\n"
	phase43ResultCmd  = `test "$CHECKS_RESULT" = success`
)

// phase43ShardProblems reports every way the sharded layout, its fan-in job
// and the absence of the temporary reference job differ from the contract.
func phase43ShardProblems(workflow string) []string {
	_, blocks := phase43Jobs(workflow)
	var problems []string
	need := func(job, what, want string) {
		if !strings.Contains(blocks[job], want) {
			problems = append(problems, job+" lacks "+what)
		}
	}
	for _, c := range []struct{ what, want string }{
		{"the shard axis", "        shard: [1, 2, 3]\n"},
		{"the test shard 3 exclusion (test shard 3 unexcluded)", phase43Exclusion},
		{"the job name count expression", phase43NameCount},
		{"the shard step count env", phase43CountEnv},
		{"the mode axis", "        mode: [test, race]\n"},
		{"the shard script call with COUNT from SHARD_COUNT", phase43ShardRun},
		{"the shard step name", "      - name: suite shard\n"},
		{"an upload step that always runs", "      - name: Upload suite shard results\n        if: always()\n        uses: actions/upload-artifact@v4\n"},
		{"the shard artifact name", "name: suite-${{ matrix.os }}-${{ matrix.mode }}-${{ matrix.shard }}\n"},
		{"overwrite for re-runs", "overwrite: true\n"},
		{"an artifact error when empty", "if-no-files-found: error\n"},
	} {
		need("checks", c.what, c.want)
	}
	// The count appears as a GitHub expression (job name, step env) and as a
	// spec; derive race and ordinary counts from each spelling and compare.
	exprCount := regexp.MustCompile(`\$\{\{ matrix\.mode == 'race' && (\d+) \|\| (\d+) \}\}`)
	specCount := regexp.MustCompile(`check-go-shards\.sh all "\$RUNNER_TEMP/shards" test=(\d+),race=(\d+) `)
	var seen []string
	for _, m := range exprCount.FindAllStringSubmatch(blocks["checks"], -1) {
		seen = append(seen, "race="+m[1]+",test="+m[2])
	}
	if len(seen) != 2 {
		problems = append(problems, "the three count statements agree: want the expression in the job name and the step env, found "+fmt.Sprint(len(seen)))
	}
	if m := specCount.FindStringSubmatch(blocks["shard-completeness"]); m == nil {
		problems = append(problems, "the three count statements agree: completeness spec not found")
	} else {
		seen = append(seen, "race="+m[2]+",test="+m[1])
	}
	for _, c := range seen {
		if c != seen[len(seen)-1] {
			problems = append(problems, "the three count statements agree: disagreement "+strings.Join(seen, " vs "))
			break
		}
	}
	done := blocks["shard-completeness"]
	if done == "" {
		problems = append(problems, "shard-completeness job is missing")
	} else {
		header := phase43JobHeader(done)
		if !strings.Contains(header, "\n    needs: [checks]\n") {
			problems = append(problems, "shard-completeness does not need checks")
		}
		if !strings.Contains(header, "\n    if: ${{ always() && ") {
			problems = append(problems, "shard-completeness lacks always()")
		}
		for _, c := range []struct{ what, want string }{
			{"the per-mode count spec and the expected sha", `sh scripts/check-go-shards.sh all "$RUNNER_TEMP/shards" ` + phase43CountSpec + ` "$EXPECTED_SHA"`},
			{"the suite-* download pattern", "pattern: suite-*\n"},
			{"the checks result in env", "CHECKS_RESULT: ${{ needs.checks.result }}\n"},
			{"the always-run result step", phase43ResultStep},
			{"the result command", phase43ResultCmd},
		} {
			if !strings.Contains(done, c.want) {
				problems = append(problems, "shard-completeness lacks "+c.what)
			}
		}
	}
	if _, ok := blocks["reference"]; ok {
		problems = append(problems, "temporary reference job was not removed")
	}
	return problems
}

// phase43ScriptProblems reports flags the shard script must carry for each mode.
func phase43ScriptProblems(script string) []string {
	var problems []string
	for _, want := range []string{"-race", "-timeout=30m", "-timeout=20m", "-count=1"} {
		if !strings.Contains(script, want) {
			problems = append(problems, "shard script lacks "+want)
		}
	}
	return problems
}

func TestPhase43ShardWorkflowControls(t *testing.T) {
	workflow := string(mustRead(t, testsupport.ProjectPath(".github", "workflows", "ci.yml")))
	script := string(mustRead(t, testsupport.ProjectPath("scripts", "shard-go-tests.sh")))
	if problems := phase43ShardProblems(workflow); len(problems) != 0 {
		t.Fatalf("shard workflow problems: %v", problems)
	}
	if problems := phase43ScriptProblems(script); len(problems) != 0 {
		t.Fatalf("shard script problems: %v", problems)
	}
	_, blocks := phase43Jobs(workflow)
	shardJob := func(want string) string { return strings.Join(phase43ShardProblems(want), ";") }

	armed := func(name, anchor, replacement, want string) {
		t.Run("armed-"+name, func(t *testing.T) {
			mutated := strings.Replace(workflow, anchor, replacement, 1)
			if mutated == workflow {
				t.Fatal("control did not mutate the workflow")
			}
			if got := shardJob(mutated); !strings.Contains(got, want) {
				t.Fatalf("armed control not detected: %q", got)
			}
		})
	}
	armed("count-changed", phase43ShardRun, strings.Replace(phase43ShardRun, `"$SHARD_COUNT"`, `2`, 1), "shard script call with COUNT from SHARD_COUNT")
	armed("exclusion-removed", phase43Exclusion, "", "test shard 3 unexcluded")
	armed("name-expression-changed", phase43NameCount, "${{ matrix.shard }}/${{ matrix.mode == 'race' && 4 || 2 }})\n", "three count statements agree")
	armed("env-expression-changed", phase43CountEnv, "          SHARD_COUNT: ${{ matrix.mode == 'race' && 3 || 3 }}\n", "three count statements agree")
	armed("upload-removed", "      - name: Upload suite shard results\n        if: always()\n", "      - name: Upload suite shard results\n", "upload step that always runs")
	armed("completeness-count", phase43CountSpec, "test=2,race=2", "three count statements agree")
	armed("completeness-spec-dropped", phase43CountSpec, "2", "completeness spec not found")
	armed("completeness-always-removed", "    if: ${{ always() && (github.event_name", "    if: ${{ (github.event_name", "shard-completeness lacks always()")
	armed("completeness-needs-removed", "    needs: [checks]\n", "", "does not need checks")
	armed("completeness-pattern", "pattern: suite-*\n", "pattern: shard-*\n", "suite-* download pattern")
	armed("result-step-always-removed", phase43ResultStep, "      - name: every suite leg passed\n", "always-run result step")
	armed("result-step-removed", "        run: "+phase43ResultCmd+"\n", "        run: "+`true`+"\n", "result command")

	t.Run("armed-shard-step-continue-on-error", func(t *testing.T) {
		block := blocks["checks"]
		mutated := strings.Replace(workflow, block, strings.Replace(block, "      - name: suite shard\n", "      - name: suite shard\n        continue-on-error: true\n", 1), 1)
		if got := strings.Join(phase43NativeEnvProblems(mutated), ";"); !strings.Contains(got, "checks uses continue-on-error") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})
	t.Run("armed-completeness-continue-on-error", func(t *testing.T) {
		block := blocks["shard-completeness"]
		mutated := strings.Replace(workflow, block, strings.Replace(block, "    runs-on: ubuntu-latest\n", "    runs-on: ubuntu-latest\n    continue-on-error: true\n", 1), 1)
		if got := strings.Join(phase43NativeEnvProblems(mutated), ";"); !strings.Contains(got, "shard-completeness uses continue-on-error") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})
	t.Run("armed-completeness-runs-go-test", func(t *testing.T) {
		block := blocks["shard-completeness"]
		mutated := strings.Replace(workflow, block, block+"      - run: go test ./...\n", 1)
		if got := strings.Join(phase43NativeEnvProblems(mutated), ";"); !strings.Contains(got, "non-suite exception but runs go test") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})
	t.Run("armed-script-without-race", func(t *testing.T) {
		mutated := strings.ReplaceAll(script, "-race", "-norace")
		if got := strings.Join(phase43ScriptProblems(mutated), ";"); !strings.Contains(got, "lacks -race") {
			t.Fatalf("armed control not detected: %q", got)
		}
	})

	// The result step's command, run for real: only success may pass.
	done := blocks["shard-completeness"]
	m := regexp.MustCompile(`(?m)^        run: (test "\$CHECKS_RESULT" = success)$`).FindStringSubmatch(done)
	if m == nil {
		t.Fatal("result step command not found")
	}
	for result, wantZero := range map[string]bool{"success": true, "failure": false, "skipped": false, "cancelled": false, "": false} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		cmd := exec.CommandContext(ctx, "sh", "-c", m[1])
		cmd.Env = append(os.Environ(), "CHECKS_RESULT="+result)
		err := cmd.Run()
		cancel()
		if wantZero != (err == nil) {
			t.Fatalf("CHECKS_RESULT=%q: exit error %v, want zero exit %v", result, err, wantZero)
		}
	}
}

// TestPhase43ShardPins runs the shard script on the synthetic module: weighted
// dealing, hand pins, the refusals around them and assignment-only mode.
func TestPhase43ShardPins(t *testing.T) {
	script := string(mustRead(t, testsupport.ProjectPath("scripts", "shard-go-tests.sh")))
	if !strings.Contains(script, "pins=${SHARD_PINS-}\n") {
		t.Fatal("the shard script no longer defaults to an empty pin list")
	}
	if strings.Contains(script, `internal/compiler/check"`) {
		t.Fatal("the shard script still hard-codes heavy packages")
	}
	// run executes one shard in assignment-only mode with the given weights file
	// content (empty means the fixture default) and pins.
	run := func(t *testing.T, mod, weights, pins string, count, index int) (phase43Result, string) {
		t.Helper()
		dir := filepath.Join(t.TempDir(), fmt.Sprintf("out%d", index))
		args := []string{"env", "SHARD_PLAN_ONLY=1", "SHARD_PINS=" + pins}
		if weights != "" {
			path := filepath.Join(t.TempDir(), "weights.txt")
			if err := os.WriteFile(path, []byte(weights), 0o644); err != nil {
				t.Fatal(err)
			}
			args = append(args, "SHARD_WEIGHTS="+path)
		}
		args = append(args, "sh", "scripts/shard-go-tests.sh", "test", fmt.Sprint(index), fmt.Sprint(count), dir)
		return phase43Sh(t, mod, args...), dir
	}
	assigned := func(t *testing.T, mod, weights, pins string, count int) []string {
		t.Helper()
		got := make([]string, count)
		for index := 1; index <= count; index++ {
			result, dir := run(t, mod, weights, pins, count, index)
			if result.exit != 0 {
				t.Fatalf("shard %d exit %d\n%s\n%s", index, result.exit, result.stdout, result.stderr)
			}
			got[index-1] = strings.Join(phase43Lines(t, filepath.Join(dir, "assigned.txt")), ",")
		}
		return got
	}
	const weighted = "default package 0\ntest TestA 5\ntest TestB 2\ntest TestC 2\ntest TestNotListed 99\npackage internal/nowhere 40\n"
	t.Run("default-weights", func(t *testing.T) {
		got := assigned(t, phase43Fixture(t), "", "", 2)
		if got[0] != "TestA,TestC" || got[1] != "TestB" {
			t.Fatalf("assignment = %v, want [TestA,TestC] and [TestB]", got)
		}
	})
	t.Run("weighted-deal-ignores-unlisted-names", func(t *testing.T) {
		got := assigned(t, phase43Fixture(t), weighted, "", 2)
		if got[0] != "TestA" || got[1] != "TestB,TestC" {
			t.Fatalf("assignment = %v, want [TestA] and [TestB TestC]", got)
		}
	})
	t.Run("pinned-name-lands-on-its-shard", func(t *testing.T) {
		got := assigned(t, phase43Fixture(t), weighted, "TestB:1", 2)
		if got[0] != "TestB,TestC" || got[1] != "TestA" {
			t.Fatalf("assignment = %v, want [TestB,TestC] and [TestA]", got)
		}
	})
	t.Run("plan-only-writes-the-plan-and-runs-nothing", func(t *testing.T) {
		mod := phase43Fixture(t)
		result, dir := run(t, mod, "", "", 2, 1)
		if result.exit != 0 || !strings.Contains(result.stdout, "shard plan:") {
			t.Fatalf("plan-only run: exit %d\n%s\n%s", result.exit, result.stdout, result.stderr)
		}
		for _, name := range []string{"list.txt", "all-packages.txt", "pinned.txt", "assigned.txt", "packages.txt"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Fatalf("plan-only run did not write %s: %v", name, err)
			}
		}
		for _, name := range []string{"session.jsonl", "meta.json"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				t.Fatalf("plan-only run wrote %s", name)
			}
		}
		again, dir2 := run(t, mod, "", "", 2, 1)
		if again.exit != 0 {
			t.Fatalf("second plan-only run: %s", again.stderr)
		}
		for _, name := range []string{"assigned.txt", "packages.txt"} {
			if !bytes.Equal(mustRead(t, filepath.Join(dir, name)), mustRead(t, filepath.Join(dir2, name))) {
				t.Fatalf("%s differs between two runs of the same shard", name)
			}
		}
	})
	refusal := func(name, weights, pins string, count int, reason string) {
		t.Run(name, func(t *testing.T) {
			result, _ := run(t, phase43Fixture(t), weights, pins, count, count)
			if result.exit == 0 || !strings.Contains(result.stderr, "reason="+reason) {
				t.Fatalf("want reason=%s: exit %d stderr %q", reason, result.exit, result.stderr)
			}
		})
	}
	refusal("armed-unknown-pin-refused", "", "TestNoSuchTest:1", 2, "unknown_pin")
	refusal("armed-pin-beyond-count-refused", "", "TestB:3", 2, "bad_pin")
	refusal("malformed-weights-refused", "test TestA\n", "", 2, "bad_weights")
	refusal("duplicate-weights-refused", "test TestA 1\ntest TestA 2\n", "", 2, "bad_weights")
	refusal("negative-weights-refused", "test TestA -1\n", "", 2, "bad_weights")
	refusal("empty-assignment-refused", "", "", 4, "empty_assignment")
	t.Run("missing-weights-refused", func(t *testing.T) {
		mod := phase43Fixture(t)
		dir := filepath.Join(t.TempDir(), "out")
		result := phase43Sh(t, mod, "env", "SHARD_PLAN_ONLY=1", "SHARD_WEIGHTS="+filepath.Join(t.TempDir(), "absent.txt"),
			"sh", "scripts/shard-go-tests.sh", "test", "1", "2", dir)
		if result.exit == 0 || !strings.Contains(result.stderr, "reason=weights_missing") {
			t.Fatalf("missing weights not refused: exit %d stderr %q", result.exit, result.stderr)
		}
	})
}
