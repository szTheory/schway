package session_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/exitcode"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// The expected M008 subject set is built here from the frozen M007 manifest,
// the Phase 39 to 41 fixture ledgers, literal tables and test declarations in
// the test sources, and the Phase 41 required subjects. Nothing in it is read
// from a producer log or from the manifest under test.

const phase42M007SHA256 = "5a110d3c4c8fa64a7287da2398e685c1b6eb5cdef1080308be5117fdf8a14690"

const (
	phase42PackageCommand = "./cmd/schway"
	phase42PackageNative  = "./internal/compiler/native"
	phase42PackageSession = "./internal/compiler/session"
)

// phase42InventoryChildren is both the list of subtests this file runs and the
// events the m008-inventory control must report.
var phase42InventoryChildren = []string{
	"clean",
	"missing-program", "extra-program", "duplicate-program",
	"missing-case", "extra-case", "duplicate-case",
	"missing-root", "extra-root", "duplicate-root",
	"missing-event", "extra-event", "duplicate-event",
	"required-pair-missing", "required-pair-excluded", "unlisted-root", "stale-exclusion", "excluded-and-selected",
	"altered-case-exit", "altered-case-stdout", "altered-case-stderr", "altered-expected-output-bytes",
	"missing-reached", "extra-reached", "duplicate-reached", "swapped-reached", "reached-not-an-event",
	"altered-inherited-case", "extra-control", "undeclared-root", "event-outside-pattern",
	"blank-exclusion-reason", "multiline-exclusion-reason",
	"extra-structured",
	"split-programs", "split-controls",
}

// phase42Excluded names every TestPhase39, TestPhase40 and TestPhase41 root
// that no M008 control selects. All of them still run in the hosted
// `go test ./...` and race steps.
var phase42Excluded = map[phase42Subject]string{
	{"./cmd/schway", "TestPhase40ProductDiagnosticReviewEvidence"}: "checks a recorded diagnostic review, not a byte answer of either utility",

	{"./internal/compiler/cgen", "TestPhase40CgenAdmissionChecksProductOperandTypeFacts"}:            "emitter admission check on hand-built core, reached by no utility run",
	{"./internal/compiler/cgen", "TestPhase40CgenEmissionReservesOwningProductVisits"}:               "emitter work accounting, not utility behavior",
	{"./internal/compiler/cgen", "TestPhase40CgenImportFanoutChargesEveryOwningPass"}:                "emitter work accounting under import fanout",
	{"./internal/compiler/cgen", "TestPhase40CgenManyUnusedProductsDoNotNeedAnUnchargedSizingPass"}:  "emitter sizing-pass cost bound",
	{"./internal/compiler/cgen", "TestPhase40CgenProductAdmissionIsLocalAndLoadBearing"}:             "emitter admission locality on hand-built core",
	{"./internal/compiler/cgen", "TestPhase40IllegalProductPayloadKindRefusesAtCgenBoundary"}:        "malformed-core refusal that no checked source reaches",
	{"./internal/compiler/cgen", "TestPhase40MalformedProductTypeFactIDsStopBeforeIndex"}:            "malformed type-fact refusal at the emitter boundary",
	{"./internal/compiler/cgen", "TestPhase40NativeEmitterSupportsSharedScannerProductTail"}:         "emitter shape support, covered by the public native matrices",
	{"./internal/compiler/cgen", "TestPhase40ProductC17ByValueLowering"}:                             "C17 lowering detail, covered by the public native matrices",
	{"./internal/compiler/cgen", "TestPhase40ProductC17FieldMapping"}:                                "C17 field mapping, covered by the metric mutation control",
	{"./internal/compiler/cgen", "TestPhase40ProductCallResultReferenceCountsRawCellAtCgenBoundary"}: "raw-cell accounting at the emitter boundary",
	{"./internal/compiler/cgen", "TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted"}:       "raw metadata accounting on hand-built core",
	{"./internal/compiler/cgen", "TestPhase40RawProductPayloadOnUnrelatedOperationRefuses"}:          "raw payload refusal on hand-built core",

	{"./internal/compiler/check", "TestPhase40NamedProductFieldDiagnostics"}:                "checker diagnostic wording for record fields",
	{"./internal/compiler/check", "TestPhase40ProductConstructionProjectionAndDiagnostics"}: "checker record construction unit cases",
	{"./internal/compiler/check", "TestPhase40ProductDiagnostics"}:                          "checker record diagnostic unit cases",
	{"./internal/compiler/check", "TestPhase40ScalarProductTailComposition"}:                "checker tail composition unit cases",

	{"./internal/compiler/corevalidate", "TestPhase40IllegalProductPayloadKindRefusesBeforeClone"}:             "malformed-core refusal that no checked source reaches",
	{"./internal/compiler/corevalidate", "TestPhase40MalformedProductTypeFactIDsStopBeforeClone"}:              "malformed type-fact refusal before clone",
	{"./internal/compiler/corevalidate", "TestPhase40ProductCallResultReferenceCountsRawCellBeforeClone"}:      "raw-cell accounting before clone",
	{"./internal/compiler/corevalidate", "TestPhase40ProductImportedRawIdentity"}:                              "imported identity unit case on raw core",
	{"./internal/compiler/corevalidate", "TestPhase40ProductRawCoreFactsAndPreflight"}:                         "raw core fact preflight unit cases",
	{"./internal/compiler/corevalidate", "TestPhase40ProductUninitializedFieldEachCFGCheck"}:                   "uninitialized-field CFG check on hand-built core",
	{"./internal/compiler/corevalidate", "TestPhase40ProductUninitializedFieldRawCore"}:                        "uninitialized-field refusal on raw core",
	{"./internal/compiler/corevalidate", "TestPhase40ProductWorkIsChargedByValidationAndIndexing"}:             "validator work accounting",
	{"./internal/compiler/corevalidate", "TestPhase40ProductWorkLimitStopsValidate"}:                           "validator work-limit bound",
	{"./internal/compiler/corevalidate", "TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted"}:         "raw metadata accounting on hand-built core",
	{"./internal/compiler/corevalidate", "TestPhase40RawProductPayloadOnUnrelatedOperationRefusesBeforeClone"}: "raw payload refusal before clone",
	{"./internal/compiler/corevalidate", "TestPhase40ScalarLoopProductTailRawCore"}:                            "raw core loop-tail unit case",

	{"./internal/compiler/interp", "TestPhase40IllegalProductPayloadKindRefusesAtInterpreterBoundary"}:        "malformed-core refusal that no checked source reaches",
	{"./internal/compiler/interp", "TestPhase40InterpreterAdmissionChecksProductOperandTypeFacts"}:            "interpreter admission check on hand-built core",
	{"./internal/compiler/interp", "TestPhase40InterpreterExecutionReservesOwningProductVisits"}:              "interpreter work accounting, not utility behavior",
	{"./internal/compiler/interp", "TestPhase40InterpreterImportFanoutChargesEveryOwningPass"}:                "interpreter work accounting under import fanout",
	{"./internal/compiler/interp", "TestPhase40InterpreterProductAdmissionIsLocalAndLoadBearing"}:             "interpreter admission locality on hand-built core",
	{"./internal/compiler/interp", "TestPhase40MalformedProductTypeFactIDsStopBeforeIndex"}:                   "malformed type-fact refusal at the interpreter boundary",
	{"./internal/compiler/interp", "TestPhase40ProductCallResultReferenceCountsRawCellAtInterpreterBoundary"}: "raw-cell accounting at the interpreter boundary",
	{"./internal/compiler/interp", "TestPhase40ProductRuntimeValue"}:                                          "record runtime value unit case, covered by the public matrices",
	{"./internal/compiler/interp", "TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted"}:              "raw metadata accounting on hand-built core",
	{"./internal/compiler/interp", "TestPhase40RawProductPayloadOnUnrelatedOperationRefuses"}:                 "raw payload refusal on hand-built core",

	{"./internal/compiler/modload", "TestPhase40ProductTypeImportIdentityAndMergedLimits"}: "record type import identity and limits in the loader",
	{"./internal/compiler/modload", "TestPhase40ProductVisibleTypeNamespace"}:              "record type namespace visibility in the loader",

	{"./internal/compiler/native", "TestPhase40BindingsAllowOnlyActiveCompilerASanIgnorelist"}: "binding-file sanitizer ignorelist policy",
	{"./internal/compiler/native", "TestPhase40LocalProductNativeTracer"}:                      "local record tracer program, not a shipped utility",
	{"./internal/compiler/native", "TestPhase40ProductNativeLowering"}:                         "record lowering unit case, covered by the public native matrices",
	{"./internal/compiler/native", "TestPhase40ProductNativeOwnerCleanup"}:                     "record owner cleanup on a tracer program, superseded by the utility cleanup roots",
	{"./internal/compiler/native", "TestPhase40ProductOwnerSanitizer"}:                         "sanitizer lane for a tracer program",

	{"./internal/compiler/originvalidate", "TestPhase40IllegalProductPayloadKindRefusesAtOriginBoundary"}:        "malformed-core refusal that no checked source reaches",
	{"./internal/compiler/originvalidate", "TestPhase40MalformedProductTypeFactIDsStopBeforeIndex"}:              "malformed type-fact refusal at the origin boundary",
	{"./internal/compiler/originvalidate", "TestPhase40OriginImportFanoutChargesEveryOwningPass"}:                "origin validator work accounting under import fanout",
	{"./internal/compiler/originvalidate", "TestPhase40ProductCallResultReferenceCountsRawCellAtOriginBoundary"}: "raw-cell accounting at the origin boundary",
	{"./internal/compiler/originvalidate", "TestPhase40ProductImportedOriginIdentity"}:                           "imported origin identity unit case",
	{"./internal/compiler/originvalidate", "TestPhase40ProductOriginFactsAndBounds"}:                             "origin fact and bound unit cases",
	{"./internal/compiler/originvalidate", "TestPhase40ProductWorkUsesOriginValidatorVisits"}:                    "origin validator visit accounting",
	{"./internal/compiler/originvalidate", "TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted"}:         "raw metadata accounting on hand-built core",
	{"./internal/compiler/originvalidate", "TestPhase40RawProductPayloadOnUnrelatedOperationRefuses"}:            "raw payload refusal on hand-built core",

	{"./internal/compiler/pathoracle", "TestPhase40IllegalProductPayloadKindRefusesAtPathBoundary"}:        "malformed-core refusal that no checked source reaches",
	{"./internal/compiler/pathoracle", "TestPhase40MalformedProductTypeFactIDsStopBeforeIndex"}:            "malformed type-fact refusal at the path boundary",
	{"./internal/compiler/pathoracle", "TestPhase40PathImportFanoutChargesEveryOwningPass"}:                "path oracle work accounting under import fanout",
	{"./internal/compiler/pathoracle", "TestPhase40ProductCallResultReferenceCountsRawCellAtPathBoundary"}: "raw-cell accounting at the path boundary",
	{"./internal/compiler/pathoracle", "TestPhase40ProductPathFactsAndBounds"}:                             "path fact and bound unit cases",
	{"./internal/compiler/pathoracle", "TestPhase40ProductWorkUsesPathOracleVisits"}:                       "path oracle visit accounting",
	{"./internal/compiler/pathoracle", "TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted"}:       "raw metadata accounting on hand-built core",
	{"./internal/compiler/pathoracle", "TestPhase40RawProductPayloadOnUnrelatedOperationRefuses"}:          "raw payload refusal on hand-built core",
	{"./internal/compiler/pathoracle", "TestPhase40ScalarProductTailIndependentPeers"}:                     "peer agreement on a tracer loop-tail shape",

	{"./internal/compiler/session", "TestPhase39FixtureLedgerAdmissions"}:      "declared in both session test packages, so a control would report one name twice",
	{"./internal/compiler/session", "TestPhase39FixtureLedgerControls"}:        "declared in both session test packages, so its events would be duplicated",
	{"./internal/compiler/session", "TestPhase39LongestLineAnswersAndDefects"}: "pre-record longest_line answers, restated by the public matrices",
	{"./internal/compiler/session", "TestPhase40FixtureLedgerAdmissions"}:      "also declared in both session test packages; a control would report it twice",
	{"./internal/compiler/session", "TestPhase40FixtureLedgerControls"}:        "also declared in both session test packages; its events would be duplicated",
	{"./internal/compiler/session", "TestPhase40ImportedProductTracer"}:        "imported record tracer program, not a shipped utility",
	{"./internal/compiler/session", "TestPhase40LocalProductTracer"}:           "local record tracer program, not a shipped utility",
	{"./internal/compiler/session", "TestPhase40ProductImportDigestControls"}:  "record import digest controls on tracer modules",
	{"./internal/compiler/session", "TestPhase40ProductLiteralFields"}:         "record literal field unit cases",
	{"./internal/compiler/session", "TestPhase40ProductOwnerTracer"}:           "record owner tracer, superseded by the owner lifecycle roots",
	{"./internal/compiler/session", "TestPhase40ProductSchemaCompatibility"}:   "core schema compatibility, not utility behavior",

	{"./internal/compiler/surfacemanifest", "TestPhase40InstalledProductSurface"}:              "record surface listing, superseded by the Unit route surface root",
	{"./internal/compiler/surfacemanifest", "TestPhase40LocalProductSurface"}:                  "local record surface listing",
	{"./internal/compiler/surfacemanifest", "TestPhase40OwnerRouteSurface"}:                    "earlier owner route surface, superseded by the Unit route surface root",
	{"./internal/compiler/surfacemanifest", "TestPhase40ProductWorkManifestUsesExactContract"}: "record work-limit manifest contract",
	{"./internal/compiler/surfacemanifest", "TestPhase40TypeImportSurface"}:                    "type import surface listing",

	{"./internal/compiler/syntax", "TestPhase40ConstructorBoundLocalDiagnostic"}: "parser diagnostic for a constructor binding",
	{"./internal/compiler/syntax", "TestPhase40ProductSyntaxAndBounds"}:          "record syntax and parser bounds",
	{"./internal/compiler/syntax", "TestPhase40UnsupportedProductForms"}:         "parser refusals for unsupported record forms",
}

// phase42UnlistedChildren transcribes, from their source, the subtests of the
// selected roots that required-subjects.json does not list. The shared-scan
// matrix children are derived from its literal table instead.
func phase42UnlistedChildren(matrixNames []string) map[phase42Subject][]string {
	engines := func(names ...string) []string {
		var out []string
		for _, name := range names {
			out = append(out, name+"/interpreter", name+"/native")
		}
		return out
	}
	return map[phase42Subject][]string{
		{phase42PackageCommand, "TestPhase39LongestLinePublicFileRunTracer"}:    {"interpreter-with-clang-unavailable", "native-private-one-shot"},
		{phase42PackageCommand, "TestPhase39LongestLinePublicMutationControls"}: engines("faithful", "wrong-delimiter", "drop-final-suffix"),
		{phase42PackageCommand, "TestPhase40LongestLineSharedScanPublicMatrix"}: engines(matrixNames...),
		{phase42PackageCommand, "TestPhase40LongestLineMutationControls"}: engines("faithful", "swapped-field-label-mutant",
			"wrong-lf-delimiter-mutant", "dropped-final-suffix-mutant"),
		{phase42PackageCommand, "TestPhase41WCCompatibilityDisclaimer"}: nil,
		{phase42PackageCommand, "TestPhase41UnitRouteNeighborDiagnostics"}: {
			"unit-local-record-consumer", "u64-local-record-consumer", "unit-local-consumer-imported-record-accepted",
			"u64-local-scalar-consumer-accepted", "write-without-projection", "write-without-consumer-call",
			"extra-call-after-projection", "value-tail", "owner-result", "owner-live-output", "post-release-view",
			"post-release-loop", "missing-brace-before-declaration", "extra-call-before-projection",
		},
		{phase42PackageNative, "TestPhase39LongestLinePhysicalCleanup"}: {
			"success-and-consumer-release", "cap-and-cap-plus-one", "read-eio", "malloc-null", "missing-free-mutant", "short-read-mutant",
		},
		{phase42PackageSession, "TestPhase39LongestLineBindingIdentity"}: nil,
		{phase42PackageSession, "TestPhase40ScanMetricMutationControls"}: engines("faithful",
			"swapped-field-labels-longest-line-bytes", "wrong-lf-delimiter-longest-line-bytes",
			"dropped-final-suffix-longest-line-bytes", "wrong-whitespace-words", "dropped-word-start-words",
			"wrong-bytes-field-bytes", "wrong-line-count-lines"),
		{phase42PackageSession, "TestPhase42SubjectInventory"}: phase42InventoryChildren,
	}
}

type phase42Subject struct{ pkg, name string }

type phase42Answer struct {
	exit           int
	stdout, stderr string
}

type phase42NewCase struct {
	program, key string
	answer       phase42Answer
	reached      []string // one test name per engine, in ./cmd/schway
}

type phase42Sources struct {
	m007       []byte
	programs   []string // runnable programs named by the new fixture ledgers
	newCases   []phase42NewCase
	required   map[phase42Subject][]string
	enumerated map[phase42Subject]bool // TestPhase39, 40 and 41 declarations
	declared   map[phase42Subject]bool // every test declaration
	excluded   map[phase42Subject]string
	unlisted   map[phase42Subject][]string
	readFile   func(string) ([]byte, error)
}

type phase42RootLine struct {
	control, pkg string
	names        []string
}

type phase42Rows struct {
	programs, controls []string
	roots              []phase42RootLine
	events             [][2]string // control, test
	cases              []string
	reached            []string
	structured         []string
	problems           []string
}

var phase42RootName = regexp.MustCompile(`^Test[A-Za-z0-9_]+$`)

func phase42Parse(data []byte) phase42Rows {
	var rows phase42Rows
	lists := map[string]int{}
	list := func(key, line string) []string {
		lists[key]++
		if lists[key] == 2 {
			// The driver and gate read only the first of these lines.
			rows.problems = append(rows.problems, "repeated "+key+" line")
		}
		return strings.Split(strings.TrimPrefix(line, key+"="), ",")
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		switch {
		case strings.HasPrefix(line, "programs="):
			rows.programs = append(rows.programs, list("programs", line)...)
		case strings.HasPrefix(line, "controls="):
			rows.controls = append(rows.controls, list("controls", line)...)
		case strings.HasPrefix(line, "# root "):
			if len(fields) != 5 || !strings.HasPrefix(fields[4], "^") || !strings.HasSuffix(fields[4], "$") {
				rows.problems = append(rows.problems, "malformed root row: "+line)
				continue
			}
			pattern := strings.TrimSuffix(strings.TrimPrefix(fields[4], "^"), "$")
			if strings.HasPrefix(pattern, "(") && strings.HasSuffix(pattern, ")") {
				pattern = strings.TrimSuffix(strings.TrimPrefix(pattern, "("), ")")
			}
			names := strings.Split(pattern, "|")
			for _, name := range names {
				if !phase42RootName.MatchString(name) {
					rows.problems = append(rows.problems, "unsupported root pattern: "+line)
				}
			}
			rows.roots = append(rows.roots, phase42RootLine{control: fields[2], pkg: fields[3], names: names})
		case strings.HasPrefix(line, "# event "):
			if len(fields) != 4 {
				rows.problems = append(rows.problems, "malformed event row: "+line)
				continue
			}
			rows.events = append(rows.events, [2]string{fields[2], fields[3]})
		case strings.HasPrefix(line, "# case "):
			rows.cases = append(rows.cases, line)
		case strings.HasPrefix(line, "# reached "):
			rows.reached = append(rows.reached, strings.Join(fields[2:], " "))
		case strings.HasPrefix(line, "# structured "):
			rows.structured = append(rows.structured, line)
		}
	}
	return rows
}

// phase42Compare reports each subject of one kind that is missing from, extra
// to or duplicated in got.
func phase42Compare[K comparable](kind string, want map[K]bool, got []K, name func(K) string) []string {
	var problems []string
	seen := make(map[K]int, len(got))
	for _, item := range got {
		seen[item]++
		if seen[item] == 2 {
			problems = append(problems, "duplicate "+kind+": "+name(item))
		}
		if seen[item] == 1 && !want[item] {
			problems = append(problems, "extra "+kind+": "+name(item))
		}
	}
	for item := range want {
		if seen[item] == 0 {
			problems = append(problems, "missing "+kind+": "+name(item))
		}
	}
	return problems
}

func phase42SubjectName(subject phase42Subject) string { return subject.pkg + " " + subject.name }

func phase42CaseFields(line string) (program, key string, exit int, stdout, stderr string, ok bool) {
	fields := strings.SplitN(line, " ", 7)
	if len(fields) != 7 {
		return "", "", 0, "", "", false
	}
	exit, err := strconv.Atoi(fields[4])
	return fields[2], fields[3], exit, fields[5], fields[6], err == nil
}

// phase42InventoryProblems compares the manifest with the expected subject set
// derived from sources.
func phase42InventoryProblems(sources phase42Sources, manifest []byte) []string {
	old := phase42Parse(sources.m007)
	got := phase42Parse(manifest)
	problems := append(slices.Clone(old.problems), got.problems...)
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	// Programs.
	wantPrograms := map[string]bool{}
	for _, program := range append(slices.Clone(old.programs), sources.programs...) {
		wantPrograms[program] = true
	}
	problems = append(problems, phase42Compare("program", wantPrograms, got.programs, func(s string) string { return s })...)

	// Case keys and their answers.
	wantCases := map[string]bool{}
	inherited := map[string]string{}
	for _, line := range old.cases {
		program, key, _, _, _, ok := phase42CaseFields(line)
		if !ok {
			report("malformed inherited case row: %s", line)
		}
		wantCases[program+" "+key] = true
		inherited[program+" "+key] = line
	}
	added := map[string]phase42Answer{}
	for _, item := range sources.newCases {
		wantCases[item.program+" "+item.key] = true
		added[item.program+" "+item.key] = item.answer
	}
	var gotCases []string
	for _, line := range got.cases {
		program, key, exit, stdout, stderr, ok := phase42CaseFields(line)
		if !ok {
			report("malformed case row: %s", line)
			continue
		}
		identity := program + " " + key
		gotCases = append(gotCases, identity)
		if want, exists := inherited[identity]; exists && want != line {
			report("altered case: %s differs from its inherited row", identity)
		}
		want, exists := added[identity]
		if !exists {
			continue
		}
		have := phase42Answer{exit: exit}
		switch {
		case stdout == "-":
		case strings.HasPrefix(stdout, "@"):
			data, err := sources.readFile(strings.TrimPrefix(stdout, "@"))
			if err != nil {
				report("unreadable expected output for case: %s", identity)
			}
			have.stdout = string(data)
		default:
			have.stdout = stdout + "\n"
		}
		if stderr != "-" {
			have.stderr = stderr + "\n"
		}
		if have != want {
			report("altered case: %s = %+v, source literal is %+v", identity, have, want)
		}
	}
	problems = append(problems, phase42Compare("case", wantCases, gotCases, func(s string) string { return s })...)

	// Roots.
	wantRoots := map[phase42Subject]bool{}
	wantEvents := map[phase42Subject]bool{}
	oldPackages := map[string]string{}
	for _, root := range old.roots {
		oldPackages[root.control] = root.pkg
		for _, name := range root.names {
			wantRoots[phase42Subject{root.pkg, name}] = true
		}
	}
	for _, event := range old.events {
		wantEvents[phase42Subject{oldPackages[event[0]], event[1]}] = true
	}
	for subject, completed := range sources.required {
		wantRoots[subject] = true
		for _, name := range completed {
			wantEvents[phase42Subject{subject.pkg, name}] = true
		}
		if _, excluded := sources.excluded[subject]; excluded {
			report("required root excluded: %s", phase42SubjectName(subject))
		}
	}
	added42 := map[phase42Subject]bool{{phase42PackageSession, "TestPhase42SubjectInventory"}: true}
	for subject := range sources.enumerated {
		if _, excluded := sources.excluded[subject]; !excluded {
			added42[subject] = true
		}
	}
	for subject := range added42 {
		wantRoots[subject] = true
	}
	for subject := range wantRoots {
		if !sources.declared[subject] {
			report("root has no source declaration: %s", phase42SubjectName(subject))
		}
		if _, listed := sources.required[subject]; listed || !added42[subject] {
			continue
		}
		wantEvents[subject] = true
		for _, child := range sources.unlisted[subject] {
			wantEvents[phase42Subject{subject.pkg, subject.name + "/" + child}] = true
		}
	}
	for subject, reason := range sources.excluded {
		if !sources.enumerated[subject] {
			report("stale exclusion: %s", phase42SubjectName(subject))
		}
		if strings.TrimSpace(reason) == "" || strings.Contains(reason, "\n") {
			report("exclusion needs a one-line reason: %s", phase42SubjectName(subject))
		}
	}
	var gotRoots []phase42Subject
	packages, patterns := map[string]string{}, map[string][]string{}
	var rootControls []string
	for _, root := range got.roots {
		rootControls = append(rootControls, root.control)
		packages[root.control], patterns[root.control] = root.pkg, root.names
		for _, name := range root.names {
			subject := phase42Subject{root.pkg, name}
			gotRoots = append(gotRoots, subject)
			if _, excluded := sources.excluded[subject]; excluded {
				report("excluded root is also selected: %s", phase42SubjectName(subject))
			}
		}
	}
	problems = append(problems, phase42Compare("root", wantRoots, gotRoots, phase42SubjectName)...)
	wantControls := map[string]bool{}
	for _, control := range rootControls {
		wantControls[control] = true
	}
	problems = append(problems, phase42Compare("control", wantControls, got.controls, func(s string) string { return s })...)

	// Events.
	var gotEvents []phase42Subject
	for _, event := range got.events {
		control, test := event[0], event[1]
		top, _, _ := strings.Cut(test, "/")
		if !slices.Contains(patterns[control], top) {
			report("event outside its control pattern: %s %s", control, test)
		}
		gotEvents = append(gotEvents, phase42Subject{packages[control], test})
	}
	problems = append(problems, phase42Compare("event", wantEvents, gotEvents, phase42SubjectName)...)

	// Reached rows: inherited ones, plus one per engine for every new case.
	wantReached := map[string]bool{}
	for _, row := range old.reached {
		wantReached[row] = true
	}
	for _, item := range sources.newCases {
		for _, test := range item.reached {
			wantReached[fmt.Sprintf("%s %s %s %s", item.program, item.key, phase42PackageCommand, test)] = true
			if !wantEvents[phase42Subject{phase42PackageCommand, test}] {
				report("reached test is not an expected event: %s", test)
			}
		}
	}
	problems = append(problems, phase42Compare("reached row", wantReached, got.reached, func(s string) string { return s })...)

	// Structured rows carry claims of their own; M008 adds none to M007.
	wantStructured := map[string]bool{}
	for _, row := range old.structured {
		wantStructured[row] = true
	}
	problems = append(problems, phase42Compare("structured row", wantStructured, got.structured, func(s string) string { return s })...)
	slices.Sort(problems)
	return problems
}

type phase42TestFiles struct {
	declared map[phase42Subject]*ast.FuncDecl
}

func phase42ParseTestSources(t *testing.T) phase42TestFiles {
	t.Helper()
	files := phase42TestFiles{declared: map[phase42Subject]*ast.FuncDecl{}}
	root := testsupport.ProjectPath()
	fileSet := token.NewFileSet()
	for _, tree := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, tree), func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if entry.Name() == "testdata" {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, "_test.go") {
				return nil
			}
			parsed, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			relative, err := filepath.Rel(root, filepath.Dir(path))
			if err != nil {
				return err
			}
			for _, declaration := range parsed.Decls {
				function, ok := declaration.(*ast.FuncDecl)
				if !ok || function.Recv != nil || !strings.HasPrefix(function.Name.Name, "Test") || len(function.Type.Params.List) != 1 {
					continue
				}
				pointer, ok := function.Type.Params.List[0].Type.(*ast.StarExpr)
				if !ok {
					continue
				}
				if selector, ok := pointer.X.(*ast.SelectorExpr); !ok || selector.Sel.Name != "T" {
					continue
				}
				files.declared[phase42Subject{"./" + filepath.ToSlash(relative), function.Name.Name}] = function
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func (files phase42TestFiles) function(t *testing.T, pkg, name string) *ast.FuncDecl {
	t.Helper()
	function := files.declared[phase42Subject{pkg, name}]
	if function == nil {
		t.Fatalf("source test %s %s is missing", pkg, name)
	}
	return function
}

func phase42Fields(literal *ast.CompositeLit) map[string]ast.Expr {
	fields := map[string]ast.Expr{}
	for _, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if key, ok := pair.Key.(*ast.Ident); ok {
				fields[key.Name] = pair.Value
			}
		}
	}
	return fields
}

// phase42Table returns the keyed rows of the literal slice assigned to variable.
func phase42Table(t *testing.T, function *ast.FuncDecl, variable string) []map[string]ast.Expr {
	t.Helper()
	var rows []map[string]ast.Expr
	ast.Inspect(function, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		if name, ok := assign.Lhs[0].(*ast.Ident); !ok || name.Name != variable {
			return true
		}
		if literal, ok := assign.Rhs[0].(*ast.CompositeLit); ok {
			for _, element := range literal.Elts {
				if row, ok := element.(*ast.CompositeLit); ok {
					rows = append(rows, phase42Fields(row))
				}
			}
		}
		return true
	})
	if len(rows) == 0 {
		t.Fatalf("%s has no literal table %q", function.Name.Name, variable)
	}
	return rows
}

func phase42String(t *testing.T, fields map[string]ast.Expr, key string) string {
	t.Helper()
	expression, ok := fields[key]
	if !ok {
		return ""
	}
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		t.Fatalf("table field %q is not a string literal", key)
	}
	value, err := strconv.Unquote(literal.Value)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func phase42Int(t *testing.T, fields map[string]ast.Expr, key string) int {
	t.Helper()
	expression, ok := fields[key]
	if !ok {
		return 0
	}
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.INT {
		t.Fatalf("table field %q is not an integer literal", key)
	}
	value, err := strconv.Atoi(literal.Value)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// phase42RefusalExit reads the single non-zero literal in `code != N`.
func phase42RefusalExit(t *testing.T, function *ast.FuncDecl) int {
	t.Helper()
	exits := map[int]bool{}
	ast.Inspect(function, func(node ast.Node) bool {
		binary, ok := node.(*ast.BinaryExpr)
		if !ok || binary.Op != token.NEQ {
			return true
		}
		if name, ok := binary.X.(*ast.Ident); !ok || name.Name != "code" {
			return true
		}
		if literal, ok := binary.Y.(*ast.BasicLit); ok && literal.Kind == token.INT && literal.Value != "0" {
			value, err := strconv.Atoi(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			exits[value] = true
		}
		return true
	})
	if len(exits) != 1 {
		t.Fatalf("%s refusal exit literals = %v, want exactly one", function.Name.Name, exits)
	}
	return slices.Collect(maps.Keys(exits))[0]
}

// phase42NewCases reads the four literal tables of public PATH runs and returns
// the M008 cases together with the shared-scan matrix vector names.
func phase42NewCases(t *testing.T, files phase42TestFiles) ([]phase42NewCase, []string) {
	t.Helper()
	var cases []phase42NewCase
	var matrixNames []string
	add := func(program, key string, answer phase42Answer, interpreter, native string) {
		cases = append(cases, phase42NewCase{program: program, key: key, answer: answer, reached: []string{interpreter, native}})
	}

	const matrix = "TestPhase40LongestLineSharedScanPublicMatrix"
	for _, row := range phase42Table(t, files.function(t, phase42PackageCommand, matrix), "vectors") {
		name := phase42String(t, row, "name")
		matrixNames = append(matrixNames, name)
		add("longest_line", name, phase42Answer{stdout: phase42String(t, row, "want")},
			matrix+"/"+name+"/interpreter", matrix+"/"+name+"/native")
	}

	const outcomes = "TestPhase39FileRunOutcomes"
	function := files.function(t, phase42PackageCommand, outcomes)
	for _, row := range phase42Table(t, function, "successes") {
		name := phase42String(t, row, "name")
		add("longest_line", name, phase42Answer{stdout: phase42String(t, row, "want")},
			outcomes+"/interpreter/"+name, outcomes+"/native/"+name)
	}
	refusal := phase42RefusalExit(t, function)
	for _, row := range phase42Table(t, function, "failures") {
		name := phase42String(t, row, "name")
		const group = "/typed-errors-have-exact-private-tuples/"
		add("longest_line", name, phase42Answer{exit: refusal, stderr: phase42String(t, row, "stderr")},
			outcomes+"/interpreter"+group+name, outcomes+"/native"+group+name)
	}

	const answers = "TestPhase41WCIndependentByteAnswers"
	for _, row := range phase42Table(t, files.function(t, phase42PackageCommand, answers), "cases") {
		name := phase42String(t, row, "name")
		add("wc", name, phase42Answer{exit: phase42Int(t, row, "wantStatus"), stdout: phase42String(t, row, "want"), stderr: phase42String(t, row, "wantStderr")},
			answers+"/"+name+"/interpreter", answers+"/"+name+"/native")
	}

	const public = "TestPhase41UnitFilePublicOutcomes"
	var missing []string
	ast.Inspect(files.function(t, phase42PackageCommand, public), func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		fields := phase42Fields(literal)
		if value, ok := fields["name"].(*ast.BasicLit); ok && value.Value == `"missing"` {
			missing = append(missing, phase42String(t, fields, "stderr"))
		}
		return true
	})
	if len(missing) != 1 {
		t.Fatalf("%s missing outcomes = %d, want exactly one", public, len(missing))
	}
	// The source asserts exitcode.AppInputRefused and empty stdout for it.
	add("wc", "missing", phase42Answer{exit: exitcode.AppInputRefused, stderr: missing[0]},
		public+"/interpreter-missing", public+"/native-missing")
	return cases, matrixNames
}

// phase42LedgerPrograms names the runnable programs the Phase 39 to 41 fixture
// ledgers admit. Library sources under lib/ are not programs.
func phase42LedgerPrograms(t *testing.T) []string {
	t.Helper()
	var programs []string
	for _, phase := range []string{"phase39", "phase40", "phase41"} {
		var ledger struct {
			Entries []struct {
				Path string `json:"path"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(mustRead(t, testsupport.ProjectPath("testdata", phase, "new-fixture-ledger.json")), &ledger); err != nil {
			t.Fatal(err)
		}
		for _, entry := range ledger.Entries {
			program := strings.TrimSuffix(filepath.Base(entry.Path), ".schway")
			if !strings.Contains(entry.Path, "/lib/") && !slices.Contains(programs, program) {
				programs = append(programs, program)
			}
		}
	}
	return programs
}

func phase42RequiredSubjects(t *testing.T) map[phase42Subject][]string {
	t.Helper()
	var document struct {
		Tasks map[string]struct {
			Packages []struct {
				Package string `json:"package"`
				Roots   []struct {
					Name      string   `json:"name"`
					Completed []string `json:"completed"`
				} `json:"roots"`
			} `json:"packages"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal(mustRead(t, testsupport.ProjectPath("testdata", "phase41", "required-subjects.json")), &document); err != nil {
		t.Fatal(err)
	}
	required := map[phase42Subject][]string{}
	for _, task := range document.Tasks {
		for _, pkg := range task.Packages {
			for _, root := range pkg.Roots {
				subject := phase42Subject{pkg.Package, root.Name}
				for _, name := range root.Completed {
					if !slices.Contains(required[subject], name) {
						required[subject] = append(required[subject], name)
					}
				}
			}
		}
	}
	if len(required) == 0 {
		t.Fatal("required subjects are empty")
	}
	return required
}

func phase42LoadSources(t *testing.T) phase42Sources {
	t.Helper()
	m007 := mustRead(t, testsupport.ProjectPath("testdata", "receipts", "M007.manifest"))
	if got := fmt.Sprintf("%x", sha256.Sum256(m007)); got != phase42M007SHA256 {
		t.Fatalf("M007 manifest sha256=%s, want the frozen %s", got, phase42M007SHA256)
	}
	files := phase42ParseTestSources(t)
	cases, matrixNames := phase42NewCases(t, files)
	sources := phase42Sources{
		m007:       m007,
		programs:   phase42LedgerPrograms(t),
		newCases:   cases,
		required:   phase42RequiredSubjects(t),
		enumerated: map[phase42Subject]bool{},
		declared:   map[phase42Subject]bool{},
		excluded:   phase42Excluded,
		unlisted:   phase42UnlistedChildren(matrixNames),
		readFile: func(path string) ([]byte, error) {
			return os.ReadFile(testsupport.ProjectPath(filepath.FromSlash(path)))
		},
	}
	phases := regexp.MustCompile(`^TestPhase(39|40|41)([^0-9]|$)`)
	for subject := range files.declared {
		sources.declared[subject] = true
		if phases.MatchString(subject.name) {
			sources.enumerated[subject] = true
		}
	}
	return sources
}

func TestPhase42SubjectInventory(t *testing.T) {
	sources := phase42LoadSources(t)
	manifest := mustRead(t, testsupport.ProjectPath("testdata", "receipts", "M008.manifest"))

	requireProblem := func(t *testing.T, problems []string, want string) {
		t.Helper()
		for _, problem := range problems {
			if strings.HasPrefix(problem, want) {
				return
			}
		}
		t.Fatalf("comparator did not report %q; problems=%q", want, problems)
	}
	replace := func(t *testing.T, old, replacement string) []byte {
		t.Helper()
		mutated := strings.Replace(string(manifest), old, replacement, 1)
		if mutated == string(manifest) {
			t.Fatalf("mutation anchor %q not found", old)
		}
		return []byte(mutated)
	}
	appendRow := func(row string) []byte { return []byte(string(manifest) + row + "\n") }
	rejects := func(mutated func(*testing.T) []byte, want string) func(*testing.T) {
		return func(t *testing.T) {
			requireProblem(t, phase42InventoryProblems(sources, mutated(t)), want)
		}
	}
	line := func(old, replacement string) func(*testing.T) []byte {
		return func(t *testing.T) []byte { return replace(t, old, replacement) }
	}
	extra := func(row string) func(*testing.T) []byte {
		return func(*testing.T) []byte { return appendRow(row) }
	}

	const (
		wcEmptyCase  = "# case wc empty 0 @testdata/phase42/wc-empty.out -"
		cgenEvent    = "# event m008-cgen TestPhase27OutputExactLimit"
		programsTail = ",longest_line,wc\n"
		surfaceRoots = "# root m008-surface ./cmd/schway ^("
		reachedHead  = "# reached wc empty ./cmd/schway TestPhase41WCIndependentByteAnswers/"
		emptyNative  = reachedHead + "empty/native"
		otherNative  = "# reached wc one-byte ./cmd/schway TestPhase41WCIndependentByteAnswers/one-byte/native"
		emptyRow     = "wc empty ./cmd/schway TestPhase41WCIndependentByteAnswers/"
	)
	// reason rewrites the reason of one real exclusion.
	reason := func(value string) func(*testing.T) {
		return func(t *testing.T) {
			excluded := phase42Subject{phase42PackageCommand, "TestPhase40ProductDiagnosticReviewEvidence"}
			changed := sources
			changed.excluded = maps.Clone(sources.excluded)
			if _, ok := changed.excluded[excluded]; !ok {
				t.Fatalf("exclusion %s is gone", phase42SubjectName(excluded))
			}
			changed.excluded[excluded] = value
			requireProblem(t, phase42InventoryProblems(changed, manifest), "exclusion needs a one-line reason: "+phase42SubjectName(excluded))
		}
	}
	controls := map[string]func(*testing.T){
		"clean": func(t *testing.T) {
			if problems := phase42InventoryProblems(sources, manifest); len(problems) != 0 {
				t.Fatalf("M008 inventory differs from the source enumeration:\n%s", strings.Join(problems, "\n"))
			}
		},
		"missing-program":   rejects(line(programsTail, ",longest_line\n"), "missing program: wc"),
		"extra-program":     rejects(line(programsTail, ",longest_line,wc,phantom\n"), "extra program: phantom"),
		"duplicate-program": rejects(line(programsTail, ",longest_line,wc,wc\n"), "duplicate program: wc"),
		"missing-case":      rejects(line(wcEmptyCase+"\n", ""), "missing case: wc empty"),
		"extra-case":        rejects(extra("# case wc phantom 0 1 -"), "extra case: wc phantom"),
		"duplicate-case":    rejects(extra(wcEmptyCase), "duplicate case: wc empty"),
		"missing-root":      rejects(line("TestPhase41WCPublicTracer|", ""), "missing root: ./cmd/schway TestPhase41WCPublicTracer"),
		"extra-root":        rejects(line(surfaceRoots, surfaceRoots+"TestPhasePhantom|"), "extra root: ./cmd/schway TestPhasePhantom"),
		"duplicate-root":    rejects(line(surfaceRoots, surfaceRoots+"TestPhase41WCPublicTracer|"), "duplicate root: ./cmd/schway TestPhase41WCPublicTracer"),
		"missing-event":     rejects(line(cgenEvent+"\n", ""), "missing event: ./internal/compiler/cgen TestPhase27OutputExactLimit"),
		"extra-event": rejects(extra("# event m008-wc-public TestPhase41WCPublicTracer/phantom"),
			"extra event: ./cmd/schway TestPhase41WCPublicTracer/phantom"),
		"duplicate-event":       rejects(extra(cgenEvent), "duplicate event: ./internal/compiler/cgen TestPhase27OutputExactLimit"),
		"required-pair-missing": rejects(line("|TestPhase27OutputExactLimit|TestPhase27OutputCrossingWrite|TestPhase27OutputProductionLimit|TestPhase27OutputFailureStopsExecution", "|TestPhase27OutputCrossingWrite|TestPhase27OutputProductionLimit|TestPhase27OutputFailureStopsExecution"), "missing root: ./internal/compiler/cgen TestPhase27OutputExactLimit"),
		"required-pair-excluded": func(t *testing.T) {
			changed := sources
			changed.excluded = maps.Clone(sources.excluded)
			changed.excluded[phase42Subject{"./internal/compiler/cgen", "TestPhase27OutputExactLimit"}] = "not wanted"
			requireProblem(t, phase42InventoryProblems(changed, manifest), "required root excluded: ./internal/compiler/cgen TestPhase27OutputExactLimit")
		},
		"unlisted-root": func(t *testing.T) {
			changed := sources
			changed.enumerated = maps.Clone(sources.enumerated)
			changed.declared = maps.Clone(sources.declared)
			added := phase42Subject{phase42PackageCommand, "TestPhase41UnlistedPhantom"}
			changed.enumerated[added], changed.declared[added] = true, true
			requireProblem(t, phase42InventoryProblems(changed, manifest), "missing root: ./cmd/schway TestPhase41UnlistedPhantom")
		},
		"stale-exclusion": func(t *testing.T) {
			changed := sources
			changed.excluded = maps.Clone(sources.excluded)
			changed.excluded[phase42Subject{phase42PackageCommand, "TestPhase41GonePhantom"}] = "removed test"
			requireProblem(t, phase42InventoryProblems(changed, manifest), "stale exclusion: ./cmd/schway TestPhase41GonePhantom")
		},
		"excluded-and-selected": func(t *testing.T) {
			changed := sources
			changed.excluded = maps.Clone(sources.excluded)
			changed.excluded[phase42Subject{phase42PackageCommand, "TestPhase41WCCompatibilityDisclaimer"}] = "also excluded"
			requireProblem(t, phase42InventoryProblems(changed, manifest), "excluded root is also selected: ./cmd/schway TestPhase41WCCompatibilityDisclaimer")
		},
		"altered-case-exit":   rejects(line("# case wc maximum-plus-one 65 ", "# case wc maximum-plus-one 64 "), "altered case: wc maximum-plus-one"),
		"altered-case-stdout": rejects(line("# case longest_line max-file-size 0 65536 -", "# case longest_line max-file-size 0 65535 -"), "altered case: longest_line max-file-size"),
		"altered-case-stderr": rejects(line("# case longest_line cap-plus-one 65 - FileError.FileTooLarge", "# case longest_line cap-plus-one 65 - FileError.FileUnavailable"), "altered case: longest_line cap-plus-one"),
		"altered-expected-output-bytes": func(t *testing.T) {
			changed := sources
			changed.readFile = func(path string) ([]byte, error) {
				data, err := sources.readFile(path)
				if path == "testdata/phase42/wc-empty.out" {
					return []byte("0 0 0"), err
				}
				return data, err
			}
			requireProblem(t, phase42InventoryProblems(changed, manifest), "altered case: wc empty")
		},
		"missing-reached":   rejects(line(emptyNative+"\n", ""), "missing reached row: "+emptyRow+"empty/native"),
		"extra-reached":     rejects(extra(reachedHead+"phantom/native"), "extra reached row: "+emptyRow+"phantom/native"),
		"duplicate-reached": rejects(extra(emptyNative), "duplicate reached row: "+emptyRow+"empty/native"),
		// Two cases trade their native events, so every name and count still holds.
		"swapped-reached": rejects(func(t *testing.T) []byte {
			const marker = "# reached swap-marker"
			swapped := replace(t, emptyNative+"\n", marker+"\n")
			for _, step := range [][2]string{
				{otherNative + "\n", strings.Replace(otherNative, "one-byte/native", "empty/native", 1) + "\n"},
				{marker + "\n", reachedHead + "one-byte/native\n"},
			} {
				next := strings.Replace(string(swapped), step[0], step[1], 1)
				if next == string(swapped) {
					t.Fatalf("mutation anchor %q not found", step[0])
				}
				swapped = []byte(next)
			}
			return swapped
		}, "extra reached row: "+emptyRow+"one-byte/native"),
		"reached-not-an-event": func(t *testing.T) {
			changed := sources
			changed.newCases = append(slices.Clone(sources.newCases), phase42NewCase{program: "wc", key: "empty",
				answer: phase42Answer{stdout: "0 0 0\n"}, reached: []string{"TestPhasePhantom/native"}})
			requireProblem(t, phase42InventoryProblems(changed, manifest), "reached test is not an expected event: TestPhasePhantom/native")
		},
		"altered-inherited-case": rejects(line("# case checksum zero 0 65537 -", "# case checksum zero 0 65538 -"),
			"altered case: checksum zero differs from its inherited row"),
		"extra-control": rejects(line(",m008-inventory\n", ",m008-inventory,phantom\n"), "extra control: phantom"),
		"undeclared-root": func(t *testing.T) {
			changed := sources
			changed.declared = maps.Clone(sources.declared)
			delete(changed.declared, phase42Subject{phase42PackageCommand, "TestPhase41WCPublicTracer"})
			requireProblem(t, phase42InventoryProblems(changed, manifest), "root has no source declaration: ./cmd/schway TestPhase41WCPublicTracer")
		},
		"event-outside-pattern": rejects(extra("# event m008-wc-public TestPhasePhantom"),
			"event outside its control pattern: m008-wc-public TestPhasePhantom"),
		"blank-exclusion-reason":     reason(" "),
		"multiline-exclusion-reason": reason("first line\nsecond line"),
		// The binder accepts this row: its test reference is a real event.
		"extra-structured": rejects(extra("# structured phantom ./cmd/schway TestPhase41WCPublicTracer phantom=999"),
			"extra structured row: # structured phantom "),
		"split-programs": rejects(line(programsTail, ",longest_line\nprograms=wc\n"), "repeated programs line"),
		"split-controls": rejects(line(",m008-inventory\n", "\ncontrols=m008-inventory\n"), "repeated controls line"),
	}
	if len(controls) != len(phase42InventoryChildren) {
		t.Fatalf("inventory controls=%d, declared children=%d", len(controls), len(phase42InventoryChildren))
	}
	for _, name := range phase42InventoryChildren {
		control := controls[name]
		if control == nil {
			t.Fatalf("declared inventory child %q has no control", name)
		}
		t.Run(name, control)
	}
}
