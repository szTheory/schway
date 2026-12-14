package session_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/syntax"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

// Phase 30 pre-change byte-identity golden (D-15, plan 30-00). The golden at
// testdata/phase30/prechange-corpus.json was generated at the PLAN_BASE commit
// recorded in its revision field, before any module change. For every
// committed .schway under examples/ and testdata/, it pins SHA-256 of the
// CheckCommandFile result JSON, the core JSON, cgen.EmitApplication output (or
// error), Phase16ControlNativeC output (or error), the DebugMapCommandFile
// result JSON (or error), and the syntax.Format output.
//
// The evidence, explain and query routes stay single-file (D-22) on unchanged
// code paths. Their byte identity follows from unchanged core and C and is
// already pinned by TestPhase272AcceptedCorpusByteIdentity and
// TestPhase273ConformanceCorpusByteIdentity, so no evidence, explain or query
// field is recorded here (D-15 scope note, 2026-10-12).
//
// The golden is never regenerated after a production change in this phase.
//
// Only cgen.EmitApplication and session.Phase16ControlNativeC are called as
// emitters: the Phase 16 public-emitter inventory tracks every other public
// emitter call in test files too.

const phase30GoldenSchema = "phase30.prechange-corpus/1"
const (
	phase30DiagnosticFieldSet         = 2
	phase30ControlNativeCSuccessorSHA = "ffdaaf82e1fcd0137bd677f36085305c6c5f9049649f6c3345107ce72fd286a8"
	phase30Phase371LedgerSHA          = "2dd098ee0038f120d0670c3dd059b589834d610ebbc8f02b42f645e032235c78"
	phase30Phase371CensusSHA          = "518f32d2fcab58fce5719baf5d7248e3f032d48afc212bb535a463aa1a9c5f27"
)

// phase30PreChangeMinCorpus is the entry count observed when the golden was
// generated (walked files plus the one generated row); it keeps the walk from
// going inert.
const phase30PreChangeMinCorpus = 160

// phase30GeneratedOverWorkKey names the generated no-import row. It is not a
// path: it is built in a TempDir at write and compare time and never committed
// (D-27).
const phase30GeneratedOverWorkKey = "generated:phase30/no-import-over-work"

// phase30OverWorkFunctions and phase30OverWorkStatements size the generated
// source so session.Check reports check.work_limit while the source stays
// within syntax.MaxSourceBytes, syntax.MaxTokens and the per-file function cap.
// Counts only; no timing is pinned (D-28).
const (
	phase30OverWorkFunctions  = 400
	phase30OverWorkStatements = 10
)

// phase30NewCommittedPaths lists the only walked sources allowed to be absent
// from the golden: sources committed after the golden was generated.
var phase30NewCommittedPaths = map[string]bool{
	// 2026-10-12 (Phase 30, D-27): the adler32 module library and its CLI
	// entry are new committed examples added after the golden was generated;
	// the golden stays frozen (D-15).
	"examples/checksum/adler32.schway":     true,
	"examples/checksum/adler32_cli.schway": true,
	// 2026-10-12 (Phase 31, plan 31-01): the bounded file checksum entry.
	"examples/checksum/checksum.schway": true,
	// 2026-10-12 (Phase 31, plan 31-07): the second consumer of the library.
	"examples/checksum/adler_low.schway": true,
	// 2026-10-14 (Phase 35, plan 35-05): public bitwise runtime witness.
	"examples/bitwise.schway": true,
	// 2026-10-16 (Phase 37, plan 37-01): CRC32 module and low-byte witnesses.
	"examples/crc32/crc32.schway":   true,
	"examples/crc32/crc_low.schway": true,
	// 2026-10-16 (Phase 37, plan 37-09): shared CRC32 library source.
	"examples/crc32/lib/crc32.schway": true,
	// 2026-10-19 (Phase 39, plan 39-01): scalar longest_line entry and library.
	"examples/longest_line/longest_line.schway":     true,
	"examples/longest_line/lib/longest_line.schway": true,
	// 2026-10-20 (Phase 40, plan 40-04): the shared four-field scan module.
	"examples/longest_line/lib/scan.schway": true,
	// 2026-10-20 (Phase 41, plan 41-01, APP-19): the public wc sibling.
	"examples/longest_line/wc.schway": true,
	// 2026-10-14 (Phase 36, plan 36-06): repeated helper-call examples.
	"examples/helper_calls/crc_step.schway": true,
	"examples/helper_calls/importer.schway": true,
	"examples/helper_calls/public.schway":   true,
}

// phase30RetiredPaths lists frozen-golden paths that may be absent because the
// source was deliberately retired; observing one again is a failure.
var phase30RetiredPaths = map[string]bool{
	// 2026-10-12 (Phase 32, DX-19, D-06): retired path; may be absent; a failure if observed again. The golden stays frozen.
	"examples/checksum.schway": true,
}

// phase30FormatChanges maps a frozen golden path to its new format_sha256.
// 2026-10-12 (Phase 32, plan 32-01, D-10c): the var-body formatter fix changes format_sha256 for these frozen entries; the golden stays frozen (D-15).
var phase30FormatChanges = map[string]string{
	"examples/phase29/adler32_fixture.schway": "b2824fdd0f08960277fbc1a1d1670d373bb169f38c93995d0b60427e96c51ca3",
	"examples/phase29/byte_index_oob.schway":  "736a53528232a598ba5d5d51710e7bf824c80c8997cee56db4be357a82e9b6e4",
	"testdata/phase29/adler32_library.schway": "ec1f3a40c576cc19d47563b5e5e76ca2213de1ad35a578845da9169c94237a36",
}

type phase30PreChangeGolden struct {
	Schema   string                  `json:"schema"`
	Revision string                  `json:"revision"`
	Entries  []phase30PreChangeEntry `json:"entries"`
}

type phase30PreChangeEntry struct {
	Path            string `json:"path"`
	CheckSHA256     string `json:"check_sha256"`
	CoreSHA256      string `json:"core_sha256"`
	EmitApplication string `json:"emit_application"`
	ControlNativeC  string `json:"control_native_c"`
	DebugMap        string `json:"debug_map"`
	FormatSHA256    string `json:"format_sha256"`
}

type phase30DiagnosticFieldDelta struct {
	Field    string
	OldValue string
	NewValue string
}

type phase30DiagnosticSuccessor struct {
	Path         string
	SourceSHA256 string
	Fields       []phase30DiagnosticFieldDelta
}

// The original diagnostic successors remain bound to their source receipts.
// Phase40 adds only exact current diagnostic successors for unchanged invalid
// fixtures whose declaration expectation now names the admitted `record`
// keyword; the frozen Phase30 corpus is never rewritten.
var phase30DiagnosticSuccessors = []phase30DiagnosticSuccessor{
	{
		Path:         "testdata/distinctness/empty_file.schway",
		SourceSHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "b37e9b0d3f2409696e4ae793abf77f9809656b89608d60b8b3e5c1f56860b066", NewValue: "2573586eb07540699df90017bd0359e6571fa593ca5498b43c2845136f124bb8"},
			{Field: "debug_map", OldValue: "ce01026ac83a1a193242c873bdf9a2f928447c478aefa08d8f5aac1377db49b0", NewValue: "3089cc4f6c08ceb2e37747781800eecca665b010bdcaad956cf04d6ed9d9f1cc"},
		},
	},
	{
		Path:         "testdata/distinctness/stray_semicolon.schway",
		SourceSHA256: "790604cb6cbe849f792a944b1966a0ef524567b89068e3d55fadf4961df3b70c",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "3e5aabbccd3f03aa8c18df9354e4cc59ebd129eb2bc7746e23d8a5de42aa15e8", NewValue: "68cae9371eaca270e32621f6c3247c06fb2bcf7a4d4069a239007cea2f50e5cf"},
			{Field: "debug_map", OldValue: "d466d043f062a0a70c8f992d888958f6a878b56f8091fba16b95bfd75c85a384", NewValue: "b575a320799c039f3839f6d4197232fe7ff478264505b625c4e8e6215b96a12a"},
		},
	},
	{
		Path:         "testdata/phase1/malformed.schway",
		SourceSHA256: "309bd8935a51ecb20ffb7f028ef523be63c7e21342b35ed867983f38570e2e96",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "68d6464896c15cc9fd83d58560ab26469a66ca2f624a76a293c3cdae2b0c6f38", NewValue: "5d0de77ce1729fbfe17a22ff4339324e6c677ad1ebc608c713a7072e97cd9bae"},
			{Field: "debug_map", OldValue: "db185d2299c521b7903b4eb8788dd6b4272097ac2eb3a826f6b7fc4e49a37285", NewValue: "7b96fad67cece422fd70847661a88ff0241cb263338cbb4571ac940e8f2f3b5d"},
		},
	},
	{
		Path:         "testdata/phase19/literal_malformed.schway",
		SourceSHA256: "3dc93519d28272ba037adf9ef1fa1a213d5d4e6fdba23a8a80999bc78d39f8a6",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "c1160ccc39c0753f5fc172edbd1879e72e3e1263ee010455e83c77f0734f6add", NewValue: "c70e3af4fd58c523b82b4ccaea93295871fe084377f21f78ea7eba2dce74045c"},
			{Field: "debug_map", OldValue: "35cbe88c6b5791dcfa365dd898553ee57b5d261cfeee0982424c97c06fd206b9", NewValue: "9359ffac578c9ece6cd00cb7cb8edfa688e73e82ace2df97caa698d5fc02de7c"},
		},
	},
	{
		Path: "testdata/distinctness/arithmetic.schway", SourceSHA256: "35b94319ea028fc7799a25f59abb5011e2ba4e08d46220047eacc0ed0288769f",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "b083de00a7ae0ebb714a9769ec5220c4f79b4699080d846ae3533bea65df5cc5", NewValue: "752407f1d288d969a2abae3f6ba42e5dbebde52d80cbd994ebbde19067ecf1a7"},
			{Field: "debug_map", OldValue: "0110bd7a2aa2f1637da63d0b0856e7a3520b62a8461c9447de760725f16a2c61", NewValue: "c440197d81a69984b4a4919d58479d23dfc9c9ab2ac7eb8dcf937c672584933a"},
		},
	},
	{
		Path: "testdata/distinctness/for_range.schway", SourceSHA256: "b26aad797d36c0093093c8d35499528c6ac7b0f0d5bc9541373ef92c34b0948c",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "146aa1edc05ef932b46a10484a285742e0fcf29616b198340debeb91a8f4f5e9", NewValue: "7baf1f941901b39ceba98ec453db68074d0093727887945ee6bc217476fc8e0c"},
			{Field: "debug_map", OldValue: "993e1d1472a45416330255cf5fa5b90b05c5a674293538f310f188c19142ba11", NewValue: "d2fb9464918c868cae2e1c4267e65a9c69995d528c9d0e76c94130aa0c507b56"},
		},
	},
	{
		Path: "testdata/distinctness/lone_else.schway", SourceSHA256: "4a255ff3a559a9bd5ba03f1f4259e1b193e17a39c712e6898069044c49729779",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "b2dd30f40860d1b978f1cb682594cd0e6dc763e94ab8e313462aa92f3f0fb974", NewValue: "9380a9f5b5278dfe840cf45310d4d413ee7b8d6d222b5efb853ee49b0e07f958"},
			{Field: "debug_map", OldValue: "52e887a61b3ab0cb64a98746abd3109cbf8fe4798203fb4b70a7598e6a58449d", NewValue: "27e6ddc64eba7ba4fbbf15aacc2cc6fcdb49dacecd46c99efc05df1c51022a9a"},
		},
	},
	{
		Path: "testdata/distinctness/one_token_hard_case.schway", SourceSHA256: "bb4ae789ea529fca06c1e4939d7efc536aab40f7d56697903ed0fd52bf87bab4",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "77d8275bc32ff54e0c268aa1e62ce25b3186f1ebdb471fa278b74bac41e85bb1", NewValue: "30db232b35c484ccd2e88a9ab239452ee5a724429baee8534776564782af0fa3"},
			{Field: "debug_map", OldValue: "f67aeab1fc0630fcbbb102523967e95f062c6bb62f8c7040f2c08b58f314487c", NewValue: "d214ab5681d4f963847450fa2f5d93b9aee94570146cb82201dec887ce771477"},
		},
	},
	{
		Path: "testdata/distinctness/spiral_bare.schway", SourceSHA256: "40ab7e3966a43b3a74811c887605558f0b89c64b01e2ea785686dea6a12ae58e",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "ba5310c278badea04df7c0b5d886be37680a58bc90e26ca583bf941b2beb7599", NewValue: "1a9663ac03c05115117676fd598e438f984e838b44939ff37ed850d945b85170"},
			{Field: "debug_map", OldValue: "3298fa38aea0b3236b9494f09d9080de91cb1b74941f338be1dbfe2aa518af62", NewValue: "896094da5913090611eb6e7c2602374e3313eda3abe32e7ca22e766fee4d8328"},
		},
	},
	{
		Path: "testdata/distinctness/spiral_full.schway", SourceSHA256: "4836f82c2c300ea3929536f3714936c6241c09542f1a84eb2e25edbf526aec22",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "7f683b898d3ac79b762fa3661fb6b41b9f4ff2a2ecc3e0b6d27139fce9b225c8", NewValue: "c949e4f5ce7823acd4898ba672a3491294756318db2fd62939a981b63f63700f"},
			{Field: "debug_map", OldValue: "73269b7a7f5709a61c347122aade5b644652f53394e5fe3444443d2477219a09", NewValue: "35e083e5089d2a2dd9f28a367db9be980af296bb20d5d24bfc3fb85b458ad8c5"},
		},
	},
	{
		Path: "testdata/distinctness/spiral_narrow.schway", SourceSHA256: "89b474e36705bc3ba8969500866fb5b93f82594149de5ca0075edc46399b81bd",
		Fields: []phase30DiagnosticFieldDelta{
			{Field: "check_sha256", OldValue: "54e9e5e66f13fdbd4b61387faf6e6152a5566813f1e8e9ff339048ea0ae64317", NewValue: "c68571b6fd799eaa4b6c30da6662605e1b6334a10cfda6e3ba35415e844ae4b6"},
			{Field: "debug_map", OldValue: "30a7d320e8efc15daf7471c827fdab0791939a60d2ee8cccbf755ae74dbe0b9c", NewValue: "2cc89ecad7ad6300dfc4a3291bb4abb94c038bb65b0f31efe50755ba638ca76b"},
		},
	},
}

var phase30ExpectedDiagnosticPaths = map[string]bool{
	"testdata/distinctness/empty_file.schway":          true,
	"testdata/distinctness/stray_semicolon.schway":     true,
	"testdata/phase1/malformed.schway":                 true,
	"testdata/phase19/literal_malformed.schway":        true,
	"testdata/distinctness/arithmetic.schway":          true,
	"testdata/distinctness/for_range.schway":           true,
	"testdata/distinctness/lone_else.schway":           true,
	"testdata/distinctness/one_token_hard_case.schway": true,
	"testdata/distinctness/spiral_bare.schway":         true,
	"testdata/distinctness/spiral_full.schway":         true,
	"testdata/distinctness/spiral_narrow.schway":       true,
}

func phase30EntryField(entry phase30PreChangeEntry, field string) string {
	switch field {
	case "check_sha256":
		return entry.CheckSHA256
	case "debug_map":
		return entry.DebugMap
	default:
		return ""
	}
}

func phase30ValidDigest(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size
}

func phase30DiagnosticSuccessorProblems(golden phase30PreChangeGolden, observed []phase30PreChangeEntry, successors []phase30DiagnosticSuccessor) []string {
	var problems []string
	if len(successors) != len(phase30ExpectedDiagnosticPaths) {
		problems = append(problems, fmt.Sprintf("diagnostic successor table has %d paths, want %d", len(successors), len(phase30ExpectedDiagnosticPaths)))
	}
	goldenByPath := map[string]phase30PreChangeEntry{}
	for _, entry := range golden.Entries {
		goldenByPath[entry.Path] = entry
	}
	observedByPath := map[string]phase30PreChangeEntry{}
	observedCount := map[string]int{}
	for _, entry := range observed {
		observedCount[entry.Path]++
		observedByPath[entry.Path] = entry
	}
	for path := range phase30ExpectedDiagnosticPaths {
		if observedCount[path] != 1 {
			problems = append(problems, fmt.Sprintf("diagnostic source %s occurs %d times in observed entries, want 1", path, observedCount[path]))
		}
	}

	seenPaths := map[string]int{}
	for _, successor := range successors {
		seenPaths[successor.Path]++
		if !phase30ExpectedDiagnosticPaths[successor.Path] {
			problems = append(problems, successor.Path+": diagnostic successor has an unauthorized path")
			continue
		}
		if seenPaths[successor.Path] > 1 {
			problems = append(problems, successor.Path+": duplicate diagnostic successor path")
			continue
		}
		if !phase30ValidDigest(successor.SourceSHA256) {
			problems = append(problems, successor.Path+": diagnostic source SHA-256 is malformed")
		}
		source, err := os.ReadFile(testsupport.ProjectPath(filepath.FromSlash(successor.Path)))
		if err != nil {
			problems = append(problems, successor.Path+": read diagnostic source: "+err.Error())
		} else if phase30Hash(source) != successor.SourceSHA256 {
			problems = append(problems, successor.Path+": diagnostic source bytes changed")
		}
		old, hasOld := goldenByPath[successor.Path]
		current, hasCurrent := observedByPath[successor.Path]
		if !hasOld {
			problems = append(problems, successor.Path+": diagnostic source is absent from frozen golden")
		}
		if !hasCurrent {
			problems = append(problems, successor.Path+": diagnostic source is absent from observed entries")
		}
		if len(successor.Fields) != phase30DiagnosticFieldSet {
			problems = append(problems, fmt.Sprintf("%s: diagnostic successor has %d fields, want %d", successor.Path, len(successor.Fields), phase30DiagnosticFieldSet))
		}
		seenFields := map[string]int{}
		for _, delta := range successor.Fields {
			seenFields[delta.Field]++
			if delta.Field != "check_sha256" && delta.Field != "debug_map" {
				problems = append(problems, fmt.Sprintf("%s: unauthorized diagnostic field %q", successor.Path, delta.Field))
				continue
			}
			if seenFields[delta.Field] > 1 {
				problems = append(problems, fmt.Sprintf("%s: duplicate diagnostic field %q", successor.Path, delta.Field))
				continue
			}
			if !phase30ValidDigest(delta.OldValue) || !phase30ValidDigest(delta.NewValue) || delta.OldValue == delta.NewValue {
				problems = append(problems, fmt.Sprintf("%s: invalid old/new diagnostic values for %s", successor.Path, delta.Field))
			}
			if hasOld && phase30EntryField(old, delta.Field) != delta.OldValue {
				problems = append(problems, fmt.Sprintf("%s: %s old value is not the frozen golden value", successor.Path, delta.Field))
			}
			if hasCurrent && phase30EntryField(current, delta.Field) != delta.NewValue {
				problems = append(problems, fmt.Sprintf("%s: %s new value is not the observed value", successor.Path, delta.Field))
			}
		}
		for _, field := range []string{"check_sha256", "debug_map"} {
			if seenFields[field] != 1 {
				problems = append(problems, fmt.Sprintf("%s: missing diagnostic field %s", successor.Path, field))
			}
		}
	}
	for path := range phase30ExpectedDiagnosticPaths {
		if seenPaths[path] != 1 {
			problems = append(problems, fmt.Sprintf("%s: diagnostic successor occurs %d times, want 1", path, seenPaths[path]))
		}
	}
	return problems
}

func phase30GoldenPath() string {
	return testsupport.ProjectPath("testdata", "phase30", "prechange-corpus.json")
}

func phase30Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func phase30JSONHash(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return phase30Hash(encoded)
}

// phase30OverWorkNoImportSource builds the deterministic no-import source for
// the generated over-work row. Plan 30-08 reuses it to prove the debug-map
// route keeps its guard-free result.
func phase30OverWorkNoImportSource() []byte {
	var b strings.Builder
	b.WriteString("module examples.phase30.over_work\n\nexport {\n  fn main\n}\n\n")
	for i := 0; i < phase30OverWorkFunctions; i++ {
		fmt.Fprintf(&b, "fn f%d(n: U64) -> U64 {\n", i)
		for j := 0; j < phase30OverWorkStatements; j++ {
			fmt.Fprintf(&b, "  let v%d = n + %d\n", j, j)
		}
		b.WriteString("  n\n}\n\n")
	}
	b.WriteString("fn main(n: U64) -> U64 {\n  n\n}\n")
	return []byte(b.String())
}

// phase30DebugMapField records the DebugMapCommandFile result JSON hash, the
// verbatim error, or the recovered panic text. Some committed sources already
// panic inside debugmap.Build at PLAN_BASE; that behavior is part of the bytes
// plan 30-08 must not move, so it is pinned rather than hidden.
func phase30DebugMapField(t *testing.T, path string) (field string) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			field = fmt.Sprintf("panic: %v", recovered)
		}
	}()
	result, err := session.DebugMapCommandFile(path, "")
	if err != nil {
		return "error: " + err.Error()
	}
	return phase30JSONHash(t, result)
}

// phase30ObserveFile records the six pinned fields for one source file on disk.
func phase30ObserveFile(t *testing.T, key, path string) phase30PreChangeEntry {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := phase30PreChangeEntry{Path: key}

	checkResult, checkErr := session.CheckCommandFile(path)
	if checkErr != nil {
		entry.CheckSHA256 = "error: " + checkErr.Error()
	} else {
		entry.CheckSHA256 = phase30JSONHash(t, checkResult)
	}

	checked := session.Check(source)
	if len(checked.Diagnostics) != 0 {
		const skipped = "skipped: check diagnostics"
		entry.CoreSHA256 = skipped
		entry.EmitApplication = skipped
		entry.ControlNativeC = skipped
	} else {
		entry.CoreSHA256 = phase30JSONHash(t, checked.Program)
		if emitted, emitErr := cgen.EmitApplication(checked.Program); emitErr != nil {
			entry.EmitApplication = "error: " + emitErr.Error()
		} else {
			entry.EmitApplication = phase30Hash([]byte(emitted))
		}
		if emitted, emitErr := session.Phase16ControlNativeC(checked.Program, "phase30-prechange"); emitErr != nil {
			entry.ControlNativeC = "error: " + emitErr.Error()
		} else {
			entry.ControlNativeC = phase30Hash([]byte(emitted))
		}
	}

	entry.DebugMap = phase30DebugMapField(t, path)

	entry.FormatSHA256 = phase30Hash(syntax.Format(syntax.Parse(source).Tree))
	return entry
}

func phase30Observe(t *testing.T) []phase30PreChangeEntry {
	t.Helper()
	projectRoot := testsupport.ProjectPath(".")
	var entries []phase30PreChangeEntry
	for _, root := range []string{testsupport.ProjectPath("examples"), testsupport.ProjectPath("testdata")} {
		err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if info.IsDir() || !strings.HasSuffix(path, ".schway") {
				return nil
			}
			if info.Size() > int64(syntax.MaxSourceBytes) {
				return nil
			}
			relative, err := filepath.Rel(projectRoot, path)
			if err != nil {
				return err
			}
			entries = append(entries, phase30ObserveFile(t, filepath.ToSlash(relative), path))
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}

	generated := filepath.Join(t.TempDir(), "over_work.schway")
	source := phase30OverWorkNoImportSource()
	if len(source) > syntax.MaxSourceBytes {
		t.Fatalf("generated over-work source is %d bytes, over the %d byte limit", len(source), syntax.MaxSourceBytes)
	}
	if err := os.WriteFile(generated, source, 0o644); err != nil {
		t.Fatal(err)
	}
	checked := session.Check(source)
	encodedDiagnostics, err := json.Marshal(checked.Diagnostics)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encodedDiagnostics), "check.work_limit") {
		t.Fatalf("generated over-work source must report check.work_limit, got %s", encodedDiagnostics)
	}
	entries = append(entries, phase30ObserveFile(t, phase30GeneratedOverWorkKey, generated))

	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries
}

type phase30CByteEdit struct {
	Offset       int    `json:"offset"`
	BeforeBase64 string `json:"before_base64"`
	AfterBase64  string `json:"after_base64"`
	AnchorBase64 string `json:"anchor_base64"`
	AnchorOffset int    `json:"anchor_offset"`
	AnchorCount  int    `json:"anchor_count"`
}

type phase30CAmendment struct {
	Corpus       string             `json:"corpus"`
	Path         string             `json:"path"`
	Route        string             `json:"route"`
	SourceSHA256 string             `json:"source_sha256"`
	CoreSHA256   string             `json:"checked_core_sha256"`
	OldCSHA256   string             `json:"old_c_sha256"`
	Edits        []phase30CByteEdit `json:"edits"`
	NewCSHA256   string             `json:"expected_c_sha256"`
}

type phase30CensusRoute struct {
	Name          string `json:"route"`
	Outcome       string `json:"outcome"`
	CBase64       string `json:"c_base64"`
	CBytes        int    `json:"c_bytes"`
	CSHA256       string `json:"c_sha256"`
	FrozenOutcome string `json:"frozen_outcome"`
	FrozenCBase64 string `json:"frozen_c_base64"`
	FrozenCBytes  int    `json:"frozen_c_bytes"`
	FrozenCSHA256 string `json:"frozen_c_sha256"`
}

type phase30CensusEntry struct {
	Corpus      string               `json:"corpus"`
	Path        string               `json:"path"`
	SourceB64   string               `json:"source_base64"`
	SourceBytes int                  `json:"source_bytes"`
	SourceSHA   string               `json:"source_sha256"`
	CoreB64     string               `json:"checked_core_base64"`
	CoreBytes   int                  `json:"checked_core_bytes"`
	CoreSHA     string               `json:"checked_core_sha256"`
	Routes      []phase30CensusRoute `json:"routes"`
}

func phase30ValidateControlNativeCSuccessor(t *testing.T, golden phase30PreChangeGolden, observed []phase30PreChangeEntry) {
	t.Helper()
	const (
		path       = "examples/sum_to_n.schway"
		corpus     = "phase34"
		routeName  = "control_native_c"
		sourceSHA  = "6e3a5c992eb45a741ba17d55df3c378e681a7b151544d6625000cc23411f3aa6"
		coreSHA    = "b149a1761f25983ae17d817bc034bc03da8a3f12e5a699c236deb929a0055b36"
		oldCSHA    = "163eb1d42ad269797fb0ea95be9252c643fb495e1f10d4bba372979186bed02c"
		editOffset = 10977
		anchorSHA  = "ab9272e10d7e766a8a57afd6ed649119c0d19297ad0819c657e0ed219fdf675d"
	)
	ledgerRaw, err := os.ReadFile(testsupport.ProjectPath("testdata", "phase371", "compatibility-amendments.json"))
	if err != nil {
		t.Fatalf("read frozen Phase371 amendment ledger: %v", err)
	}
	if phase30Hash(ledgerRaw) != phase30Phase371LedgerSHA {
		t.Fatalf("Phase371 amendment ledger bytes changed: sha256=%s", phase30Hash(ledgerRaw))
	}
	var ledger struct {
		Schema  string              `json:"schema"`
		Entries []phase30CAmendment `json:"entries"`
	}
	if err := json.Unmarshal(ledgerRaw, &ledger); err != nil {
		t.Fatalf("decode frozen Phase371 amendment ledger: %v", err)
	}
	var amendment *phase30CAmendment
	for i := range ledger.Entries {
		entry := &ledger.Entries[i]
		if entry.Corpus == corpus && entry.Path == path && entry.Route == routeName {
			if amendment != nil {
				t.Fatalf("Phase371 ledger has duplicate %s/%s/%s rows", corpus, path, routeName)
			}
			amendment = entry
		}
	}
	if ledger.Schema != "phase371.compatibility-amendments/1" || amendment == nil {
		t.Fatalf("frozen Phase371 ledger lacks the exact %s/%s/%s amendment", corpus, path, routeName)
	}
	if amendment.SourceSHA256 != sourceSHA || amendment.CoreSHA256 != coreSHA || amendment.OldCSHA256 != oldCSHA || amendment.NewCSHA256 != phase30ControlNativeCSuccessorSHA || len(amendment.Edits) != 1 {
		t.Fatalf("Phase371 control_native_c amendment bindings changed: %+v", *amendment)
	}
	edit := amendment.Edits[0]
	before, beforeErr := base64.StdEncoding.DecodeString(edit.BeforeBase64)
	after, afterErr := base64.StdEncoding.DecodeString(edit.AfterBase64)
	anchor, anchorErr := base64.StdEncoding.DecodeString(edit.AnchorBase64)
	if beforeErr != nil || afterErr != nil || anchorErr != nil || edit.Offset != editOffset || edit.AnchorOffset != 2 || edit.AnchorCount != 1 || len(before) != 60 || len(after) != 1397 || len(anchor) != 81 || phase30Hash(anchor) != anchorSHA || bytes.Equal(before, after) {
		t.Fatal("Phase371 control_native_c exact byte edit metadata changed")
	}

	censusRaw, err := os.ReadFile(testsupport.ProjectPath("testdata", "phase371", "pre-emitter-census.json"))
	if err != nil {
		t.Fatalf("read frozen Phase371 pre-emitter census: %v", err)
	}
	if phase30Hash(censusRaw) != phase30Phase371CensusSHA {
		t.Fatalf("Phase371 pre-emitter census bytes changed: sha256=%s", phase30Hash(censusRaw))
	}
	var census struct {
		Entries []phase30CensusEntry `json:"entries"`
	}
	if err := json.Unmarshal(censusRaw, &census); err != nil {
		t.Fatalf("decode frozen Phase371 pre-emitter census: %v", err)
	}
	var censusEntry *phase30CensusEntry
	for i := range census.Entries {
		entry := &census.Entries[i]
		if entry.Corpus == corpus && entry.Path == path {
			if censusEntry != nil {
				t.Fatalf("Phase371 census has duplicate %s/%s rows", corpus, path)
			}
			censusEntry = entry
		}
	}
	if censusEntry == nil || censusEntry.SourceSHA != sourceSHA || censusEntry.CoreSHA != coreSHA {
		t.Fatal("Phase371 census source/core binding for sum_to_n changed")
	}
	oldC, err := base64.StdEncoding.DecodeString(censusEntryRoute(t, *censusEntry, routeName).CBase64)
	if err != nil {
		t.Fatalf("decode frozen Phase371 control_native_c bytes: %v", err)
	}
	route := censusEntryRoute(t, *censusEntry, routeName)
	if route.Outcome != "emitted" || route.FrozenOutcome != "emitted" || route.CBytes != len(oldC) || route.FrozenCBytes != len(oldC) || route.CSHA256 != oldCSHA || route.FrozenCSHA256 != oldCSHA || phase30Hash(oldC) != oldCSHA {
		t.Fatal("Phase371 census no longer binds the old control_native_c bytes")
	}
	frozenC, err := base64.StdEncoding.DecodeString(route.FrozenCBase64)
	if err != nil || !bytes.Equal(frozenC, oldC) {
		t.Fatal("Phase371 frozen control_native_c bytes differ from the old route bytes")
	}
	if bytes.Count(oldC, anchor) != 1 || edit.Offset < 0 || edit.Offset > len(oldC)-len(before) || edit.Offset-edit.AnchorOffset < 0 || !bytes.Equal(oldC[edit.Offset-edit.AnchorOffset:edit.Offset-edit.AnchorOffset+len(anchor)], anchor) || !bytes.Equal(oldC[edit.Offset:edit.Offset+len(before)], before) {
		t.Fatal("Phase371 control_native_c before bytes do not match the unique recorded anchor")
	}
	expectedC := append(append(append([]byte(nil), oldC[:edit.Offset]...), after...), oldC[edit.Offset+len(before):]...)
	if phase30Hash(expectedC) != phase30ControlNativeCSuccessorSHA {
		t.Fatal("Phase371 exact recorded control_native_c edit does not produce its expected successor hash")
	}

	source, err := os.ReadFile(testsupport.ProjectPath(filepath.FromSlash(path)))
	if err != nil || phase30Hash(source) != sourceSHA {
		t.Fatalf("current sum_to_n source does not match Phase371 binding: %v", err)
	}
	checked := session.Check(source)
	if len(checked.Diagnostics) != 0 {
		t.Fatalf("current sum_to_n check returned diagnostics: %v", checked.Diagnostics)
	}
	coreBytes, err := json.Marshal(checked.Program)
	if err != nil || phase30Hash(coreBytes) != coreSHA {
		t.Fatalf("current sum_to_n core does not match Phase371 binding: %v", err)
	}
	currentC, err := session.Phase16ControlNativeC(checked.Program, "phase34-prechange")
	if err != nil || !bytes.Equal([]byte(currentC), expectedC) {
		t.Fatalf("current sum_to_n control_native_c bytes do not match the recorded edit: %v", err)
	}

	var frozenRow, observedRow *phase30PreChangeEntry
	for i := range golden.Entries {
		if golden.Entries[i].Path == path {
			if frozenRow != nil {
				t.Fatal("Phase30 golden has duplicate sum_to_n rows")
			}
			frozenRow = &golden.Entries[i]
		}
	}
	for i := range observed {
		if observed[i].Path == path {
			if observedRow != nil {
				t.Fatal("Phase30 observation has duplicate sum_to_n rows")
			}
			observedRow = &observed[i]
		}
	}
	if frozenRow == nil || frozenRow.ControlNativeC != oldCSHA || observedRow == nil || observedRow.ControlNativeC != phase30ControlNativeCSuccessorSHA {
		t.Fatal("Phase30 sum_to_n control_native_c fields do not match the reused Phase371 old/new binding")
	}
}

func censusEntryRoute(t *testing.T, entry phase30CensusEntry, name string) phase30CensusRoute {
	t.Helper()
	var found *phase30CensusRoute
	for i := range entry.Routes {
		if entry.Routes[i].Name == name {
			if found != nil {
				t.Fatalf("Phase371 census has duplicate %s routes for %s", name, entry.Path)
			}
			found = &entry.Routes[i]
		}
	}
	if found == nil {
		t.Fatalf("Phase371 census route %s is missing for %s", name, entry.Path)
	}
	return *found
}

// phase30Compare reports every difference between the golden and the observed
// entries. An empty result means byte identity holds.
func phase30Compare(golden phase30PreChangeGolden, observed []phase30PreChangeEntry) []string {
	problems := phase30DiagnosticSuccessorProblems(golden, observed, phase30DiagnosticSuccessors)
	diagnosticSuccessors := map[string]string{}
	for _, successor := range phase30DiagnosticSuccessors {
		for _, field := range successor.Fields {
			diagnosticSuccessors[successor.Path+"\x00"+field.Field] = field.NewValue
		}
	}
	byPath := map[string]phase30PreChangeEntry{}
	for _, entry := range observed {
		byPath[entry.Path] = entry
	}
	goldenPaths := map[string]bool{}
	for _, want := range golden.Entries {
		goldenPaths[want.Path] = true
		got, ok := byPath[want.Path]
		if !ok {
			if phase30RetiredPaths[want.Path] {
				continue
			}
			if want.Path == phase30GeneratedOverWorkKey {
				problems = append(problems, want.Path+": generated row missing")
			} else {
				problems = append(problems, want.Path+": recorded at golden revision "+golden.Revision+" but no longer present")
			}
			continue
		}
		fields := []struct{ name, got, want string }{
			{"check_sha256", got.CheckSHA256, want.CheckSHA256},
			{"core_sha256", got.CoreSHA256, want.CoreSHA256},
			{"emit_application", got.EmitApplication, want.EmitApplication},
			{"control_native_c", got.ControlNativeC, want.ControlNativeC},
			{"debug_map", got.DebugMap, want.DebugMap},
			{"format_sha256", got.FormatSHA256, want.FormatSHA256},
		}
		for _, field := range fields {
			if successor, ok := diagnosticSuccessors[want.Path+"\x00"+field.name]; ok {
				field.want = successor
			}
			if want.Path == "examples/sum_to_n.schway" && field.name == "control_native_c" {
				field.want = phase30ControlNativeCSuccessorSHA
			}
			if field.name == "format_sha256" {
				if changed, ok := phase30FormatChanges[want.Path]; ok {
					if changed == want.FormatSHA256 {
						problems = append(problems, want.Path+": stale phase30FormatChanges entry equals the golden")
					}
					field.want = changed
				}
			}
			if field.got != field.want {
				problems = append(problems, fmt.Sprintf("%s: %s changed: got %q want %q", want.Path, field.name, field.got, field.want))
			}
		}
	}
	for _, entry := range observed {
		if phase30RetiredPaths[entry.Path] {
			problems = append(problems, entry.Path+": retired path observed again")
			continue
		}
		if !goldenPaths[entry.Path] && !phase30NewCommittedPaths[entry.Path] {
			problems = append(problems, entry.Path+": walked source is absent from the golden and not in the allow-list")
		}
	}
	return problems
}

func phase30LoadGolden(t *testing.T) phase30PreChangeGolden {
	t.Helper()
	raw, err := os.ReadFile(phase30GoldenPath())
	if err != nil {
		t.Fatal(err)
	}
	var golden phase30PreChangeGolden
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if golden.Schema != phase30GoldenSchema {
		t.Fatalf("golden schema %q, want %q", golden.Schema, phase30GoldenSchema)
	}
	return golden
}

func TestPhase30PreChangeGolden(t *testing.T) {
	observed := phase30Observe(t)
	if os.Getenv("SCHWAY_PHASE30_WRITE_GOLDEN") == "1" {
		// The revision is supplied by the caller (git rev-parse HEAD) rather
		// than spawned here, so this test never starts a subprocess.
		revision := strings.TrimSpace(os.Getenv("SCHWAY_PHASE30_GOLDEN_REVISION"))
		if revision == "" {
			t.Fatal("SCHWAY_PHASE30_GOLDEN_REVISION must name the commit the golden is generated at")
		}
		golden := phase30PreChangeGolden{Schema: phase30GoldenSchema, Revision: revision, Entries: observed}
		encoded, err := json.MarshalIndent(golden, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(phase30GoldenPath()), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(phase30GoldenPath(), append(encoded, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %d entries at %s", len(observed), golden.Revision)
		return
	}

	golden := phase30LoadGolden(t)
	if len(golden.Entries) < phase30PreChangeMinCorpus {
		t.Fatalf("golden has %d entries, want at least %d", len(golden.Entries), phase30PreChangeMinCorpus)
	}
	phase30ValidateControlNativeCSuccessor(t, golden, observed)
	for _, problem := range phase30Compare(golden, observed) {
		t.Error(problem)
	}
}

func TestPhase30PreChangeGoldenIsNotInert(t *testing.T) {
	golden := phase30LoadGolden(t)
	if len(golden.Entries) == 0 {
		t.Fatal("golden has no entries")
	}
	observed := phase30Observe(t)
	phase30ValidateControlNativeCSuccessor(t, golden, observed)
	if problems := phase30Compare(golden, observed); len(problems) != 0 {
		t.Fatalf("baseline comparison must be clean before the control: %v", problems)
	}

	mutated := phase30PreChangeGolden{Schema: golden.Schema, Revision: golden.Revision, Entries: append([]phase30PreChangeEntry(nil), golden.Entries...)}
	var target *phase30PreChangeEntry
	for i := range mutated.Entries {
		if !phase30RetiredPaths[mutated.Entries[i].Path] {
			target = &mutated.Entries[i]
			break
		}
	}
	flipped := []byte(target.CheckSHA256)
	if flipped[0] == '0' {
		flipped[0] = '1'
	} else {
		flipped[0] = '0'
	}
	target.CheckSHA256 = string(flipped)
	if problems := phase30Compare(mutated, observed); len(problems) == 0 {
		t.Fatal("flipping one recorded hash was not reported: the golden comparison is inert")
	}
	t.Run("diagnostic-successor-bindings", func(t *testing.T) {
		clone := func(source []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			copyRows := make([]phase30DiagnosticSuccessor, len(source))
			for i, row := range source {
				copyRows[i] = row
				copyRows[i].Fields = append([]phase30DiagnosticFieldDelta(nil), row.Fields...)
			}
			return copyRows
		}
		check := func(name, expected string, mutate func([]phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor) {
			t.Run(name, func(t *testing.T) {
				saved := phase30DiagnosticSuccessors
				phase30DiagnosticSuccessors = mutate(clone(saved))
				t.Cleanup(func() { phase30DiagnosticSuccessors = saved })
				for _, problem := range phase30Compare(golden, observed) {
					if strings.Contains(problem, expected) {
						return
					}
				}
				t.Fatalf("successor mutation %q was not rejected with %q", name, expected)
			})
		}
		check("wrong-path", "unauthorized path", func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			rows[0].Path = "testdata/phase1/not-the-recorded-file.schway"
			return rows
		})
		check("wrong-field", "unauthorized diagnostic field", func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			rows[0].Fields[0].Field = "core_sha256"
			return rows
		})
		check("wrong-source", "diagnostic source bytes changed", func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			rows[0].SourceSHA256 = strings.Repeat("0", 64)
			return rows
		})
		check("wrong-old-value", "old value is not the frozen golden value", func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			rows[0].Fields[0].OldValue = strings.Repeat("0", 64)
			return rows
		})
		check("wrong-new-value", "new value is not the observed value", func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			rows[0].Fields[0].NewValue = strings.Repeat("0", 64)
			return rows
		})
		check("removed-successor", fmt.Sprintf("diagnostic successor table has %d paths, want %d", len(phase30DiagnosticSuccessors)-1, len(phase30ExpectedDiagnosticPaths)), func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			return rows[1:]
		})
		check("duplicate-successor", "duplicate diagnostic successor path", func(rows []phase30DiagnosticSuccessor) []phase30DiagnosticSuccessor {
			return append(rows, rows[0])
		})
	})
	t.Run("unrelated-field-remains-pinned", func(t *testing.T) {
		changed := append([]phase30PreChangeEntry(nil), observed...)
		for i := range changed {
			if changed[i].Path == "examples/sum_to_n.schway" {
				changed[i].CoreSHA256 = strings.Repeat("0", 64)
				break
			}
		}
		for _, problem := range phase30Compare(golden, changed) {
			if strings.Contains(problem, "core_sha256 changed") {
				return
			}
		}
		t.Fatal("an unrelated core hash change was accepted by the narrow diagnostic and C successors")
	})

	t.Run("format-change-stale", func(t *testing.T) {
		saved := phase30FormatChanges
		t.Cleanup(func() { phase30FormatChanges = saved })
		stale := map[string]string{}
		for path, value := range saved {
			stale[path] = value
		}
		var target string
		for path := range saved {
			target = path
			break
		}
		for _, entry := range golden.Entries {
			if entry.Path == target {
				stale[target] = entry.FormatSHA256
			}
		}
		phase30FormatChanges = stale
		found := false
		for _, problem := range phase30Compare(golden, observed) {
			if strings.Contains(problem, "stale phase30FormatChanges entry") {
				found = true
			}
		}
		if !found {
			t.Fatal("a phase30FormatChanges entry equal to the golden was not reported stale")
		}
	})
	t.Run("retired-observed-again", func(t *testing.T) {
		again := append([]phase30PreChangeEntry(nil), observed...)
		again = append(again, phase30PreChangeEntry{Path: "examples/checksum.schway"})
		found := false
		for _, problem := range phase30Compare(golden, again) {
			if strings.Contains(problem, "retired path observed again") {
				found = true
			}
		}
		if !found {
			t.Fatal("a retired path observed again was not reported")
		}
	})
}
