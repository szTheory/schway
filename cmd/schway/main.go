package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"github.com/szTheory/schway/internal/compiler/evidence"
	"github.com/szTheory/schway/internal/compiler/execution"
	"github.com/szTheory/schway/internal/compiler/exitcode"
	"github.com/szTheory/schway/internal/compiler/measure"
	"github.com/szTheory/schway/internal/compiler/native"
	"github.com/szTheory/schway/internal/compiler/protocol"
	"github.com/szTheory/schway/internal/compiler/session"
	"github.com/szTheory/schway/internal/compiler/surfacemanifest"
)

const (
	exitSuccess       = exitcode.Success
	exitInvalidSource = exitcode.Invalid
	exitOperational   = exitcode.Operational
	exitUsage         = exitcode.Usage
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	// Source applications have a separate grammar from conformance runs. Find
	// their first separator before global extractors can consume opaque argv.
	if hasSeparatorMarkedSourceRun(args) {
		return runFileApplication(args)
	}
	// Route the application command before global flag extraction so the token
	// after `--` stays opaque, even when it is spelled like a lang flag.
	if len(args) > 0 && args[0] == "surface" {
		return runSurface(args)
	}
	if len(args) > 1 && args[0] == "--json" && args[1] == "surface" {
		return runSurface(args)
	}
	if len(args) > 0 && args[0] == "app" {
		return runApplication(args)
	}
	if len(args) > 1 && args[0] == "--json" && args[1] == "app" {
		return runApplication(args[1:])
	}
	args, jsonMode, ok := extractJSON(args)
	if !ok {
		return emit(usageResult(), true, false)
	}
	args, depth, ok := extractDepth(args)
	if !ok {
		return emit(usageResult(), jsonMode, false)
	}
	args, kind, cursor, ok := extractKindAndCursor(args)
	if !ok {
		return emit(usageResult(), jsonMode, false)
	}
	args, expand, ok := extractExpand(args)
	if !ok {
		return emit(usageResult(), jsonMode, false)
	}
	if len(args) == 4 && args[0] == "build" && args[2] == "--output" {
		return runBuild(args[1], args[3], jsonMode)
	}
	if len(args) == 6 && args[0] == "build" {
		if args[2] == "--manifest" && args[4] == "--output" {
			return runBuild(args[1], args[5], jsonMode, args[3])
		}
		if args[2] == "--output" && args[4] == "--manifest" {
			return runBuild(args[1], args[3], jsonMode, args[5])
		}
	}
	if len(args) == 3 && args[0] == "explain" {
		return runExplain(args[1], args[2], depth, jsonMode)
	}
	if len(args) == 3 && args[0] == "query" {
		return runQuery(args[1], args[2], kind, cursor, depth, jsonMode)
	}
	if len(args) == 2 && args[0] == "format" {
		return runFormat(args[1], false, jsonMode)
	}
	if len(args) == 3 && args[0] == "format" && args[1] == "--check" {
		return runFormat(args[2], true, jsonMode)
	}
	if len(args) == 2 && args[0] == "check" {
		return runCheck(args[1], jsonMode)
	}
	if len(args) == 2 && args[0] == "evidence" {
		return runEvidence(args[1], jsonMode)
	}
	if len(args) == 4 && args[0] == "evidence" && args[1] == "--validate" {
		return runEvidenceValidation(args[2], args[3], expand, jsonMode)
	}
	if len(args) == 2 && args[0] == "verify" {
		return runVerify(args[1], jsonMode)
	}
	if len(args) == 1 && args[0] == "stats" {
		return runStats()
	}
	if len(args) == 4 && args[0] == "interface" && args[1] == "export" {
		return runInterfaceExport(args[2], args[3], jsonMode)
	}
	if len(args) == 4 && args[0] == "interface" && args[1] == "core" {
		return runInterfaceCore(args[2], args[3], jsonMode)
	}
	if len(args) == 4 && args[0] == "interface" && args[1] == "check" {
		return runInterfaceCheck(args[2], args[3], jsonMode)
	}
	if len(args) == 2 && args[0] == "debug-map" {
		return runDebugMap(args[1], "", jsonMode)
	}
	if len(args) == 3 && args[0] == "debug-map" {
		return runDebugMap(args[1], args[2], jsonMode)
	}
	if len(args) == 3 && args[0] == "run" && strings.HasPrefix(args[1], "--engine=") {
		engine := strings.TrimPrefix(args[1], "--engine=")
		switch engine {
		case "interpreter":
			return runInterpreter(args[2], jsonMode)
		case "native":
			return runNative(args[2], jsonMode)
		default:
			return emit(problemResult("run", protocol.StatusUsage, "tool.unsupported_engine", "expected interpreter or native"), jsonMode, false)
		}
	}
	return emit(usageResult(), jsonMode, false)
}

func runSurface(raw []string) int {
	valid := len(raw) == 2 && (raw[0] == "surface" && raw[1] == "--json" || raw[0] == "--json" && raw[1] == "surface")
	if !valid {
		jsonMode := false
		for _, arg := range raw {
			if arg == "--json" {
				jsonMode = true
			}
		}
		return emit(usageResult(), jsonMode, false)
	}
	data, err := surfacemanifest.JSON(surfacemanifest.Current())
	if err != nil {
		return emit(problemResult("surface", protocol.StatusOperational, "tool.encode_failed", "unable to encode current surface"), true, false)
	}
	if _, err := os.Stdout.Write(data); err != nil {
		return exitOperational
	}
	return exitSuccess
}

func runFormat(path string, checkOnly, jsonMode bool) int {
	result, err := session.FormatCommandFile(path, checkOnly)
	if err != nil {
		return emit(problemResult("format", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	if !checkOnly && !jsonMode && result.Status == protocol.StatusPass {
		if _, err := os.Stdout.Write([]byte(result.Formatted)); err != nil {
			return emit(problemResult("format", protocol.StatusOperational, "tool.write_failed", "unable to write output"), false, false)
		}
		return exitSuccess
	}
	return emit(result, jsonMode, false)
}

func runNative(path string, jsonMode bool) int {
	result, err := session.RunNativeCommandFile(context.Background(), path, native.DefaultRunner())
	if err != nil {
		return emit(problemResult("run", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

const fileRunUsage = "usage: schway run --engine=interpreter SOURCE -- PATH\n       schway run --engine=native SOURCE --manifest MANIFEST -- PATH"

type fileRunSpec struct {
	engine   string
	source   string
	manifest string
	path     string
}

// hasSeparatorMarkedSourceRun recognizes only `run` after any leading global
// presentation flags. The no-separator conformance form stays on its existing
// path through runInterpreter/runNative.
func hasSeparatorMarkedSourceRun(args []string) bool {
	separator := -1
	for index, argument := range args {
		if argument == "--" {
			separator = index
			break
		}
	}
	if separator < 0 {
		return false
	}
	index := 0
	for index < separator {
		argument := args[index]
		switch {
		case argument == "--json", argument == "--expand",
			strings.HasPrefix(argument, "--depth="),
			strings.HasPrefix(argument, "--kind="),
			strings.HasPrefix(argument, "--cursor="):
			index++
		case argument == "run":
			return true
		default:
			return false
		}
	}
	return false
}

func parseFileRun(args []string) (fileRunSpec, bool) {
	separator := -1
	for index, argument := range args {
		if argument == "--" {
			separator = index
			break
		}
	}
	if separator < 0 || separator+2 != len(args) || len(args) == 0 || args[0] != "run" {
		return fileRunSpec{}, false
	}
	spec := fileRunSpec{path: args[separator+1]}
	seenEngine, seenManifest := false, false
	for index := 1; index < separator; index++ {
		argument := args[index]
		switch {
		case strings.HasPrefix(argument, "--engine="):
			if seenEngine {
				return fileRunSpec{}, false
			}
			seenEngine = true
			spec.engine = strings.TrimPrefix(argument, "--engine=")
			if spec.engine != "interpreter" && spec.engine != "native" {
				return fileRunSpec{}, false
			}
		case argument == "--manifest":
			if seenManifest || index+1 >= separator || args[index+1] == "" {
				return fileRunSpec{}, false
			}
			seenManifest = true
			spec.manifest = args[index+1]
			index++
		case strings.HasPrefix(argument, "--"):
			return fileRunSpec{}, false
		default:
			if spec.source != "" || argument == "" {
				return fileRunSpec{}, false
			}
			spec.source = argument
		}
	}
	if !seenEngine || spec.source == "" || (spec.engine == "native") != seenManifest {
		return fileRunSpec{}, false
	}
	return spec, true
}

func runFileApplication(args []string) int {
	spec, ok := parseFileRun(args)
	if !ok {
		fmt.Fprintln(os.Stderr, fileRunUsage)
		return exitUsage
	}
	if spec.path == "" {
		return exitcode.AppInputRefused
	}
	if len(spec.path) > native.MaxApplicationArgumentBytes {
		fmt.Fprintln(os.Stderr, "schway run: input exceeds 4096 bytes")
		return exitcode.AppInputRefused
	}
	if strings.IndexByte(spec.path, 0) >= 0 {
		fmt.Fprintln(os.Stderr, "schway run: input contains NUL")
		return exitcode.AppInputRefused
	}

	checked, err := session.CheckCommandFile(spec.source)
	if err != nil {
		fmt.Fprintln(os.Stderr, "schway run: unable to read source")
		return exitOperational
	}
	checked.Command = "run"
	if checked.Status != protocol.StatusPass {
		return emit(checked, false, false)
	}

	if spec.engine == "interpreter" {
		result, diagnostics, err := session.RunInterpreterFileApplication(spec.source, spec.path)
		if len(diagnostics) > 0 {
			checked.Status = protocol.StatusInvalid
			checked.Diagnostics = diagnostics
			return emit(checked, false, false)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "schway run: interpreter file application failed")
			return exitOperational
		}
		if result.ExplicitOutput {
			outputExit, outputDiagnostic := writeUnitFileApplicationOutcome(os.Stdout, result.Output, result.OutputLimitExceeded)
			if outputDiagnostic != "" {
				fmt.Fprintln(os.Stderr, outputDiagnostic)
				if outputExit != exitSuccess {
					return outputExit
				}
			}
		} else if len(result.Output) > 0 {
			if _, err := os.Stdout.Write(result.Output); err != nil {
				fmt.Fprintln(os.Stderr, "schway run: unable to write application output")
				return exitOperational
			}
		}
		switch result.Execution.Outcome.Kind {
		case execution.OutcomeReturned:
			return exitSuccess
		case execution.OutcomeTypedFailure:
			if result.Execution.Outcome.Value != "" {
				fmt.Fprintf(os.Stderr, "FileError.%s\n", result.Execution.Outcome.Value)
			}
			return exitcode.AppInputRefused
		default:
			// Evidence-disabled interpreter results intentionally omit defect
			// details. Preserve any completed output and keep the checked defect
			// a failure rather than converting its zero value into success.
			return exitcode.AppInputRefused
		}
	}
	return runNativeFileApplication(spec)
}

func writeUnitFileApplicationOutput(destination io.Writer, data []byte) error {
	if len(data) == 0 {
		return nil
	}
	written, err := destination.Write(data)
	if err != nil {
		return err
	}
	if written != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

func writeUnitFileApplicationOutcome(destination io.Writer, data []byte, limitExceeded bool) (int, string) {
	if err := writeUnitFileApplicationOutput(destination, data); err != nil {
		return exitOperational, "schway: unable to write application output"
	}
	if limitExceeded {
		return exitcode.AppInputRefused, "schway: application output limit exceeded"
	}
	return exitSuccess, ""
}

func runNativeFileApplication(spec fileRunSpec) (exit int) {
	tempDir, err := os.MkdirTemp("", "schway-run-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "schway run: unable to create private build directory")
		return exitOperational
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil && exit == exitSuccess {
			fmt.Fprintln(os.Stderr, "schway run: unable to remove private build directory")
			exit = exitOperational
		}
	}()

	artifact := filepath.Join(tempDir, "application")
	_, diagnostics, err := session.BuildApplicationFile(context.Background(), spec.source, artifact, native.DefaultRunner(), spec.manifest)
	if len(diagnostics) > 0 {
		checked, checkErr := session.CheckCommandFile(spec.source)
		if checkErr == nil {
			checked.Command = "run"
			checked.Status = protocol.StatusInvalid
			checked.Diagnostics = diagnostics
			return emit(checked, false, false)
		}
		fmt.Fprintln(os.Stderr, "schway run: source admission refused")
		return exitInvalidSource
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "schway run: native build failed")
		return exitOperational
	}

	outcome, err := native.RunApplication(context.Background(), artifact, spec.path, os.Stdout, os.Stderr)
	if err != nil {
		if outcome.Diagnostic != "" {
			fmt.Fprintf(os.Stderr, "schway run: %s\n", outcome.Diagnostic)
		}
		return appRunExitCode(outcome, err)
	}
	switch outcome.Kind {
	case native.RunTimedOut, native.RunLaunchError:
		fmt.Fprintf(os.Stderr, "schway run: %s\n", outcome.Diagnostic)
	case native.RunExited, native.RunSignaled:
	default:
		fmt.Fprintln(os.Stderr, "schway run: invalid process outcome")
		return exitcode.AppLaunchError
	}
	return appRunExitCode(outcome, nil)
}

func runBuild(sourcePath, outputPath string, jsonMode bool, manifestPath ...string) int {
	receipt, result, err := session.BuildApplicationCommandFile(context.Background(), sourcePath, outputPath, native.DefaultRunner(), manifestPath...)
	if len(result.Diagnostics) > 0 {
		return emit(result, jsonMode, false)
	}
	if err != nil {
		code := "native.build_failed"
		var toolError *native.ToolError
		if errors.As(err, &toolError) && toolError.Code != "" {
			code = toolError.Code
		}
		message := "unable to build retained application: " + err.Error()
		return emit(problemResult("build", protocol.StatusOperational, code, message), jsonMode, false)
	}
	if jsonMode {
		if err := json.NewEncoder(os.Stdout).Encode(receipt); err != nil {
			fmt.Fprintln(os.Stderr, "build: unable to write build receipt summary")
			return exitOperational
		}
		return exitSuccess
	}
	if _, err := fmt.Fprintf(os.Stdout, "built %s\n", outputPath); err != nil {
		return exitOperational
	}
	return exitSuccess
}

func runApplication(args []string) int {
	if len(args) > 1 && args[1] == "verify" {
		return runApplicationVerify(args)
	}
	return runApplicationRun(args)
}

func runApplicationRun(args []string) int {
	if len(args) < 5 || args[1] != "run" {
		fmt.Fprintln(os.Stderr, "usage: schway app run ARTIFACT [--report REPORT] [--evidence=events] -- INPUT")
		return exitUsage
	}
	separator := -1
	for index := 3; index < len(args); index++ {
		if args[index] == "--" {
			separator = index
			break
		}
	}
	if separator < 0 || separator+2 != len(args) {
		fmt.Fprintln(os.Stderr, "usage: schway app run ARTIFACT [--report REPORT] [--evidence=events] -- INPUT")
		return exitUsage
	}
	reportPath := ""
	evidenceMode := native.EvidenceDisabled
	seenReport, seenEvidence := false, false
	for index := 3; index < separator; index++ {
		switch {
		case args[index] == "--report":
			if seenReport || index+1 >= separator || args[index+1] == "" {
				fmt.Fprintln(os.Stderr, "schway app run: --report requires one path and may appear only once")
				return exitUsage
			}
			seenReport = true
			reportPath = args[index+1]
			index++
		case args[index] == "--evidence=events":
			if seenEvidence {
				fmt.Fprintln(os.Stderr, "schway app run: --evidence may appear only once")
				return exitUsage
			}
			seenEvidence = true
			evidenceMode = native.EvidenceEvents
		case strings.HasPrefix(args[index], "--evidence="):
			fmt.Fprintln(os.Stderr, "schway app run: --evidence supports only events")
			return exitUsage
		default:
			fmt.Fprintln(os.Stderr, "schway app run: unknown option")
			return exitUsage
		}
	}
	if seenEvidence && !seenReport {
		fmt.Fprintln(os.Stderr, "schway app run: --evidence=events requires --report")
		return exitUsage
	}
	var outcome native.RunOutcome
	var err error
	if seenReport {
		outcome, _, err = native.RunApplicationWithEvidence(context.Background(), args[2], args[separator+1], reportPath, evidenceMode, os.Stdout, os.Stderr)
	} else {
		outcome, err = native.RunApplication(context.Background(), args[2], args[separator+1], os.Stdout, os.Stderr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "schway app run: %v\n", err)
		return appRunExitCode(outcome, err)
	}
	switch outcome.Kind {
	case native.RunTimedOut, native.RunLaunchError:
		fmt.Fprintf(os.Stderr, "schway app run: %s\n", outcome.Diagnostic)
	case native.RunExited, native.RunSignaled:
	default:
		fmt.Fprintln(os.Stderr, "schway app run: invalid process outcome")
	}
	return appRunExitCode(outcome, nil)
}

// appRunExitCode decides the app run exit status (D-08): a child exit status
// passes through unchanged; host-side failures use the app-run codes.
func appRunExitCode(outcome native.RunOutcome, err error) int {
	if err != nil {
		var toolError *native.ToolError
		if errors.As(err, &toolError) && (toolError.Code == "native.input_too_long" || toolError.Code == "native.input_contains_nul") {
			return exitcode.AppInputRefused
		}
		return exitcode.AppLaunchError
	}
	switch outcome.Kind {
	case native.RunExited:
		return outcome.ExitCode
	case native.RunSignaled:
		return exitcode.SignalExit(outcome.SignalNumber)
	case native.RunTimedOut:
		return exitcode.AppTimeout
	default:
		return exitcode.AppLaunchError
	}
}

func runApplicationVerify(args []string) int {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: schway app verify SOURCE --cases CASES --report REPORT")
		return exitUsage
	}
	casesPath, reportPath := "", ""
	seenCases, seenReport := false, false
	for index := 3; index < len(args); index++ {
		switch args[index] {
		case "--cases":
			if seenCases || index+1 >= len(args) || args[index+1] == "" {
				fmt.Fprintln(os.Stderr, "schway app verify: --cases requires one path and may appear only once")
				return exitUsage
			}
			seenCases = true
			casesPath = args[index+1]
			index++
		case "--report":
			if seenReport || index+1 >= len(args) || args[index+1] == "" {
				fmt.Fprintln(os.Stderr, "schway app verify: --report requires one path and may appear only once")
				return exitUsage
			}
			seenReport = true
			reportPath = args[index+1]
			index++
		case "--manifest":
			fmt.Fprintln(os.Stderr, "schway app verify: local C manifests are unsupported on the replay route")
			return exitUsage
		default:
			fmt.Fprintln(os.Stderr, "schway app verify: unknown option")
			return exitUsage
		}
	}
	if !seenCases || !seenReport {
		fmt.Fprintln(os.Stderr, "usage: schway app verify SOURCE --cases CASES --report REPORT")
		return exitUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	report, err := session.VerifyApplicationCasesFile(ctx, args[2], casesPath, reportPath, native.DefaultRunner())
	if err != nil {
		var refusal *session.SourceRefusalError
		if errors.As(err, &refusal) {
			fmt.Fprintf(os.Stderr, "schway app verify: source refused: %s\n", refusal.Code())
			result := protocol.New("app verify", protocol.StatusInvalid)
			result.Diagnostics = refusal.Diagnostics
			if refusal.Presentation != nil {
				result = protocol.WithPresentation(result, *refusal.Presentation)
			}
			human, renderErr := protocol.Human(result)
			if renderErr == nil {
				if _, detail, found := strings.Cut(human, "\n"); found {
					fmt.Fprint(os.Stderr, detail)
				}
			}
			if reportFailure := strings.TrimSpace(strings.TrimPrefix(err.Error(), refusal.Error())); reportFailure != "" {
				fmt.Fprintln(os.Stderr, reportFailure)
			}
			return exitInvalidSource
		}
		fmt.Fprintf(os.Stderr, "schway app verify: %v\n", err)
		return exitOperational
	}
	if !report.Verified {
		fmt.Fprintf(os.Stderr, "schway app verify: verification failed; see %s\n", reportPath)
		return exitOperational
	}
	fmt.Fprintf(os.Stdout, "verified %d replay cases\n", len(report.Cases))
	return exitSuccess
}

func runCheck(path string, jsonMode bool) int {
	result, err := session.CheckCommandFile(path)
	if err != nil {
		return emit(problemResult("check", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

func runInterpreter(path string, jsonMode bool) int {
	result, err := session.RunInterpreterCommandFile(path)
	if err != nil {
		return emit(problemResult("run", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

func runEvidence(path string, jsonMode bool) int {
	product, result, err := session.EvidenceCommandFile(context.Background(), path)
	if err != nil {
		// D-02-02: route the specific ValidationError code (e.g.
		// evidence.canonical_unstable) through to the CLI instead of
		// collapsing every build failure into the generic
		// evidence.operation_failed code that only tests could previously see.
		return emit(problemResult("evidence", protocol.StatusOperational, evidence.ErrorCode(err), "unable to construct evidence"), jsonMode, false)
	}
	if !jsonMode && result.Status == protocol.StatusPass {
		if _, err := os.Stdout.Write(product.ManifestBytes); err != nil {
			return emit(problemResult("evidence", protocol.StatusOperational, "tool.write_failed", "unable to write output"), false, false)
		}
		return exitSuccess
	}
	return emit(result, jsonMode, false)
}

func runEvidenceValidation(manifestPath, sourcePath string, expand, jsonMode bool) int {
	result := session.ValidateEvidenceExpanded(context.Background(), manifestPath, sourcePath, expand)
	return emit(result, jsonMode, false)
}

func runVerify(corpus string, jsonMode bool) int {
	if isPhase7Corpus(corpus) {
		result, err := session.VerifyPhase7ControlsAndWork(context.Background())
		if err != nil {
			return emit(problemResult("verify", protocol.StatusOperational, "tool.phase7_gate_failed", "unable to run the phase 7 control-and-work gate"), jsonMode, false)
		}
		return emit(result, jsonMode, false)
	}
	if isPhase6Corpus(corpus) {
		result, err := session.VerifyPhase6ControlsAndWork(context.Background())
		if err != nil {
			return emit(problemResult("verify", protocol.StatusOperational, "tool.phase6_gate_failed", "unable to run the phase 6 control-and-work gate"), jsonMode, false)
		}
		return emit(result, jsonMode, false)
	}
	if isPhase5Corpus(corpus) {
		result, err := session.VerifyPhase5ControlsAndWork(context.Background())
		if err != nil {
			if family := session.Phase16M004RefusalFamily(err); family != "" {
				return emit(problemResult("verify", protocol.StatusOperational, "verify.m004_refusal", family), jsonMode, false)
			}
			return emit(problemResult("verify", protocol.StatusOperational, "tool.phase5_gate_failed", "unable to run the phase 5 control-and-work gate"), jsonMode, false)
		}
		return emit(result, jsonMode, false)
	}
	result := session.VerifyCorpusFile(context.Background(), corpus, native.DefaultRunner())
	return emit(result, jsonMode, false)
}

// runStats is plan 06-15's small Go statistics seam for
// scripts/verify-phase6.sh's own D-06-19 20-sample observation loop: it
// reads newline-separated integer samples from stdin and prints their
// measure.Samples.Summary() (p50, p95, CoV, count) as a single line of
// JSON. This keeps the shell side of the sampling loop thin -- it drives
// the binary WarmSampleCount times and collects raw elapsed_ns values,
// then pipes them through THIS command -- rather than reimplementing
// sorted-index percentile selection in sed, so the statistical logic
// itself stays unit-tested Go (measure.Samples.Summary(), already covered
// by internal/compiler/measure's own test suite) instead of untested
// shell arithmetic.
func runStats() int {
	scanner := bufio.NewScanner(os.Stdin)
	var samples measure.Samples
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "stats: invalid sample %q: %v\n", line, err)
			return exitUsage
		}
		samples = append(samples, value)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "stats: %v\n", err)
		return exitOperational
	}
	summary, err := samples.Summary()
	if err != nil {
		fmt.Fprintf(os.Stderr, "stats: %v\n", err)
		return exitOperational
	}
	fmt.Printf("{\"p50\":%d,\"p95\":%d,\"cov\":%g,\"count\":%d}\n", summary.P50, summary.P95, summary.CoV, summary.Count)
	return exitSuccess
}

// isPhase7Corpus recognizes the testdata/phase07 corpus by its own
// characteristic marker fixture (call_basic.schway, the Phase 07 tracer
// fixture), the same dispatch-by-marker-file discipline isPhase5Corpus/
// isPhase6Corpus already established. Checked BEFORE isPhase6Corpus so a
// Phase 07 corpus is never accidentally swallowed by an earlier check; a
// directory with no Phase 07 marker falls through unchanged to the
// existing dispatch chain (isPhase6Corpus, isPhase5Corpus, then the
// default VerifyCorpusFile path). D-07-41: this dispatch lives at the CLI
// layer, mirroring isPhase5Corpus/isPhase6Corpus's own precedent of
// keeping session.go's generic VerifyCorpus untouched by each new phase.
func isPhase7Corpus(corpus string) bool {
	_, err := os.Stat(filepath.Join(corpus, "call_basic.schway"))
	return err == nil
}

// isPhase6Corpus recognizes the testdata/phase6 corpus by its own
// characteristic marker fixture (heldout_match_defect.schway, per
// testdata/phase6/README), the same dispatch-by-marker-file discipline
// isPhase5Corpus already established. Checked BEFORE isPhase5Corpus so a
// Phase 6 corpus is never accidentally swallowed by an earlier check; a
// directory with no Phase 6 marker falls through unchanged to the existing
// dispatch chain (isPhase5Corpus, then the default VerifyCorpusFile path).
func isPhase6Corpus(corpus string) bool {
	_, err := os.Stat(filepath.Join(corpus, "heldout_match_defect.schway"))
	return err == nil
}

// isPhase5Corpus recognizes the testdata/phase5 corpus by its own
// characteristic marker fixture (restrict_borrow.schway), the same
// dispatch-by-marker-file discipline session.VerifyCorpus itself uses to
// pick between the foreign/borrowed/owned corpora. D-05-17 requires the
// Phase 5 gate to be reachable through `schway verify testdata/phase5` (the
// mandatory verify/release cost lane scripts/verify-phase5.sh drives), but
// session.go stays untouched throughout Phase 5 (every new Phase 5
// surface lives in session_phase5*.go siblings) -- so this dispatch lives
// at the CLI layer instead of inside session.VerifyCorpus itself.
func isPhase5Corpus(corpus string) bool {
	_, err := os.Stat(filepath.Join(corpus, "restrict_borrow.schway"))
	return err == nil
}

// runInterfaceExport is OWN-04's producer-side CLI seam: it checks SRC,
// independently recomputes every declared public origin from the typed core
// alone, and — only on success — writes a body-stripped, digest-bound
// interface summary to OUT.
func runInterfaceExport(source, out string, jsonMode bool) int {
	result, err := session.InterfaceExportCommandFile(source, out)
	if err != nil {
		return emit(problemResult("interface", protocol.StatusOperational, "tool.operation_failed", "unable to export interface"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

// runInterfaceCore writes the checked-and-validated core artifact for SRC to
// OUT — a standalone way to obtain the exact bytes an interface summary's
// digest is bound to (a real pipeline already retains this from `lang
// check`).
func runInterfaceCore(source, out string, jsonMode bool) int {
	result, err := session.InterfaceCoreCommandFile(source, out)
	if err != nil {
		return emit(problemResult("interface", protocol.StatusOperational, "tool.operation_failed", "unable to write core artifact"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

// runInterfaceCheck is OWN-04's consumer-side CLI seam: a genuinely separate
// process invocation that decides origin/access questions from SUMMARY alone.
// CORE's bytes are hashed and compared against SUMMARY's recorded digest but
// are never decoded into a core.Program — this is the real second invocation
// success criterion 4 requires, not an in-process simulation.
func runInterfaceCheck(summary, core string, jsonMode bool) int {
	result, err := session.InterfaceCheckCommandFile(summary, core)
	if err != nil {
		return emit(problemResult("interface", protocol.StatusOperational, "tool.read_failed", "unable to read interface inputs"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

// runDebugMap is the bounded debug-lineage experiment's CLI seam
// (D-01..D-04, Task 03-07-01): with no query it dumps the full joined
// source/core/operation map for SRC; with a query it resolves a single
// operation ID, proving the honest not_captured report through the shipped
// binary for an ID the map never produced.
func runDebugMap(source, query string, jsonMode bool) int {
	result, err := session.DebugMapCommandFile(source, query)
	if err != nil {
		return emit(problemResult("debug-map", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

// runExplain is D-06-02's/D-06-04's CLI seam for the net-new `lang.explain/0`
// schema: it re-derives the requested diagnostic's bounded cause DAG from
// SRC on this cold invocation alone (D-06-02 forbids any persisted store or
// daemon a bare ID could resolve against, matching the `debug-map SRC
// [QUERY]` operand convention).
func runExplain(source, id string, depth int, jsonMode bool) int {
	result, err := session.ExplainCommandFile(source, id, depth)
	if err != nil {
		return emit(problemResult("explain", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

// runQuery is D-06-01's CLI seam for the net-new `lang.query/0` schema: one
// joined addressing surface over the five stable ID vocabularies already
// shipped in the tree, re-derived from SRC on this cold invocation alone
// (matching explain/debug-map's no-persisted-store discipline).
func runQuery(source, address, kind, cursor string, depth int, jsonMode bool) int {
	options := session.QueryOptions{Kind: kind, Cursor: cursor, Depth: depth}
	result, err := session.QueryCommandFile(source, address, options)
	if err != nil {
		return emit(problemResult("query", protocol.StatusOperational, "tool.read_failed", "unable to read input"), jsonMode, false)
	}
	return emit(result, jsonMode, false)
}

// extractKindAndCursor strips `--kind=K` and `--cursor=C` flags from args,
// mirroring extractDepth/extractJSON's own strip-and-report shape. A
// repeated flag is a usage error (returns ok=false), exactly like
// extractJSON's repeated-flag case.
func extractKindAndCursor(args []string) ([]string, string, string, bool) {
	filtered := make([]string, 0, len(args))
	kind := ""
	cursor := ""
	seenKind := false
	seenCursor := false
	for _, argument := range args {
		switch {
		case strings.HasPrefix(argument, "--kind="):
			if seenKind {
				return nil, "", "", false
			}
			seenKind = true
			kind = strings.TrimPrefix(argument, "--kind=")
		case strings.HasPrefix(argument, "--cursor="):
			if seenCursor {
				return nil, "", "", false
			}
			seenCursor = true
			cursor = strings.TrimPrefix(argument, "--cursor=")
		default:
			filtered = append(filtered, argument)
		}
	}
	return filtered, kind, cursor, true
}

// extractDepth strips one `--depth=N` flag from args, mirroring
// extractJSON's own strip-and-report shape. A missing flag resolves to
// protocol.ExplainDefaultDepth; a malformed or repeated flag is a usage
// error (returns ok=false), exactly like extractJSON's repeated-flag case.
func extractDepth(args []string) ([]string, int, bool) {
	filtered := make([]string, 0, len(args))
	depth := protocol.ExplainDefaultDepth
	seen := false
	for _, argument := range args {
		if strings.HasPrefix(argument, "--depth=") {
			if seen {
				return nil, 0, false
			}
			seen = true
			parsed, err := strconv.Atoi(strings.TrimPrefix(argument, "--depth="))
			if err != nil || parsed <= 0 {
				return nil, 0, false
			}
			depth = parsed
			continue
		}
		filtered = append(filtered, argument)
	}
	return filtered, depth, true
}

// extractExpand strips the boolean "--expand" flag (DX-03's evidence-trace
// expansion request), mirroring extractJSON's own boolean-flag-stripping
// shape exactly.
func extractExpand(args []string) ([]string, bool, bool) {
	filtered := make([]string, 0, len(args))
	expand := false
	for _, argument := range args {
		if argument == "--expand" {
			if expand {
				return nil, false, false
			}
			expand = true
			continue
		}
		filtered = append(filtered, argument)
	}
	return filtered, expand, true
}

func extractJSON(args []string) ([]string, bool, bool) {
	filtered := make([]string, 0, len(args))
	jsonMode := false
	for _, argument := range args {
		if argument == "--json" {
			if jsonMode {
				return nil, true, false
			}
			jsonMode = true
			continue
		}
		filtered = append(filtered, argument)
	}
	return filtered, jsonMode, true
}

func emit(result protocol.Result, jsonMode, forceStderr bool) int {
	result = result.Finalize()
	var encoded []byte
	var err error
	if jsonMode {
		encoded, err = protocol.JSON(result)
	} else {
		var humanOutput string
		humanOutput, err = protocol.Human(result)
		encoded = []byte(humanOutput)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "tool.encode_failed: unable to encode command result")
		return exitOperational
	}
	destination := io.Writer(os.Stdout)
	if !jsonMode && (result.Status != protocol.StatusPass || forceStderr) {
		destination = os.Stderr
	}
	if _, err := destination.Write(encoded); err != nil {
		return exitOperational
	}
	return protocol.ExitCode(result.Status)
}

func problemResult(command, status, code, message string) protocol.Result {
	result := protocol.New(command, status)
	result.Diagnostics = []diagnostic.Diagnostic{diagnostic.Error(code, diagnostic.Span{}, message)}
	return result
}

func usageResult() protocol.Result {
	return problemResult("usage", protocol.StatusUsage, "tool.usage", "usage: schway [--json] surface --json | build SOURCE --output ARTIFACT [--manifest MANIFEST] | build SOURCE --manifest MANIFEST --output ARTIFACT | app run ARTIFACT [--report REPORT] [--evidence=events] -- INPUT | app verify SOURCE --cases CASES --report REPORT | format [--check] FILE | check FILE | run --engine=interpreter|native FILE | run --engine=interpreter SOURCE -- PATH | run --engine=native SOURCE --manifest MANIFEST -- PATH | evidence FILE | evidence --validate MANIFEST FILE [--expand] | verify CORPUS | interface export SRC OUT | interface core SRC OUT | interface check SUMMARY CORE | debug-map SRC [QUERY] | stats | explain SRC ID [--depth=N] | query SRC ID_OR_PATTERN [--kind=symbol|type|ownership|dependency|test] [--depth=N] [--cursor=C]; imports load only in: "+strings.Join(check.ModuleAwareRoutes(), ", "))
}
