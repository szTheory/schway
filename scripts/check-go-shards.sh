#!/bin/sh
# Completeness, skip, comparison and required-name checks over the artifacts
# written by scripts/shard-go-tests.sh. Artifacts are data: this script decodes
# them strictly, never evaluates them, and fails closed.
#
#   pair ARTDIR OS MODE COUNT SKIPFILE [SHA]   check one (os, mode) shard set
#   all ARTDIR COUNTSPEC [SHA]                 check the four (os, mode) pairs; COUNTSPEC is N or test=N,race=M
#   weights MIN HOST MODE COUNT ARTDIR...      print a weights file measured from artifacts
#   balance WEIGHTS MAXRATIO SHARDDIR...       score assignment-only outputs against a weights file
#   compare REFDIR ARTDIR OS MODE COUNT        unsharded events vs sharded events
#   skips EVENTS...                            print every skipped test name
#   require ARTDIR OS MODE COUNT LISTFILE      every listed name has a final pass
#   summarize FILE...                          short human summary of event files
set -eu
here=$(CDPATH= cd "$(dirname "$0")" && pwd -P)
exec python3 - "$here" "$@" <<'PY'
import json
import os
import re
import sys

HERE = sys.argv[1]
ARGS = sys.argv[2:]
SESSION_REL = "internal/compiler/session"
RUNNERS = {"linux": "ubuntu-latest", "macos": "macos-latest"}
MODES = ("test", "race")
FINAL = ("pass", "fail", "skip")
SHARD_FILES = ("meta.json", "list.txt", "assigned.txt", "all-packages.txt",
               "packages.txt", "session.jsonl", "packages.jsonl")


class Problems:
    def __init__(self, label):
        self.label = label
        self.items = []

    def add(self, reason, detail=""):
        self.items.append((reason, detail))

    def emit(self):
        for reason, detail in self.items:
            line = "%s: status=fail reason=%s" % (self.label, reason)
            if detail:
                line += " detail=" + detail.replace("\n", " ")
            print(line, file=sys.stderr)

    def __bool__(self):
        return bool(self.items)


def usage():
    print("shard check: status=fail reason=bad_usage", file=sys.stderr)
    sys.exit(2)


def read_text(path):
    with open(path, "rb") as handle:
        return handle.read().decode("utf-8")


def read_lines(path):
    return [line for line in read_text(path).split("\n") if line != ""]


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate key")
        result[key] = value
    return result


def decode_events(path, problems, name):
    """Return the list of event dicts; malformed lines are reported and dropped."""
    events = []
    raw = open(path, "rb").read()
    if raw and not raw.endswith(b"\n"):
        problems.add("bad_event", "%s: no final newline" % name)
    for number, encoded in enumerate(raw.split(b"\n"), 1):
        if encoded == b"" :
            continue
        try:
            item = json.loads(encoded.decode("utf-8"), object_pairs_hook=unique_object)
        except (UnicodeDecodeError, ValueError):
            problems.add("bad_event", "%s:%d not JSON" % (name, number))
            continue
        if type(item) is not dict or type(item.get("Action")) is not str:
            problems.add("bad_event", "%s:%d not an event object" % (name, number))
            continue
        action = item["Action"]
        if type(item.get("Package")) is not str:
            if action in ("build-output", "build-fail") and type(item.get("ImportPath")) is str:
                events.append(item)
                continue
            problems.add("bad_event", "%s:%d missing Package" % (name, number))
            continue
        if "Test" in item and type(item["Test"]) is not str:
            problems.add("bad_event", "%s:%d bad Test" % (name, number))
            continue
        events.append(item)
    return events


def finals(events):
    """Last pass/fail/skip action per (package, test or ''); a fail is never
    overwritten, so a name defined in both the package and its external test
    package cannot hide a failure behind the other copy's pass."""
    result = {}
    for item in events:
        if item["Action"] in FINAL and "Package" in item:
            key = (item["Package"], item.get("Test", ""))
            if result.get(key) != "fail":
                result[key] = item["Action"]
    return result


def shard_dir(artdir, host, mode, index):
    return os.path.join(artdir, "suite-%s-%s-%d" % (RUNNERS[host], mode, index))


def normalize_package(module, package):
    if package.startswith("./"):
        return module + "/" + package[2:]
    if package == ".":
        return module
    return package


def parse_skip_file(path, module, problems):
    entries = {}
    try:
        lines = read_text(path).split("\n")
    except (OSError, UnicodeDecodeError):
        problems.add("skip_file_missing", path)
        return None
    for number, line in enumerate(lines, 1):
        text = line.strip()
        if text == "" or text.startswith("#"):
            continue
        words = text.split()
        if len(words) not in (2, 3) or (len(words) == 3 and words[2] not in MODES):
            problems.add("skip_file_bad", "%s:%d" % (path, number))
            continue
        key = (normalize_package(module, words[0]), words[1])
        entries.setdefault(key, set()).add(words[2] if len(words) == 3 else "")
    return entries


def load_meta(path, problems, where):
    try:
        meta = json.loads(read_text(path), object_pairs_hook=unique_object)
    except (OSError, ValueError):
        problems.add("meta_mismatch", "%s: meta.json unreadable" % where)
        return None
    if type(meta) is not dict:
        problems.add("meta_mismatch", "%s: meta.json not an object" % where)
        return None
    return meta


def check_pair(artdir, host, mode, count, skipfile, sha, label="shard check"):
    problems = Problems(label)
    stats = {"tests": 0, "packages": 0, "skips": 0}
    if host not in RUNNERS or mode not in MODES or count < 1:
        problems.add("bad_usage", "os=%s mode=%s count=%d" % (host, mode, count))
        return problems, stats

    prefix = "suite-%s-%s-" % (RUNNERS[host], mode)
    present = sorted(name for name in os.listdir(artdir) if name.startswith(prefix)) if os.path.isdir(artdir) else []
    expected_names = {"%s%d" % (prefix, i) for i in range(1, count + 1)}
    for name in present:
        if name not in expected_names:
            problems.add("unexpected_shard", name)

    shards = {}
    for index in range(1, count + 1):
        directory = shard_dir(artdir, host, mode, index)
        if not os.path.isdir(directory):
            problems.add("missing_shard", os.path.basename(directory))
            continue
        absent = [n for n in SHARD_FILES if not os.path.isfile(os.path.join(directory, n))]
        if absent:
            problems.add("missing_file", "%s: %s" % (os.path.basename(directory), ",".join(absent)))
            continue
        shards[index] = directory
    if not shards:
        return problems, stats

    # meta
    metas = {}
    for index, directory in shards.items():
        where = os.path.basename(directory)
        meta = load_meta(os.path.join(directory, "meta.json"), problems, where)
        if meta is None:
            continue
        expected = {"os": host, "mode": mode, "index": index, "count": count}
        for key, want in expected.items():
            if meta.get(key) != want or type(meta.get(key)) is not type(want):
                problems.add("meta_mismatch", "%s: %s=%r want %r" % (where, key, meta.get(key), want))
        for key in ("module", "sha"):
            if type(meta.get(key)) is not str:
                problems.add("meta_mismatch", "%s: %s missing" % (where, key))
        for key in ("session_exit", "packages_exit"):
            if type(meta.get(key)) is not int:
                problems.add("meta_mismatch", "%s: %s missing" % (where, key))
        metas[index] = meta
    for key in ("module", "sha"):
        values = {meta.get(key) for meta in metas.values() if type(meta.get(key)) is str}
        if len(values) > 1:
            problems.add("meta_mismatch", "%s differs between shards" % key)
    if sha is not None:
        for index, meta in metas.items():
            if meta.get("sha") != sha:
                problems.add("meta_mismatch", "shard %d sha %r want %r" % (index, meta.get("sha"), sha))
    module = next((m.get("module") for m in metas.values() if type(m.get("module")) is str), "")
    session_pkg = module + "/" + SESSION_REL

    # skip file
    allow = None
    if skipfile is not None:
        allow = parse_skip_file(skipfile, module, problems)

    # lists
    lists = {i: read_lines(os.path.join(d, "list.txt")) for i, d in shards.items()}
    base = lists[min(lists)]
    for index, listing in lists.items():
        if listing != base:
            problems.add("list_mismatch", "shard %d list differs from shard %d" % (index, min(lists)))
    allpk = {i: read_lines(os.path.join(d, "all-packages.txt")) for i, d in shards.items()}
    pbase = allpk[min(allpk)]
    for index, listing in allpk.items():
        if listing != pbase:
            problems.add("package_list_mismatch", "shard %d package list differs from shard %d" % (index, min(allpk)))

    # assignment: disjoint, union equals the list
    assigned = {i: read_lines(os.path.join(d, "assigned.txt")) for i, d in shards.items()}
    owner = {}
    for index in sorted(assigned):
        for name in assigned[index]:
            if name in owner and owner[name] != index:
                problems.add("duplicate_test", "%s in shards %d and %d" % (name, owner[name], index))
            elif name in owner:
                problems.add("duplicate_test", "%s twice in shard %d" % (name, index))
            owner.setdefault(name, index)
    full = set(base)
    if len(shards) == count:
        for name in sorted(full - set(owner)):
            problems.add("dropped_test", name)
    for name in sorted(set(owner) - full):
        problems.add("unexpected_test", "%s assigned but not listed" % name)
    stats["tests"] = len(full)

    # events
    pkg_finals = {}
    silent_packages = set()
    skipped = set()
    for index, directory in sorted(shards.items()):
        where = os.path.basename(directory)
        meta = metas.get(index, {})
        if meta.get("session_exit", 0) != 0 or meta.get("packages_exit", 0) != 0:
            problems.add("shard_failed", "%s: session_exit=%s packages_exit=%s" % (
                where, meta.get("session_exit"), meta.get("packages_exit")))

        spath = os.path.join(directory, "session.jsonl")
        if os.path.getsize(spath) == 0:
            problems.add("empty_events", where + "/session.jsonl")
        else:
            events = decode_events(spath, problems, where + "/session.jsonl")
            for item in events:
                if item["Action"] in ("build-output", "build-fail"):
                    if item["Action"] == "build-fail":
                        problems.add("failed_test", "%s: build failure %s" % (where, item.get("ImportPath")))
                    continue
                if item["Package"] != session_pkg:
                    problems.add("bad_event", "%s: session.jsonl event for package %s" % (where, item["Package"]))
            session_events = [e for e in events if e.get("Package") == session_pkg]
            fin = finals(session_events)
            ran = {e["Test"] for e in session_events if e["Action"] == "run" and "/" not in e.get("Test", "") and e.get("Test")}
            mine = set(assigned[index])
            for name in sorted(mine):
                if name not in ran or (session_pkg, name) not in fin:
                    problems.add("not_run", "%s: %s" % (where, name))
            for name in sorted(ran - mine):
                problems.add("unexpected_test", "%s: %s ran but is not assigned" % (where, name))
            if fin.get((session_pkg, "")) != "pass":
                problems.add("session_incomplete", "%s: no package-level pass for %s" % (where, session_pkg))
            for (pkg, test), action in sorted(fin.items()):
                if action == "fail":
                    problems.add("failed_test", "%s: %s %s" % (where, pkg, test or "(package)"))
                if action == "skip" and test:
                    skipped.add((pkg, test))
            check_unlisted(problems, allow, mode, [(session_pkg, t) for (p, t), a in fin.items() if a == "skip" and t], where)

        ppath = os.path.join(directory, "packages.jsonl")
        shard_packages = read_lines(os.path.join(directory, "packages.txt"))
        if os.path.getsize(ppath) == 0:
            if shard_packages:
                problems.add("empty_events", where + "/packages.jsonl")
                silent_packages.update(shard_packages)
        else:
            events = decode_events(ppath, problems, where + "/packages.jsonl")
            for item in events:
                if item["Action"] == "build-fail":
                    problems.add("failed_test", "%s: build failure %s" % (where, item.get("ImportPath")))
            real = [e for e in events if e["Action"] not in ("build-output", "build-fail")]
            fin = finals(real)
            for (pkg, test), action in sorted(fin.items()):
                if test == "":
                    pkg_finals.setdefault(pkg, []).append((index, action))
                    if action == "fail":
                        problems.add("failed_test", "%s: package %s" % (where, pkg))
                else:
                    if action == "fail":
                        problems.add("failed_test", "%s: %s %s" % (where, pkg, test))
                    if action == "skip":
                        skipped.add((pkg, test))
            check_unlisted(problems, allow, mode, [(p, t) for (p, t), a in fin.items() if a == "skip" and t], where)
            # a package reported twice inside one events file shows up here
            counts = {}
            for item in real:
                if item["Action"] in FINAL and not item.get("Test"):
                    counts[item["Package"]] = counts.get(item["Package"], 0) + 1
            for pkg, n in counts.items():
                if n > 1:
                    pkg_finals.setdefault(pkg, []).extend([(index, "dup")] * (n - 1))

    # packages: every non-session package exactly once
    non_session = [p for p in pbase if p != session_pkg]
    stats["packages"] = len(non_session) + 1
    for pkg in non_session:
        seen = pkg_finals.get(pkg, [])
        if not seen:
            if pkg not in silent_packages and len(shards) == count:
                problems.add("package_missing", pkg)
        elif len(seen) > 1:
            problems.add("package_twice", "%s in shards %s" % (pkg, ",".join(str(i) for i, _ in seen)))
    stats["skips"] = len(skipped)
    return problems, stats


def check_unlisted(problems, allow, mode, skips, where):
    if allow is None:
        return
    for pkg, test in sorted(set(skips)):
        modes = allow.get((pkg, test))
        if modes is None or ("" not in modes and mode not in modes):
            problems.add("unlisted_skip", "%s: %s %s" % (where, pkg, test))


def cmd_pair(args):
    if len(args) not in (5, 6):
        usage()
    artdir, host, mode, count, skipfile = args[:5]
    sha = args[5] if len(args) == 6 else None
    try:
        count = int(count)
    except ValueError:
        usage()
    problems, stats = check_pair(artdir, host, mode, count, skipfile, sha)
    if problems:
        problems.emit()
        return 1
    print("shard check: status=pass os=%s mode=%s shards=%d tests=%d packages=%d skips=%d" % (
        host, mode, count, stats["tests"], stats["packages"], stats["skips"]))
    return 0


def parse_countspec(spec):
    """A positive integer (both modes) or test=N,race=M with each key once."""
    if re.fullmatch(r"[1-9][0-9]*", spec):
        return {mode: int(spec) for mode in MODES}
    counts = {}
    for part in spec.split(","):
        key, sep, value = part.partition("=")
        if not sep or key not in MODES or key in counts or not re.fullmatch(r"[1-9][0-9]*", value):
            usage()
        counts[key] = int(value)
    if set(counts) != set(MODES):
        usage()
    return counts


def cmd_all(args):
    if len(args) not in (2, 3):
        usage()
    artdir = args[0]
    counts = parse_countspec(args[1])
    sha = args[2] if len(args) == 3 else None
    status = 0
    for host in ("linux", "macos"):
        for mode in MODES:
            count = counts[mode]
            skipfile = os.path.join(HERE, "ci", "expected-skips-%s.txt" % host)
            problems, stats = check_pair(artdir, host, mode, count, skipfile, sha,
                                         label="shard check %s/%s" % (host, mode))
            if problems:
                problems.emit()
                status = 1
            else:
                print("shard check: status=pass os=%s mode=%s shards=%d tests=%d packages=%d skips=%d" % (
                    host, mode, count, stats["tests"], stats["packages"], stats["skips"]))
    return status


WEIGHT_NUMBER = re.compile(r"[0-9]+(\.[0-9]+)?")
DEFAULT_WEIGHTS = {"factor": 0.6, "test": 0.2, "package": 5.0}


def parse_weights(path, problems):
    """Same grammar as scripts/shard-go-tests.sh: test NAME S, package REL S,
    default test S, default package S, package_factor F. Returns a dict or None."""
    try:
        lines = read_text(path).split("\n")
    except (OSError, UnicodeDecodeError):
        problems.add("weights_missing", path)
        return None
    result = {"factor": DEFAULT_WEIGHTS["factor"], "default": {"test": DEFAULT_WEIGHTS["test"],
              "package": DEFAULT_WEIGHTS["package"]}, "test": {}, "package": {}}
    seen = set()
    ok = True
    for number, line in enumerate(lines, 1):
        text = line.strip()
        if text == "" or text.startswith("#"):
            continue
        words = text.split()
        key = None
        value = None
        if words[0] == "package_factor" and len(words) == 2:
            key, value = ("factor",), words[1]
        elif words[0] == "default" and len(words) == 3 and words[1] in ("test", "package"):
            key, value = ("default", words[1]), words[2]
        elif words[0] in ("test", "package") and len(words) == 3:
            key, value = (words[0], words[1]), words[2]
        if key is None or not WEIGHT_NUMBER.fullmatch(value) or key in seen:
            problems.add("bad_weights", "%s:%d" % (path, number))
            ok = False
            continue
        seen.add(key)
        if key[0] == "factor":
            result["factor"] = float(value)
        elif key[0] == "default":
            result["default"][key[1]] = float(value)
        else:
            result[key[0]][key[1]] = float(value)
    return result if ok else None


def relative_package(module, package):
    if package == module:
        return "."
    if module and package.startswith(module + "/"):
        return package[len(module) + 1:]
    return package


def cmd_weights(args):
    if len(args) < 5:
        usage()
    minimum, host, mode, count = args[:4]
    artdirs = args[4:]
    try:
        minimum = float(minimum)
        count = int(count)
    except ValueError:
        usage()
    if host not in RUNNERS or mode not in MODES or count < 1:
        usage()
    problems = Problems("shard weights")
    tests = {}
    packages = {}
    for artdir in artdirs:
        events, module = shard_events(artdir, host, mode, count, problems)
        if problems:
            continue
        session_pkg = module + "/" + SESSION_REL
        elapsed = {}
        for item in events:
            if item["Action"] in FINAL and "Package" in item:
                key = (item["Package"], item.get("Test", ""))
                value = item.get("Elapsed")
                elapsed[key] = float(value) if type(value) in (int, float) else 0.0
        for (pkg, test), seconds in elapsed.items():
            if pkg == session_pkg:
                if test and "/" not in test:
                    tests.setdefault(test, []).append(seconds)
            elif test == "":
                packages.setdefault(relative_package(module, pkg), []).append(seconds)
    if problems:
        problems.emit()
        return 1
    mean = lambda values: sum(values) / len(values)
    test_means = {name: mean(values) for name, values in tests.items()}
    package_means = {name: mean(values) for name, values in packages.items()}
    below = [v for v in test_means.values() if v < minimum]
    ordered = sorted(package_means.values())
    if ordered:
        middle = len(ordered) // 2
        median = ordered[middle] if len(ordered) % 2 else (ordered[middle - 1] + ordered[middle]) / 2
    else:
        median = DEFAULT_WEIGHTS["package"]
    print("package_factor %s" % DEFAULT_WEIGHTS["factor"])
    print("default test %.2f" % (mean(below) if below else DEFAULT_WEIGHTS["test"]))
    print("default package %.1f" % median)
    for name, seconds in sorted(test_means.items(), key=lambda kv: (-kv[1], kv[0])):
        if seconds >= minimum:
            print("test %s %.1f" % (name, seconds))
    for name, seconds in sorted(package_means.items(), key=lambda kv: (-kv[1], kv[0])):
        print("package %s %.1f" % (name, seconds))
    return 0


def cmd_balance(args):
    if len(args) < 3:
        usage()
    weights_path, maxratio = args[:2]
    shard_dirs = args[2:]
    try:
        maxratio = float(maxratio)
    except ValueError:
        usage()
    problems = Problems("shard balance")
    weights = parse_weights(weights_path, problems)
    predicted = []
    lines = []
    if weights is not None:
        for number, directory in enumerate(shard_dirs, 1):
            try:
                assigned = read_lines(os.path.join(directory, "assigned.txt"))
                packages = read_lines(os.path.join(directory, "packages.txt"))
                every = read_lines(os.path.join(directory, "all-packages.txt"))
            except (OSError, UnicodeDecodeError):
                problems.add("missing_file", directory)
                continue
            suffix = "/" + SESSION_REL
            module = next((p[:-len(suffix)] for p in every if p.endswith(suffix)), "")
            session = sum(weights["test"].get(name, weights["default"]["test"]) for name in assigned)
            each = [weights["package"].get(relative_package(module, pkg), weights["default"]["package"]) for pkg in packages]
            package = max([max(each) if each else 0.0, weights["factor"] * sum(each)])
            predicted.append(session + package)
            lines.append("shard %d session=%.1f packages=%.1f predicted=%.1f" % (number, session, package, session + package))
    if problems or not predicted:
        problems.emit()
        return 1
    for line in lines:
        print(line)
    low, high = min(predicted), max(predicted)
    ratio = 1.0 if high == 0 else (float("inf") if low == 0 else high / low)
    text = "%.2f" % ratio
    if ratio > maxratio:
        print("balance: status=fail ratio=%s" % text)
        return 1
    print("balance: status=pass ratio=%s" % text)
    return 0


def shard_events(artdir, host, mode, count, problems):
    events = []
    module = ""
    for index in range(1, count + 1):
        directory = shard_dir(artdir, host, mode, index)
        if not os.path.isdir(directory):
            problems.add("missing_shard", os.path.basename(directory))
            continue
        meta_path = os.path.join(directory, "meta.json")
        if os.path.isfile(meta_path) and not module:
            meta = load_meta(meta_path, problems, os.path.basename(directory))
            if meta and type(meta.get("module")) is str:
                module = meta["module"]
        for name in ("session.jsonl", "packages.jsonl"):
            path = os.path.join(directory, name)
            if not os.path.isfile(path):
                problems.add("missing_file", "%s/%s" % (os.path.basename(directory), name))
                continue
            if os.path.getsize(path) == 0:
                if name == "session.jsonl":
                    problems.add("empty_events", "%s/%s" % (os.path.basename(directory), name))
                continue
            events.extend(e for e in decode_events(path, problems, "%s/%s" % (os.path.basename(directory), name))
                          if e["Action"] not in ("build-output", "build-fail"))
    return events, module


def entry_set(events):
    return {(p, t, a) for (p, t), a in finals(events).items()}


def cmd_compare(args):
    if len(args) != 5:
        usage()
    refdir, artdir, host, mode, count = args
    count = int(count)
    problems = Problems("shard compare")
    ref_path = os.path.join(refdir, "events.jsonl")
    ref = None
    if not os.path.isfile(ref_path) or os.path.getsize(ref_path) == 0:
        problems.add("empty_events", ref_path)
    else:
        ref = [e for e in decode_events(ref_path, problems, "events.jsonl")
               if e["Action"] not in ("build-output", "build-fail")]
    shards, _ = shard_events(artdir, host, mode, count, problems)
    if ref is not None and not problems:
        a, b = entry_set(ref), entry_set(shards)
        only_ref, only_shards = sorted(a - b), sorted(b - a)
        for p, t, act in only_ref:
            print("only_reference %s %s %s" % (p, t or "-", act), file=sys.stderr)
        for p, t, act in only_shards:
            print("only_shards %s %s %s" % (p, t or "-", act), file=sys.stderr)
        if only_ref or only_shards:
            problems.add("compare_mismatch", "only_reference=%d only_shards=%d" % (len(only_ref), len(only_shards)))
        else:
            print("shard compare: status=pass entries=%d" % len(a))
            return 0
    problems.emit()
    return 1


def cmd_skips(args):
    if not args:
        usage()
    problems = Problems("shard skips")
    names = set()
    for path in args:
        if not os.path.isfile(path) or os.path.getsize(path) == 0:
            problems.add("empty_events", path)
            continue
        events = decode_events(path, problems, os.path.basename(path))
        for (pkg, test), action in finals([e for e in events if e["Action"] not in ("build-output", "build-fail")]).items():
            if action == "skip" and test:
                names.add("%s %s" % (pkg, test))
    if problems:
        problems.emit()
        return 1
    for name in sorted(names):
        print(name)
    return 0


def cmd_require(args):
    if len(args) != 5:
        usage()
    artdir, host, mode, count, listfile = args
    count = int(count)
    problems = Problems("shard require")
    try:
        wanted = [l.strip() for l in read_text(listfile).split("\n") if l.strip() and not l.strip().startswith("#")]
    except (OSError, UnicodeDecodeError):
        problems.add("empty_require_list", listfile)
        wanted = []
    else:
        if not wanted:
            problems.add("empty_require_list", listfile)
    events, module = shard_events(artdir, host, mode, count, problems)
    if wanted and not problems:
        fin = finals(events)
        for line in wanted:
            words = line.split()
            if len(words) != 2:
                problems.add("required_test_missing", "bad line: " + line)
                continue
            key = (normalize_package(module, words[0]), words[1])
            if fin.get(key) != "pass":
                problems.add("required_test_missing", "%s %s" % key)
        if not problems:
            print("shard require: status=pass os=%s mode=%s names=%d" % (host, mode, len(wanted)))
            return 0
    problems.emit()
    return 1


def cmd_summarize(args):
    for path in args:
        if not os.path.isfile(path):
            print("summary: missing %s" % path)
            continue
        outputs = {}
        build = {}
        results = {}
        for encoded in open(path, "rb").read().split(b"\n"):
            if not encoded:
                continue
            try:
                item = json.loads(encoded.decode("utf-8"))
            except (UnicodeDecodeError, ValueError):
                print(encoded.decode("utf-8", "replace"))
                continue
            if type(item) is not dict:
                continue
            action = item.get("Action")
            pkg = item.get("Package", "")
            test = item.get("Test", "")
            if action == "output" and type(item.get("Output")) is str:
                outputs.setdefault((pkg, test), []).append(item["Output"])
            elif action == "build-output" and type(item.get("Output")) is str:
                build.setdefault(item.get("ImportPath", ""), []).append(item["Output"])
            elif action == "build-fail":
                sys.stdout.write("BUILD FAIL %s\n%s" % (item.get("ImportPath"), "".join(build.get(item.get("ImportPath", ""), []))))
            elif action in FINAL:
                if test:
                    if action == "fail":
                        sys.stdout.write("--- FAIL %s %s\n%s" % (pkg, test, "".join(outputs.get((pkg, test), []))))
                else:
                    results[pkg] = (action, item.get("Elapsed"))
                    if action == "fail":
                        sys.stdout.write("--- FAIL package %s\n%s" % (pkg, "".join(outputs.get((pkg, ""), [])[-40:])))
        for pkg, (action, elapsed) in sorted(results.items()):
            print("%-5s %s %s" % (action, pkg, "" if elapsed is None else "%.1fs" % elapsed))
    return 0


COMMANDS = {
    "pair": cmd_pair,
    "all": cmd_all,
    "weights": cmd_weights,
    "balance": cmd_balance,
    "compare": cmd_compare,
    "skips": cmd_skips,
    "require": cmd_require,
    "summarize": cmd_summarize,
}

if not ARGS or ARGS[0] not in COMMANDS:
    usage()
sys.exit(COMMANDS[ARGS[0]](ARGS[1:]))
PY
