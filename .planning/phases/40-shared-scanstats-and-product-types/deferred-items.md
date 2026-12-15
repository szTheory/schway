# Deferred Items

- The optional `gsd_run windows append` for the sanitizer ignorelist deviation was rejected because the existing rendered `.planning/WINDOWS.md` table disagrees with fenced JSON for row 13. The command made no file changes. Reconcile the pre-existing ledger before the next Windows-ledger mutation; no unrelated ledger edit was made in this plan.
  status: acknowledged

## Unsynchronized test witnesses outside the file-run path (found 2026-12-14)

`check`, `originvalidate`, `pathoracle` and `cgen` write plain package-level
test witnesses from non-test code. Two compilations in one process would likely
race on them. This was found by reading, not by running. No non-test code in the
repository starts goroutines, and no Phase 40 requirement claims concurrent
compilation. The witness on the concurrent file-run path is fixed in 085b4a8b.
Fix these before any claim or caller that compiles concurrently.

The pre-freeze review also found that `reduce` keeps `entryFunctionID`, which is
real state and not a test witness, in a package variable set by each `Reduce`
call. Concurrent `Reduce` calls could return wrong results. Pass it as a
parameter before any caller reduces concurrently.
