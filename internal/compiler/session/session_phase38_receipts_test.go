package session_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func TestPhase38ReceiptTracer(t *testing.T) {
	cli := testsupport.BuildCLI(t)
	work := t.TempDir()
	input := filepath.Join(work, "check.bin")
	if err := os.WriteFile(input, []byte("123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, engine := range []string{"interpreter", "native"} {
		t.Run(engine, func(t *testing.T) {
			args := []string{"run", "--engine=" + engine, testsupport.ProjectPath("examples", "crc32", "crc32.schway")}
			if engine == "native" {
				args = append(args, "--manifest", testsupport.ProjectPath("examples", "crc32", "file_bytes.bindings.json"))
			}
			args = append(args, "--", input)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, cli, args...)
			cmd.Dir = work
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if ctx.Err() != nil {
				t.Fatalf("CRC public route exceeded its deadline: %v", ctx.Err())
			}
			if err != nil {
				t.Fatalf("CRC public route failed: %v; stderr=%q", err, stderr.String())
			}
			if stdout.String() != "3421780262\n" || stderr.Len() != 0 {
				t.Fatalf("CRC tuple = (stdout=%q, stderr=%q), want (3421780262 newline, empty)", stdout.String(), stderr.String())
			}
		})
	}

	t.Run("bounded-public-probe", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "sh", testsupport.ProjectPath("scripts", "verify-phase32.sh"), "--milestone", "M007", "--probe", "crc32/check")
		cmd.Dir = testsupport.ProjectPath()
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); ctx.Err() != nil {
			t.Fatalf("bounded receipt probe exceeded its deadline: %v", ctx.Err())
		} else if err != nil {
			t.Fatalf("bounded receipt probe failed: %v; stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "phase38 probe result status=pass") || strings.Contains(stdout.String(), "phase38 host result") {
			t.Fatalf("probe output did not have its bounded marker: %q", stdout.String())
		}
	})

	t.Run("synthetic-two-host-binding-and-revisions", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		got := phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog)
		if got.exit != 0 || !strings.Contains(got.stdout, "phase38 binding: status=pass") {
			t.Fatalf("valid synthetic receipt was not bound: exit=%d stdout=%q stderr=%q", got.exit, got.stdout, got.stderr)
		}

		wrongRun := fixture.run
		wrongRun.HeadSHA = strings.Repeat("1", 40)
		got = phase38RunBinding(t, fixture, wrongRun, fixture.linuxLog, fixture.macosLog)
		phase38RequireRefusal(t, got, "wrong_revision")

		for _, host := range []string{"Linux", "macOS"} {
			logs := map[string][]byte{"Linux": fixture.linuxLog, "macOS": fixture.macosLog}
			mutated := bytes.Replace(logs[host], []byte("headsha="+fixture.freeze.FreezeSHA), []byte("headsha="+strings.Repeat("2", 40)), 1)
			if bytes.Equal(mutated, logs[host]) {
				t.Fatalf("could not mutate %s log headsha", host)
			}
			if host == "Linux" {
				got = phase38RunBinding(t, fixture, fixture.run, mutated, fixture.macosLog)
			} else {
				got = phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, mutated)
			}
			phase38RequireRefusal(t, got, "wrong_revision")
		}
	})

	t.Run("probe-is-not-a-host-receipt", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		probe := []byte("phase38 probe result status=pass\n")
		got := phase38RunBinding(t, fixture, fixture.run, probe, probe)
		phase38RequireRefusal(t, got, "probe_not_full_receipt")
	})
}

func TestPhase38ManifestConsumerBindings(t *testing.T) {
	manifest, err := os.ReadFile(testsupport.ProjectPath("testdata", "receipts", "M007.manifest"))
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(testsupport.ProjectPath("testdata", "receipts", "M006.manifest"))
	if err != nil {
		t.Fatal(err)
	}
	actualOld := make([]string, 0, 39)
	actualCases := make([]string, 0, 106)
	caseKeys := map[string]bool{}
	for _, line := range strings.Split(string(manifest), "\n") {
		if strings.HasPrefix(line, "# case ") {
			actualCases = append(actualCases, line)
			fields := strings.Fields(line)
			if len(fields) < 4 {
				t.Errorf("malformed manifest case row: %s", line)
			} else {
				key := fields[2] + "/" + fields[3]
				if caseKeys[key] {
					t.Errorf("duplicate manifest case identity: %s", key)
				}
				caseKeys[key] = true
			}
			if !strings.HasPrefix(line, "# case crc32 ") && !strings.HasPrefix(line, "# case crc_low ") && !strings.HasPrefix(line, "# case helper_") {
				actualOld = append(actualOld, line)
			}
		}
	}
	wantOld := make([]string, 0, 39)
	for _, line := range strings.Split(string(old), "\n") {
		if strings.HasPrefix(line, "# case ") {
			wantOld = append(wantOld, line)
		}
	}
	if !reflect.DeepEqual(actualOld, wantOld) || len(wantOld) != 39 {
		t.Fatalf("M007 inherited M006 case rows differ: actual=%d want=%d", len(actualOld), len(wantOld))
	}
	if len(actualCases) != 106 || len(caseKeys) != 106 {
		t.Fatalf("M007 distinct case inventory = %d rows / %d keys, want 106 / 106", len(actualCases), len(caseKeys))
	}
	lines := map[string]int{}
	for _, line := range strings.Split(string(manifest), "\n") {
		if line != "" {
			lines[line]++
		}
	}
	rootPackages := map[string]string{}
	eventNames := map[string]map[string]bool{}
	for _, line := range strings.Split(string(manifest), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 5 && fields[0] == "#" && fields[1] == "root" {
			control := fields[2]
			if _, exists := rootPackages[control]; exists {
				t.Errorf("manifest control %s has multiple registered source roots", control)
			}
			rootPackages[control] = fields[3]
		}
		if len(fields) >= 4 && fields[0] == "#" && fields[1] == "event" {
			control, name := fields[2], fields[3]
			if eventNames[control] == nil {
				eventNames[control] = map[string]bool{}
			}
			eventNames[control][name] = true
		}
	}
	controls := make([]string, 0, len(eventNames))
	for control := range eventNames {
		controls = append(controls, control)
	}
	sort.Strings(controls)
	// A slash inside one T.Run name does not create an intermediate testing.T.
	// Keep these source-confirmed compound names atomic in the event inventory.
	compoundNamePrefixes := map[string]map[string]bool{
		"crc-public": {},
		"bitwise-public": {
			"TestPhase35PublicConformanceWitness/interpreter": true,
			"TestPhase35PublicConformanceWitness/native":      true,
		},
		"bitwise-shift": {
			"TestPhase35ShiftAdmission/accepted": true,
		},
		"phase371-session": {
			"TestPhase371DefectReasonUTF8Admission/source": true,
			"TestPhase371DefectReasonUTF8Admission/valid":  true,
		},
	}
	crcConsumers, err := testsupport.CRC32Consumers()
	if err != nil {
		t.Fatal(err)
	}
	// phase37RunDirectNULControls creates one compound T.Run per dispatch,
	// unlike the nested case/consumer/engine runs for ordinary file inputs.
	for _, consumer := range crcConsumers {
		prefix := "TestPhase37PublicFileMatrix/nul-direct-dispatch/" + consumer.ID
		compoundNamePrefixes["crc-public"][prefix] = true
		for _, engine := range []string{"interpreter", "native"} {
			compoundNamePrefixes["crc-public"][prefix+"/"+engine] = true
		}
	}
	for _, control := range controls {
		names := eventNames[control]
		packageName, registered := rootPackages[control]
		if !registered {
			t.Errorf("manifest event control %s has no registered source package", control)
			continue
		}
		missingAncestors := map[string]bool{}
		for name := range names {
			parts := strings.Split(name, "/")
			for i := 1; i < len(parts); i++ {
				ancestor := strings.Join(parts[:i], "/")
				if !names[ancestor] && !compoundNamePrefixes[control][ancestor] {
					missingAncestors[ancestor] = true
				}
			}
		}
		ancestors := make([]string, 0, len(missingAncestors))
		for ancestor := range missingAncestors {
			ancestors = append(ancestors, ancestor)
		}
		sort.Strings(ancestors)
		for _, ancestor := range ancestors {
			t.Errorf("manifest control %s package %s is missing ancestor event %s", control, packageName, ancestor)
		}
		for prefix := range compoundNamePrefixes[control] {
			if names[prefix] {
				t.Errorf("manifest control %s package %s split compound T.Run name into ancestor event %s", control, packageName, prefix)
			}
			hasChild := false
			for name := range names {
				if strings.HasPrefix(name, prefix+"/") {
					hasChild = true
					break
				}
			}
			if !hasChild {
				t.Errorf("manifest control %s package %s has no compound T.Run event below %s", control, packageName, prefix)
			}
		}
	}
	// Independently close the entire C-generation name tree. A partial source
	// projection cannot detect phantom siblings elsewhere in the inventory.
	if err := phase38CgenEventInventoryError(manifest); err != nil {
		t.Fatal(err)
	}
	const countedRoot = "TestPhase371CountedDefectReasonBytes"
	withoutNoCall := make([]string, 0)
	for _, line := range strings.Split(string(manifest), "\n") {
		if !strings.HasPrefix(line, "# event phase371-cgen TestPhase371NoCallScalarDefectNativeConformance") {
			withoutNoCall = append(withoutNoCall, line)
		}
	}
	for _, control := range []struct {
		name string
		data []byte
	}{
		{"phantom-direct-lane", append(append([]byte(nil), manifest...), []byte("\n# event phase371-cgen "+countedRoot+"/O0\n")...)},
		{"missing-subtree", []byte(strings.Join(withoutNoCall, "\n"))},
		{"duplicate-row", append(append([]byte(nil), manifest...), []byte("\n# event phase371-cgen "+countedRoot+"/no_call/ascii/O0\n")...)},
	} {
		if err := phase38CgenEventInventoryError(control.data); err == nil {
			t.Errorf("independent C-generation event contract accepted %s", control.name)
		}
	}
	// Compare the inexpensive compound-name branch to actual source events;
	// inventory self-consistency cannot establish which parents T.Run emits.
	_, nulSourceNames := phase38CaptureGoJSON(t, "./cmd/schway", "^TestPhase37PublicFileMatrix$/^nul-direct-dispatch$")
	var nulManifestNames []string
	for name := range eventNames["crc-public"] {
		if name == "TestPhase37PublicFileMatrix" || name == "TestPhase37PublicFileMatrix/nul-direct-dispatch" || strings.HasPrefix(name, "TestPhase37PublicFileMatrix/nul-direct-dispatch/") {
			nulManifestNames = append(nulManifestNames, name)
		}
	}
	sort.Strings(nulManifestNames)
	sort.Strings(nulSourceNames)
	if !reflect.DeepEqual(nulManifestNames, nulSourceNames) {
		t.Fatalf("crc-public NUL manifest events differ from source Go JSON: manifest=%v source=%v", nulManifestNames, nulSourceNames)
	}
	// One optimization lane is sufficient to expose a wholly omitted child
	// subtree without running the counted-reason/native optimization parents.
	const noCallRoot = "TestPhase371NoCallScalarDefectNativeConformance"
	_, noCallSourceNames := phase38CaptureGoJSON(t, "./internal/compiler/cgen", "^"+noCallRoot+"$/^O0$")
	var noCallManifestNames []string
	for name := range eventNames["phase371-cgen"] {
		if name == noCallRoot || name == noCallRoot+"/O0" {
			noCallManifestNames = append(noCallManifestNames, name)
		}
	}
	sort.Strings(noCallManifestNames)
	sort.Strings(noCallSourceNames)
	if !reflect.DeepEqual(noCallManifestNames, noCallSourceNames) {
		t.Fatalf("phase371-cgen no-call O0 manifest events differ from source Go JSON: manifest=%v source=%v", noCallManifestNames, noCallSourceNames)
	}
	for _, lane := range []string{"O0", "O3", "O3-LTO"} {
		if lines["# event phase371-cgen "+noCallRoot+"/"+lane] != 1 {
			t.Errorf("manifest must bind the declared no-call native lane exactly once: %s/%s", noCallRoot, lane)
		}
	}
	// One counted-reason leaf establishes the real witness/reason/lane nesting.
	// The parent also executes its unconditional sanitizer and application checks;
	// the whole optimization matrix remains a hosted obligation.
	_, countedSourceNames := phase38CaptureGoJSON(t, "./internal/compiler/cgen", "^"+countedRoot+"$/^no_call$/^ascii$/^O0$")
	countedWant := []string{countedRoot, countedRoot + "/no_call", countedRoot + "/no_call/ascii", countedRoot + "/no_call/ascii/O0"}
	sort.Strings(countedSourceNames)
	sort.Strings(countedWant)
	if !reflect.DeepEqual(countedSourceNames, countedWant) {
		t.Fatalf("counted-reason source nesting differs from the independent contract: source=%v want=%v", countedSourceNames, countedWant)
	}
	for _, source := range []struct{ control, packageName, pattern string }{
		{"route-audit", "./cmd/schway", "^TestPhase32PublicRouteAudit$"},
		{"receipt-rules", "./internal/compiler/session", "^TestPhase32ReceiptLivingClaims$"},
		{"phase371-executionpeer", "./internal/compiler/executionpeer", "^(TestPhase371LegacyDefectClosesAllActiveFrames|TestPhase371DefectTerminalControls|TestPhase371ForeignFailureOpFailAttribution|TestPhase371ForeignFailureAttributionControls)$"},
		{"phase371-session", "./internal/compiler/session", "^(TestPhase371DefectReasonUTF8Admission|TestPhase371PreEmitterRouteCensus|TestPhase371CompatibilityAmendmentControls)$"},
	} {
		_, sourceNames := phase38CaptureGoJSON(t, source.packageName, source.pattern)
		manifestNames := phase38ManifestEventNames(manifest, source.control)
		sort.Strings(sourceNames)
		sort.Strings(manifestNames)
		if !reflect.DeepEqual(manifestNames, sourceNames) {
			t.Fatalf("%s manifest events differ from source Go JSON: manifest=%v source=%v", source.control, manifestNames, sourceNames)
		}
	}
	for _, consumer := range []string{"crc32", "crc_low"} {
		cases, err := testsupport.CRC32CaseMatrix()
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range cases {
			if row.Kind == "direct-argument" {
				continue
			}
			want := row.Expected[consumer]
			program := consumer
			caseLine := fmt.Sprintf("# case %s %s %d %s %s", program, row.ID, want.Exit, phase38ManifestField(want.Stdout), phase38ManifestField(want.Stderr))
			if lines[caseLine] != 1 {
				t.Errorf("manifest does not bind fixture tuple exactly once: %s", caseLine)
			}
			for _, engine := range []string{"native", "interpreter"} {
				name := fmt.Sprintf("TestPhase37PublicFileMatrix/%s/%s/%s", row.ID, consumer, engine)
				line := fmt.Sprintf("# reached %s %s ./cmd/schway %s", program, row.ID, name)
				if lines[line] != 1 {
					t.Errorf("manifest is missing reached case binding: %s", line)
				}
			}
		}
	}
	helper := phase36ReadHelperValues(t)
	for _, row := range helper.Cases {
		program := "helper_inline"
		if row.Source == "crc_step.schway" {
			program = "helper_crc_step"
		} else if row.Source == "importer.schway" {
			program = "helper_importer"
		}
		caseLine := fmt.Sprintf("# case %s %s %d %s %s", program, row.Case, row.ExpectedExit, phase38ManifestField(row.ExpectedStdout), phase38ManifestField(row.ExpectedStderr))
		if lines[caseLine] != 1 {
			t.Errorf("helper fixture tuple is not inventoried exactly once: %s", caseLine)
		}
		line := fmt.Sprintf("# reached %s %s ./internal/compiler/session TestPhase36HelperAnswersAndDefects/%s", program, row.Case, row.Case)
		if lines[line] != 1 {
			t.Errorf("helper fixture consumer binding is missing: %s", line)
		}
	}
	for _, record := range []string{
		"# structured public-helper ./cmd/schway TestPhase36PublicHelperConformance/interpreter TestPhase36PublicHelperConformance/native value=1994146192 calls=2 returns=3 resources=0",
		"# structured bitwise-locked ./cmd/schway TestPhase35PublicConformanceWitness/interpreter/locked-264 TestPhase35PublicConformanceWitness/native/locked-264 value=264",
		"# structured bitwise-alternate ./cmd/schway TestPhase35PublicConformanceWitness/interpreter/alternate-8 TestPhase35PublicConformanceWitness/native/alternate-8 value=8",
		"# root bitwise-optimization ./internal/compiler/session ^TestPhase35BitwiseOptimizationMatrix$",
		"# structured bitwise-optimization-locked ./internal/compiler/session TestPhase35BitwiseOptimizationMatrix/locked-association/O0 TestPhase35BitwiseOptimizationMatrix/locked-association/O3 TestPhase35BitwiseOptimizationMatrix/locked-association/O3-flto value=264",
		"# structured bitwise-optimization-alternate ./internal/compiler/session TestPhase35BitwiseOptimizationMatrix/alternate-final-mask-association/O0 TestPhase35BitwiseOptimizationMatrix/alternate-final-mask-association/O3 TestPhase35BitwiseOptimizationMatrix/alternate-final-mask-association/O3-flto value=8",
		"# event codedigest TestPhase32CodeDigest/sh-equals-go",
		"# event codedigest TestPhase32CodeDigest/subdirectory-equals-root",
		"# event codedigest TestPhase32CodeDigest/empty-listing-refused",
		"# event codedigest TestPhase32CodeDigest/armed-code-edit",
		"# event codedigest TestPhase32CodeDigest/md-edit-ignored",
		"# event codedigest TestPhase32CodeDigest/planning-edit-ignored",
	} {
		if strings.HasPrefix(record, "# structured ") && lines[record] != 1 {
			t.Errorf("manifest structured witness is missing: %s", record)
		} else if strings.HasPrefix(record, "# event ") && lines[record] != 1 {
			t.Errorf("manifest control descendant is missing: %s", record)
		}
	}
	if !strings.Contains(string(manifest), "controls=guide,route-audit,codedigest,receipt-rules,crc-public,helper-answers,helper-optimization,public-helper,bitwise-public,bitwise-optimization,") {
		t.Fatal("manifest controls omit the named Phase 35 optimization matrix")
	}
	for _, vector := range phase35ReadValueVectors(t).Cases {
		for _, suffix := range []string{"", "/O0", "/O3", "/O3-flto"} {
			record := "# event bitwise-optimization TestPhase35BitwiseOptimizationMatrix/" + vector.Name + suffix
			if lines[record] != 1 {
				t.Errorf("bitwise optimization event inventory is incomplete: %s", record)
			}
		}
	}
}

func TestPhase38ProducerInventoryControls(t *testing.T) {
	t.Run("actual-go-json-package-lifecycle-through-binding", func(t *testing.T) {
		raw, names := phase38CaptureGoJSON(t, "./internal/compiler/session", "^TestPhase32CodeDigest$")
		realFixture := phase38NewBindingFixtureForControl(t, "codedigest", "./internal/compiler/session", "^TestPhase32CodeDigest$", names, raw)
		got := phase38RunBinding(t, realFixture, realFixture.run, realFixture.linuxLog, realFixture.macosLog)
		if got.exit != 0 || !strings.Contains(got.stdout, "phase38 binding: status=pass") {
			t.Fatalf("binding parser rejected real go-test-json package lifecycle: exit=%d stdout=%q stderr=%q", got.exit, got.stdout, got.stderr)
		}

		wrongPackage := phase38MutateGoJSONPackage(t, raw, names)
		wrongFixture := phase38NewBindingFixtureForControl(t, "codedigest", "./internal/compiler/session", "^TestPhase32CodeDigest$", names, wrongPackage)
		phase38RequireRefusal(t, phase38RunBinding(t, wrongFixture, wrongFixture.run, wrongFixture.linuxLog, wrongFixture.macosLog), "control_event_inventory")
	})

	t.Run("actual-route-audit-json-capture-and-binding", func(t *testing.T) {
		env := phase38EnvWith(os.Environ(), "GOCACHE", "/tmp/ai-lang-verification-gocache")
		env = phase38EnvWith(env, "PHASE38_TEST_CONTROL_CAPTURE", "route-audit")
		env = phase38EnvWith(env, "PHASE38_RUN_ID", "9001")
		env = phase38EnvWith(env, "PHASE38_RUN_ATTEMPT", "1")
		produced := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", env, "--milestone", "M007")
		if produced.exit != 0 || !strings.Contains(produced.stdout, "phase38 control name=route-audit package=./cmd/schway") {
			t.Fatalf("producer's bounded route-audit JSON capture failed: exit=%d stdout=%q stderr=%q", produced.exit, produced.stdout, produced.stderr)
		}
		producerJSON, producerNames := phase38CaptureProducerOutput(t, produced.stdout, "route-audit")
		realJSON, realNames := phase38CaptureGoJSON(t, "./cmd/schway", "^TestPhase32PublicRouteAudit$")
		if !reflect.DeepEqual(producerNames, realNames) {
			t.Fatalf("route-audit producer and source Go JSON names differ: producer=%v source=%v", producerNames, realNames)
		}
		producerSignatures := phase38GoJSONRunPassSignatures(t, producerJSON)
		sourceSignatures := phase38GoJSONRunPassSignatures(t, realJSON)
		sort.Strings(producerSignatures)
		sort.Strings(sourceSignatures)
		if !reflect.DeepEqual(producerSignatures, sourceSignatures) {
			t.Fatalf("route-audit producer run/pass events differ from bounded source Go JSON: producer=%v source=%v", producerSignatures, sourceSignatures)
		}

		fixture := phase38NewBindingFixtureForControl(t, "route-audit", "./cmd/schway", "^TestPhase32PublicRouteAudit$", realNames, producerJSON)
		valid := phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog)
		if valid.exit != 0 || !strings.Contains(valid.stdout, "phase38 binding: status=pass") {
			t.Fatalf("binding parser rejected the real route-audit producer events: exit=%d stdout=%q stderr=%q", valid.exit, valid.stdout, valid.stderr)
		}

		missing := phase38MutateGoJSONTestEvent(t, producerJSON, "TestPhase32PublicRouteAudit/programs-line-drift", "run", "")
		missing = phase38MutateGoJSONTestEvent(t, missing, "TestPhase32PublicRouteAudit/programs-line-drift", "pass", "")
		missingFixture := phase38NewBindingFixtureForControl(t, "route-audit", "./cmd/schway", "^TestPhase32PublicRouteAudit$", realNames, missing)
		phase38RequireRefusal(t, phase38RunBinding(t, missingFixture, missingFixture.run, missingFixture.linuxLog, missingFixture.macosLog), "control_event_incomplete")

		skipped := phase38MutateGoJSONTestEvent(t, producerJSON, "TestPhase32PublicRouteAudit/programs-line-drift", "run", "skip")
		skippedFixture := phase38NewBindingFixtureForControl(t, "route-audit", "./cmd/schway", "^TestPhase32PublicRouteAudit$", realNames, skipped)
		phase38RequireRefusal(t, phase38RunBinding(t, skippedFixture, skippedFixture.run, skippedFixture.linuxLog, skippedFixture.macosLog), "control_test_skipped")

		runMutatedProducer := func(raw []byte) phase33CommandResult {
			mutationEnv := phase38ProducerJSONMutationEnv(t, raw)
			mutationEnv = phase38EnvWith(mutationEnv, "PHASE38_TEST_CONTROL_CAPTURE", "route-audit")
			mutationEnv = phase38EnvWith(mutationEnv, "PHASE38_RUN_ID", "9001")
			mutationEnv = phase38EnvWith(mutationEnv, "PHASE38_RUN_ATTEMPT", "1")
			return phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", mutationEnv, "--milestone", "M007")
		}
		missingProducer := runMutatedProducer(missing)
		if missingProducer.exit == 0 || !strings.Contains(missingProducer.stdout+missingProducer.stderr, "missing or partial required event in route-audit") ||
			!strings.Contains(missingProducer.stdout+missingProducer.stderr, "control_inventory_failed") {
			t.Fatalf("producer accepted missing route-audit child events: exit=%d stdout=%q stderr=%q", missingProducer.exit, missingProducer.stdout, missingProducer.stderr)
		}
		skippedProducer := runMutatedProducer(skipped)
		if skippedProducer.exit == 0 || !strings.Contains(skippedProducer.stdout+skippedProducer.stderr, "required test skipped: TestPhase32PublicRouteAudit/programs-line-drift") ||
			!strings.Contains(skippedProducer.stdout+skippedProducer.stderr, "control_inventory_failed") {
			t.Fatalf("producer accepted a skipped route-audit child: exit=%d stdout=%q stderr=%q", skippedProducer.exit, skippedProducer.stdout, skippedProducer.stderr)
		}
	})

	t.Run("go-unavailable", func(t *testing.T) {
		shPath, err := exec.LookPath("sh")
		if err != nil {
			t.Fatalf("resolve sh for private PATH: %v", err)
		}
		shPath, err = filepath.EvalSymlinks(shPath)
		if err != nil {
			t.Fatalf("resolve sh target: %v", err)
		}
		privateBin := filepath.Join(t.TempDir(), "bin")
		if err := os.Mkdir(privateBin, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(shPath, filepath.Join(privateBin, "sh")); err != nil {
			t.Fatalf("install private sh: %v", err)
		}
		privateEnv := []string{"PATH=" + privateBin}
		probe, err := testsupport.RunCLIErr(context.Background(), shPath, privateEnv, "-c", "command -v go")
		if err != nil {
			t.Fatalf("bounded command-v go probe infrastructure failed: %v", err)
		}
		if probe.Exit == 0 {
			t.Fatal("private PATH unexpectedly resolves go")
		}
		got := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", privateEnv, "--milestone", "M007", "--probe", "crc32/check")
		if got.exit == 0 || !strings.Contains(got.stdout+got.stderr, "unavailable_tool_go") || strings.Contains(got.stdout+got.stderr, "unavailable_tool_sh") {
			t.Fatalf("sh-only PATH did not reach the unavailable-Go refusal: exit=%d stdout=%q stderr=%q", got.exit, got.stdout, got.stderr)
		}
	})

	t.Run("go-available", func(t *testing.T) {
		goPath, err := exec.LookPath("go")
		if err != nil {
			t.Fatalf("resolve real go executable: %v", err)
		}
		goPath, err = filepath.EvalSymlinks(goPath)
		if err != nil {
			t.Fatalf("resolve real go target: %v", err)
		}
		if info, err := os.Stat(goPath); err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
			t.Fatalf("resolved go is not an executable regular file: path=%q info=%v err=%v", goPath, info, err)
		}
		env := phase38EnvWith(os.Environ(), "GOCACHE", "/tmp/ai-lang-verification-gocache")
		got := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", env, "--milestone", "M007", "--probe", "crc32/check")
		if got.exit != 0 || !strings.Contains(got.stdout, "phase38 probe result status=pass") || strings.Contains(got.stdout+got.stderr, "unavailable_tool_go") {
			t.Fatalf("real-Go bounded probe did not reach success: exit=%d stdout=%q stderr=%q", got.exit, got.stdout, got.stderr)
		}
	})

	t.Run("inventory-protocol-controls", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		valid := phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog)
		if valid.exit != 0 || !strings.Contains(valid.stdout, "phase38 binding: status=pass") {
			t.Fatalf("complete synthetic event inventory was refused: %#v", valid)
		}
		for _, tc := range []struct {
			name, events, reason string
		}{
			{name: "skipped-required-root", events: string(phase38SyntheticEvents("skip")), reason: "control_test_skipped"},
			{name: "truncated-before-pass", events: string(phase38SyntheticEvents("run")), reason: "control_event_incomplete"},
			{name: "missing-required-name", events: string(phase38SyntheticEvents("run", "pass", "extra")), reason: "control_event_inventory"},
			{name: "duplicate-run-event", events: string(phase38SyntheticEvents("run", "run", "pass")), reason: "control_event_inventory"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mutated := bytes.Replace(fixture.linuxLog,
					[]byte(hex.EncodeToString(phase38SyntheticEvents("run", "output", "pass"))),
					[]byte(hex.EncodeToString([]byte(tc.events))), 1)
				got := phase38RunBinding(t, fixture, fixture.run, mutated, fixture.macosLog)
				phase38RequireRefusal(t, got, tc.reason)
			})
		}

		badSelector := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", os.Environ(), "--milestone", "M007", "--probe", "crc32/not-a-case")
		if badSelector.exit == 0 || !strings.Contains(badSelector.stdout+badSelector.stderr, "invalid_selector") {
			t.Fatalf("producer accepted an empty or unrecognized probe selector: %#v", badSelector)
		}
		countEnv := phase38EnvWith(os.Environ(), "PHASE38_TEST_CASE_COUNT_CONTROL", "positive")
		positiveCount := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", countEnv, "--milestone", "M007")
		if positiveCount.exit != 0 || !strings.Contains(positiveCount.stdout, "phase38 case-count-control actual=106 expected=106 status=pass") {
			t.Fatalf("producer did not accept its complete distinct M007 case count: %#v", positiveCount)
		}
		countEnv = phase38EnvWith(os.Environ(), "PHASE38_TEST_CASE_COUNT_CONTROL", "negative")
		negativeCount := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", countEnv, "--milestone", "M007")
		if negativeCount.exit == 0 || !strings.Contains(negativeCount.stdout+negativeCount.stderr, "incomplete_cases") {
			t.Fatalf("producer accepted a short M007 case count: %#v", negativeCount)
		}
		for _, tc := range []struct{ key, value string }{{"PHASE38_RUN_ID", "0"}, {"PHASE38_RUN_ATTEMPT", "1.0"}} {
			invalidEnv := phase38EnvWith(os.Environ(), "PHASE38_RUN_ID", "9001")
			invalidEnv = phase38EnvWith(invalidEnv, "PHASE38_RUN_ATTEMPT", "1")
			invalidEnv = phase38EnvWith(invalidEnv, tc.key, tc.value)
			invalid := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", invalidEnv, "--milestone", "M007")
			if invalid.exit == 0 || !strings.Contains(invalid.stdout+invalid.stderr, "invalid_host_run_identity") {
				t.Fatalf("producer accepted invalid host identity %s=%q: %#v", tc.key, tc.value, invalid)
			}
		}

		t.Run("actual-producer-json-capture", func(t *testing.T) {
			env := phase38EnvWith(os.Environ(), "GOCACHE", "/tmp/ai-lang-verification-gocache")
			env = phase38EnvWith(env, "PHASE38_TEST_CONTROL_CAPTURE", "codedigest")
			env = phase38EnvWith(env, "PHASE38_RUN_ID", "9001")
			env = phase38EnvWith(env, "PHASE38_RUN_ATTEMPT", "1")
			got := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", env, "--milestone", "M007")
			if got.exit != 0 || !strings.Contains(got.stdout, "phase38 control name=codedigest package=./internal/compiler/session tests=TestPhase32CodeDigest status=pass") {
				t.Fatalf("producer's bounded real JSON capture failed: exit=%d stdout=%q stderr=%q", got.exit, got.stdout, got.stderr)
			}
			host := map[string]string{"darwin": "macOS", "linux": "Linux"}[runtime.GOOS]
			if host == "" {
				t.Fatalf("unsupported producer test host: %s", runtime.GOOS)
			}
			if !strings.Contains(got.stdout, "host="+host+" run_id=9001 attempt=1 ") {
				t.Fatalf("producer omitted the selected host run identity: %q", got.stdout)
			}
			if strings.Contains(got.stdout, "phase38 host result") {
				t.Fatalf("one-control diagnostic claimed a complete host receipt: %q", got.stdout)
			}
			_, names := phase38CaptureProducerOutput(t, got.stdout, "codedigest")
			realJSON, actualNames := phase38CaptureGoJSON(t, "./internal/compiler/session", "^TestPhase32CodeDigest$")
			if !reflect.DeepEqual(names, actualNames) {
				t.Fatalf("producer and actual go test event names differ: producer=%v actual=%v", names, actualNames)
			}

			wrongPackage := phase38MutateGoJSONPackage(t, realJSON, actualNames)
			wrongEnv := phase38ProducerJSONMutationEnv(t, wrongPackage)
			wrongEnv = phase38EnvWith(wrongEnv, "PHASE38_TEST_CONTROL_CAPTURE", "codedigest")
			wrongEnv = phase38EnvWith(wrongEnv, "PHASE38_RUN_ID", "9001")
			wrongEnv = phase38EnvWith(wrongEnv, "PHASE38_RUN_ATTEMPT", "1")
			wrong := phase33RunAtEnv(t, testsupport.ProjectPath(), "scripts/verify-phase32.sh", wrongEnv, "--milestone", "M007")
			if wrong.exit == 0 || !strings.Contains(wrong.stdout+wrong.stderr, "malformed JSON event: codedigest") ||
				!strings.Contains(wrong.stdout+wrong.stderr, "control_inventory_failed") ||
				strings.Contains(wrong.stdout, "phase38 control name=codedigest") {
				t.Fatalf("producer parser accepted real Go JSON with a wrong Package field: exit=%d stdout=%q stderr=%q", wrong.exit, wrong.stdout, wrong.stderr)
			}
		})
	})
}

func TestPhase38BindingControls(t *testing.T) {
	fixture := phase38NewBindingFixture(t)
	valid := phase38RunBindingWithOrder(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog, true)
	if valid.exit != 0 || !strings.Contains(valid.stdout, "phase38 binding: status=pass") {
		t.Fatalf("valid reversed host/log order was refused: %#v", valid)
	}

	for _, tc := range []struct {
		name, reason string
		mutate       func(*phase38RunFixture)
	}{
		{"mixed-attempt", "mixed_attempt", func(run *phase38RunFixture) { run.Artifacts[0].Attempt++ }},
		{"duplicate-host", "required_logs", func(run *phase38RunFixture) { run.Logs[1].Host = run.Logs[0].Host }},
		{"missing-job", "required_jobs", func(run *phase38RunFixture) { run.Jobs = run.Jobs[:3] }},
		{"missing-artifact", "required_artifacts", func(run *phase38RunFixture) { run.Artifacts = run.Artifacts[:1] }},
		{"zero-attempt", "run_identity", func(run *phase38RunFixture) { run.Attempt = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := phase38CloneRun(t, fixture.run)
			tc.mutate(&run)
			got := phase38RunBinding(t, fixture, run, fixture.linuxLog, fixture.macosLog)
			phase38RequireRefusal(t, got, tc.reason)
		})
	}

	t.Run("fractional-run-id", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog)
		raw, err := os.ReadFile(filepath.Join(fixture.root, filepath.FromSlash(fixture.runPath)))
		if err != nil {
			t.Fatal(err)
		}
		mutated := bytes.Replace(raw, []byte(`"run_id": 9001`), []byte(`"run_id": 9001.5`), 1)
		if bytes.Equal(mutated, raw) {
			mutated = bytes.Replace(raw, []byte(`"run_id":9001`), []byte(`"run_id":9001.5`), 1)
		}
		if bytes.Equal(mutated, raw) {
			t.Fatal("could not mutate run ID to a fractional JSON number")
		}
		phase38Write(t, fixture.root, fixture.runPath, mutated)
		phase38RequireRefusal(t, phase38RunBindingFromFiles(t, fixture), "run_identity")
	})

	for _, tc := range []struct {
		name, old, replacement string
		nth                    int
		reason                 string
	}{
		{"fractional-artifact-run-id", `"run_id":9001`, `"run_id":9001.0`, 2, "mixed_attempt"},
		{"boolean-artifact-attempt", `"attempt":1`, `"attempt":true`, 2, "mixed_attempt"},
		{"fractional-log-artifact-id", `"artifact_id":21`, `"artifact_id":21.0`, 1, "artifact_log_membership"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := phase38NewBindingFixture(t)
			raw, err := os.ReadFile(filepath.Join(fixture.root, filepath.FromSlash(fixture.runPath)))
			if err != nil {
				t.Fatal(err)
			}
			mutated, ok := phase38ReplaceNth(raw, []byte(tc.old), []byte(tc.replacement), tc.nth)
			if !ok {
				t.Fatalf("could not mutate JSON field %q occurrence %d", tc.old, tc.nth)
			}
			phase38Write(t, fixture.root, fixture.runPath, mutated)
			phase38RequireRefusal(t, phase38RunBindingFromFiles(t, fixture), tc.reason)
		})
	}

	t.Run("dispatch-input-integer-alias", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		raw, err := os.ReadFile(filepath.Join(fixture.root, filepath.FromSlash(fixture.freezePath)))
		if err != nil {
			t.Fatal(err)
		}
		mutated := bytes.Replace(raw, []byte(`"phase26_focused":false`), []byte(`"phase26_focused":0`), 1)
		if bytes.Equal(mutated, raw) {
			t.Fatal("could not mutate boolean dispatch input")
		}
		phase38Write(t, fixture.root, fixture.freezePath, mutated)
		phase38RequireRefusal(t, phase38RunBindingFromFiles(t, fixture), "dispatch_inputs")
	})

	t.Run("log-attempt-mismatch", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		mutated := bytes.Replace(fixture.linuxLog, []byte("attempt=1"), []byte("attempt=2"), 1)
		if bytes.Equal(mutated, fixture.linuxLog) {
			t.Fatal("could not mutate log attempt")
		}
		phase38RequireRefusal(t, phase38RunBinding(t, fixture, fixture.run, mutated, fixture.macosLog), "mixed_attempt")
	})

	t.Run("log-run-id-mismatch", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		mutated := bytes.Replace(fixture.linuxLog, []byte("run_id=9001"), []byte("run_id=9002"), 1)
		if bytes.Equal(mutated, fixture.linuxLog) {
			t.Fatal("could not mutate log run ID")
		}
		phase38RequireRefusal(t, phase38RunBinding(t, fixture, fixture.run, mutated, fixture.macosLog), "run_identity")
	})

	t.Run("log-bytes-altered-after-hash", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		phase38RunBinding(t, fixture, fixture.run, fixture.linuxLog, fixture.macosLog)
		path := filepath.Join(fixture.root, filepath.FromSlash(fixture.linuxPath))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		data[0] = 'x'
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		phase38RequireRefusal(t, phase38RunBindingFromFiles(t, fixture), "log_bytes_mismatch")
	})
}

func TestPhase38FreezeWorktreeControls(t *testing.T) {
	t.Run("clean-source-and-planning-descendant", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		valid := phase38RunFreeze(t, fixture, fixture.freeze)
		if valid.exit != 0 || !strings.Contains(valid.stdout, "phase38 freeze-preflight: status=pass") {
			t.Fatalf("clean freeze preflight was refused: %#v", valid)
		}
		phase38Write(t, fixture.root, ".planning/only.md", []byte("planning-only\n"))
		phase32Git(t, fixture.root, "add", ".planning/only.md")
		phase32Git(t, fixture.root, "commit", "-qm", "planning-only descendant")
		valid = phase38RunFreeze(t, fixture, fixture.freeze)
		if valid.exit != 0 || !strings.Contains(valid.stdout, "phase38 freeze-preflight: status=pass") {
			t.Fatalf("planning-only descendant invalidated the digest freeze: %#v", valid)
		}
	})

	for _, tc := range []struct {
		name, reason string
		stage        bool
		path         string
	}{
		{"unstaged-digest-input", "digest_worktree_dirty", false, "cmd/probe.go"},
		{"staged-digest-input", "digest_worktree_dirty", true, "cmd/probe.go"},
		{"untracked-digest-input", "digest_worktree_dirty", false, "cmd/new.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := phase38NewBindingFixture(t)
			path := tc.path
			if tc.name == "unstaged-digest-input" || tc.name == "staged-digest-input" {
				phase38Write(t, fixture.root, path, []byte("package main\nfunc Changed() {}\n"))
			} else {
				phase38Write(t, fixture.root, path, []byte("package main\n"))
			}
			if tc.stage {
				phase32Git(t, fixture.root, "add", path)
			}
			phase38RequireFreezeRefusal(t, phase38RunFreeze(t, fixture, fixture.freeze), tc.reason)
		})
	}

	for _, tc := range []struct {
		name, reason string
		mutate       func(t *testing.T, fixture phase38BindingFixture)
	}{
		{"missing-review-record", "preparation_missing", func(t *testing.T, fixture phase38BindingFixture) {
			path := filepath.Join(fixture.root, filepath.FromSlash(fixture.freeze.Preparation["review"].Path))
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}},
		{"changed-review-bytes", "preparation_digest_mismatch", func(t *testing.T, fixture phase38BindingFixture) {
			link := fixture.freeze.Preparation["review"]
			phase38Write(t, fixture.root, link.Path, []byte("changed review bytes\n"))
		}},
		{"stale-security-source", "preparation_stale", func(t *testing.T, fixture phase38BindingFixture) {
			link := fixture.freeze.Preparation["security"]
			data := mustRead(t, filepath.Join(fixture.root, filepath.FromSlash(link.Path)))
			data = bytes.Replace(data, []byte("source_sha="+fixture.freeze.FreezeSHA), []byte("source_sha="+strings.Repeat("1", 40)), 1)
			phase38Write(t, fixture.root, link.Path, data)
			link.SHA256 = phase38SHA256(data)
			fixture.freeze.Preparation["security"] = link
		}},
		{"open-review-disposition", "preparation_open", func(t *testing.T, fixture phase38BindingFixture) {
			link := fixture.freeze.Preparation["review"]
			data := mustRead(t, filepath.Join(fixture.root, filepath.FromSlash(link.Path)))
			data = bytes.Replace(data, []byte("disposition=clear"), []byte("disposition=issues_found"), 1)
			phase38Write(t, fixture.root, link.Path, data)
			link.SHA256 = phase38SHA256(data)
			link.Disposition = "issues_found"
			fixture.freeze.Preparation["review"] = link
		}},
		{"missing-review-marker", "preparation_record", func(t *testing.T, fixture phase38BindingFixture) {
			link := fixture.freeze.Preparation["review"]
			path := filepath.Join(fixture.root, filepath.FromSlash(link.Path))
			data := mustRead(t, path)
			marker := bytes.Index(data, []byte("<!-- phase38-preparation/"))
			if marker < 0 {
				t.Fatal("fixture marker missing")
			}
			data = data[:marker]
			phase38Write(t, fixture.root, link.Path, data)
			link.SHA256 = phase38SHA256(data)
			fixture.freeze.Preparation["review"] = link
		}},
		{"duplicate-review-marker", "preparation_record", func(t *testing.T, fixture phase38BindingFixture) {
			link := fixture.freeze.Preparation["review"]
			path := filepath.Join(fixture.root, filepath.FromSlash(link.Path))
			data := mustRead(t, path)
			marker := bytes.Index(data, []byte("<!-- phase38-preparation/"))
			if marker < 0 {
				t.Fatal("fixture marker missing")
			}
			data = append(data, bytes.Clone(data[marker:])...)
			phase38Write(t, fixture.root, link.Path, data)
			link.SHA256 = phase38SHA256(data)
			fixture.freeze.Preparation["review"] = link
		}},
		{"marker-before-frontmatter", "preparation_record", func(t *testing.T, fixture phase38BindingFixture) {
			link := fixture.freeze.Preparation["review"]
			path := filepath.Join(fixture.root, filepath.FromSlash(link.Path))
			data := mustRead(t, path)
			marker := bytes.Index(data, []byte("<!-- phase38-preparation/"))
			if marker < 0 {
				t.Fatal("fixture marker missing")
			}
			data = append(bytes.Clone(data[marker:]), data[:marker]...)
			phase38Write(t, fixture.root, link.Path, data)
			link.SHA256 = phase38SHA256(data)
			fixture.freeze.Preparation["review"] = link
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := phase38NewBindingFixture(t)
			tc.mutate(t, fixture)
			phase38RequireFreezeRefusal(t, phase38RunFreeze(t, fixture, fixture.freeze), tc.reason)
		})
	}

	t.Run("changed-and-reverted-history", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		phase38Write(t, fixture.root, "cmd/probe.go", []byte("package main\nfunc Probe() int { return 1 }\n"))
		phase32Git(t, fixture.root, "add", "cmd/probe.go")
		phase32Git(t, fixture.root, "commit", "-qm", "change digest input")
		phase38Write(t, fixture.root, "cmd/probe.go", []byte("package main\nfunc Probe() int { return 3421780262 }\n"))
		phase32Git(t, fixture.root, "add", "cmd/probe.go")
		phase32Git(t, fixture.root, "commit", "-qm", "restore digest input")
		phase38RequireFreezeRefusal(t, phase38RunFreeze(t, fixture, fixture.freeze), "freeze_history_changed")
	})

	t.Run("workspace-config-baselines-and-controls", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		config := phase38GitBytes(t, fixture.root, "show", fixture.freeze.FreezeSHA+":"+fixture.freeze.WorkspaceConfig.Path)
		fixture.freeze.WorkspaceConfig.SHA256 = phase38SHA256(config)
		valid := phase38RunFreeze(t, fixture, fixture.freeze)
		if valid.exit != 0 || !strings.Contains(valid.stdout, "phase38 freeze-preflight: status=pass") {
			t.Fatalf("current workspace config baseline invalidated freeze: %#v", valid)
		}
		changed := phase38DistinctConfigBytes(t, config)
		phase38Write(t, fixture.root, fixture.freeze.WorkspaceConfig.Path, changed)
		phase38RequireFreezeRefusal(t, phase38RunFreeze(t, fixture, fixture.freeze), "config_changed")

		stagedFixture := phase38NewBindingFixture(t)
		stagedBaseline := phase38GitBytes(t, stagedFixture.root, "show", stagedFixture.freeze.FreezeSHA+":"+stagedFixture.freeze.WorkspaceConfig.Path)
		stagedConfig := phase38DistinctConfigBytes(t, stagedBaseline)
		phase38Write(t, stagedFixture.root, stagedFixture.freeze.WorkspaceConfig.Path, stagedConfig)
		stagedFixture.freeze.WorkspaceConfig.SHA256 = phase38SHA256(stagedConfig)
		phase32Git(t, stagedFixture.root, "add", stagedFixture.freeze.WorkspaceConfig.Path)
		phase38RequireFreezeRefusal(t, phase38RunFreeze(t, stagedFixture, stagedFixture.freeze), "config_staged")
	})

	t.Run("merge-only-digest-path-change-and-revert", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		original := phase38GitBytes(t, fixture.root, "show", fixture.freeze.FreezeSHA+":cmd/probe.go")
		phase38MergeOnlyRoundTrip(t, fixture, "cmd/probe.go", []byte("package main\nfunc Probe() int { return 8675309 }\n"), original)
		phase38RequireFreezeRefusal(t, phase38RunFreeze(t, fixture, fixture.freeze), "freeze_history_changed")
	})
}

func TestPhase38FinalCandidateControls(t *testing.T) {
	t.Run("planning-descendant-reports-actual-candidate", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		run := fixture.run
		run.IngestBaseSHA = fixture.freeze.FreezeSHA
		phase38Write(t, fixture.root, ".planning/ingest-base.md", []byte("reviewed base\n"))
		phase32Git(t, fixture.root, "add", ".planning/ingest-base.md")
		phase32Git(t, fixture.root, "commit", "-qm", "planning-only ingest descendant")
		candidate := phase32GateHead(t, fixture.root)
		got := phase38RunFinal(t, fixture, run)
		if got.exit != 0 || !strings.Contains(got.stdout, "phase38 final: status=pass candidate="+candidate) || candidate == run.HeadSHA {
			t.Fatalf("final mode did not report its actual planning-only candidate: exit=%d candidate=%s hosted=%s stdout=%q stderr=%q", got.exit, candidate, run.HeadSHA, got.stdout, got.stderr)
		}
	})

	for _, tc := range []struct {
		name   string
		setup  func(t *testing.T, fixture phase38BindingFixture, run *phase38RunFixture)
		reason string
	}{
		{"missing-ingest-base", func(_ *testing.T, _ phase38BindingFixture, run *phase38RunFixture) { run.IngestBaseSHA = "" }, "final_ingest_base"},
		{"malformed-ingest-base", func(_ *testing.T, _ phase38BindingFixture, run *phase38RunFixture) {
			run.IngestBaseSHA = "not-a-commit"
		}, "final_ingest_base"},
		{"wrong-hosted-head", func(_ *testing.T, _ phase38BindingFixture, run *phase38RunFixture) {
			run.HeadSHA = strings.Repeat("1", 40)
		}, "wrong_revision"},
		{"dirty-source", func(t *testing.T, fixture phase38BindingFixture, _ *phase38RunFixture) {
			phase38Write(t, fixture.root, "cmd/probe.go", []byte("package main\nfunc Changed() int { return 7 }\n"))
		}, "digest_worktree_dirty"},
		{"uncommitted-readme", func(t *testing.T, fixture phase38BindingFixture, _ *phase38RunFixture) {
			phase38Write(t, fixture.root, "README.md", []byte("uncommitted documentation\n"))
		}, "final_nonplanning_change"},
		{"staged-readme", func(t *testing.T, fixture phase38BindingFixture, _ *phase38RunFixture) {
			phase38Write(t, fixture.root, "README.md", []byte("staged documentation\n"))
			phase32Git(t, fixture.root, "add", "README.md")
		}, "final_nonplanning_change"},
		{"untracked-readme", func(t *testing.T, fixture phase38BindingFixture, _ *phase38RunFixture) {
			phase38Write(t, fixture.root, "notes.txt", []byte("untracked outside planning\n"))
		}, "final_nonplanning_change"},
		{"committed-readme", func(t *testing.T, fixture phase38BindingFixture, _ *phase38RunFixture) {
			phase38Write(t, fixture.root, "README.md", []byte("committed documentation\n"))
			phase32Git(t, fixture.root, "add", "README.md")
			phase32Git(t, fixture.root, "commit", "-qm", "documentation outside planning")
		}, "final_nonplanning_change"},
		{"committed-readme-change-then-revert", func(t *testing.T, fixture phase38BindingFixture, _ *phase38RunFixture) {
			original := mustRead(t, filepath.Join(fixture.root, "README.md"))
			phase38Write(t, fixture.root, "README.md", []byte("temporary documentation change\n"))
			phase32Git(t, fixture.root, "add", "README.md")
			phase32Git(t, fixture.root, "commit", "-qm", "change documentation")
			phase38Write(t, fixture.root, "README.md", original)
			phase32Git(t, fixture.root, "add", "README.md")
			phase32Git(t, fixture.root, "commit", "-qm", "restore documentation")
		}, "final_nonplanning_change"},
		{"merge-only-readme-create-and-remove", func(t *testing.T, fixture phase38BindingFixture, run *phase38RunFixture) {
			original := phase38GitBytes(t, fixture.root, "show", fixture.freeze.FreezeSHA+":README.md")
			phase38MergeOnlyRoundTrip(t, fixture, "README.md", []byte("merge-only README content\n"), original)
			run.IngestBaseSHA = fixture.freeze.FreezeSHA
		}, "final_nonplanning_change"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := phase38NewBindingFixture(t)
			run := fixture.run
			run.IngestBaseSHA = fixture.freeze.FreezeSHA
			tc.setup(t, fixture, &run)
			phase38RequireFinalRefusal(t, phase38RunFinal(t, fixture, run), tc.reason)
		})
	}

	t.Run("workspace-config-commit-and-restore", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		baseline := phase38GitBytes(t, fixture.root, "show", fixture.freeze.FreezeSHA+":.planning/config.json")
		workspaceConfig := phase38DistinctConfigBytes(t, baseline)
		fixture.freeze.WorkspaceConfig.SHA256 = phase38SHA256(workspaceConfig)
		phase38Write(t, fixture.root, fixture.freeze.WorkspaceConfig.Path, workspaceConfig)
		phase32Git(t, fixture.root, "add", fixture.freeze.WorkspaceConfig.Path)
		phase32Git(t, fixture.root, "commit", "-qm", "persist workspace config bytes")
		if diff := phase38GitOutput(t, fixture.root, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD^", "HEAD", "--", fixture.freeze.WorkspaceConfig.Path); diff != fixture.freeze.WorkspaceConfig.Path {
			t.Fatalf("changed config commit has no tracked path diff: %q", diff)
		}
		phase38Write(t, fixture.root, fixture.freeze.WorkspaceConfig.Path, baseline)
		phase32Git(t, fixture.root, "add", fixture.freeze.WorkspaceConfig.Path)
		phase32Git(t, fixture.root, "commit", "-qm", "restore tracked config")
		if diff := phase38GitOutput(t, fixture.root, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD^", "HEAD", "--", fixture.freeze.WorkspaceConfig.Path); diff != fixture.freeze.WorkspaceConfig.Path {
			t.Fatalf("restore config commit has no tracked path diff: %q", diff)
		}
		phase38Write(t, fixture.root, fixture.freeze.WorkspaceConfig.Path, workspaceConfig)
		run := fixture.run
		run.IngestBaseSHA = fixture.freeze.FreezeSHA
		phase38RequireFinalRefusal(t, phase38RunFinal(t, fixture, run), "config_history_changed")
	})

	t.Run("ingest-base-not-ancestor-of-candidate", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		run := fixture.run
		originalBranch := phase38GitOutput(t, fixture.root, "branch", "--show-current")
		phase32Git(t, fixture.root, "checkout", "-b", "other-ingest")
		phase38Write(t, fixture.root, ".planning/other.md", []byte("other branch\n"))
		phase32Git(t, fixture.root, "add", ".planning/other.md")
		phase32Git(t, fixture.root, "commit", "-qm", "other planning branch")
		run.IngestBaseSHA = phase32GateHead(t, fixture.root)
		phase32Git(t, fixture.root, "checkout", originalBranch)
		phase38RequireFinalRefusal(t, phase38RunFinal(t, fixture, run), "final_ingest_base_ancestry")
	})

	t.Run("ingest-base-before-freeze", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		run := fixture.run
		run.IngestBaseSHA = phase38GitOutput(t, fixture.root, "rev-parse", "HEAD^")
		phase38RequireFinalRefusal(t, phase38RunFinal(t, fixture, run), "final_ingest_base_ancestry")
	})
}

func TestPhase38FreezeCommitConfigControls(t *testing.T) {
	t.Run("unchanged-history", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		freeze := phase38RunFreeze(t, fixture, fixture.freeze)
		if freeze.exit != 0 || !strings.Contains(freeze.stdout, "phase38 freeze-preflight: status=pass") {
			t.Fatalf("unchanged fixture config should pass freeze: exit=%d stdout=%q stderr=%q", freeze.exit, freeze.stdout, freeze.stderr)
		}
		run := fixture.run
		run.IngestBaseSHA = fixture.freeze.FreezeSHA
		final := phase38RunFinal(t, fixture, run)
		if final.exit != 0 || !strings.Contains(final.stdout, "phase38 receipt gate: status=pass") {
			t.Fatalf("unchanged fixture config should pass hosted validation: exit=%d stdout=%q stderr=%q", final.exit, final.stdout, final.stderr)
		}
	})

	t.Run("planning-only-merge", func(t *testing.T) {
		fixture := phase38NewBindingFixture(t)
		mainBranch := phase38GitOutput(t, fixture.root, "branch", "--show-current")
		configPath := fixture.freeze.WorkspaceConfig.Path
		configBefore := phase38GitBytes(t, fixture.root, "show", fixture.freeze.FreezeSHA+":"+configPath)
		phase32Git(t, fixture.root, "checkout", "-b", "phase38-planning-side")
		phase38Write(t, fixture.root, ".planning/planning-side.md", []byte("planning-only side parent\n"))
		phase32Git(t, fixture.root, "add", ".planning/planning-side.md")
		phase32Git(t, fixture.root, "commit", "-qm", "planning-only side parent")
		phase32Git(t, fixture.root, "checkout", mainBranch)
		phase32Git(t, fixture.root, "merge", "--no-ff", "-m", "planning-only merge", "phase38-planning-side")
		parents := strings.Fields(phase38GitOutput(t, fixture.root, "show", "-s", "--format=%P", "HEAD"))
		if len(parents) != 2 {
			t.Fatalf("planning-only fixture has %d parents, want 2", len(parents))
		}
		current := phase38GitBytes(t, fixture.root, "show", "HEAD:"+configPath)
		for _, parent := range parents {
			parentConfig := phase38GitBytes(t, fixture.root, "show", parent+":"+configPath)
			if !bytes.Equal(current, parentConfig) || !bytes.Equal(configBefore, parentConfig) {
				t.Fatalf("planning-only merge changed config relative to parent %s", parent)
			}
		}
		phase38BindFixtureAtHead(t, &fixture)
		freeze := phase38RunFreeze(t, fixture, fixture.freeze)
		if freeze.exit != 0 || !strings.Contains(freeze.stdout, "phase38 freeze-preflight: status=pass") {
			t.Fatalf("planning-only merge should pass freeze: exit=%d stdout=%q stderr=%q", freeze.exit, freeze.stdout, freeze.stderr)
		}
	})

	for _, mergeFreeze := range []bool{false, true} {
		name := "ordinary-freeze-commit"
		if mergeFreeze {
			name = "merge-freeze-commit"
		}
		t.Run(name, func(t *testing.T) {
			fixture := phase38NewBindingFixture(t)
			mainBranch := phase38GitOutput(t, fixture.root, "branch", "--show-current")
			configPath := fixture.freeze.WorkspaceConfig.Path
			baseline := phase38GitBytes(t, fixture.root, "show", fixture.freeze.FreezeSHA+":"+configPath)
			changed := phase38DistinctConfigBytes(t, baseline)
			if mergeFreeze {
				phase32Git(t, fixture.root, "checkout", "-b", "phase38-freeze-config-side")
				phase38Write(t, fixture.root, ".planning/freeze-side.md", []byte("planning-only side parent\n"))
				phase32Git(t, fixture.root, "add", ".planning/freeze-side.md")
				phase32Git(t, fixture.root, "commit", "-qm", "planning-only freeze side parent")
				phase32Git(t, fixture.root, "checkout", mainBranch)
				phase32Git(t, fixture.root, "merge", "--no-ff", "--no-commit", "phase38-freeze-config-side")
			}

			phase38Write(t, fixture.root, configPath, changed)
			phase32Git(t, fixture.root, "add", fixture.freeze.WorkspaceConfig.Path)
			message := "freeze commit records workspace config"
			if mergeFreeze {
				message = "merge freeze commit records workspace config"
			}
			phase32Git(t, fixture.root, "commit", "-qm", message)
			parents := strings.Fields(phase38GitOutput(t, fixture.root, "show", "-s", "--format=%P", "HEAD"))
			wantParents := 1
			if mergeFreeze {
				wantParents = 2
			}
			if len(parents) != wantParents {
				t.Fatalf("config history fixture has %d parents, want %d", len(parents), wantParents)
			}
			current := phase38GitBytes(t, fixture.root, "show", "HEAD:"+configPath)
			for _, parent := range parents {
				parentConfig := phase38GitBytes(t, fixture.root, "show", parent+":"+configPath)
				if bytes.Equal(current, parentConfig) {
					t.Fatalf("config history commit is not byte-different from parent %s", parent)
				}
			}
			if diff := phase38GitOutput(t, fixture.root, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD^", "HEAD", "--", configPath); diff != configPath {
				t.Fatalf("config history commit lacks expected parent diff: %q", diff)
			}
			phase38BindFixtureAtHead(t, &fixture)
			if status := phase38GitOutput(t, fixture.root, "status", "--porcelain", "--", fixture.freeze.WorkspaceConfig.Path); status != "" {
				t.Fatalf("freeze config control is not clean: %q", status)
			}
			if mergeFreeze {
				parents := strings.Fields(phase38GitOutput(t, fixture.root, "show", "-s", "--format=%P", fixture.freeze.FreezeSHA))
				if len(parents) != 2 {
					t.Fatalf("merge freeze fixture has %d parents, want 2", len(parents))
				}
			}

			phase38RequireFreezeRefusal(t, phase38RunFreeze(t, fixture, fixture.freeze), "config_history_changed")
			run := fixture.run
			run.IngestBaseSHA = fixture.freeze.FreezeSHA
			final := phase38RunFinal(t, fixture, run)
			if !strings.Contains(final.stdout, "phase38 receipt gate: status=pass") {
				t.Fatalf("freeze config control failed hosted evidence validation before the expected refusal: %#v", final)
			}
			phase38RequireFinalRefusal(t, final, "config_history_changed")
		})
	}
}

func TestPhase38WorkflowFailureControls(t *testing.T) {
	workflow := string(mustRead(t, testsupport.ProjectPath(".github", "workflows", "ci.yml")))
	name := "      - name: scripts/verify-phase32.sh M007\n"
	start := strings.Index(workflow, name)
	if start < 0 {
		t.Fatal("CI workflow is missing the M007 producer step")
	}
	section := workflow[start:]
	if next := strings.Index(section[len(name):], "      - name:"); next >= 0 {
		section = section[:len(name)+next]
	}
	for _, required := range []string{"shell: bash", "PHASE38_RUN_ID: ${{ github.run_id }}", "PHASE38_RUN_ATTEMPT: ${{ github.run_attempt }}", "set -o pipefail", "sh scripts/verify-phase32.sh --milestone M007 2>&1 | tee"} {
		if !strings.Contains(section, required) {
			t.Fatalf("M007 producer step is missing %q", required)
		}
	}
	uploadName := "      - name: Upload M007 host receipt\n"
	uploadStart := strings.Index(workflow[start+len(name):], uploadName)
	if uploadStart >= 0 {
		uploadStart += start + len(name)
	}
	if uploadStart < 0 {
		t.Fatal("CI workflow is missing the M007 receipt upload")
	}
	upload := workflow[uploadStart:]
	if next := strings.Index(upload[len(uploadName):], "      - name:"); next >= 0 {
		upload = upload[:len(uploadName)+next]
	}
	for _, required := range []string{"if: ${{ always() }}", "${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}", "if-no-files-found: error"} {
		if !strings.Contains(upload, required) {
			t.Fatalf("M007 upload is missing %q", required)
		}
	}

	runLine := "        run: |\n"
	run := strings.Index(section, runLine)
	if run < 0 {
		t.Fatal("M007 step has no run block")
	}
	body := section[run+len(runLine):]
	var commands []string
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "      - name:") {
			break
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "          ") {
			t.Fatalf("unexpected indentation in extracted M007 run block: %q", line)
		}
		commands = append(commands, strings.TrimPrefix(line, "          "))
	}
	script := strings.Join(commands, "\n") + "\n"
	script = strings.ReplaceAll(script, "${{ matrix.os }}", "Linux")
	script = strings.ReplaceAll(script, "${{ github.run_id }}", "9001")
	script = strings.ReplaceAll(script, "${{ github.run_attempt }}", "1")
	work := t.TempDir()
	fakeBin := filepath.Join(work, "bin")
	if err := os.MkdirAll(fakeBin, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeProducer := filepath.Join(fakeBin, "sh")
	if err := os.WriteFile(fakeProducer, []byte("#!/bin/sh\nprintf 'synthetic producer failure\\n'\nexit 29\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	temp := filepath.Join(work, "runner-temp")
	if err := os.MkdirAll(temp, 0o755); err != nil {
		t.Fatal(err)
	}
	environment := phase38EnvWith(os.Environ(), "PATH", fakeBin+":"+os.Getenv("PATH"))
	environment = phase38EnvWith(environment, "RUNNER_TEMP", temp)
	result, err := testsupport.RunCLIErr(context.Background(), "/bin/bash", environment, "-c", `cd "$0" && `+script, work)
	if err != nil {
		t.Fatalf("CI workflow subprocess infrastructure failed: %v stdout=%q stderr=%q script=%q", err, result.Stdout, result.Stderr, script)
	}
	if result.Exit == 0 || !strings.Contains(string(result.Stdout), "synthetic producer failure") {
		t.Fatalf("CI pipe masked producer failure: exit=%d stdout=%q stderr=%q script=%q", result.Exit, result.Stdout, result.Stderr, script)
	}
	receipt := filepath.Join(temp, "phase38", "receipt-Linux-9001-1.log")
	if data, readErr := os.ReadFile(receipt); readErr != nil || !strings.Contains(string(data), "synthetic producer failure") {
		t.Fatalf("always-upload receipt path was not populated: data=%q err=%v", data, readErr)
	}
}

func phase38CloneRun(t *testing.T, run phase38RunFixture) phase38RunFixture {
	t.Helper()
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	var cloned phase38RunFixture
	if err := json.Unmarshal(data, &cloned); err != nil {
		t.Fatal(err)
	}
	return cloned
}

func phase38RunFreeze(t *testing.T, fixture phase38BindingFixture, freeze phase38FreezeFixture) phase33CommandResult {
	t.Helper()
	phase38WriteJSON(t, fixture.root, fixture.freezePath, freeze)
	return phase33RunAtEnv(t, fixture.root, "scripts/check-milestone-binding.sh", envWith("EXPECTED_CODEDIGEST", fixture.digest), "freeze", fixture.freezePath)
}

func phase38RunFinal(t *testing.T, fixture phase38BindingFixture, run phase38RunFixture) phase33CommandResult {
	t.Helper()
	phase38WriteJSON(t, fixture.root, fixture.freezePath, fixture.freeze)
	phase38WriteJSON(t, fixture.root, fixture.runPath, run)
	phase38Write(t, fixture.root, fixture.linuxPath, fixture.linuxLog)
	phase38Write(t, fixture.root, fixture.macosPath, fixture.macosLog)
	return phase33RunAtEnv(t, fixture.root, "scripts/check-milestone-binding.sh", envWith("EXPECTED_CODEDIGEST", fixture.digest),
		"final", fixture.freezePath, fixture.runPath, fixture.linuxPath, fixture.macosPath)
}

func phase38RequireFreezeRefusal(t *testing.T, got phase33CommandResult, reason string) {
	t.Helper()
	if got.exit == 0 || !strings.Contains(got.stdout+got.stderr, "phase38 freeze-preflight: status=fail reason="+reason) {
		t.Fatalf("wanted freeze refusal %q, got exit=%d stdout=%q stderr=%q", reason, got.exit, got.stdout, got.stderr)
	}
}

func phase38RequireFinalRefusal(t *testing.T, got phase33CommandResult, reason string) {
	t.Helper()
	if got.exit == 0 || !strings.Contains(got.stdout+got.stderr, "phase38 final: status=fail reason="+reason) {
		t.Fatalf("wanted final refusal %q, got exit=%d stdout=%q stderr=%q", reason, got.exit, got.stdout, got.stderr)
	}
}

func phase38EnvWith(env []string, key, value string) []string {
	out := make([]string, 0, len(env)+1)
	prefix := key + "="
	for _, item := range env {
		if !strings.HasPrefix(item, prefix) {
			out = append(out, item)
		}
	}
	return append(out, prefix+value)
}

func phase38DistinctConfigBytes(t *testing.T, baseline []byte) []byte {
	t.Helper()
	var config map[string]any
	if err := json.Unmarshal(baseline, &config); err != nil || config == nil {
		t.Fatalf("fixture baseline config is not a JSON object: err=%v", err)
	}
	config["phase38_fixture_only_mutation"] = true
	changed, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture-only config mutation: %v", err)
	}
	changed = append(changed, '\n')
	if !json.Valid(changed) || bytes.Equal(changed, baseline) || phase38SHA256(changed) == phase38SHA256(baseline) {
		t.Fatal("fixture config mutation must be valid JSON with distinct bytes and digest")
	}
	return changed
}

func phase38ManifestField(value string) string {
	value = strings.TrimSuffix(value, "\n")
	if value == "" {
		return "-"
	}
	return value
}

type phase38FreezeFixture struct {
	Schema          string                         `json:"schema"`
	FreezeSHA       string                         `json:"freeze_sha"`
	CodeDigest      string                         `json:"codedigest"`
	Manifest        phase38ManifestIdentity        `json:"manifest"`
	WorkspaceConfig phase38WorkspaceConfigIdentity `json:"workspace_config"`
	Repository      string                         `json:"repository"`
	Destination     string                         `json:"destination_ref"`
	WorkflowPath    string                         `json:"workflow_path"`
	Inputs          map[string]bool                `json:"inputs"`
	Preparation     map[string]phase38SourceLink   `json:"preparation"`
}

type phase38ManifestIdentity struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type phase38WorkspaceConfigIdentity struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type phase38SourceLink struct {
	Path        string `json:"path"`
	SHA256      string `json:"sha256"`
	SourceSHA   string `json:"source_sha"`
	CodeDigest  string `json:"codedigest"`
	Disposition string `json:"disposition"`
}

type phase38RunFixture struct {
	Schema        string                   `json:"schema"`
	Repository    string                   `json:"repository"`
	WorkflowPath  string                   `json:"workflow_path"`
	Event         string                   `json:"event"`
	RunID         int64                    `json:"run_id"`
	Attempt       int64                    `json:"attempt"`
	URL           string                   `json:"url"`
	Ref           string                   `json:"ref"`
	HeadSHA       string                   `json:"head_sha"`
	IngestBaseSHA string                   `json:"ingest_base_sha,omitempty"`
	Status        string                   `json:"status"`
	Conclusion    string                   `json:"conclusion"`
	Jobs          []phase38JobFixture      `json:"jobs"`
	Artifacts     []phase38ArtifactFixture `json:"artifacts"`
	Logs          []phase38LogFixture      `json:"logs"`
}

type phase38JobFixture struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	Conclusion string            `json:"conclusion"`
	Steps      map[string]string `json:"steps,omitempty"`
}

type phase38ArtifactFixture struct {
	Name          string `json:"name"`
	ID            int64  `json:"id"`
	ArchiveDigest string `json:"archive_digest"`
	ExpiresAt     string `json:"expires_at"`
	RunID         int64  `json:"run_id"`
	Attempt       int64  `json:"attempt"`
}

type phase38LogFixture struct {
	ArtifactID int64  `json:"artifact_id"`
	Host       string `json:"host"`
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	SHA256     string `json:"sha256"`
}

type phase38BindingFixture struct {
	root       string
	digest     string
	freezePath string
	runPath    string
	linuxPath  string
	macosPath  string
	freeze     phase38FreezeFixture
	run        phase38RunFixture
	linuxLog   []byte
	macosLog   []byte
}

func phase38NewBindingFixture(t *testing.T) phase38BindingFixture {
	return phase38NewBindingFixtureForControl(t, "smoke", "./cmd/schway", "^TestSmoke$", []string{"TestSmoke"}, phase38SyntheticEvents("run", "output", "pass"))
}

func phase38NewBindingFixtureForControl(t *testing.T, control, packageName, pattern string, names []string, rawEvents []byte) phase38BindingFixture {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"cmd", "cmd/schway", "internal/compiler/session", "scripts", "testdata/receipts", ".github/workflows", ".planning/phases/38-milestone-receipts"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	phase38Write(t, root, "cmd/probe.go", []byte("package main\nfunc Probe() int { return 3421780262 }\n"))
	phase38Write(t, root, "cmd/schway/probe.go", []byte("package main\nfunc Probe() int { return 3421780262 }\n"))
	phase38Write(t, root, "internal/compiler/session/probe.go", []byte("package session\nfunc Probe() int { return 3421780262 }\n"))
	phase38Write(t, root, "go.mod", []byte("module github.com/szTheory/schway\n\ngo 1.24\n"))
	phase38Write(t, root, ".github/workflows/ci.yml", []byte("name: CI\n"))
	phase38Write(t, root, "README.md", []byte("synthetic repository\n"))
	workspaceConfig := phase38GitBytes(t, testsupport.ProjectPath(), "show", "HEAD:.planning/config.json")
	phase38Write(t, root, ".planning/config.json", workspaceConfig)
	phase38Write(t, root, "testdata/receipts/M006.manifest", []byte("label=phase32\nprograms=crc32\ncontrols=smoke\n# case crc32 check 0 3421780262 -\n"))
	var manifest strings.Builder
	fmt.Fprintf(&manifest, "label=phase38\nprograms=crc32\ncontrols=%s\n# case crc32 check 0 3421780262 -\n# root %s %s %s\n", control, control, packageName, pattern)
	for _, name := range names {
		fmt.Fprintf(&manifest, "# event %s %s\n", control, name)
	}
	if control == "smoke" {
		fmt.Fprintf(&manifest, "# reached crc32 check %s TestSmoke\n", packageName)
	}
	phase38Write(t, root, "testdata/receipts/M007.manifest", []byte(manifest.String()))
	for _, name := range []string{"scripts/codedigest.sh", "scripts/check-freeze.sh", "scripts/check-receipts.sh"} {
		phase38Write(t, root, name, mustRead(t, testsupport.ProjectPath(filepath.FromSlash(name))))
	}
	if source, err := os.ReadFile(testsupport.ProjectPath("scripts", "check-milestone-binding.sh")); err == nil {
		phase38Write(t, root, "scripts/check-milestone-binding.sh", source)
	}
	phase32Git(t, root, "init", "-q")
	phase32Git(t, root, "add", "cmd", "internal", "go.mod", ".github", "scripts", "testdata", "README.md", ".planning/config.json")
	phase32Git(t, root, "commit", "-qm", "synthetic M007 preparation")
	phase38Write(t, root, ".planning/freeze-base.md", []byte("synthetic freeze base\n"))
	phase32Git(t, root, "add", ".planning/freeze-base.md")
	phase32Git(t, root, "commit", "-qm", "planning freeze base")
	head := phase32GateHead(t, root)
	digest := phase32ShDigest(t, root)
	manifestBytes := mustRead(t, filepath.Join(root, "testdata/receipts/M007.manifest"))
	manifestHash := sha256.Sum256(manifestBytes)
	preparation := make(map[string]phase38SourceLink, 4)
	for kind, disposition := range map[string]string{"review": "clear", "security": "secured", "validation": "focused", "audit": "EVD-17-pending"} {
		path := map[string]string{
			"review":     ".planning/phases/38-milestone-receipts/38-PRE-FREEZE-REVIEW.md",
			"security":   ".planning/phases/38-milestone-receipts/38-PRE-FREEZE-SECURITY.md",
			"validation": ".planning/phases/38-milestone-receipts/38-VALIDATION.md",
			"audit":      ".planning/M007-MILESTONE-AUDIT.md",
		}[kind]
		data := phase38PreparationRecord(kind, head, digest, disposition)
		phase38Write(t, root, path, data)
		preparation[kind] = phase38SourceLink{Path: path, SHA256: phase38SHA256(data), SourceSHA: head, CodeDigest: digest, Disposition: disposition}
	}
	configHash := sha256.Sum256(workspaceConfig)
	freeze := phase38FreezeFixture{
		Schema: "schway.m007-freeze/1", FreezeSHA: head, CodeDigest: digest,
		Manifest:        phase38ManifestIdentity{Path: "testdata/receipts/M007.manifest", SHA256: hex.EncodeToString(manifestHash[:])},
		WorkspaceConfig: phase38WorkspaceConfigIdentity{Path: ".planning/config.json", SHA256: hex.EncodeToString(configHash[:])},
		Repository:      "szTheory/schway", Destination: "refs/heads/phase26-validation", WorkflowPath: ".github/workflows/ci.yml",
		Inputs:      map[string]bool{"record_validation_corpus": false, "phase26_focused": false, "spike008_strict": false},
		Preparation: preparation,
	}
	linux := phase38SyntheticLog("Linux", head, digest, 9001, 1, control, packageName, names, rawEvents)
	macos := phase38SyntheticLog("macOS", head, digest, 9001, 1, control, packageName, names, rawEvents)
	linuxHash, macosHash := sha256.Sum256(linux), sha256.Sum256(macos)
	run := phase38RunFixture{
		Schema: "schway.m007-hosted-run/1", Repository: freeze.Repository, WorkflowPath: freeze.WorkflowPath,
		Event: "workflow_dispatch", RunID: 9001, Attempt: 1,
		URL: "https://github.com/szTheory/schway/actions/runs/9001/attempts/1",
		Ref: freeze.Destination, HeadSHA: head, Status: "completed", Conclusion: "success",
		Jobs: []phase38JobFixture{
			{ID: 11, Name: "checks (ubuntu-latest)", Conclusion: "success", Steps: map[string]string{"full": "success", "race": "success"}},
			{ID: 12, Name: "checks (macos-latest)", Conclusion: "success", Steps: map[string]string{"full": "success", "race": "success"}},
			{ID: 13, Name: "current evidence aggregate (ubuntu-latest)", Conclusion: "success"},
			{ID: 14, Name: "current evidence aggregate (macos-latest)", Conclusion: "success"},
		},
		Artifacts: []phase38ArtifactFixture{
			{Name: "phase38-receipt-ubuntu-latest-" + head + "-9001-1", ID: 21, ArchiveDigest: "sha256:" + strings.Repeat("e", 64), ExpiresAt: time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339), RunID: 9001, Attempt: 1},
			{Name: "phase38-receipt-macos-latest-" + head + "-9001-1", ID: 22, ArchiveDigest: "sha256:" + strings.Repeat("f", 64), ExpiresAt: time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339), RunID: 9001, Attempt: 1},
		},
		Logs: []phase38LogFixture{
			{ArtifactID: 21, Host: "Linux", Path: ".planning/phases/38-milestone-receipts/receipt-ubuntu-latest.log", Bytes: int64(len(linux)), SHA256: hex.EncodeToString(linuxHash[:])},
			{ArtifactID: 22, Host: "macOS", Path: ".planning/phases/38-milestone-receipts/receipt-macos-latest.log", Bytes: int64(len(macos)), SHA256: hex.EncodeToString(macosHash[:])},
		},
	}
	fixture := phase38BindingFixture{
		root: root, digest: digest,
		freezePath: ".planning/phases/38-milestone-receipts/38-FREEZE.json",
		runPath:    ".planning/phases/38-milestone-receipts/38-HOST-RUN.json",
		linuxPath:  ".planning/phases/38-milestone-receipts/receipt-ubuntu-latest.log",
		macosPath:  ".planning/phases/38-milestone-receipts/receipt-macos-latest.log",
		freeze:     freeze, run: run, linuxLog: linux, macosLog: macos,
	}
	phase38WriteJSON(t, root, fixture.freezePath, freeze)
	phase38WriteJSON(t, root, fixture.runPath, run)
	phase38Write(t, root, fixture.linuxPath, linux)
	phase38Write(t, root, fixture.macosPath, macos)
	return fixture
}

func phase38SyntheticLog(host, headSHA, digest string, runID, attempt int64, control, packageName string, names []string, rawEvents []byte) []byte {
	arch, target, goHost := "x86_64", "x86_64-pc-linux-gnu", "linux/amd64"
	if host == "macOS" {
		arch, target, goHost = "arm64", "arm64-apple-darwin", "darwin/arm64"
	}
	roots := make([]string, 0, len(names))
	for _, name := range names {
		if !strings.Contains(name, "/") {
			roots = append(roots, name)
		}
	}
	return []byte(fmt.Sprintf("phase38 host identity host=%s run_id=%d attempt=%d arch=%s go=%s clang_target=%s headsha=%s codedigest=%s tree=clean\n", host, runID, attempt, arch, goHost, target, headSHA, digest) +
		"phase38 toolchain go=\"go version go1.24.0\" clang=\"clang version\"\n" +
		"phase38-control-events-hex " + control + " " + hex.EncodeToString(rawEvents) + "\n" +
		"phase38 case program=crc32 input=check expected_exit=0 actual_exit=0 stdout=exact stderr=exact status=pass\n" +
		fmt.Sprintf("phase38 control name=%s package=%s tests=%s status=pass\n", control, packageName, strings.Join(roots, " ")) +
		fmt.Sprintf("phase38 host result host=%s codedigest=%s tree=clean cases=1 controls=1 programs=crc32 status=pass\n", host, digest))
}

func phase38SyntheticEvents(actions ...string) []byte {
	lines := []string{`{"Action":"start","Package":"github.com/szTheory/schway/cmd/schway"}`}
	for _, action := range actions {
		if action == "extra" {
			lines = append(lines, `{"Action":"run","Package":"github.com/szTheory/schway/cmd/schway","Test":"TestOther"}`, `{"Action":"pass","Package":"github.com/szTheory/schway/cmd/schway","Test":"TestOther"}`)
			continue
		}
		if action == "output" {
			lines = append(lines, `{"Action":"output","Package":"github.com/szTheory/schway/cmd/schway","Test":"TestSmoke","Output":"interpreter-with-clang-unavailable"}`)
			continue
		}
		lines = append(lines, `{"Action":"`+action+`","Package":"github.com/szTheory/schway/cmd/schway","Test":"TestSmoke"}`)
	}
	lines = append(lines, `{"Action":"pass","Package":"github.com/szTheory/schway/cmd/schway","Elapsed":0.01}`)
	return []byte(strings.Join(lines, "\n") + "\n")
}

func phase38PreparationRecord(kind, sourceSHA, digest, disposition string) []byte {
	return []byte(fmt.Sprintf("---\nphase: 38-milestone-receipts\nkind: %s\n---\n<!-- phase38-preparation/1 kind=%s source_sha=%s codedigest=%s disposition=%s -->\n", kind, kind, sourceSHA, digest, disposition))
}

func phase38SHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func phase38CaptureGoJSON(t *testing.T, packageName, pattern string) ([]byte, []string) {
	t.Helper()
	result, err := testsupport.RunCLIErr(context.Background(), "go", phase38EnvWith(os.Environ(), "GOCACHE", "/tmp/ai-lang-verification-gocache"), "-C", testsupport.ProjectPath(), "test", "-json", "-count=1", "-timeout=75s", "-run", pattern, packageName)
	if err != nil {
		t.Fatalf("bounded real go test JSON capture infrastructure failed: %v; stdout=%q stderr=%q", err, result.Stdout, result.Stderr)
	}
	if result.Exit != 0 {
		t.Fatalf("bounded real go test JSON capture failed: exit=%d stdout=%q stderr=%q", result.Exit, result.Stdout, result.Stderr)
	}
	var names []string
	for _, line := range bytes.Split(bytes.TrimSuffix(result.Stdout, []byte("\n")), []byte("\n")) {
		var item struct {
			Action  string `json:"Action"`
			Test    string `json:"Test"`
			Package string `json:"Package"`
		}
		if err := json.Unmarshal(line, &item); err != nil {
			t.Fatalf("captured go test JSON is invalid: %v", err)
		}
		if item.Test != "" && item.Action == "run" {
			names = append(names, item.Test)
		}
	}
	return bytes.Clone(result.Stdout), names
}

func phase38ManifestEventNames(manifest []byte, control string) []string {
	var names []string
	for _, line := range strings.Split(string(manifest), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[0] == "#" && fields[1] == "event" && fields[2] == control {
			names = append(names, fields[3])
		}
	}
	return names
}

func phase38CgenEventInventoryError(manifest []byte) error {
	// This closed protocol oracle is authored independently of the manifest and
	// producer. Keep all real parents, but never infer parents by splitting paths.
	const counted = "TestPhase371CountedDefectReasonBytes"
	const noCall = "TestPhase371NoCallScalarDefectNativeConformance"
	const scalar = "TestPhase33ScalarExplicitDefectShells"
	expected := []string{counted, counted + "/static_readonly_counted_storage", noCall, scalar}
	lanes := []string{"O0", "O3", "O3-LTO"}
	for _, lane := range lanes {
		expected = append(expected, noCall+"/"+lane)
	}
	reasons := []string{"ascii", "control_then_hex_digit", "nul_then_a", "nul_then_z", "other_controls", "non_ascii", "replacement_character", "literal_backslash_escapes"}
	for _, witness := range []string{"no_call", "dynamic_entry", "dynamic_helper"} {
		parent := counted + "/" + witness
		expected = append(expected, parent)
		for index, reason := range reasons {
			child := parent + "/" + reason
			expected = append(expected, child)
			for _, lane := range lanes {
				if index > 3 && lane != "O0" {
					continue
				}
				expected = append(expected, child+"/"+lane)
			}
		}
	}
	for _, location := range []string{"entry", "helper"} {
		parent := scalar + "/" + location
		expected = append(expected, parent, parent+"/native", parent+"/application")
		for _, lane := range lanes {
			expected = append(expected, parent+"/native/"+lane)
		}
	}
	want := make(map[string]bool, len(expected))
	for _, name := range expected {
		want[name] = true
	}
	if len(expected) != 94 || len(want) != 94 {
		return fmt.Errorf("independent C-generation oracle must contain 94 unique names, got %d rows/%d names", len(expected), len(want))
	}
	counts := map[string]int{}
	for _, name := range phase38ManifestEventNames(manifest, "phase371-cgen") {
		counts[name]++
	}
	var missing, unexpected []string
	for name := range want {
		if counts[name] == 0 {
			missing = append(missing, name)
		}
	}
	for name, count := range counts {
		if !want[name] || count != 1 {
			unexpected = append(unexpected, fmt.Sprintf("%s(count=%d)", name, count))
		}
	}
	if len(missing) != 0 || len(unexpected) != 0 {
		sort.Strings(missing)
		sort.Strings(unexpected)
		return fmt.Errorf("phase371-cgen differs from the independent 94-name contract: missing=%v unexpected=%v", missing, unexpected)
	}
	return nil
}

func phase38MutateGoJSONPackage(t *testing.T, raw []byte, names []string) []byte {
	t.Helper()
	if len(raw) == 0 || !bytes.HasSuffix(raw, []byte("\n")) {
		t.Fatal("real Go JSON capture is empty or incomplete")
	}
	if len(names) == 0 {
		t.Fatal("real Go JSON capture has no test run names")
	}
	originalSignatures := phase38GoJSONRunPassSignatures(t, raw)
	if len(originalSignatures) == 0 {
		t.Fatal("real Go JSON capture has no run/pass test events")
	}
	var mutated bytes.Buffer
	packageFields := 0
	for _, line := range bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
		var item map[string]json.RawMessage
		if err := json.Unmarshal(line, &item); err != nil {
			t.Fatalf("real Go JSON event is invalid before package mutation: %v", err)
		}
		if _, ok := item["Package"]; !ok {
			t.Fatal("real Go JSON event omits Package")
		}
		item["Package"] = json.RawMessage(`"wrong/package"`)
		encoded, err := json.Marshal(item)
		if err != nil {
			t.Fatalf("could not encode wrong-package Go JSON event: %v", err)
		}
		mutated.Write(encoded)
		mutated.WriteByte('\n')
		packageFields++
	}
	if packageFields == 0 {
		t.Fatal("real Go JSON capture had no package fields to mutate")
	}
	result := mutated.Bytes()
	if !reflect.DeepEqual(originalSignatures, phase38GoJSONRunPassSignatures(t, result)) {
		t.Fatal("Package mutation changed Go JSON run/pass event identities")
	}
	for _, name := range names {
		if !phase38HasJSONSignature(originalSignatures, "run", name) || !phase38HasJSONSignature(originalSignatures, "pass", name) {
			t.Fatalf("real Go JSON capture lacks a run/pass pair for %q", name)
		}
	}
	return bytes.Clone(result)
}

func phase38MutateGoJSONTestEvent(t *testing.T, raw []byte, testName, action, replacementAction string) []byte {
	t.Helper()
	if len(raw) == 0 || !bytes.HasSuffix(raw, []byte("\n")) {
		t.Fatal("real Go JSON capture is empty or incomplete")
	}
	var mutated bytes.Buffer
	matched := 0
	for _, line := range bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
		var item map[string]json.RawMessage
		if err := json.Unmarshal(line, &item); err != nil {
			t.Fatalf("real Go JSON event is invalid before test-event mutation: %v", err)
		}
		var gotAction, gotTest string
		if err := json.Unmarshal(item["Action"], &gotAction); err != nil {
			t.Fatalf("Go JSON event has invalid Action before mutation: %v", err)
		}
		if err := json.Unmarshal(item["Test"], &gotTest); err != nil && len(item["Test"]) > 0 {
			t.Fatalf("Go JSON event has invalid Test before mutation: %v", err)
		}
		if gotAction == action && gotTest == testName {
			matched++
			if replacementAction == "" {
				continue
			}
			item["Action"], _ = json.Marshal(replacementAction)
		}
		encoded, err := json.Marshal(item)
		if err != nil {
			t.Fatalf("could not encode mutated Go JSON event: %v", err)
		}
		mutated.Write(encoded)
		mutated.WriteByte('\n')
	}
	if matched != 1 {
		t.Fatalf("expected one %s event for %q to mutate, found %d", action, testName, matched)
	}
	return bytes.Clone(mutated.Bytes())
}

func phase38GoJSONRunPassSignatures(t *testing.T, raw []byte) []string {
	t.Helper()
	var signatures []string
	for _, line := range bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
		var item struct {
			Action string `json:"Action"`
			Test   string `json:"Test"`
		}
		if err := json.Unmarshal(line, &item); err != nil {
			t.Fatalf("Go JSON event is invalid while checking run/pass names: %v", err)
		}
		if item.Action == "run" || item.Action == "pass" {
			signatures = append(signatures, item.Action+"\x00"+item.Test)
		}
	}
	return signatures
}

func phase38HasJSONSignature(signatures []string, action, name string) bool {
	for _, signature := range signatures {
		if signature == action+"\x00"+name {
			return true
		}
	}
	return false
}

func phase38ProducerJSONMutationEnv(t *testing.T, raw []byte) []string {
	t.Helper()
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("could not locate Go for producer JSON mutation control: %v", err)
	}
	fakeBin := t.TempDir()
	jsonPath := filepath.Join(fakeBin, "real-go-test.json")
	if err := os.WriteFile(jsonPath, raw, 0o600); err != nil {
		t.Fatalf("could not save mutated real Go JSON capture: %v", err)
	}
	fakeGo := filepath.Join(fakeBin, "go")
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = test ] && [ \"$2\" = -json ]; then\n" +
		"  cat \"$PHASE38_TEST_JSON\"\n" +
		"  exit $?\n" +
		"fi\n" +
		"exec \"$PHASE38_REAL_GO\" \"$@\"\n"
	if err := os.WriteFile(fakeGo, []byte(script), 0o755); err != nil {
		t.Fatalf("could not create bounded Go JSON mutation wrapper: %v", err)
	}
	env := phase38EnvWith(os.Environ(), "PATH", fakeBin+":"+os.Getenv("PATH"))
	env = phase38EnvWith(env, "PHASE38_REAL_GO", goBinary)
	env = phase38EnvWith(env, "PHASE38_TEST_JSON", jsonPath)
	env = phase38EnvWith(env, "GOCACHE", "/tmp/ai-lang-verification-gocache")
	return env
}

func phase38CaptureProducerOutput(t *testing.T, output, control string) ([]byte, []string) {
	t.Helper()
	var raw []byte
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, "phase38-control-events-hex "+control+" ") {
			fields := strings.Fields(line)
			if len(fields) != 3 {
				t.Fatalf("malformed producer event record %q", line)
			}
			decoded, err := hex.DecodeString(fields[2])
			if err != nil {
				t.Fatalf("producer event record is not lowercase hex: %v", err)
			}
			if hex.EncodeToString(decoded) != fields[2] {
				t.Fatalf("producer event record does not round-trip through lowercase hex")
			}
			raw = decoded
		}
	}
	if len(raw) == 0 {
		t.Fatalf("producer did not emit raw event bytes: %q", output)
	}
	var names []string
	for _, line := range bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
		var item struct {
			Action string `json:"Action"`
			Test   string `json:"Test"`
		}
		if err := json.Unmarshal(line, &item); err != nil {
			t.Fatalf("producer captured invalid go test JSON: %v", err)
		}
		if item.Test != "" && item.Action == "run" {
			names = append(names, item.Test)
		}
	}
	return raw, names
}

func phase38ReplaceNth(input, old, replacement []byte, nth int) ([]byte, bool) {
	if nth < 1 {
		return input, false
	}
	start := 0
	for i := 1; i <= nth; i++ {
		rel := bytes.Index(input[start:], old)
		if rel < 0 {
			return input, false
		}
		start += rel
		if i == nth {
			return bytes.Join([][]byte{input[:start], replacement, input[start+len(old):]}, nil), true
		}
		start += len(old)
	}
	return input, false
}

func phase38RunBinding(t *testing.T, fixture phase38BindingFixture, run phase38RunFixture, linux, macos []byte) phase33CommandResult {
	return phase38RunBindingWithOrder(t, fixture, run, linux, macos, false)
}

func phase38RunBindingWithOrder(t *testing.T, fixture phase38BindingFixture, run phase38RunFixture, linux, macos []byte, reverse bool) phase33CommandResult {
	t.Helper()
	phase38WriteJSON(t, fixture.root, fixture.runPath, run)
	phase38Write(t, fixture.root, fixture.linuxPath, linux)
	phase38Write(t, fixture.root, fixture.macosPath, macos)
	logs := map[string][]byte{"Linux": linux, "macOS": macos}
	for i := range run.Logs {
		data := logs[run.Logs[i].Host]
		digest := sha256.Sum256(data)
		run.Logs[i].Bytes, run.Logs[i].SHA256 = int64(len(data)), hex.EncodeToString(digest[:])
	}
	phase38WriteJSON(t, fixture.root, fixture.runPath, run)
	firstPath, secondPath := fixture.linuxPath, fixture.macosPath
	if reverse {
		firstPath, secondPath = secondPath, firstPath
	}
	return phase33RunAtEnv(t, fixture.root, "scripts/check-milestone-binding.sh", envWith("EXPECTED_CODEDIGEST", fixture.digest),
		"run", fixture.freezePath, fixture.runPath, firstPath, secondPath)
}

func phase38RunBindingFromFiles(t *testing.T, fixture phase38BindingFixture) phase33CommandResult {
	t.Helper()
	return phase33RunAtEnv(t, fixture.root, "scripts/check-milestone-binding.sh", envWith("EXPECTED_CODEDIGEST", fixture.digest),
		"run", fixture.freezePath, fixture.runPath, fixture.linuxPath, fixture.macosPath)
}

func phase38RequireRefusal(t *testing.T, got phase33CommandResult, reason string) {
	t.Helper()
	if got.exit == 0 || !strings.Contains(got.stdout+got.stderr, "phase38 binding: status=fail reason="+reason) {
		t.Fatalf("wanted binding refusal %q, got exit=%d stdout=%q stderr=%q", reason, got.exit, got.stdout, got.stderr)
	}
}

func phase38Write(t *testing.T, root, name string, data []byte) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func phase38GitBytes(t *testing.T, root string, arguments ...string) []byte {
	t.Helper()
	full := append([]string{"-C", root}, arguments...)
	result := testsupport.RunCLI(t, "git", nil, full...)
	if result.Exit != 0 {
		t.Fatalf("git %v: exit=%d stdout=%q stderr=%q", arguments, result.Exit, result.Stdout, result.Stderr)
	}
	return result.Stdout
}

func phase38GitOutput(t *testing.T, root string, arguments ...string) string {
	t.Helper()
	return strings.TrimSpace(string(phase38GitBytes(t, root, arguments...)))
}

func phase38MergeOnlyRoundTrip(t *testing.T, fixture phase38BindingFixture, path string, changed, baseline []byte) {
	t.Helper()
	root := fixture.root
	mainBranch := phase38GitOutput(t, root, "branch", "--show-current")
	phase32Git(t, root, "checkout", "-b", "phase38-merge-add")
	phase38Write(t, root, ".planning/merge-add.md", []byte("planning branch one\n"))
	phase32Git(t, root, "add", ".planning/merge-add.md")
	phase32Git(t, root, "commit", "-qm", "planning branch one")
	phase32Git(t, root, "checkout", mainBranch)
	phase32Git(t, root, "merge", "--no-ff", "--no-commit", "phase38-merge-add")
	phase38Write(t, root, path, changed)
	phase32Git(t, root, "add", path)
	phase32Git(t, root, "commit", "-qm", "merge-only path introduction")
	phase32Git(t, root, "checkout", "-b", "phase38-merge-remove", fixture.freeze.FreezeSHA)
	phase38Write(t, root, ".planning/merge-remove.md", []byte("planning branch two\n"))
	phase32Git(t, root, "add", ".planning/merge-remove.md")
	phase32Git(t, root, "commit", "-qm", "planning branch two")
	phase32Git(t, root, "checkout", mainBranch)
	phase32Git(t, root, "merge", "--no-ff", "--no-commit", "phase38-merge-remove")
	phase38Write(t, root, path, baseline)
	phase32Git(t, root, "add", path)
	phase32Git(t, root, "commit", "-qm", "merge-only path removal")
}

func phase38BindFixtureAtHead(t *testing.T, fixture *phase38BindingFixture) {
	t.Helper()
	head := phase32GateHead(t, fixture.root)
	digest := phase32ShDigest(t, fixture.root)
	fixture.freeze.FreezeSHA, fixture.freeze.CodeDigest, fixture.digest = head, digest, digest
	manifest := mustRead(t, filepath.Join(fixture.root, filepath.FromSlash(fixture.freeze.Manifest.Path)))
	fixture.freeze.Manifest.SHA256 = phase38SHA256(manifest)
	config := mustRead(t, filepath.Join(fixture.root, filepath.FromSlash(fixture.freeze.WorkspaceConfig.Path)))
	fixture.freeze.WorkspaceConfig.SHA256 = phase38SHA256(config)
	for kind, link := range fixture.freeze.Preparation {
		data := phase38PreparationRecord(kind, head, digest, link.Disposition)
		phase38Write(t, fixture.root, link.Path, data)
		link.SHA256, link.SourceSHA, link.CodeDigest = phase38SHA256(data), head, digest
		fixture.freeze.Preparation[kind] = link
	}
	run := fixture.run
	run.HeadSHA, run.IngestBaseSHA = head, head
	for i := range run.Artifacts {
		hostOS := "ubuntu-latest"
		if strings.Contains(run.Artifacts[i].Name, "macos-latest") {
			hostOS = "macos-latest"
		}
		run.Artifacts[i].Name = fmt.Sprintf("phase38-receipt-%s-%s-%d-%d", hostOS, head, run.RunID, run.Attempt)
	}
	for i := range run.Logs {
		var data []byte
		switch run.Logs[i].Host {
		case "Linux":
			data = phase38SyntheticLog("Linux", head, digest, run.RunID, run.Attempt, "smoke", "./cmd/schway", []string{"TestSmoke"}, phase38SyntheticEvents("run", "output", "pass"))
		case "macOS":
			data = phase38SyntheticLog("macOS", head, digest, run.RunID, run.Attempt, "smoke", "./cmd/schway", []string{"TestSmoke"}, phase38SyntheticEvents("run", "output", "pass"))
		default:
			t.Fatalf("unexpected fixture host %q", run.Logs[i].Host)
		}
		sum := sha256.Sum256(data)
		run.Logs[i].Bytes, run.Logs[i].SHA256 = int64(len(data)), hex.EncodeToString(sum[:])
		if run.Logs[i].Host == "Linux" {
			fixture.linuxLog = data
		} else {
			fixture.macosLog = data
		}
	}
	fixture.run = run
}

func phase38WriteJSON(t *testing.T, root, name string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	phase38Write(t, root, name, append(data, '\n'))
}
