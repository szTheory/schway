#!/bin/sh
set -eu

fail() {
	echo "phase41 verify: $1" >&2
	exit 1
}

[ "$#" -eq 1 ] || fail "usage: $0 TASK-ID"
task=$1
case "$task" in
	41-01-01)
		package_count=1
		timeout_seconds=180
		go_timeout=165s
		;;
	41-01-02)
		package_count=3
		timeout_seconds=180
		go_timeout=165s
		;;
	41-01-03)
		package_count=1
		timeout_seconds=60
		go_timeout=55s
		;;
	41-02-01)
		package_count=2
		timeout_seconds=180
		go_timeout=165s
		;;
	41-02-02)
		package_count=3
		timeout_seconds=60
		go_timeout=55s
		;;
	41-02-03)
		package_count=3
		timeout_seconds=60
		go_timeout=55s
		;;
	41-03-01)
		package_count=1
		timeout_seconds=180
		go_timeout=165s
		;;
	41-03-02)
		package_count=4
		timeout_seconds=180
		go_timeout=165s
		;;
	41-03-03)
		package_count=1
		timeout_seconds=180
		go_timeout=165s
		;;
	41-04-01)
		package_count=2
		timeout_seconds=180
		go_timeout=165s
		;;
	41-04-02)
		package_count=1
		timeout_seconds=60
		go_timeout=55s
		;;
	41-04-03)
		package_count=1
		timeout_seconds=180
		go_timeout=165s
		;;
	*) fail "unknown or not-yet-enabled task id: $task" ;;
esac

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd -P)
cd "$root"
expected=testdata/phase41/required-subjects.json
[ -f "$expected" ] || fail "required-subject inventory is missing"
command -v go >/dev/null 2>&1 || fail "go is required"
command -v node >/dev/null 2>&1 || fail "node is required for exact JSON inventory validation"
command -v git >/dev/null 2>&1 || fail "git is required for source hashes"
gsd_tools=${GSD_TOOLS:-${HOME}/.codex/gsd-core/bin/gsd-tools.cjs}
[ -f "$gsd_tools" ] || fail "GSD run-with-timeout is unavailable at $gsd_tools"

run_dir=$(mktemp -d "/tmp/schway-phase41-${task}.XXXXXX")
package_index=1
while [ "$package_index" -le "$package_count" ]; do
	case "$task:$package_index" in
		41-01-01:1)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41WCPublicTracer TestPhase40SharedScanPublicTracer'
			;;
		41-01-02:1)
			package=./internal/compiler/interp
			import_path=github.com/szTheory/schway/internal/compiler/interp
			roots='TestPhase41UnitFileApplicationTracer TestPhase41UnitFileApplicationOutputCap TestPhase27OutputExactLimit TestPhase27OutputCrossingWrite TestPhase27OutputProductionLimit'
			;;
		41-01-02:2)
			package=./internal/compiler/cgen
			import_path=github.com/szTheory/schway/internal/compiler/cgen
			roots='TestPhase41UnitFileOutputLowering TestPhase27OutputExactLimit TestPhase27OutputCrossingWrite TestPhase27OutputProductionLimit TestPhase27OutputFailureStopsExecution TestPhase31FileErrorStderrTable'
			;;
		41-01-02:3)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41UnitFilePublicOutcomes TestPhase39LongestLinePublicFileMatrix TestPhase39FileRunOutcomes'
			;;
		41-01-03:1)
			package=./internal/compiler/session
			import_path=github.com/szTheory/schway/internal/compiler/session
			roots='TestPhase41FixtureLedgerAdmissions TestPhase41FixtureLedgerControls TestPhase40SharedScanSourceIdentity'
			;;
		41-02-01:1)
			package=./internal/compiler/session
			import_path=github.com/szTheory/schway/internal/compiler/session
			roots='TestPhase41UnitGenericRouteTracer TestPhase41PreReleaseDefectLimit'
			;;
		41-02-01:2)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41WCPublicTracer'
			;;
		41-02-02:1)
			package=./internal/compiler/check
			import_path=github.com/szTheory/schway/internal/compiler/check
			roots='TestPhase41UnitFileOwnerRoute TestPhase40ProductFileOwnerRoute'
			;;
		41-02-02:2)
			package=./internal/compiler/corevalidate
			import_path=github.com/szTheory/schway/internal/compiler/corevalidate
			roots='TestPhase41UnitFileOwnerLifecycle TestPhase40ProductCoreOwnerLifecycle'
			;;
		41-02-02:3)
			package=./internal/compiler/originvalidate
			import_path=github.com/szTheory/schway/internal/compiler/originvalidate
			roots='TestPhase41UnitFileOwnerOriginControls TestPhase40ProductOriginAndOwnerControls'
			;;
		41-02-03:1)
			package=./internal/compiler/pathoracle
			import_path=github.com/szTheory/schway/internal/compiler/pathoracle
			roots='TestPhase41UnitFileOwnerPaths TestPhase40ProductFileOwnerPaths'
			;;
		41-02-03:2)
			package=./internal/compiler/interp
			import_path=github.com/szTheory/schway/internal/compiler/interp
			roots='TestPhase41UnitFileInterpreterControls TestPhase40ProductInterpreterOwnerControls'
			;;
		41-02-03:3)
			package=./internal/compiler/cgen
			import_path=github.com/szTheory/schway/internal/compiler/cgen
			roots='TestPhase41UnitFileEmitterControls TestPhase40ProductEmitterOwnerControls'
			;;
		41-03-01:1)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41WCIndependentByteAnswers TestPhase41WCReachedMutationControls'
			;;
		41-03-02:1)
			package=./internal/compiler/interp
			import_path=github.com/szTheory/schway/internal/compiler/interp
			roots='TestPhase41UnitFileSinkTransportControls'
			timeout_seconds=60
			go_timeout=55s
			;;
		41-03-02:2)
			package=./internal/compiler/cgen
			import_path=github.com/szTheory/schway/internal/compiler/cgen
			roots='TestPhase41GeneratedCWriteAndFlushFailures'
			timeout_seconds=180
			go_timeout=165s
			;;
		41-03-02:3)
			package=./internal/compiler/native
			import_path=github.com/szTheory/schway/internal/compiler/native
			roots='TestPhase41UnitFilePhysicalCleanup TestPhase41UnitFileBrokenPipeOutcomes TestPhase40SharedScanPhysicalCleanup'
			timeout_seconds=180
			go_timeout=165s
			;;
		41-03-02:4)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41UnitFilePublicOutcomes'
			timeout_seconds=60
			go_timeout=55s
			;;
		41-03-03:1)
			package=./internal/compiler/session
			import_path=github.com/szTheory/schway/internal/compiler/session
			roots='TestPhase41WCSharedScanIdentity TestPhase41ControlInventoryIntegrity TestPhase40SharedScanSourceIdentity'
			;;
		41-04-01:1)
			package=./internal/compiler/surfacemanifest
			import_path=github.com/szTheory/schway/internal/compiler/surfacemanifest
			roots='TestPhase41UnitOwnerRouteSurface'
			;;
		41-04-01:2)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41InstalledUnitSurface'
			;;
		41-04-02:1)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41UnitFileDiagnosticGuidance TestPhase41UnitDiagnosticExamples TestPhase40ProductDiagnosticGuidance'
			;;
		41-04-03:1)
			package=./cmd/schway
			import_path=github.com/szTheory/schway/cmd/schway
			roots='TestPhase41WCCleanCheckoutGuide TestPhase37GuideCleanCheckout'
			;;
		*) fail "fixed task/package mapping is incomplete for $task package $package_index" ;;
	esac

	log="$run_dir/$(printf '%s' "$package" | tr '/.' '__').jsonl"
	if [ "$package_count" -eq 1 ]; then
		receipt="$run_dir/receipt.json"
	else
		receipt="$run_dir/receipt-$package_index.json"
	fi
	regex="^($(printf '%s' "$roots" | tr ' ' '|'))$"
	go_command="GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout $go_timeout -run '$regex' $package"

	set +e
	GOCACHE=/tmp/ai-lang-verification-gocache node "$gsd_tools" run-with-timeout "$timeout_seconds" -- \
		go test -json -count=1 -timeout "$go_timeout" -run "$regex" "$package" >"$log" 2>&1
	go_status=$?
	set -e

	set +e
	PHASE41_EXPECTED_ROOTS="$roots" node - "$expected" "$log" "$receipt" "$task" "$package_index" "$package_count" "$package" "$import_path" "$go_status" "$go_command" "$run_dir" <<'NODE'
const fs = require("node:fs");
const crypto = require("node:crypto");
const { spawnSync } = require("node:child_process");
const validateReceipt = require("./scripts/phase41-receipt-validator.js");

const [inventoryPath, logPath, receiptPath, taskId, indexText, countText, packagePath, importPath, statusText, command, runDir] = process.argv.slice(2);
const errors = [];
const packageIndex = Number(indexText) - 1;
const packageCount = Number(countText);
const goStatus = Number(statusText);
let inventory;
try {
  inventory = JSON.parse(fs.readFileSync(inventoryPath, "utf8"));
} catch (error) {
  process.stderr.write(`phase41 verify: invalid inventory JSON: ${error.message}\n`);
  process.exit(1);
}
const task = inventory.tasks && inventory.tasks[taskId];
if (!task) errors.push(`task ${taskId} is absent from the independent inventory`);
const packages = task && Array.isArray(task.packages) ? task.packages : [];
if (packages.length !== packageCount) errors.push(`task package count=${packages.length}, fixed runner count=${packageCount}`);
const selected = packages[packageIndex] || {};
if (selected.package !== packagePath) errors.push(`inventory package=${selected.package}, fixed runner package=${packagePath}`);
if (selected.import_path !== importPath) errors.push(`inventory import path=${selected.import_path}, fixed runner import path=${importPath}`);

const roots = Array.isArray(selected.roots) ? selected.roots : [];
const expectedRoots = (process.env.PHASE41_EXPECTED_ROOTS || "").split(/\s+/).filter(Boolean);
const inventoryRoots = roots.map((root) => root.name);
if (JSON.stringify(inventoryRoots) !== JSON.stringify(expectedRoots)) {
  errors.push(`inventory roots=${JSON.stringify(inventoryRoots)}, fixed runner roots=${JSON.stringify(expectedRoots)}`);
}
const expectedNames = [];
for (const root of roots) {
  if (!root || typeof root.name !== "string" || !root.name || !Array.isArray(root.completed)) {
    errors.push("root entry is malformed");
    continue;
  }
  if (!root.completed.includes(root.name)) errors.push(`root inventory omits completed root ${root.name}`);
  for (const name of root.completed) {
    if (typeof name !== "string" || !(name === root.name || name.startsWith(`${root.name}/`))) {
      errors.push(`invalid descendant ${JSON.stringify(name)} for root ${root.name}`);
    }
    expectedNames.push(name);
  }
}
if (new Set(expectedNames).size !== expectedNames.length) errors.push("inventory contains duplicate completed test names");
const sourceFiles = task && Array.isArray(task.source_files) ? task.source_files : [];
if (sourceFiles.length === 0 || new Set(sourceFiles).size !== sourceFiles.length) errors.push("source_files must be a non-empty unique fixed list");

let events = [];
try {
  const lines = fs.readFileSync(logPath, "utf8").split(/\r?\n/).filter((line) => line.length > 0);
  if (lines.length === 0) errors.push("go test emitted no JSON events");
  events = lines.map((line, index) => {
    try { return JSON.parse(line); }
    catch (error) { errors.push(`malformed JSON event line ${index + 1}: ${error.message}`); return null; }
  }).filter(Boolean);
} catch (error) {
  errors.push(`cannot read raw event log: ${error.message}`);
}

const terminal = events.filter((event) => ["pass", "fail", "skip"].includes(event.Action) && event.Test);
const actualNames = terminal.map((event) => event.Test);
const counts = new Map();
for (const name of actualNames) counts.set(name, (counts.get(name) || 0) + 1);
for (const [name, count] of counts) if (count !== 1) errors.push(`completed test ${name} appeared ${count} times`);
const sorted = (items) => [...items].sort();
if (JSON.stringify(sorted(actualNames)) !== JSON.stringify(sorted(expectedNames))) {
  errors.push(`completed test inventory differs: expected=${JSON.stringify(sorted(expectedNames))} actual=${JSON.stringify(sorted(actualNames))}`);
}
for (const event of events) {
  if (event.Package && event.Package !== importPath) errors.push(`unexpected package event ${event.Package}`);
  if (event.Action === "skip") errors.push(`required selector skipped: ${event.Test || event.Package || "<unknown>"}`);
  if (event.Action === "fail") errors.push(`test/package failed: ${event.Test || event.Package || "<unknown>"}`);
}
if (goStatus !== 0) errors.push(`go test exit status=${goStatus}`);

const sourceHashes = {};
for (const file of sourceFiles) {
  const result = spawnSync("git", ["hash-object", file], { encoding: "utf8" });
  if (result.status !== 0) {
    errors.push(`source hash failed for ${file}: ${(result.stderr || "").trim()}`);
    continue;
  }
  sourceHashes[file] = result.stdout.trim();
}
let rawLogSHA256 = "";
try {
  rawLogSHA256 = crypto.createHash("sha256").update(fs.readFileSync(logPath)).digest("hex");
} catch (error) {
  errors.push(`raw log digest failed: ${error.message}`);
}
const receipt = {
  schema: "schway.phase41.task-run/1",
  task: taskId,
  command,
  package: packagePath,
  import_path: importPath,
  expected_roots: expectedRoots,
  expected_completed_tests: sorted(expectedNames),
  actual_completed_tests: sorted(actualNames),
  actual_terminal_events: terminal.map((event) => ({ test: event.Test || "", action: event.Action })),
  go_exit_code: goStatus,
  source_files: sourceFiles,
  source_hashes: sourceHashes,
  raw_log: logPath,
  raw_log_sha256: rawLogSHA256,
  run_directory: runDir,
  status: errors.length === 0 ? "pass" : "fail",
  errors: [...errors],
};
for (const error of validateReceipt(receipt, sourceHashes)) {
  if (!errors.includes(error)) errors.push(error);
}
receipt.status = errors.length === 0 ? "pass" : "fail";
receipt.errors = errors;
fs.writeFileSync(receiptPath, `${JSON.stringify(receipt, null, 2)}\n`);
if (errors.length) {
  for (const error of errors) process.stderr.write(`phase41 verify: ${error}\n`);
  process.stderr.write(`phase41 verify: raw log and receipt retained in ${runDir}\n`);
  process.exit(1);
}
process.stdout.write(`phase41 verify: ${taskId} package ${packageIndex + 1}/${packageCount} passed ${actualNames.length} exact test subjects; receipt=${receiptPath}\n`);
NODE
	validator_status=$?
	set -e

	[ "$validator_status" -eq 0 ] || exit "$validator_status"
	package_index=$((package_index + 1))
done
