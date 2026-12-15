package session_test

import (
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
	phase43ShardRun    = `run: sh scripts/shard-go-tests.sh "$SHARD_MODE" "$SHARD_INDEX" 2 "$RUNNER_TEMP/suite"`
	phase43ResultStep  = "      - name: every suite leg passed\n        if: always()\n"
	phase43ResultCmd   = `test "$CHECKS_RESULT" = success`
	phase43ReferenceIf = "\n    if: github.event_name == 'workflow_dispatch' && inputs.shard_reference\n"
)

// phase43ShardProblems reports every way the sharded layout, its fan-in job
// and (while present) the temporary reference job differ from the contract.
func phase43ShardProblems(workflow string) []string {
	_, blocks := phase43Jobs(workflow)
	var problems []string
	need := func(job, what, want string) {
		if !strings.Contains(blocks[job], want) {
			problems = append(problems, job+" lacks "+what)
		}
	}
	for _, c := range []struct{ what, want string }{
		{"the shard axis", "        shard: [1, 2]\n"},
		{"the mode axis", "        mode: [test, race]\n"},
		{"the shard script call with COUNT 2", phase43ShardRun},
		{"the shard step name", "      - name: suite shard\n"},
		{"an upload step that always runs", "      - name: Upload suite shard results\n        if: always()\n        uses: actions/upload-artifact@v4\n"},
		{"the shard artifact name", "name: suite-${{ matrix.os }}-${{ matrix.mode }}-${{ matrix.shard }}\n"},
		{"overwrite for re-runs", "overwrite: true\n"},
		{"an artifact error when empty", "if-no-files-found: error\n"},
	} {
		need("checks", c.what, c.want)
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
			{"COUNT 2 and the expected sha", `sh scripts/check-go-shards.sh all "$RUNNER_TEMP/shards" 2 "$EXPECTED_SHA"`},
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
	if ref, ok := blocks["reference"]; ok {
		if !strings.Contains(ref, phase43ReferenceIf) {
			problems = append(problems, "reference is not dispatch-only on shard_reference")
		}
		if strings.Contains(ref, "shard-go-tests.sh") {
			problems = append(problems, "reference uses the shard script")
		}
		if !strings.Contains(ref, `>"$RUNNER_TEMP/reference/events.jsonl"`) || !strings.Contains(ref, "path: ${{ runner.temp }}/reference\n") {
			problems = append(problems, "reference upload path and events redirect are not one directory")
		}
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
	armed("count-changed", phase43ShardRun, strings.Replace(phase43ShardRun, ` 2 "$RUNNER_TEMP`, ` 3 "$RUNNER_TEMP`, 1), "shard script call with COUNT 2")
	armed("upload-removed", "      - name: Upload suite shard results\n        if: always()\n", "      - name: Upload suite shard results\n", "upload step that always runs")
	armed("completeness-count", `all "$RUNNER_TEMP/shards" 2 `, `all "$RUNNER_TEMP/shards" 1 `, "COUNT 2")
	armed("completeness-always-removed", "    if: ${{ always() && (github.event_name", "    if: ${{ (github.event_name", "shard-completeness lacks always()")
	armed("completeness-needs-removed", "    needs: [checks]\n", "", "does not need checks")
	armed("completeness-pattern", "pattern: suite-*\n", "pattern: shard-*\n", "suite-* download pattern")
	armed("result-step-always-removed", phase43ResultStep, "      - name: every suite leg passed\n", "always-run result step")
	armed("result-step-removed", "        run: "+phase43ResultCmd+"\n", "        run: "+`true`+"\n", "result command")
	armed("reference-not-dispatch-only", phase43ReferenceIf, "\n    if: true\n", "reference is not dispatch-only")
	armed("reference-upload-dir", "path: ${{ runner.temp }}/reference\n", "path: ${{ runner.temp }}/reference/events.jsonl\n", "not one directory")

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

// TestPhase43ShardPins runs a copy of the shard script with pins set: a pinned
// name lands on its shard, the rest keep sorted positions among the unpinned
// names, and a pin for a name that does not exist is refused.
func TestPhase43ShardPins(t *testing.T) {
	script := string(mustRead(t, testsupport.ProjectPath("scripts", "shard-go-tests.sh")))
	const defaultPin = "pins=${SHARD_PINS-TestPhase36EngineCallMutationControls:1}\n"
	if !strings.Contains(script, defaultPin) {
		t.Fatal("the shard script no longer pins TestPhase36EngineCallMutationControls to shard 1 by default")
	}
	run := func(t *testing.T, mod, pin string, index int) (phase43Result, string) {
		t.Helper()
		phase43Write(t, mod, "scripts/shard-go-tests.sh", strings.Replace(script, defaultPin, "pins=${SHARD_PINS-"+pin+"}\n", 1))
		dir := filepath.Join(t.TempDir(), fmt.Sprintf("out%d", index))
		result := phase43Sh(t, mod, "env", "-u", "SHARD_PINS", "sh", "scripts/shard-go-tests.sh", "test", fmt.Sprint(index), "2", dir)
		return result, dir
	}
	t.Run("pinned-name-lands-on-its-shard", func(t *testing.T) {
		mod := phase43Fixture(t)
		var got [2][]string
		for index := 1; index <= 2; index++ {
			result, dir := run(t, mod, "TestB:2", index)
			if result.exit != 0 {
				t.Fatalf("shard %d exit %d\n%s\n%s", index, result.exit, result.stdout, result.stderr)
			}
			got[index-1] = phase43Lines(t, filepath.Join(dir, "assigned.txt"))
		}
		if strings.Join(got[0], ",") != "TestA" || strings.Join(got[1], ",") != "TestB,TestC" {
			t.Fatalf("assignment = %v, want [TestA] and [TestB TestC]", got)
		}
	})
	t.Run("armed-unknown-pin-refused", func(t *testing.T) {
		mod := phase43Fixture(t)
		result, _ := run(t, mod, "TestNoSuchTest:1", 1)
		if result.exit == 0 || !strings.Contains(result.stderr, "reason=unknown_pin") {
			t.Fatalf("unknown pin not refused: exit %d stderr %q", result.exit, result.stderr)
		}
	})
	t.Run("armed-pin-beyond-count-refused", func(t *testing.T) {
		mod := phase43Fixture(t)
		result, _ := run(t, mod, "TestB:3", 1)
		if result.exit == 0 || !strings.Contains(result.stderr, "reason=bad_pin") {
			t.Fatalf("bad pin not refused: exit %d stderr %q", result.exit, result.stderr)
		}
	})
}
