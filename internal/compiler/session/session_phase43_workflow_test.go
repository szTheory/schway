package session_test

import (
	"regexp"
	"strings"
	"testing"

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
