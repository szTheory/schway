"use strict";

function validateReceipt(receipt, currentSourceHashes) {
  const errors = [];
  const add = (message) => errors.push(message);
  const isRecord = (value) => value !== null && typeof value === "object" && !Array.isArray(value);
  const isUniqueStrings = (values) => Array.isArray(values) && values.length > 0 &&
    values.every((value) => typeof value === "string" && value.length > 0) &&
    new Set(values).size === values.length;
  const sorted = (values) => [...values].sort();
  const sha1 = (value) => typeof value === "string" && /^[0-9a-f]{40}$/.test(value);
  const sha256 = (value) => typeof value === "string" && /^[0-9a-f]{64}$/.test(value);

  if (!isRecord(receipt)) return ["receipt must be an object"];
  if (receipt.schema !== "schway.phase41.task-run/1") add("receipt schema is missing or unsupported");
  for (const field of ["task", "command", "package", "import_path", "raw_log", "run_directory"]) {
    if (typeof receipt[field] !== "string" || receipt[field].length === 0) add(`${field} must be a non-empty string`);
  }
  if (!Number.isInteger(receipt.go_exit_code) || receipt.go_exit_code !== 0) add("Go exit status must be zero");
  if (receipt.status !== "pass") add("receipt status is not pass");
  if (!Array.isArray(receipt.errors) || receipt.errors.length !== 0) add("receipt contains prior validation errors");
  if (!sha256(receipt.raw_log_sha256)) add("raw log SHA-256 is missing or malformed");

  const roots = receipt.expected_roots;
  if (!isUniqueStrings(roots)) add("expected roots must be a non-empty unique list");
  const expected = receipt.expected_completed_tests;
  if (!isUniqueStrings(expected)) add("expected completed names must be a non-empty unique list");
  if (Array.isArray(roots) && Array.isArray(expected)) {
    for (const root of roots) {
      if (!expected.includes(root)) add(`expected completion inventory omits root ${root}`);
    }
    for (const name of expected) {
      if (!roots.some((root) => name === root || name.startsWith(`${root}/`))) {
        add(`unexpected expected completion name ${JSON.stringify(name)}`);
      }
    }
  }

  const events = receipt.actual_terminal_events;
  const eventNames = [];
  if (!Array.isArray(events) || events.length === 0) {
    add("terminal completion events must be a non-empty list");
  } else {
    for (const [index, event] of events.entries()) {
      if (!isRecord(event) || typeof event.test !== "string" || event.test.length === 0) {
        add(`malformed completion event ${index + 1}: missing test name`);
        continue;
      }
      if (!["pass", "fail", "skip"].includes(event.action)) {
        add(`malformed completion event ${index + 1}: invalid action ${JSON.stringify(event.action)}`);
        continue;
      }
      eventNames.push(event.test);
      if (event.action !== "pass") add(`required completion ${event.test} ended as ${event.action}`);
    }
  }
  if (new Set(eventNames).size !== eventNames.length) add("actual completion events contain duplicate names");

  const actual = receipt.actual_completed_tests;
  if (!isUniqueStrings(actual)) add("actual completed names must be a non-empty unique list");
  if (Array.isArray(actual) && Array.isArray(events)) {
    if (JSON.stringify(sorted(actual)) !== JSON.stringify(sorted(eventNames))) {
      add("actual completed names differ from terminal completion events");
    }
  }
  if (Array.isArray(expected) && Array.isArray(actual) &&
      JSON.stringify(sorted(expected)) !== JSON.stringify(sorted(actual))) {
    add("actual completed names differ from the fixed expected inventory");
  }

  const sourceFiles = receipt.source_files;
  if (!isUniqueStrings(sourceFiles)) add("source files must be a non-empty unique list");
  const recordedHashes = receipt.source_hashes;
  const currentHashes = currentSourceHashes;
  if (!isRecord(recordedHashes) || !isRecord(currentHashes)) {
    add("recorded and current source hashes must be objects");
  } else {
    const sourceKeys = Array.isArray(sourceFiles) ? sorted(sourceFiles) : [];
    const recordedKeys = sorted(Object.keys(recordedHashes));
    const currentKeys = sorted(Object.keys(currentHashes));
    if (JSON.stringify(sourceKeys) !== JSON.stringify(recordedKeys)) add("recorded source hashes do not exactly cover source files");
    if (JSON.stringify(sourceKeys) !== JSON.stringify(currentKeys)) add("current source hashes do not exactly cover source files");
    for (const file of sourceKeys) {
      if (!sha1(recordedHashes[file])) add(`malformed recorded source hash for ${file}`);
      if (!sha1(currentHashes[file])) add(`malformed current source hash for ${file}`);
      else if (recordedHashes[file] !== currentHashes[file]) add(`stale source hash for ${file}`);
    }
  }

  return errors;
}

if (require.main === module) {
  let input = "";
  process.stdin.setEncoding("utf8");
  process.stdin.on("data", (chunk) => { input += chunk; });
  process.stdin.on("end", () => {
    try {
      const request = JSON.parse(input);
      const errors = validateReceipt(request.receipt, request.current_source_hashes);
      process.stdout.write(`${JSON.stringify({ valid: errors.length === 0, errors })}\n`);
    } catch (error) {
      process.stderr.write(`phase41 receipt validator: ${error.message}\n`);
      process.exitCode = 1;
    }
  });
}

module.exports = validateReceipt;
