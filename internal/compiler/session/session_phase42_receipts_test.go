package session_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

const (
	phase42FreezeSchema  = "schway.m008-freeze/1"
	phase42RunSchema     = "schway.m008-hosted-run/1"
	phase42ManifestPath  = "testdata/receipts/M008.manifest"
	phase42PhaseDir      = ".planning/phases/42-final-source-evidence"
	phase42RunID         = 9001
	phase42ModulePrefix  = "github.com/szTheory/schway/"
	phase42InheritedPath = "testdata/receipts/M007.manifest"
)

// phase42Manifest holds the rows a synthetic host log must answer. It is used
// only to build binder inputs; the inventory comparator has its own parser.
type phase42Manifest struct {
	programs string
	controls []string
	packages map[string]string
	events   map[string][]string
	cases    [][]string
}

func phase42ParseManifest(t *testing.T, data []byte) phase42Manifest {
	t.Helper()
	manifest := phase42Manifest{packages: map[string]string{}, events: map[string][]string{}}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		switch {
		case strings.HasPrefix(line, "programs="):
			manifest.programs = strings.TrimPrefix(line, "programs=")
		case strings.HasPrefix(line, "controls="):
			manifest.controls = strings.Split(strings.TrimPrefix(line, "controls="), ",")
		case strings.HasPrefix(line, "# root ") && len(fields) == 5:
			manifest.packages[fields[2]] = fields[3]
		case strings.HasPrefix(line, "# event ") && len(fields) == 4:
			manifest.events[fields[2]] = append(manifest.events[fields[2]], fields[3])
		case strings.HasPrefix(line, "# case ") && len(fields) >= 7:
			manifest.cases = append(manifest.cases, fields[2:])
		}
	}
	if manifest.programs == "" || len(manifest.controls) == 0 || len(manifest.cases) == 0 {
		t.Fatal("synthetic receipt input manifest is empty")
	}
	return manifest
}

func phase42SyntheticLog(host, head, digest string, manifest phase42Manifest) []byte {
	arch, target, goHost := "x86_64", "x86_64-pc-linux-gnu", "linux/amd64"
	if host == "macOS" {
		arch, target, goHost = "arm64", "arm64-apple-darwin", "darwin/arm64"
	}
	var log strings.Builder
	fmt.Fprintf(&log, "phase42 host identity host=%s run_id=%d attempt=1 arch=%s go=%s clang_target=%s headsha=%s codedigest=%s tree=clean\n", host, phase42RunID, arch, goHost, target, head, digest)
	log.WriteString("phase42 toolchain go=\"go version go1.24.0\" clang=\"clang version\"\n")
	for _, control := range manifest.controls {
		packageName := manifest.packages[control]
		importPath := phase42ModulePrefix + strings.TrimPrefix(packageName, "./")
		events := []string{fmt.Sprintf(`{"Action":"start","Package":%q}`, importPath)}
		var roots []string
		for _, name := range manifest.events[control] {
			for _, action := range []string{"run", "pass"} {
				events = append(events, fmt.Sprintf(`{"Action":%q,"Package":%q,"Test":%q}`, action, importPath, name))
			}
			if !strings.Contains(name, "/") {
				roots = append(roots, name)
			}
		}
		events = append(events, fmt.Sprintf(`{"Action":"pass","Package":%q}`, importPath))
		sort.Strings(roots)
		fmt.Fprintf(&log, "phase42-control-events-hex %s %s\n", control, hex.EncodeToString([]byte(strings.Join(events, "\n")+"\n")))
		fmt.Fprintf(&log, "phase42 control name=%s package=%s tests=%s status=pass\n", control, packageName, strings.Join(roots, " "))
	}
	for _, row := range manifest.cases {
		fmt.Fprintf(&log, "phase42 case program=%s input=%s expected_exit=%s actual_exit=%s stdout=exact stderr=exact status=pass\n", row[0], row[1], row[2], row[2])
	}
	fmt.Fprintf(&log, "phase42 host result host=%s codedigest=%s tree=clean cases=%d controls=%d programs=%s status=pass\n", host, digest, len(manifest.cases), len(manifest.controls), manifest.programs)
	return []byte(log.String())
}

func phase42PreparationRecord(kind, sourceSHA, digest, disposition string) []byte {
	return []byte(fmt.Sprintf("---\nphase: 42-final-source-evidence\nkind: %s\n---\n<!-- phase42-preparation/1 kind=%s source_sha=%s codedigest=%s disposition=%s -->\n", kind, kind, sourceSHA, digest, disposition))
}

// phase42NewBindingFixture builds a synthetic repository around the three given
// manifests, with a stub Go file in every package a root names so the binder can
// resolve it, plus the four M008 preparation records and matching host logs.
func phase42NewBindingFixture(t *testing.T, m006, m007, m008 []byte) phase38BindingFixture {
	t.Helper()
	root := t.TempDir()
	phase38Write(t, root, "go.mod", []byte("module github.com/szTheory/schway\n\ngo 1.24\n"))
	phase38Write(t, root, "cmd/probe.go", []byte("package main\n"))
	phase38Write(t, root, "internal/probe.go", []byte("package internal\n"))
	phase38Write(t, root, ".github/workflows/ci.yml", []byte("name: CI\n"))
	phase38Write(t, root, "README.md", []byte("synthetic repository\n"))
	manifest := phase42ParseManifest(t, m008)
	for _, packageName := range manifest.packages {
		relative := strings.TrimPrefix(packageName, "./")
		name := filepath.Base(relative)
		if strings.HasPrefix(relative, "cmd/") {
			name = "main"
		}
		phase38Write(t, root, relative+"/stub.go", []byte("package "+name+"\n"))
	}
	workspaceConfig := phase38GitBytes(t, testsupport.ProjectPath(), "show", "HEAD:.planning/config.json")
	phase38Write(t, root, ".planning/config.json", workspaceConfig)
	phase38Write(t, root, "testdata/receipts/M006.manifest", m006)
	phase38Write(t, root, phase42InheritedPath, m007)
	phase38Write(t, root, phase42ManifestPath, m008)
	for _, name := range []string{"scripts/codedigest.sh", "scripts/check-freeze.sh", "scripts/check-receipts.sh", "scripts/check-milestone-binding.sh"} {
		phase38Write(t, root, name, mustRead(t, testsupport.ProjectPath(filepath.FromSlash(name))))
	}
	phase32Git(t, root, "init", "-q")
	phase32Git(t, root, "add", "cmd", "internal", "go.mod", ".github", "scripts", "testdata", "README.md", ".planning/config.json")
	phase32Git(t, root, "commit", "-qm", "synthetic M008 preparation")
	phase38Write(t, root, ".planning/freeze-base.md", []byte("synthetic freeze base\n"))
	phase32Git(t, root, "add", ".planning/freeze-base.md")
	phase32Git(t, root, "commit", "-qm", "planning freeze base")
	head := phase32GateHead(t, root)
	digest := phase32ShDigest(t, root)

	preparation := make(map[string]phase38SourceLink, 4)
	for kind, record := range map[string]struct{ path, disposition string }{
		"review":     {phase42PhaseDir + "/42-PRE-FREEZE-REVIEW.md", "clear"},
		"security":   {phase42PhaseDir + "/42-PRE-FREEZE-SECURITY.md", "secured"},
		"validation": {phase42PhaseDir + "/42-VALIDATION.md", "focused"},
		"audit":      {".planning/M008-MILESTONE-AUDIT.md", "EVD-18-pending"},
	} {
		data := phase42PreparationRecord(kind, head, digest, record.disposition)
		phase38Write(t, root, record.path, data)
		preparation[kind] = phase38SourceLink{Path: record.path, SHA256: phase38SHA256(data), SourceSHA: head, CodeDigest: digest, Disposition: record.disposition}
	}
	manifestHash := sha256.Sum256(m008)
	configHash := sha256.Sum256(workspaceConfig)
	freeze := phase38FreezeFixture{
		Schema: phase42FreezeSchema, FreezeSHA: head, CodeDigest: digest,
		Manifest:        phase38ManifestIdentity{Path: phase42ManifestPath, SHA256: hex.EncodeToString(manifestHash[:])},
		WorkspaceConfig: phase38WorkspaceConfigIdentity{Path: ".planning/config.json", SHA256: hex.EncodeToString(configHash[:])},
		Repository:      "szTheory/schway", Destination: "refs/heads/phase26-validation", WorkflowPath: ".github/workflows/ci.yml",
		Inputs:      map[string]bool{"record_validation_corpus": false, "phase26_focused": false, "spike008_strict": false},
		Preparation: preparation,
	}
	linux := phase42SyntheticLog("Linux", head, digest, manifest)
	macos := phase42SyntheticLog("macOS", head, digest, manifest)
	expires := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	run := phase38RunFixture{
		Schema: phase42RunSchema, Repository: freeze.Repository, WorkflowPath: freeze.WorkflowPath,
		Event: "workflow_dispatch", RunID: phase42RunID, Attempt: 1,
		URL: "https://github.com/szTheory/schway/actions/runs/9001/attempts/1",
		Ref: freeze.Destination, HeadSHA: head, Status: "completed", Conclusion: "success",
		Jobs: []phase38JobFixture{
			{ID: 11, Name: "checks (ubuntu-latest)", Conclusion: "success", Steps: map[string]string{"full": "success", "race": "success"}},
			{ID: 12, Name: "checks (macos-latest)", Conclusion: "success", Steps: map[string]string{"full": "success", "race": "success"}},
			{ID: 13, Name: "current evidence aggregate (ubuntu-latest)", Conclusion: "success"},
			{ID: 14, Name: "current evidence aggregate (macos-latest)", Conclusion: "success"},
		},
		Artifacts: []phase38ArtifactFixture{
			{Name: "phase42-receipt-ubuntu-latest-" + head + "-9001-1", ID: 21, ArchiveDigest: "sha256:" + strings.Repeat("e", 64), ExpiresAt: expires, RunID: phase42RunID, Attempt: 1},
			{Name: "phase42-receipt-macos-latest-" + head + "-9001-1", ID: 22, ArchiveDigest: "sha256:" + strings.Repeat("f", 64), ExpiresAt: expires, RunID: phase42RunID, Attempt: 1},
		},
		Logs: []phase38LogFixture{
			{ArtifactID: 21, Host: "Linux", Path: phase42PhaseDir + "/42-HOST-UBUNTU.log"},
			{ArtifactID: 22, Host: "macOS", Path: phase42PhaseDir + "/42-HOST-MACOS.log"},
		},
	}
	for i, data := range [][]byte{linux, macos} {
		run.Logs[i].Bytes, run.Logs[i].SHA256 = int64(len(data)), phase38SHA256(data)
	}
	fixture := phase38BindingFixture{
		root: root, digest: digest,
		freezePath: phase42PhaseDir + "/42-FREEZE.json",
		runPath:    phase42PhaseDir + "/42-HOST-RUN.json",
		linuxPath:  phase42PhaseDir + "/42-HOST-UBUNTU.log",
		macosPath:  phase42PhaseDir + "/42-HOST-MACOS.log",
		freeze:     freeze, run: run, linuxLog: linux, macosLog: macos,
	}
	phase38WriteJSON(t, root, fixture.freezePath, freeze)
	return fixture
}

// phase42SmallManifests is the smallest superset chain: one inherited subject
// per milestone and one new two-engine wc subject in M008.
func phase42SmallManifests() (m006, m007, m008 []byte) {
	m006 = []byte("label=phase32\nprograms=crc32\ncontrols=smoke\n# case crc32 check 0 3421780262 -\n")
	inherited := "# case crc32 check 0 3421780262 -\n" +
		"# root smoke ./cmd/schway ^TestSmoke$\n" +
		"# event smoke TestSmoke\n" +
		"# reached crc32 check ./cmd/schway TestSmoke\n"
	m007 = []byte("label=phase38\nprograms=crc32\ncontrols=smoke\n" + inherited)
	m008 = []byte("label=phase42\nprograms=crc32,wc\ncontrols=smoke,m008-wc-public,m008-inventory\n" + inherited +
		"# root m008-wc-public ./cmd/schway ^TestSmokeWC$\n" +
		"# event m008-wc-public TestSmokeWC\n" +
		"# event m008-wc-public TestSmokeWC/empty/interpreter\n" +
		"# event m008-wc-public TestSmokeWC/empty/native\n" +
		"# case wc empty 0 @testdata/phase42/wc-empty.out -\n" +
		"# reached wc empty ./cmd/schway TestSmokeWC/empty/interpreter\n" +
		"# reached wc empty ./cmd/schway TestSmokeWC/empty/native\n" +
		"# root m008-inventory ./internal/compiler/session ^TestPhase42SubjectInventory$\n" +
		"# event m008-inventory TestPhase42SubjectInventory\n" +
		"# event m008-inventory TestPhase42SubjectInventory/clean\n")
	return m006, m007, m008
}

// phase42Bind runs binder run mode against the fixture's own freeze record.
func phase42Bind(t *testing.T, fixture phase38BindingFixture, run phase38RunFixture) phase33CommandResult {
	t.Helper()
	phase38WriteJSON(t, fixture.root, fixture.freezePath, fixture.freeze)
	return phase38RunBinding(t, fixture, run, fixture.linuxLog, fixture.macosLog)
}

func phase42RequireRefusal(t *testing.T, got phase33CommandResult, mode, reason string) {
	t.Helper()
	want := "phase42 " + mode + ": status=fail reason=" + reason
	if got.exit == 0 || !strings.Contains(got.stdout+got.stderr, want) {
		t.Fatalf("wanted refusal %q, got exit=%d stdout=%q stderr=%q", want, got.exit, got.stdout, got.stderr)
	}
}

func TestPhase42ReceiptTracer(t *testing.T) {
	for _, name := range []string{"M006.manifest", "M007.manifest", "M008.manifest"} {
		if _, err := os.Stat(testsupport.ProjectPath("testdata", "receipts", name)); err != nil {
			t.Fatal(err)
		}
	}
	m006, m007, m008 := phase42SmallManifests()
	fixture := phase42NewBindingFixture(t, m006, m007, m008)

	freeze := phase38RunFreeze(t, fixture, fixture.freeze)
	if freeze.exit != 0 || !strings.Contains(freeze.stdout, "phase42 freeze-preflight: status=pass") {
		t.Fatalf("M008 freeze was refused: %#v", freeze)
	}
	bound := phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog)
	if bound.exit != 0 || !strings.Contains(bound.stdout, "phase42 binding: status=pass") {
		t.Fatalf("M008 receipt was not bound: %#v", bound)
	}

	wrong := fixture.freeze
	wrong.Manifest = phase38ManifestIdentity{Path: phase42InheritedPath, SHA256: phase38SHA256(m007)}
	phase42RequireRefusal(t, phase38RunFreeze(t, fixture, wrong), "freeze-preflight", "manifest_identity")
}

// phase42RealManifests returns the committed M006, M007 and M008 manifests.
func phase42RealManifests(t *testing.T) (m006, m007, m008 []byte) {
	t.Helper()
	read := func(name string) []byte {
		return mustRead(t, testsupport.ProjectPath("testdata", "receipts", name))
	}
	return read("M006.manifest"), read("M007.manifest"), read("M008.manifest")
}

// phase42WithoutLine removes exactly one manifest line.
func phase42WithoutLine(t *testing.T, manifest []byte, line string) []byte {
	t.Helper()
	full := []byte("\n" + line + "\n")
	if bytes.Count(manifest, full) != 1 {
		t.Fatalf("manifest line %q occurs %d times, want one", line, bytes.Count(manifest, full))
	}
	return bytes.Replace(manifest, full, []byte("\n"), 1)
}

// phase42WithoutControl removes one control from controls= together with its
// root and event rows, leaving a self-consistent smaller manifest.
func phase42WithoutControl(t *testing.T, manifest []byte, control string) []byte {
	t.Helper()
	var kept []string
	removed := 0
	for _, line := range strings.Split(string(manifest), "\n") {
		if strings.HasPrefix(line, "# root "+control+" ") || strings.HasPrefix(line, "# event "+control+" ") {
			removed++
			continue
		}
		if names, ok := strings.CutPrefix(line, "controls="); ok {
			list := strings.Split(names, ",")
			list = slices.DeleteFunc(list, func(name string) bool { return name == control })
			line = "controls=" + strings.Join(list, ",")
		}
		kept = append(kept, line)
	}
	if removed == 0 {
		t.Fatalf("manifest has no rows for control %q", control)
	}
	return []byte(strings.Join(kept, "\n"))
}

func TestPhase42BindingControls(t *testing.T) {
	m006, m007, m008 := phase42RealManifests(t)
	fixture := phase42NewBindingFixture(t, m006, m007, m008)
	requirePass := func(t *testing.T, got phase33CommandResult, marker string) {
		t.Helper()
		if got.exit != 0 || !strings.Contains(got.stdout, marker) {
			t.Fatalf("wanted %q, got exit=%d stdout=%q stderr=%q", marker, got.exit, got.stdout, got.stderr)
		}
	}

	// Freeze mode never reads the manifest inventory, so only run mode shows
	// that the binder accepts the real manifest.
	t.Run("real-manifest", func(t *testing.T) {
		requirePass(t, phase38RunFreeze(t, fixture, fixture.freeze), "phase42 freeze-preflight: status=pass")
		requirePass(t, phase42Bind(t, fixture, fixture.run), "phase42 binding: status=pass")
	})

	t.Run("m007-freeze-naming-m008-manifest", func(t *testing.T) {
		freeze := fixture.freeze
		freeze.Schema = "schway.m007-freeze/1"
		got := phase38RunFreeze(t, fixture, freeze)
		if got.exit == 0 || !strings.Contains(got.stderr, "phase38 freeze-preflight: status=fail reason=manifest_identity") {
			t.Fatalf("M007 profile accepted the M008 manifest: %#v", got)
		}
	})
	t.Run("m008-freeze-naming-m007-manifest", func(t *testing.T) {
		freeze := fixture.freeze
		freeze.Manifest = phase38ManifestIdentity{Path: phase42InheritedPath, SHA256: phase38SHA256(m007)}
		phase42RequireRefusal(t, phase38RunFreeze(t, fixture, freeze), "freeze-preflight", "manifest_identity")
	})

	for _, tc := range []struct {
		name, reason string
		mutate       func(*phase38RunFixture)
	}{
		{"m007-run-schema", "run_schema", func(run *phase38RunFixture) { run.Schema = "schway.m007-hosted-run/1" }},
		{"m007-artifact-names", "required_artifacts", func(run *phase38RunFixture) {
			for i := range run.Artifacts {
				run.Artifacts[i].Name = strings.Replace(run.Artifacts[i].Name, "phase42-receipt-", "phase38-receipt-", 1)
			}
		}},
		{"mixed-attempt", "mixed_attempt", func(run *phase38RunFixture) { run.Artifacts[0].Attempt++ }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := phase38CloneRun(t, fixture.run)
			tc.mutate(&run)
			phase42RequireRefusal(t, phase42Bind(t, fixture, run), "binding", tc.reason)
		})
	}

	t.Run("altered-log-bytes", func(t *testing.T) {
		requirePass(t, phase42Bind(t, fixture, fixture.run), "phase42 binding: status=pass")
		altered := bytes.Clone(fixture.linuxLog)
		altered[0] = 'x'
		phase38Write(t, fixture.root, fixture.linuxPath, altered)
		phase42RequireRefusal(t, phase38RunBindingFromFiles(t, fixture), "binding", "log_bytes_mismatch")
	})

	t.Run("stale-preparation", func(t *testing.T) {
		freeze := fixture.freeze
		freeze.Preparation = maps.Clone(fixture.freeze.Preparation)
		link := freeze.Preparation["review"]
		link.SourceSHA = strings.Repeat("1", 40)
		freeze.Preparation["review"] = link
		phase42RequireRefusal(t, phase38RunFreeze(t, fixture, freeze), "freeze-preflight", "preparation_stale")
	})

	// Each mutated manifest gets its own repository, so its digest, hashes and
	// logs are consistent and only the named rule can refuse it.
	const (
		wcReached          = "# reached wc empty ./cmd/schway TestPhase41WCIndependentByteAnswers/empty/native"
		longestLineReached = "# reached longest_line empty ./cmd/schway TestPhase40LongestLineSharedScanPublicMatrix/empty/interpreter"
	)
	for _, tc := range []struct {
		name, reason string
		mutate       func(t *testing.T) []byte
	}{
		{"changed-inherited-case-row", "inherited_manifest_changed", func(t *testing.T) []byte {
			return bytes.Replace(m008, []byte("\n# case checksum zero 0 65537 -\n"), []byte("\n# case checksum zero 0 65538 -\n"), 1)
		}},
		{"removed-inherited-reached-row", "inherited_manifest_changed", func(t *testing.T) []byte {
			return phase42WithoutLine(t, m008, "# reached crc32 empty ./cmd/schway TestPhase37PublicFileMatrix/empty/crc32/native")
		}},
		{"removed-inherited-event-row", "inherited_manifest_changed", func(t *testing.T) []byte {
			return phase42WithoutLine(t, m008, "# event crc-public TestPhase37PublicFileMatrix/empty/crc32/native")
		}},
		// The wider pattern still admits every event, so only the inherited
		// comparison can refuse it.
		{"widened-inherited-root-row", "inherited_manifest_changed", func(t *testing.T) []byte {
			return bytes.Replace(m008, []byte("^TestPhase32GuideCleanCheckout$\n"), []byte("^TestPhase32GuideCleanCheckout.*$\n"), 1)
		}},
		{"removed-inherited-structured-row", "inherited_manifest_changed", func(t *testing.T) []byte {
			return phase42WithoutLine(t, m008, "# structured bitwise-locked ./cmd/schway TestPhase35PublicConformanceWitness/interpreter/locked-264 TestPhase35PublicConformanceWitness/native/locked-264 value=264")
		}},
		{"wc-one-engine-unreached", "reached_inventory", func(t *testing.T) []byte { return phase42WithoutLine(t, m008, wcReached) }},
		{"longest-line-one-engine-unreached", "reached_inventory", func(t *testing.T) []byte { return phase42WithoutLine(t, m008, longestLineReached) }},
		// The binder itself must refuse a set that never ran the comparator.
		{"inventory-control-removed", "control_inventory", func(t *testing.T) []byte { return phase42WithoutControl(t, m008, "m008-inventory") }},
		{"inventory-root-event-removed", "control_inventory", func(t *testing.T) []byte {
			return phase42WithoutLine(t, m008, "# event m008-inventory TestPhase42SubjectInventory")
		}},
		{"inventory-clean-event-removed", "control_inventory", func(t *testing.T) []byte {
			return phase42WithoutLine(t, m008, "# event m008-inventory TestPhase42SubjectInventory/clean")
		}},
		{"inventory-run-by-another-package", "control_inventory", func(t *testing.T) []byte {
			return bytes.Replace(m008, []byte("\n# root m008-inventory ./internal/compiler/session "), []byte("\n# root m008-inventory ./cmd/schway "), 1)
		}},
		{"inherited-set-relabelled", "control_inventory", func(t *testing.T) []byte {
			return bytes.Replace(m007, []byte("label=phase38\n"), []byte("label=phase42\n"), 1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mutated := tc.mutate(t)
			if bytes.Equal(mutated, m008) {
				t.Fatal("manifest mutation did not apply")
			}
			changed := phase42NewBindingFixture(t, m006, m007, mutated)
			phase42RequireRefusal(t, phase42Bind(t, changed, changed.run), "binding", tc.reason)
		})
	}

	t.Run("final-mode", func(t *testing.T) {
		final := phase42NewBindingFixture(t, m006, m007, m008)
		run := final.run
		run.IngestBaseSHA = final.freeze.FreezeSHA
		phase38Write(t, final.root, ".planning/ingest.md", []byte("planning-only\n"))
		phase32Git(t, final.root, "add", ".planning/ingest.md")
		phase32Git(t, final.root, "commit", "-qm", "planning-only descendant")
		requirePass(t, phase38RunFinal(t, final, run), "phase42 final: status=pass candidate="+phase32GateHead(t, final.root))

		phase38Write(t, final.root, "README.md", []byte("committed documentation\n"))
		phase32Git(t, final.root, "add", "README.md")
		phase32Git(t, final.root, "commit", "-qm", "documentation outside planning")
		phase42RequireRefusal(t, phase38RunFinal(t, final, run), "final", "final_nonplanning_change")
	})
}

// phase42WorkflowProblems reports missing M008 producer, upload and full-suite
// timeout wiring.
func phase42WorkflowProblems(workflow string) []string {
	start := strings.Index(workflow, "\n  evidence-aggregate:\n")
	end := strings.Index(workflow, "\n  phase26-focused:\n")
	checks := strings.Index(workflow, "\n  checks:\n")
	if checks < 0 || start < checks || end < start {
		return []string{"job boundaries not found"}
	}
	var problems []string
	if !strings.Contains(workflow[checks:start], "\n      - run: go test ./...\n        env: {GOFLAGS: -timeout=20m}\n") {
		problems = append(problems, "full-suite step lacks its 20 minute per-package timeout")
	}
	job := workflow[start:end]
	block := func(name string) (string, int) {
		at := strings.Index(job, "\n      - name: "+name+"\n")
		if at < 0 {
			problems = append(problems, "step not found: "+name)
			return "", at
		}
		step := job[at+1:]
		if next := strings.Index(step[1:], "\n      - "); next >= 0 {
			step = step[:next+1]
		}
		return step + "\n", at
	}
	previous := strings.Index(job, "- name: Upload M007 host receipt")
	producer, producerAt := block("scripts/verify-phase32.sh M008")
	upload, uploadAt := block("Upload M008 host receipt")
	following := strings.Index(job, "- name: scripts/verify-phase24.sh")
	if previous < 0 || producerAt < previous || uploadAt < producerAt || following < uploadAt {
		problems = append(problems, "M008 steps must follow the M007 upload, produce then upload, before the Phase 24 gate")
	}
	for _, want := range []string{
		"        shell: bash\n",
		"          PHASE42_RUN_ID: ${{ github.run_id }}\n",
		"          PHASE42_RUN_ATTEMPT: ${{ github.run_attempt }}\n",
		"          set -o pipefail\n",
		"          mkdir -p \"$RUNNER_TEMP/phase42\"\n",
		"          sh scripts/verify-phase32.sh --milestone M008 2>&1 | tee \"$RUNNER_TEMP/phase42/receipt-${{ matrix.os }}-${{ github.run_id }}-${{ github.run_attempt }}.log\"\n",
	} {
		if !strings.Contains(producer, want) {
			problems = append(problems, "M008 producer step lacks "+strings.TrimSpace(want))
		}
	}
	for _, want := range []string{
		"        if: ${{ always() }}\n",
		"        uses: actions/upload-artifact@v4\n",
		"          name: phase42-receipt-${{ matrix.os }}-${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}\n",
		"          path: ${{ runner.temp }}/phase42/receipt-${{ matrix.os }}-${{ github.run_id }}-${{ github.run_attempt }}.log\n",
		"          if-no-files-found: error\n",
		"          retention-days: 14\n",
	} {
		if !strings.Contains(upload, want) {
			problems = append(problems, "M008 upload step lacks "+strings.TrimSpace(want))
		}
	}
	return problems
}

func TestPhase42WorkflowControls(t *testing.T) {
	workflow := string(mustRead(t, testsupport.ProjectPath(".github", "workflows", "ci.yml")))
	if problems := phase42WorkflowProblems(workflow); len(problems) != 0 {
		t.Fatalf("M008 CI wiring problems: %v", problems)
	}
	for _, tc := range []struct{ name, anchor, want string }{
		{"producer-step", "      - name: scripts/verify-phase32.sh M008\n", "step not found: scripts/verify-phase32.sh M008"},
		{"producer-pipefail", "          mkdir -p \"$RUNNER_TEMP/phase42\"\n", "M008 producer step lacks mkdir"},
		{"upload-step", "      - name: Upload M008 host receipt\n", "step not found: Upload M008 host receipt"},
		{"upload-name", "          name: phase42-receipt-${{ matrix.os }}-${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}\n", "M008 upload step lacks name:"},
		{"full-suite-timeout", "        env: {GOFLAGS: -timeout=20m}\n", "full-suite step lacks"},
	} {
		t.Run("armed-"+tc.name, func(t *testing.T) {
			mutated := strings.Replace(workflow, tc.anchor, "", 1)
			if mutated == workflow {
				t.Fatal("control did not mutate the workflow")
			}
			if problems := strings.Join(phase42WorkflowProblems(mutated), ";"); !strings.Contains(problems, tc.want) {
				t.Fatalf("armed control not detected: %q", problems)
			}
		})
	}
}
