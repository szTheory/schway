# Phase 43: CI feedback - Pattern Map

**Mapped:** 2026-12-14
**Files analyzed:** 14 new or modified
**Analogs found:** 12 / 14

RESEARCH.md holds the layout, coverage map and meta-test inventory. This file only says what to copy, plus a few facts it does not state (marked **New**).

New file names below are suggestions except the shard script, which RESEARCH.md names.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match |
|---|---|---|---|---|
| `cmd/schway/main_phase43_receipt_cases_test.go` (new) | test | batch | `cmd/schway/main_phase32_guide_test.go` | role-match |
| `scripts/shard-go-tests.sh` (new) | utility | batch | `scripts/assert-go-tests.sh`, `scripts/evidence-run-record.sh` | role-match |
| `scripts/check-go-shards.sh` (new) | utility | transform | `scripts/check-milestone-binding.sh`, `scripts/verify-phase32.sh` | role-match |
| `scripts/ci/expected-skips-linux.txt` (new) | config | file-I/O | none | none |
| `scripts/ci/expected-skips-macos.txt` (new) | config | file-I/O | none | none |
| `internal/compiler/session/session_phase43_shard_test.go` (new) | test | file-I/O | `session_receipt_gate_test.go` | exact |
| `internal/compiler/session/session_phase43_workflow_test.go` (new, or in the Phase 32 file) | test | transform | `session_phase32_ci_test.go` | exact |
| `.github/workflows/ci.yml` | config | batch | itself | partial |
| `session_phase32_ci_test.go` | test | transform | itself | exact |
| `session_phase27_host_test.go` | test | transform | itself | exact |
| `session_phase6_test.go` | test | transform | itself | exact |
| `session_phase42_receipts_test.go` | test | transform | itself | exact |
| `session_phase38_receipts_test.go` | test | transform | itself | exact |
| `examples/phase27/README.md` | docs | n/a | its own historical note, line 112 | exact |

Bare `session_*` names are in `internal/compiler/session/`.

## Pattern Assignments

### `cmd/schway/main_phase43_receipt_cases_test.go` (test, batch)

Package `main`, so `phase32NativePolicy` is directly callable.

**Clang policy** (`main_phase32_guide_test.go` lines 352-358). The skip text must start `env:clang`: skip arguments are checked against a closed environmental set (`session_test.go:2797`, `witness_registry_test.go:888-899`).

```go
_, clangErr := exec.LookPath("clang")
if clangErr != nil {
	if phase32NativePolicy(clangErr, os.Getenv) {
		t.Fatalf("clang is required on this host: %v", clangErr)
	}
	t.Skip("env:clang toolchain unavailable on this host")
}
```

**Row parser** (`session_receipt_gate_test.go` lines 802-816). **New:** copy it; a `cmd` test cannot import `session_test`. The 5-way `SplitN` keeps a multi-word stderr whole.

```go
rest, ok := strings.CutPrefix(line, "# case ")
if !ok {
	continue
}
fields := strings.SplitN(rest, " ", 5) // program, key, exit, stdout, stderr
if len(fields) != 5 {
	t.Fatalf("malformed case line %q", line)
}
code, err := strconv.Atoi(fields[2])
```

**Expectation and argument mapping** (`scripts/verify-phase32.sh` lines 212-225). `-` means empty, `@path` means a file's bytes, any other value gets a trailing newline. `checksum` and `adler_low` take a file path as the argument; all others take the key itself.

**Build list** (same script, lines 188-194). Seven programs; `checksum` and `adler_low` use `examples/checksum/file_bytes.bindings.json`, `adler32_cli`, `adler32_fixture` and `byte_index_oob` use `examples/phase29/fixture_bytes.bindings.json`, `sum_to_n` and `fizzbuzz` use none.

**Inputs.** **New:** do not re-create the `printf` inputs. `testsupport.ChecksumCaseMatrix()` already has the same seven keys, and `testsupport.MaterializeChecksumCase(t, dir, c)` makes each one, including `missing` and `directory` (`testsupport/checksum_oracle.go` lines 128-206; usage at `main_phase32_guide_test.go` lines 360-363 and 406).

**Spawning** (`main_phase37_matrix_test.go` line 53, `testsupport.go` lines 153-160):

```go
cli := testsupport.BuildCLI(t)
result := testsupport.RunCLI(t, cli, nil, "app", "run", artifact, "--", arg)
// result.Exit, result.Stdout, result.Stderr
```

`RunCLI` sets no working directory, so pass `testsupport.ProjectPath(...)` for sources, manifests and `@` files.

### `scripts/shard-go-tests.sh` (utility, batch)

**Discovery** (`scripts/assert-go-tests.sh` lines 1-2, 12, 27-41):

```sh
#!/bin/sh
set -eu
listed=$(go test "$package" -list .)
# ... build "A|B|C" from exact names ...
go test "$package" -run "^($pattern)$" -count=1
```

**Record events and keep going after a failure** (`scripts/evidence-run-record.sh` lines 70-79):

```sh
while [ "$#" -ge 2 ]; do
  pkg="$1"; pattern="$2"; shift 2
  go test "$pkg" -run "$pattern" -json -count=1 >> "$out" 2>>"${out}.stderr" || true
done
```

Difference: that script is bash and always exits 0. The shard script must save each status (`status=0; cmd || status=$?`) and exit nonzero at the end.

### `scripts/check-go-shards.sh` (utility, transform)

**Shell wrapper** (`scripts/check-milestone-binding.sh` lines 5-7):

```sh
set -eu
root=$(CDPATH= cd "$(dirname "$0")/.." && pwd -P)
exec python3 - "$root" "$@" <<'PY'
```

**Refusal with a named reason** (same file, lines 70-80 and 626-627):

```python
class Refusal(Exception):
    def __init__(self, reason):
        self.reason = reason

def refuse(reason):
    raise Refusal(reason)
# ...
except Refusal as exc:
    fail(exc.reason)   # prints "<label>: status=fail reason=<reason>" to stderr, exit 1
```

**Strict event decoding** (`scripts/verify-phase32.sh` lines 364-374):

```python
for encoded in raw.splitlines():
    if not encoded:
        raise SystemExit("blank JSON event: " + name)
    try:
        item = json.loads(encoded.decode("utf-8"), object_pairs_hook=unique_object)
    except (UnicodeDecodeError, json.JSONDecodeError):
        raise SystemExit("invalid JSON event: " + name)
    if (type(item) is not dict or type(item.get("Action")) is not str or
        type(item.get("Package")) is not str or item["Package"] != package_import):
        raise SystemExit("malformed JSON event: " + name)
```

Lines 359-360 (refuse output that is empty, oversized or lacks a final newline) and 412-414 (exactly one `run` and one `pass` per expected test) carry over. Unlike that code, allowlisted skips are accepted and unexpected extra tests are refused per shard.

### `session_phase43_shard_test.go` (test, file-I/O)

**Table of mutations, temp dir, exact verdict** (`session_receipt_gate_test.go` lines 161-165):

```go
got := runGenericReceiptPair(t, root, manifest, logs[0], logs[1], phase32GateDigest)
want := "phase32 receipt gate: status=fail reason=" + row.reason + "\n"
if got.exit != 1 || got.stdout != "" || got.stderr != want {
	t.Fatalf("malformed controls verdict: got=%#v want exit=1 stderr=%q", got, want)
}
```

**Script runner to reuse** (`session_gate_differential_test.go` lines 25-33): `phase33RunAt(t, cwd, script, args...)` returns `{exit, stdout, stderr}`. Assert the specific reason for each control, so a refusal for the wrong cause fails.

### `session_phase43_workflow_test.go` and the Phase 32 meta-test (test, transform)

**Pure problems function plus armed control** (`session_phase32_ci_test.go` lines 25-32 and 67-75):

```go
for name, job := range jobs {
	if !strings.Contains(job, "\n      SCHWAY_REQUIRE_NATIVE: \"1\"\n") {
		problems = append(problems, name+" lacks SCHWAY_REQUIRE_NATIVE: \"1\"")
	}
	if strings.Contains(job, "continue-on-error") {
		problems = append(problems, name+" uses continue-on-error")
	}
}
// armed
mutated := strings.Replace(workflow, "      SCHWAY_REQUIRE_NATIVE: \"1\"\n", "", 1)
if mutated == workflow {
	t.Fatal("control did not mutate the workflow")
}
```

Replace the fixed boundary slicing (lines 15-24) with the job-name map.

### `.github/workflows/ci.yml` (config, batch)

**Job header to extend** (lines 52-63): keep the `if:` event filter, job-level `env:` and `fail-fast: false`.

**Upload step shape** (lines 154-161), for shard artifacts:

```yaml
      - name: Upload Phase 27 host receipt
        if: ${{ always() }}
        uses: actions/upload-artifact@v4
        with:
          name: phase27-receipt-${{ matrix.os }}-${{ github.sha }}
          path: ${{ runner.temp }}/phase27/receipt-${{ matrix.os }}.log
          if-no-files-found: error
          retention-days: 14
```

**Guard list** (lines 83-105): append new `session` test names to the `assert-go-tests.sh` argument list in the same change that adds them.

**New:** the file has no `needs:` job and no artifact download today.

### Rewritten meta-tests (keep every test name)

| File and lines | What to reuse | What breaks |
|---|---|---|
| `session_phase42_receipts_test.go` 439-591 | exact-block constants, `header` closure (509-516), armed table (566-590) | `phase42ChecksHeader`, `phase42FullSuiteSteps`, producer and upload constants |
| `session_phase27_host_test.go` 173-213 | want-list loop | **New:** once the receipt steps go, the aggregate has no `shell: bash`, `if: ${{ always() }}` or upload action, so most of the list must go; lines 208-212 pin the old literal commands |
| `session_phase32_ci_test.go` 105-175 | problems function and armed subtest | whole Phase 32 step and upload check |
| `session_phase6_test.go` 218-268 | `workflowRunsTestInPackage` (319-346), unchanged | the four literal commands at line 230 |
| `session_phase38_receipts_test.go` 1110-1193 | **New:** lines 1144-1192 run a step's `run:` block under bash with a fake `sh` on `PATH`, to prove failure is not masked; reusable for the shard step | M007 step lookup |

**New (fan-in job placement):** `phase42WorkflowProblems` treats everything from `checks:` to `evidence-aggregate:` as one job header (line 517), and `session_phase32_ci_test.go` slices `evidence-aggregate:` up to `phase26-focused:`. A job inserted in either gap is silently absorbed or fails the header check. Put the fan-in job at the end of the file, or move these slicers to the job-name map first.

### `examples/phase27/README.md` (docs)

Reword lines 72-84 as history, in the style of line 112. `session_phase27_docs_test.go` lines 41-56 still requires, among others, `scripts/verify-phase27.sh`, `phase27-receipt-macos-latest-` and `14 days`.

## Shared Patterns

| Concern | Source | Apply to |
|---|---|---|
| Missing clang fails in CI, skips locally | `cmd/schway/main_phase32_guide_test.go` 191-198 | case-table test |
| Every process spawn is bounded (repository lint) | `internal/compiler/testsupport/testsupport.go` 180-230; lint at `internal/compiler/native/native_test.go` 438-560 | both new Go tests |
| Armed control first proves it changed the input | `session_phase42_receipts_test.go` 582-587 | every new control |
| Fail closed with `status=fail reason=<name>` | `scripts/check-receipts.sh` 6-11 | verifier, shard script |

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `scripts/ci/expected-skips-linux.txt` | config | file-I/O | no committed plain-text allowlist exists; use `package TestName/sub` lines from RESEARCH.md Pattern 3, filled from the unsharded hosted run |
| `scripts/ci/expected-skips-macos.txt` | config | file-I/O | same |

The `needs:` plus `always()` fan-in job and the `actions/download-artifact@v4` step also have no analog; follow RESEARCH.md Pattern 3.

## Metadata

**Analog search scope:** `.github/workflows`, `scripts`, `cmd/schway`, `internal/compiler/session`, `internal/compiler/testsupport`, `testdata/receipts`, `examples/phase27`
**Pattern extraction date:** 2026-12-14
