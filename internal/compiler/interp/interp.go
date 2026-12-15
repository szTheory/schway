package interp

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/execution"
)

const Schema = execution.Schema0

// ErrEvidenceCapacityExhausted reports that an interpreter result is real
// but its optional execution evidence is incomplete.
var ErrEvidenceCapacityExhausted = errors.New("interp.evidence_capacity_exhausted")

type interpreterEvidenceLimits struct {
	pathBytes  int
	eventBytes int
	totalBytes int
	maxOrdinal uint64
}

var interpreterEvidenceLimitsForTest *interpreterEvidenceLimits

const maxPortableCallOrdinal = uint64(2147483647)

type eventPair struct{ invocation, id string }

type interpreterEvidence struct {
	pathLimit, eventLimit, totalLimit int
	maxOrdinal                        uint64
	pathBytes, eventBytes             int
	maxEvents                         int
	occurrences                       map[eventPair]uint64
	events                            int
	rootReserved                      bool
	exhausted                         bool
	terminalReason                    string
}

type evidenceCapacityError struct{ reason string }

func (e *evidenceCapacityError) Error() string {
	if e == nil || e.reason == "" {
		return ErrEvidenceCapacityExhausted.Error()
	}
	return ErrEvidenceCapacityExhausted.Error() + ": " + e.reason
}

func (e *evidenceCapacityError) Unwrap() error { return ErrEvidenceCapacityExhausted }

func newInterpreterEvidence() *interpreterEvidence {
	limits := interpreterEvidenceLimits{
		pathBytes: execution.MaxDocumentBytes, eventBytes: execution.MaxDocumentBytes,
		totalBytes: execution.MaxDocumentBytes, maxOrdinal: maxPortableCallOrdinal,
	}
	if interpreterEvidenceLimitsForTest != nil {
		limits = *interpreterEvidenceLimitsForTest
	}
	maxEvents := limits.totalBytes / 256
	if maxEvents < 1 {
		maxEvents = 1
	}
	return &interpreterEvidence{
		pathLimit: limits.pathBytes, eventLimit: limits.eventBytes, totalLimit: limits.totalBytes,
		maxOrdinal: limits.maxOrdinal, maxEvents: maxEvents,
		occurrences: make(map[eventPair]uint64),
	}
}

func (e *interpreterEvidence) exhaust(reason string) {
	if e == nil {
		return
	}
	if reason != "" {
		e.noteTerminal(reason)
	}
	e.exhausted = true
	e.occurrences = nil
}

func (e *interpreterEvidence) noteTerminal(reason string) {
	if e == nil || reason == "" || e.terminalReason != "" {
		return
	}
	const maxReasonBytes = 128
	if len(reason) > maxReasonBytes {
		reason = strings.Clone(reason[:maxReasonBytes])
	}
	e.terminalReason = reason
}

func (e *interpreterEvidence) capacityError() error {
	if e == nil || !e.exhausted {
		return nil
	}
	return &evidenceCapacityError{reason: e.terminalReason}
}

func (e *interpreterEvidence) reserveRoot(entryID string) bool {
	if e == nil || e.exhausted {
		return false
	}
	size := len("inv:entry:") + invocationComponentLength(entryID)
	if size > e.pathLimit || size > e.totalLimit {
		e.exhaust("")
		return false
	}
	e.pathBytes = size
	e.rootReserved = true
	return true
}

func (e *interpreterEvidence) reserveChild(parent, callID string, ordinal uint64) bool {
	if e == nil || e.exhausted {
		return false
	}
	size := len(parent) + 2 + invocationComponentLength(callID) + len(strconv.FormatUint(ordinal, 10))
	if size < len(parent) || size > e.pathLimit-e.pathBytes || e.pathBytes+size > e.totalLimit-e.eventBytes {
		e.exhaust("")
		return false
	}
	e.pathBytes += size
	return true
}

func invocationComponentLength(value string) int {
	length := 0
	for index := 0; index < len(value); index++ {
		b := value[index]
		if b == ':' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '.' || b == '_' || b == '~' {
			length++
		} else {
			length += 3
		}
	}
	return length
}

func (e *interpreterEvidence) record(events []Event, event Event) []Event {
	if e == nil {
		return append(events, event)
	}
	if event.Kind == "function.defected" {
		e.noteTerminal(event.Output)
	}
	if e.exhausted {
		return nil
	}
	key := eventPair{invocation: event.Invocation, id: event.ID}
	ordinal := e.occurrences[key]
	event.Occurrence = ordinal
	if ordinal == ^uint64(0) {
		e.exhaust("")
		return nil
	}
	e.occurrences[key] = ordinal + 1
	if e.events >= e.maxEvents {
		e.exhaust("")
		return nil
	}
	available := e.eventLimit - e.eventBytes
	if totalAvailable := e.totalLimit - e.pathBytes - e.eventBytes; totalAvailable < available {
		available = totalAvailable
	}
	comma := 0
	if e.events > 0 {
		comma = 1
		available--
	}
	encodedSize, ok := interpreterEventJSONSize(event, available)
	if !ok {
		e.exhaust("")
		return nil
	}
	e.eventBytes += encodedSize + comma
	e.events++
	return append(events, event)
}

func interpreterEventJSONSize(event Event, limit int) (int, bool) {
	if limit < 2 {
		return 0, false
	}
	size, fields := 2, 0 // braces
	add := func(n int) bool {
		separator := 0
		if fields > 0 {
			separator = 1
		}
		if n < 0 || n > limit-size-separator {
			return false
		}
		size += separator + n
		fields++
		return true
	}
	stringField := func(key, value string, optional bool) bool {
		if optional && value == "" {
			return true
		}
		separator := 0
		if fields > 0 {
			separator = 1
		}
		encodedSize, ok := interpreterJSONStringSize(value, limit-size-separator-len(key))
		return ok && add(len(key)+encodedSize)
	}
	for _, field := range []struct{ key, value string }{
		{`"schema":`, event.Schema}, {`"id":`, event.ID}, {`"kind":`, event.Kind}, {`"function_id":`, event.FunctionID},
	} {
		if !stringField(field.key, field.value, false) {
			return 0, false
		}
	}
	for _, field := range []struct{ key, value string }{
		{`"input":`, event.Input}, {`"output":`, event.Output}, {`"source_place":`, event.SourcePlace},
		{`"target_place":`, event.TargetPlace}, {`"type_id":`, event.TypeID}, {`"invocation":`, event.Invocation},
		{`"callee_function_id":`, event.CalleeFunctionID},
	} {
		if !stringField(field.key, field.value, true) {
			return 0, false
		}
	}
	if event.Occurrence != 0 && !add(len(`"occurrence":`)+len(strconv.FormatUint(event.Occurrence, 10))) {
		return 0, false
	}
	return size, true
}

func interpreterJSONStringSize(value string, limit int) (int, bool) {
	if limit < 2 {
		return 0, false
	}
	size := 2 // quotes
	for index := 0; index < len(value); {
		r, width := utf8.DecodeRuneInString(value[index:])
		increment := width
		if r == utf8.RuneError && width == 1 {
			increment = 6 // encoding/json replaces an invalid byte with \\ufffd
		} else {
			switch {
			case r == '"' || r == '\\' || r == '\b' || r == '\f' || r == '\n' || r == '\r' || r == '\t':
				increment = 2
			case r < 0x20 || r == '<' || r == '>' || r == '&' || r == '\u2028' || r == '\u2029':
				increment = 6
			}
		}
		if increment > limit-size {
			return 0, false
		}
		size += increment
		index += width
	}
	return size, true
}

func appendInterpreterEvents(evidence *interpreterEvidence, events []Event, additions ...Event) []Event {
	for _, event := range additions {
		events = evidence.record(events, event)
	}
	return events
}

func appendFrameEvent(f *frame, events []Event, build func() Event) []Event {
	if f == nil || !f.captureEnabled {
		return events
	}
	if f.captureProbe != nil {
		f.captureProbe.eventConstructions++
	}
	return appendInterpreterEvents(f.evidence, events, build())
}

func appendFrameEvents(f *frame, events []Event, build func() []Event) []Event {
	if f == nil || !f.captureEnabled {
		return events
	}
	additions := build()
	if f.captureProbe != nil {
		f.captureProbe.eventConstructions += len(additions)
	}
	return appendInterpreterEvents(f.evidence, events, additions...)
}

func noteEventConstruction(f *frame) {
	if f != nil && f.captureProbe != nil {
		f.captureProbe.eventConstructions++
	}
}

type captureFrameSnapshot struct {
	invocation string
	entryID    string
	segments   bool
	ordinals   bool
	evidence   bool
}

type capturePolicyProbe struct {
	evidenceCreations     int
	eventConstructions    int
	invocationBuilds      int
	segmentAllocations    int
	ordinalMapAllocations int
	initialEventCapacity  int
	resourceReleases      int
	frames                []captureFrameSnapshot
}

func (probe *capturePolicyProbe) observeFrame(f *frame) {
	if probe == nil {
		return
	}
	probe.frames = append(probe.frames, captureFrameSnapshot{
		invocation: f.invocation, entryID: f.entryID, segments: f.segments != nil,
		ordinals: f.nextCallOrdinals != nil, evidence: f.evidence != nil,
	})
}

// SetEvidenceLimitsForTest installs small scoped capture limits for focused
// boundary tests. It must not be used by production callers.
func SetEvidenceLimitsForTest(pathBytes, eventBytes, totalBytes, maxOrdinal int) (restore func()) {
	previous := interpreterEvidenceLimitsForTest
	interpreterEvidenceLimitsForTest = &interpreterEvidenceLimits{
		pathBytes: pathBytes, eventBytes: eventBytes, totalBytes: totalBytes,
		maxOrdinal: uint64(maxOrdinal),
	}
	return func() { interpreterEvidenceLimitsForTest = previous }
}

// schemaForProgram makes the producer boundary explicit: existing
// single-function executions retain the legacy schema selected by their
// producer (/0 for a bare match, /1 for frame-based execution), while a
// program with more than one declared function exposes dynamic activations
// and call causality through /2.
func schemaForProgram(program core.Program, legacySchema string) string {
	if len(program.Functions) > 1 {
		return execution.Schema2
	}
	return legacySchema
}

// MaxCallDepth bounds interp's own explicit []frame call stack (D-10-21) at
// a genuinely reachable ceiling -- the exact INVERSE of
// pathoracle.MaxPaths' direction (pathoracle.go:56-67). MaxPaths (4096)
// sits well ABOVE its real reachable maximum (64) so it never fires on any
// program the parser can produce today, a deliberately generous ceiling
// held in reserve for a future CFG shape. MaxCallDepth must sit BELOW the
// real structural ceiling instead: the parser's own maxFunctions (1024,
// syntax/parser.go:16) combined with callgraph's cycle refusal (every
// admitted call graph is acyclic, so a program has strictly no more
// distinct functions to call through than it declares) bounds the deepest
// possible call chain at 1024. A bound set anywhere near that ceiling would
// be decorative -- indistinguishable in practice from never firing at all.
// 128 is comfortably below 1024 (a 129-function chain fixture leaves ample
// headroom for scaffolding) and orders of magnitude above any depth
// today's fixtures exercise, so it genuinely fires on a program the
// compiler legitimately admits (D-10-23), never only on a program the
// compiler would already have refused for an unrelated reason. This
// direction is deliberately OPPOSITE MaxPaths': a reader who pattern-
// matches the two constants will otherwise draw the wrong conclusion.
const MaxCallDepth = 128

// callDepthExceededDefectReason is the stable named reason a depth-exceeded
// refusal carries: exceeding MaxCallDepth (or its test-only override)
// produces this Outcome/Event as comparable execution DATA -- modeled like
// the existing core.OpDefect arm (terminalOutcome, below), never a bare Go
// error (D-10-25) -- because Phase 11's five-axis comparator needs the
// refusal as data when diffing against native's structurally different
// limit-hit behavior.
const callDepthExceededDefectReason = "language call depth exceeded MaxCallDepth"

// maxCallDepthOverride is Task 3's Pitfall-4 subprocess-probe seam,
// following TerminatorKindsOverride's discipline (pathoracle.go:69-77):
// nil in production, consulted only through maxCallDepth(). Unlike
// TerminatorKindsOverride, this seam is deliberately unexported -- only a
// same-package test may temporarily raise or disable MaxCallDepth to drive
// the probe's cap-disabled arm; it is never a production-mutable exported
// global.
var maxCallDepthOverride func() int

// maxCallDepth reports the effective call-depth ceiling: maxCallDepthOverride()
// when set (test-only), else the production MaxCallDepth constant.
func maxCallDepth() int {
	if maxCallDepthOverride != nil {
		return maxCallDepthOverride()
	}
	return MaxCallDepth
}

// frameDrainOrderForTest is Task 1's D-10-35 observation seam, following
// maxCallDepthOverride's nil-default discipline: nil in production,
// consulted only through frameDrainOrder(). When set and returning true, it
// REVERSES the stack-traversal order drainStackForAbruptExit walks
// (outermost-first instead of the defined innermost-first, D-10-33) --
// proving via interp.CanonicalBytes divergence that this plan's ordering is
// genuinely OBSERVED by the emitted event stream, never merely computed and
// silently discarded. Unexported, exercised only by same-package tests.
var frameDrainOrderForTest func() bool

// frameDrainOrder reports the stack-INDEX traversal order for draining every
// live frame on an abrupt exit (D-10-33): a strict LIFO flattening,
// innermost frame (the top of stack, the highest index) first, then outward
// to the base frame (index 0) last. This is what makes the abrupt-path
// composition "free": call frames are already a LIFO stack, so walking it
// from the top down IS the innermost-first rule, for any number of live
// frames. frameDrainOrderForTest (D-10-35), when engaged, reverses this to
// outermost-first.
func frameDrainOrder(n int) []int {
	order := make([]int, n)
	for i := 0; i < n; i++ {
		order[i] = n - 1 - i
	}
	if frameDrainOrderForTest != nil && frameDrainOrderForTest() {
		for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
			order[i], order[j] = order[j], order[i]
		}
	}
	return order
}

// drainStackForAbruptExit flattens EVERY live resource across the whole
// frame stack for an abrupt exit -- the foreign process-root landing pad
// extended to N frames, and the SEM-08 depth refusal (PHASE-10-DEBT.md
// D-10-31: these are the ONLY two constructs that skip more than one frame,
// since OpCall is never a terminator and Lang has no exceptions or
// unwinding).
//
// D-10-31 FINDING (stated here, not only in PHASE-10-DEBT.md): core.go:559-564
// documents OpCall as never a terminator, and this language has no
// exceptions and no unwinding -- OpFail is an ordinary typed value
// propagated ONE boundary at a time, never unwinding through several. SEM-09's
// second clause therefore covers EXACTLY these two constructs -- the foreign
// landing pad above, extended here to N frames, and the depth refusal at
// runFrameStack's core.OpCall arm -- and nothing else. A test exercising
// only OpReturn/OpFail popping proves SEM-09's FIRST clause only; it says
// nothing about this function.
//
// Per frameDrainOrder's LIFO flattening, within each frame the
// order is the existing single-frame rule (liveResourcePlaces' own
// first-acquired-order iteration, UNCHANGED by this plan): composing frames
// changes nothing about within-frame ordering. Returns both the ordered
// "resource.leaked" events and the flattened live_resources place list,
// both an empty (never nil) slice when nothing is live anywhere on the
// stack. Every event's FunctionID is the OWNING frame's own function ID
// (D-10-32) -- never a depth value -- so this is sound only as long as
// recursion stays refused by callgraph (a function cannot appear twice on
// the stack, so no two live frames ever share a FunctionID).
func drainStackForAbruptExit(stack []frame, evidence *interpreterEvidence, events []Event) ([]Event, []string) {
	liveResources := []string{}
	leakIndex := 0
	for _, frameIndex := range frameDrainOrder(len(stack)) {
		f := &stack[frameIndex]
		places := frameLiveResourcePlaces(f)
		for _, place := range places {
			if f.captureEnabled {
				events = appendInterpreterEvents(evidence, events, Event{
					Schema: f.eventSchema(), ID: fmt.Sprintf("%s:event:leaked:%d", f.function.ID, leakIndex), Kind: "resource.leaked", FunctionID: f.function.ID,
					Invocation:  f.invocation,
					SourcePlace: place,
				})
			}
			leakIndex++
		}
		liveResources = append(liveResources, places...)
	}
	return events, liveResources
}

// moveAsCopyForTest is Task 2's D-10-41 fault-injection seam (QLT-08): when
// true, partitionFrameForCall skips the caller-side delete of the argument
// place, turning a move into a copy -- the caller's moved-from place stays
// readable after the call, exactly the OWN-05b violation this seam proves
// only interp itself (never check or corevalidate, which execute nothing)
// can catch. Unexported, false by default, exercised only by the
// same-package test TestMoveAsCopyMutationKilled (interp_test.go): never an
// exported package-level mutable var on a production path.
var moveAsCopyForTest = false

type Outcome = execution.Outcome
type Event = execution.Event
type Execution = execution.Execution

// ApplicationResult keeps application stdout separate from the canonical
// execution document. Successful writes do not add events; a write that
// crosses the application byte limit produces a stable defect event while
// preserving already completed chunks.
type ApplicationResult struct {
	Execution           Execution
	Output              []byte
	OutputLimitExceeded bool
	ExplicitOutput      bool
}

var applicationOutputLimitForTest = -1

// SetApplicationOutputLimitForTest lowers the file-application sink boundary
// for focused contract tests. Production keeps the execution package limit.
func SetApplicationOutputLimitForTest(limit int) (restore func()) {
	previous := applicationOutputLimitForTest
	applicationOutputLimitForTest = limit
	return func() { applicationOutputLimitForTest = previous }
}

const EvidenceScopeModelOnly = "interpreter_model_only"

// ForeignOutcome is an independently supplied semantic result for one
// checked foreign operation. It is consumed by operation ID and never
// performs host IO or represents a physical allocation/free.
type ForeignOutcome struct {
	Kind  string `json:"kind"` // "success" or "failure"
	Type  string `json:"type"`
	Value string `json:"value"`
}

// ModelResult keeps semantic interpretation separate from host observations.
// ActualHostIO and PhysicalCleanup are always false for this runner.
type ModelResult struct {
	Execution       Execution `json:"execution"`
	EvidenceScope   string    `json:"evidence_scope"`
	ActualHostIO    bool      `json:"actual_host_io"`
	PhysicalCleanup bool      `json:"physical_cleanup"`
}

// RunWithForeignOutcomes executes the checked local-owner model using
// deterministic outcomes keyed by each core operation ID. The opaque
// input is treated only as a modeled PathToken; this function never opens it.
func RunWithForeignOutcomes(program core.Program, functionName, input string, outcomes map[string]ForeignOutcome) (ModelResult, error) {
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return ModelResult{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
	}
	program = validated.Program()
	if len(program.Functions) == 0 {
		return ModelResult{}, fmt.Errorf("model-only foreign outcomes require a checked entry function")
	}
	function, ok := findFunction(program, functionName)
	if !ok {
		return ModelResult{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	phase24ErrorEntry := function.Name == "main" && function.Parameter.Type == "PathToken" && function.ReturnType == "U64" && phase24ErrorProgram(program)
	if !function.HasClosedBody() || function.Linear == nil || function.Match != nil || (len(function.Linear.Blocks) != 0 && !phase24ErrorEntry) || function.Parameter.Type != "PathToken" || function.ReturnType != "U64" {
		return ModelResult{}, fmt.Errorf("model-only foreign outcomes require the checked PathToken-to-U64 local-owner entry")
	}
	initial, err := inputValue(program, function, input)
	if err != nil {
		return ModelResult{}, err
	}
	base := newFlatFrame(function, map[string]value{function.Parameter.ID: initial})
	if phase24ErrorEntry {
		base = newBlockFrame(function, map[string]value{function.Parameter.ID: initial}, function.ID+":block:entry")
	}
	base.modeledOutcomes = make(map[string]ForeignOutcome, len(outcomes))
	base.modeledReusableOutcomes = map[string]bool{}
	base.modeledReusableUsed = map[string]bool{}
	for operationID, outcome := range outcomes {
		base.modeledOutcomes[operationID] = outcome
	}
	for _, candidate := range program.Functions {
		if candidate.Linear == nil {
			continue
		}
		for _, operation := range candidate.Linear.Operations {
			if operation.Foreign != nil && operation.Foreign.Mode == "acquire" {
				base.modeledReusableOutcomes[operation.ID] = true
			}
		}
	}
	result, err := runProgramFrameStack(program, base)
	capacityErr := errors.Is(err, ErrEvidenceCapacityExhausted)
	if err != nil && !capacityErr {
		return ModelResult{}, err
	}
	for operationID := range base.modeledReusableOutcomes {
		if base.modeledReusableUsed[operationID] {
			delete(base.modeledOutcomes, operationID)
		}
	}
	if len(base.modeledOutcomes) != 0 {
		return ModelResult{}, fmt.Errorf("modeled foreign outcomes were not consumed for operations %v", sortedOutcomeIDs(base.modeledOutcomes))
	}
	if len(result.LiveResources) != 0 {
		return ModelResult{}, fmt.Errorf("model execution reached a terminal outcome with live local resources %v", result.LiveResources)
	}
	modelResult := ModelResult{
		Execution: result, EvidenceScope: EvidenceScopeModelOnly,
		ActualHostIO: false, PhysicalCleanup: false,
	}
	if capacityErr {
		return modelResult, err
	}
	return modelResult, nil
}

// RunWithFixtureBytes runs the Phase 29 fixture bytes program (D-16) in the
// interpreter. The caller supplies the foreign behavior: bytes enter only
// through the generator parameter (D-07), never from the C adapter, so the
// interpreter and native routes stay independent. The fixture owner replays
// its lifecycle here: acquire binds an owner holding a copy of the generated
// bytes, the borrow yields a read-only view sharing them, the call passes the
// view by the ordinary frame-copy rule, and the release discharges the owner.
// An unknown case id (generator ok == false) fails the acquire through the
// typed-failure path with no owner published.
//
// D-20 / Phase 32.1 D-09, D-25: an abort-like defect (byte_at out of range,
// checked-add overflow, remainder by zero, or a user defect) kills the process
// and the OS reclaims the owner, so a defect terminal that leaves the fixture
// owner live is accepted ONLY when its final event is raised by one of those
// four operation kinds. Every other terminal with live resources is
// rejected exactly as RunWithForeignOutcomes rejects them.
func RunWithFixtureBytes(program core.Program, functionName, input string, bytes func(caseID uint64) ([]byte, bool)) (Execution, error) {
	if bytes == nil {
		return Execution{}, fmt.Errorf("fixture bytes route requires a caller-supplied byte generator")
	}
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return Execution{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
	}
	program = validated.Program()
	function, ok := findFunction(program, functionName)
	if !ok {
		return Execution{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	if !function.HasClosedBody() || function.Linear == nil || function.Match != nil || len(function.Linear.Blocks) != 0 || function.Parameter.Type != "U64" || function.ReturnType != "U64" {
		return Execution{}, fmt.Errorf("fixture bytes route requires the checked U64-to-U64 fixture-owner entry")
	}
	acquires, borrows := 0, 0
	ownerOpID := ""
	for _, operation := range function.Linear.Operations {
		if operation.Kind != core.OpForeignCall || operation.Foreign == nil {
			continue
		}
		switch {
		case operation.Foreign.Mode == "acquire" && operation.Foreign.ParameterType == "U64" && operation.Foreign.Fails != "":
			acquires++
			ownerOpID = operation.ID
		case operation.Foreign.Mode == "borrow" && operation.Foreign.ResultType == "ByteView":
			borrows++
		}
	}
	if acquires != 1 || borrows != 1 {
		return Execution{}, fmt.Errorf("fixture bytes route requires one fixture acquire and one ByteView borrow in %q", functionName)
	}
	initial, err := inputValue(program, function, input)
	if err != nil {
		return Execution{}, err
	}
	base := newFlatFrame(function, map[string]value{function.Parameter.ID: initial})
	base.fixtureBytes = bytes
	result, err := runProgramFrameStack(program, base)
	capacityErr := errors.Is(err, ErrEvidenceCapacityExhausted)
	if err != nil && !capacityErr {
		return Execution{}, err
	}
	if len(result.LiveResources) != 0 && !isAbortLikeDefect(program, result, ownerOpID) {
		return Execution{}, fmt.Errorf("model execution reached a terminal outcome with live local resources %v", result.LiveResources)
	}
	if capacityErr {
		return result, err
	}
	return result, nil
}

// RunWithFileBytes runs the checked PathToken-to-U64 file-bytes entry with a
// host-supplied reader keyed by path (Phase 31, D-07). The reader returns the
// file bytes, or a non-empty FileError alternative name. The interpreter never
// opens files itself, and it refuses (D-09) an alternative that is not one of
// the acquire contract's Fails type alternatives.
func RunWithFileBytes(program core.Program, functionName, path string, read func(path string) ([]byte, string)) (Execution, error) {
	if read == nil {
		return Execution{}, fmt.Errorf("file bytes route requires a caller-supplied file reader")
	}
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return Execution{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
	}
	program = validated.Program()
	function, ok := findFunction(program, functionName)
	if !ok {
		return Execution{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	if !function.HasClosedBody() || function.Linear == nil || function.Match != nil || len(function.Linear.Blocks) != 0 || function.Parameter.Type != "PathToken" || function.ReturnType != "U64" {
		return Execution{}, fmt.Errorf("file bytes route requires the checked PathToken-to-U64 file-owner entry")
	}
	acquires, borrows := 0, 0
	ownerOpID := ""
	for _, operation := range function.Linear.Operations {
		if operation.Kind != core.OpForeignCall || operation.Foreign == nil {
			continue
		}
		switch {
		case operation.Foreign.Mode == "acquire" && operation.Foreign.ParameterType == "PathToken" && operation.Foreign.ResultType == "FileBytes":
			acquires++
			ownerOpID = operation.ID
		case operation.Foreign.Mode == "borrow" && operation.Foreign.ResultType == "ByteView":
			borrows++
		}
	}
	if acquires != 1 || borrows != 1 {
		return Execution{}, fmt.Errorf("file bytes route requires one file acquire and one ByteView borrow in %q", functionName)
	}
	initial, err := inputValue(program, function, path)
	if err != nil {
		return Execution{}, err
	}
	base := newFlatFrame(function, map[string]value{function.Parameter.ID: initial})
	base.fileBytes = read
	result, err := runProgramFrameStack(program, base)
	capacityErr := errors.Is(err, ErrEvidenceCapacityExhausted)
	if err != nil && !capacityErr {
		return Execution{}, err
	}
	if len(result.LiveResources) != 0 && !isAbortLikeDefect(program, result, ownerOpID) {
		return Execution{}, fmt.Errorf("model execution reached a terminal outcome with live local resources %v", result.LiveResources)
	}
	if capacityErr {
		return result, err
	}
	return result, nil
}

// RunFileApplication interprets the admitted PathToken-to-U64 FileBytes
// application through the fixed Go reader. Its ordinary production boundary
// exposes no reader injection and does not construct optional execution
// evidence.
func RunFileApplication(program core.Program, functionName, path string) (ApplicationResult, error) {
	return runFileApplicationWithReader(program, functionName, path, ReadFileBytes, false)
}

func runFileApplicationWithReader(program core.Program, functionName, path string, read func(string) ([]byte, string), captureEnabled bool) (ApplicationResult, error) {
	return runFileApplicationWithProbe(program, functionName, path, read, captureEnabled, nil)
}

func runFileApplicationWithProbe(program core.Program, functionName, path string, read func(string) ([]byte, string), captureEnabled bool, probe *capturePolicyProbe) (ApplicationResult, error) {
	if read == nil {
		return ApplicationResult{}, fmt.Errorf("file application requires a reader")
	}
	if strings.IndexByte(path, 0) >= 0 || len(path) > maxFileBytesPathBytes {
		return ApplicationResult{}, fmt.Errorf("file application path must contain no NUL and be at most %d bytes", maxFileBytesPathBytes)
	}
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return ApplicationResult{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
	}
	program = validated.Program()
	function, ok := findFunction(program, functionName)
	if !ok {
		return ApplicationResult{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	rawProductCells, closureCells := 0, 0
	if err := preflightProductFacts(program, &rawProductCells, &closureCells); err != nil {
		return ApplicationResult{}, err
	}
	productWork, err := validateLocalProductFactsWithLimit(program, rawProductCells, closureCells, phase40ProductWorkLimitForTest)
	if err != nil {
		return ApplicationResult{}, err
	}
	productIndex, err := buildInterpreterProductRouteIndex(program, &productWork)
	if err != nil {
		return ApplicationResult{}, err
	}
	ownerOpID, err := validateFileApplicationEntryIndexed(program, function, productIndex, &productWork)
	if err != nil {
		return ApplicationResult{}, err
	}
	initial, err := inputValue(program, function, path)
	if err != nil {
		return ApplicationResult{}, err
	}
	outputLimit := execution.MaxApplicationOutputBytes
	if applicationOutputLimitForTest >= 0 {
		outputLimit = applicationOutputLimitForTest
	}
	sink := &applicationOutputSink{bytes: []byte{}, limit: outputLimit}
	base := newFlatFrame(function, map[string]value{function.Parameter.ID: initial})
	base.captureEnabled = captureEnabled
	base.terminal = &terminalDetails{}
	base.captureProbe = probe
	base.fileBytes = read
	base.copyFileBytes = captureEnabled
	base.applicationOutput = sink
	executionResult, runErr := runProgramFrameStack(program, base, &productWork)
	capacityErr := errors.Is(runErr, ErrEvidenceCapacityExhausted)
	if runErr != nil && !capacityErr {
		return ApplicationResult{}, runErr
	}
	if executionResult.Outcome.Kind == execution.OutcomeReturned && function.ReturnType == "U64" {
		if !sink.write([]byte(executionResult.Outcome.Value)) || !sink.write([]byte{'\n'}) {
			if len(executionResult.Events) > 0 && executionResult.Events[len(executionResult.Events)-1].Kind == "function.returned" {
				executionResult.Events = executionResult.Events[:len(executionResult.Events)-1]
			}
			returnExecution := applicationOutputLimitExecutionWithCapture(executionResult.Schema, "", function.ID, "", "", "", executionResult.Events, executionResult.LiveResources, base.evidence, captureEnabled)
			executionResult = returnExecution
		}
	}
	if len(executionResult.LiveResources) != 0 {
		abortLike := isAbortLikeDefect(program, executionResult, ownerOpID)
		if !captureEnabled || capacityErr {
			abortLike = isAbortLikeDefectWithoutCapture(program, executionResult, ownerOpID, base.terminal)
		}
		if !abortLike {
			return ApplicationResult{}, fmt.Errorf("model execution reached a terminal outcome with live local resources %v", executionResult.LiveResources)
		}
	}
	if capacityErr {
		return ApplicationResult{Execution: executionResult, Output: sink.bytes, OutputLimitExceeded: sink.limitExceeded, ExplicitOutput: function.ReturnType == "Unit"}, runErr
	}
	return ApplicationResult{Execution: executionResult, Output: sink.bytes, OutputLimitExceeded: sink.limitExceeded, ExplicitOutput: function.ReturnType == "Unit"}, nil
}

func validateFileApplicationEntry(program core.Program, function core.Function) (string, error) {
	phase40ProductWorkObservedForTest.Store(0)
	work := core.NewProductWorkMeter(0)
	defer func() { phase40ProductWorkObservedForTest.Store(int64(work.Observed())) }()
	rawProductCells, closureCells := 0, 0
	if err := preflightProductFacts(program, &rawProductCells, &closureCells); err != nil {
		return "", err
	}
	limit := core.ProductWorkLimit(rawProductCells + closureCells)
	if phase40ProductWorkLimitForTest > 0 {
		limit = phase40ProductWorkLimitForTest
	}
	work = core.NewProductWorkMeter(limit)
	if !work.Observe(rawProductCells + closureCells) {
		return "", fmt.Errorf("interp.product_limit: raw product pass exceeds the charged-work bound")
	}
	index, err := buildInterpreterProductRouteIndex(program, &work)
	if err != nil {
		return "", err
	}
	return validateFileApplicationEntryIndexed(program, function, index, &work)
}

type interpreterProductRouteIndex struct {
	byID         map[string]core.ProductType
	fieldU64     map[string]map[string]bool
	importsExact map[string]bool
}

func buildInterpreterProductRouteIndex(program core.Program, work *core.ProductWorkMeter) (interpreterProductRouteIndex, error) {
	index := interpreterProductRouteIndex{
		byID:         make(map[string]core.ProductType, len(program.ProductTypes)),
		fieldU64:     make(map[string]map[string]bool, len(program.ProductTypes)),
		importsExact: make(map[string]bool, len(program.TypeImports)),
	}
	for _, product := range program.ProductTypes {
		if !work.Observe(1) || !work.Observe(len(product.Fields)) {
			return interpreterProductRouteIndex{}, fmt.Errorf("interp.product_limit: owner product index exceeds the charged-work bound")
		}
		index.byID[product.ID] = product
		fields := make(map[string]bool, len(product.Fields))
		for _, field := range product.Fields {
			fields[field.Name] = field.Type == "U64"
		}
		index.fieldU64[product.ID] = fields
	}
	for _, imported := range program.TypeImports {
		if !work.Observe(1) {
			return interpreterProductRouteIndex{}, fmt.Errorf("interp.product_limit: owner product import index exceeds the charged-work bound")
		}
		index.importsExact[imported.From+"\x00"+imported.Module+"\x00"+imported.Name+"\x00"+imported.TypeID] = true
	}
	return index, nil
}

func validateFileApplicationEntryIndexed(program core.Program, function core.Function, productIndex interpreterProductRouteIndex, work *core.ProductWorkMeter) (string, error) {
	if function.ReturnType == "Unit" {
		return validateFileApplicationUnitEntryIndexed(program, function, productIndex, work)
	}
	if !function.HasClosedBody() || function.Linear == nil || function.Match != nil || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 ||
		function.Name != "main" || function.Module != "" || function.Parameter.Type != "PathToken" || function.ReturnType != "U64" {
		return "", fmt.Errorf("file application requires the checked root PathToken-to-U64 main entry")
	}
	if len(function.Linear.Operations) != 5 && len(function.Linear.Operations) != 6 && len(function.Linear.Operations) != 7 {
		return "", fmt.Errorf("file application requires the exact checked FileBytes entry shape")
	}
	var fileError *core.DataType
	for i := range program.DataTypes {
		if program.DataTypes[i].Name == "FileError" {
			fileError = &program.DataTypes[i]
			break
		}
	}
	if fileError == nil || len(fileError.Alternatives) != 3 || fileError.Alternatives[0] != "FileTooLarge" || fileError.Alternatives[1] != "FileUnavailable" || fileError.Alternatives[2] != "AllocFailed" {
		return "", fmt.Errorf("file application requires the exact ordered FileError alternatives")
	}
	ops := function.Linear.Operations
	acquire, borrow := ops[0], ops[1]
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || acquire.Foreign.Symbol != "schway_file_bytes_acquire" || acquire.Foreign.ABIType != "schway_file_bytes_acquire_fn" || acquire.Foreign.Mode != "acquire" || acquire.Foreign.ParameterType != "PathToken" || acquire.Foreign.ResultType != "FileBytes" || acquire.Foreign.Fails != "FileError" || acquire.Foreign.Allocator != "libc_malloc" || acquire.Foreign.Release != "schway_file_bytes_release" || acquire.Foreign.Unwind != "forbidden" || acquire.Foreign.NonlocalExit != "forbidden" || acquire.SourceID != function.Parameter.ID {
		return "", fmt.Errorf("file application acquire does not match the fixed FileBytes contract")
	}
	if borrow.Kind != core.OpForeignCall || borrow.Foreign == nil || borrow.Foreign.Symbol != "schway_file_bytes_view" || borrow.Foreign.ABIType != "schway_file_bytes_view_fn" || borrow.Foreign.Mode != "borrow" || borrow.Foreign.ParameterType != "FileBytes" || borrow.Foreign.ResultType != "ByteView" || borrow.Foreign.Fails != "" || borrow.Foreign.Allocator != "" || borrow.Foreign.Release != "" || borrow.Foreign.Unwind != "forbidden" || borrow.Foreign.NonlocalExit != "forbidden" || borrow.SourceID != acquire.TargetID {
		return "", fmt.Errorf("file application borrow does not match the fixed FileBytes contract")
	}
	call := ops[2]
	callee, ok := findFunctionByID(program, call.CalleeID)
	if call.Kind != core.OpCall || !ok || call.SourceID != borrow.TargetID || callee.Parameter.Type != "ByteView" {
		return "", fmt.Errorf("file application must call one checked ByteView consumer")
	}
	productRoute := len(ops) >= 6 && ops[3].Kind == core.OpProjectProduct
	if productRoute && disableFileBytesProductEntryRouteForTest {
		return acquire.ID, nil
	}
	if productRoute && len(ops) != 6 && len(ops) != 7 || !productRoute && len(ops) != 5 && len(ops) != 6 {
		return "", fmt.Errorf("file application requires the exact checked FileBytes entry shape")
	}
	releaseIndex := 3
	resultPlace := call.TargetID
	if productRoute {
		projection := ops[3]
		if !work.Observe(3) {
			return "", fmt.Errorf("interp.product_limit: owner product route lookup exceeds the charged-work bound")
		}
		product, found := productIndex.byID[callee.ReturnType]
		imported := productIndex.importsExact[function.Module+"\x00"+product.Module+"\x00"+product.Name+"\x00"+product.ID]
		placeTypes := make(map[string]string, len(function.Linear.Places))
		typeShapes := make(map[string]string, len(function.Linear.Types))
		for _, fact := range function.Linear.Types {
			typeShapes[fact.ID] = fact.Shape.Constructor
		}
		for _, place := range function.Linear.Places {
			placeTypes[place.ID] = typeShapes[place.TypeID]
		}
		fieldOK := productIndex.fieldU64[product.ID][projection.ProductField]
		if callee.ReturnType == "U64" || !found || !imported || placeTypes[call.TargetID] != product.ID || projection.SourceID != call.TargetID || projection.ProductID != product.ID || placeTypes[projection.TargetID] != "U64" || !fieldOK {
			return "", fmt.Errorf("file application product call and named U64 projection do not match the checked imported product")
		}
		releaseIndex = 4
		resultPlace = projection.TargetID
	} else if callee.ReturnType != "U64" {
		return "", fmt.Errorf("file application must call one checked ByteView-to-U64 consumer or imported-product consumer")
	}
	release := ops[releaseIndex]
	if release.Kind != core.OpRelease || release.Foreign == nil || release.Foreign.Symbol != "schway_file_bytes_release" || release.Foreign.ABIType != "schway_file_bytes_release_fn" || release.Foreign.Mode != "consume" || release.Foreign.ParameterType != "FileBytes" || release.Foreign.ResultType != "Unit" || release.Foreign.Allocator != "libc_malloc" || release.Foreign.Unwind != "forbidden" || release.Foreign.NonlocalExit != "forbidden" || release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID {
		return "", fmt.Errorf("file application does not release its acquired FileBytes owner")
	}
	if productRoute && len(ops) == 7 || !productRoute && len(ops) == 6 {
		tail := ops[releaseIndex+1]
		tailFunction, found := findFunctionByID(program, tail.CalleeID)
		if tail.Kind != core.OpCall || !found || tail.SourceID != resultPlace || tailFunction.Parameter.Type != "U64" || tailFunction.ReturnType != "U64" {
			return "", fmt.Errorf("file application trailing call does not match the checked U64-to-U64 shape")
		}
		resultPlace = tail.TargetID
	}
	ret := ops[len(ops)-1]
	if ret.Kind != core.OpReturn || ret.SourceID != resultPlace {
		return "", fmt.Errorf("file application does not return the FileBytes consumer result")
	}
	return acquire.ID, nil
}

func validateFileApplicationUnitEntryIndexed(program core.Program, function core.Function, productIndex interpreterProductRouteIndex, work *core.ProductWorkMeter) (string, error) {
	fail := func(message string) (string, error) { return "", fmt.Errorf("file Unit application %s", message) }
	if !function.HasClosedBody() || function.Linear == nil || function.Match != nil || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 || function.Name != "main" || function.Module != "" || function.Parameter.Type != "PathToken" || function.ReturnType != "Unit" {
		return fail("requires the checked root PathToken-to-Unit main entry")
	}
	ops := function.Linear.Operations
	if len(ops) < 6 {
		return fail("requires acquire, view, imported product, projection, release, writes and Unit completion")
	}
	var fileError *core.DataType
	for i := range program.DataTypes {
		if program.DataTypes[i].Name == "FileError" {
			fileError = &program.DataTypes[i]
			break
		}
	}
	if fileError == nil || len(fileError.Alternatives) != 3 || fileError.Alternatives[0] != "FileTooLarge" || fileError.Alternatives[1] != "FileUnavailable" || fileError.Alternatives[2] != "AllocFailed" {
		return fail("requires the exact ordered FileError alternatives")
	}
	shapes := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		shapes[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = shapes[place.TypeID]
	}
	acquire, borrow, call := ops[0], ops[1], ops[2]
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || acquire.Foreign.Symbol != "schway_file_bytes_acquire" || acquire.Foreign.ABIType != "schway_file_bytes_acquire_fn" || acquire.Foreign.Mode != "acquire" || acquire.Foreign.ParameterType != "PathToken" || acquire.Foreign.ResultType != "FileBytes" || acquire.Foreign.Fails != "FileError" || acquire.Foreign.Allocator != "libc_malloc" || acquire.Foreign.Release != "schway_file_bytes_release" || acquire.Foreign.Unwind != "forbidden" || acquire.Foreign.NonlocalExit != "forbidden" || acquire.SourceID != function.Parameter.ID || places[acquire.TargetID] != "FileBytes" {
		return fail("has an invalid acquire contract")
	}
	if borrow.Kind != core.OpForeignCall || borrow.Foreign == nil || borrow.Foreign.Symbol != "schway_file_bytes_view" || borrow.Foreign.ABIType != "schway_file_bytes_view_fn" || borrow.Foreign.Mode != "borrow" || borrow.Foreign.ParameterType != "FileBytes" || borrow.Foreign.ResultType != "ByteView" || borrow.Foreign.Unwind != "forbidden" || borrow.Foreign.NonlocalExit != "forbidden" || borrow.SourceID != acquire.TargetID || places[borrow.TargetID] != "ByteView" {
		return fail("has an invalid view contract")
	}
	callee, found := core.Function{}, false
	for _, candidate := range program.Functions {
		if !work.Observe(1) {
			return "", fmt.Errorf("interp.product_limit: Unit owner callee lookup exceeds the charged-work bound")
		}
		if candidate.ID == call.CalleeID {
			callee, found = candidate, true
			break
		}
	}
	if call.Kind != core.OpCall || call.Foreign != nil || !found || callee.Parameter.Type != "ByteView" || call.SourceID != borrow.TargetID || places[call.TargetID] != callee.ReturnType || call.ErrTargetID != "" || call.OkEdgeID != "" || call.ErrEdgeID != "" {
		return fail("does not call one checked ByteView product consumer")
	}
	product, found := productIndex.byID[callee.ReturnType]
	imported := productIndex.importsExact[function.Module+"\x00"+product.Module+"\x00"+product.Name+"\x00"+product.ID]
	if !found || !imported {
		return fail("does not use the imported product identity")
	}
	fields := make(map[string]bool, len(product.Fields))
	for _, field := range product.Fields {
		if field.Type != "U64" {
			return fail("consumer product is not flat all-U64")
		}
		fields[field.Name] = true
	}
	index, seen := 3, map[string]bool{}
	for index < len(ops) && ops[index].Kind == core.OpProjectProduct {
		if !work.Observe(1) {
			return "", fmt.Errorf("interp.product_limit: Unit projection traversal exceeds the charged-work bound")
		}
		op := ops[index]
		if op.SourceID != call.TargetID || op.ProductID != product.ID || places[op.TargetID] != "U64" || !fields[op.ProductField] || seen[op.ProductField] {
			return fail("has an invalid product projection")
		}
		seen[op.ProductField] = true
		index++
	}
	if len(seen) == 0 || index >= len(ops) {
		return fail("requires projections before release")
	}
	release := ops[index]
	if release.Kind != core.OpRelease || release.Foreign == nil || release.Foreign.Symbol != "schway_file_bytes_release" || release.Foreign.ABIType != "schway_file_bytes_release_fn" || release.Foreign.Mode != "consume" || release.Foreign.ParameterType != "FileBytes" || release.Foreign.ResultType != "Unit" || release.Foreign.Allocator != "libc_malloc" || release.Foreign.Unwind != "forbidden" || release.Foreign.NonlocalExit != "forbidden" || release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID {
		return fail("does not release its acquired owner after final projection")
	}
	for index++; index < len(ops)-1; index++ {
		if !work.Observe(1) {
			return "", fmt.Errorf("interp.product_limit: Unit output traversal exceeds the charged-work bound")
		}
		op := ops[index]
		switch op.Kind {
		case core.OpWriteU64:
			if places[op.SourceID] != "U64" {
				return fail("writes a non-U64 projection")
			}
		case core.OpWriteText, core.OpWriteNewline:
		default:
			return fail("contains an operation other than explicit output after release")
		}
	}
	ret := ops[len(ops)-1]
	if ret.Kind != core.OpReturn || ret.SourceID != "" || shapes[ret.TypeID] != "Unit" {
		return fail("does not complete with Unit")
	}
	byID := make(map[string]*core.Function, len(program.Functions))
	for i := range program.Functions {
		byID[program.Functions[i].ID] = &program.Functions[i]
	}
	visited, active := map[string]bool{}, map[string]bool{}
	closureWorkExceeded := false
	var visit func(string) bool
	visit = func(id string) bool {
		if !work.Observe(1) {
			closureWorkExceeded = true
			return false
		}
		if active[id] {
			return false
		}
		if visited[id] {
			return true
		}
		function := byID[id]
		if function == nil || function.Linear == nil || function.Match != nil {
			return false
		}
		active[id] = true
		for _, op := range function.Linear.Operations {
			if !work.Observe(1) {
				closureWorkExceeded = true
				delete(active, id)
				return false
			}
			switch op.Kind {
			case core.OpWriteU64, core.OpWriteText, core.OpWriteNewline, core.OpForeignCall, core.OpRelease:
				delete(active, id)
				return false
			case core.OpCall:
				if !work.Observe(1) {
					closureWorkExceeded = true
					delete(active, id)
					return false
				}
				if !visit(op.CalleeID) {
					delete(active, id)
					return false
				}
			}
		}
		delete(active, id)
		visited[id] = true
		return true
	}
	if !visit(callee.ID) {
		if closureWorkExceeded {
			return "", fmt.Errorf("interp.product_limit: Unit owner helper closure exceeds the charged-work bound")
		}
		return fail("reachable pre-release helper closure contains output/resource effects or a recursive/unresolved call")
	}
	return acquire.ID, nil
}

var disableFileBytesProductEntryRouteForTest bool

// fileForeignCall replays one file-bytes foreign operation. It returns a
// terminal Execution (done == true) only for the typed acquire failure.
func fileForeignCall(program core.Program, top *frame, operation core.LinearOperation, source value, events *[]Event) (Execution, bool, error) {
	contract := operation.Foreign
	if contract == nil {
		return Execution{}, false, fmt.Errorf("foreign operation %q has no checked per-operation contract", operation.ID)
	}
	var called Event
	if top.captureEnabled {
		noteEventConstruction(top)
		called = Event{
			Schema: top.eventSchema(), ID: operation.ID + ":event", Kind: "foreign.called", FunctionID: top.function.ID, Invocation: top.invocation,
			SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
		}
	}
	switch contract.Mode {
	case "acquire":
		data, alternative := top.fileBytes(source.payload)
		if alternative != "" {
			known := false
			for _, dataType := range program.DataTypes {
				if dataType.Name != contract.Fails {
					continue
				}
				for _, candidate := range dataType.Alternatives {
					if candidate == alternative {
						known = true
					}
				}
			}
			if !known {
				return Execution{}, false, fmt.Errorf("file acquire %q reader returned unknown alternative %q for %q", operation.ID, alternative, contract.Fails)
			}
			if top.captureEnabled {
				called.Kind, called.TypeID = "foreign.failed", contract.Fails
				noteEventConstruction(top)
				*events = appendInterpreterEvents(top.evidence, *events, called, Event{
					Schema: top.eventSchema(), ID: operation.ID + ":event:failed", Kind: "function.failed",
					FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID, TypeID: contract.Fails,
				})
			}
			return Execution{Schema: top.eventSchema(), Outcome: Outcome{Kind: "typed_failure", Value: alternative}, Events: *events, LiveResources: []string{}}, true, nil
		}
		ownedData := data
		if top.copyFileBytes {
			ownedData = append([]byte{}, data...)
		}
		top.values[operation.TargetID] = value{
			bytes: ownedData, isBytes: true,
			ownerOperationID: operation.ID, ownerActivationID: ownerActivationID(top, operation.ID),
		}
		top.live[operation.ID] = true
		top.liveOrder = append(top.liveOrder, operation.ID)
	case "borrow":
		if !source.isBytes || source.ownerOperationID == "" || !top.live[source.ownerOperationID] {
			return Execution{}, false, fmt.Errorf("file borrow %q has no live file owner", operation.ID)
		}
		top.values[operation.TargetID] = value{bytes: source.bytes, isBytes: true}
	default:
		return Execution{}, false, fmt.Errorf("file route does not support foreign mode %q", contract.Mode)
	}
	if top.captureEnabled {
		noteEventConstruction(top)
		*events = appendInterpreterEvents(top.evidence, *events, called)
	}
	top.idx++
	return Execution{}, false, nil
}

// abortLikeAcceptLive is an unexported D-13 test seam. Production accepts only
// the exact single acquired owner; same-package mutation tests temporarily
// widen this rule and restore it with defer.
var abortLikeAcceptLive = func(live []string, ownerOpID string) bool {
	return len(live) == 1 && live[0] == ownerOpID
}

// abortLikeReasonMatches is an unexported D-12 test seam for exact reason-byte
// matching. Production uses Go string equality without normalization.
var abortLikeReasonMatches = func(got, want string) bool { return got == want }

// isAbortLikeDefect narrows the Phase 32.1 WR-02 exception (D-12, D-13):
// accept only a defect attributed to an abort-like operation in the final
// event's function, with that operation's exact reason and exactly the one
// acquired owner still live. Other resources and terminal kinds remain errors.
func isAbortLikeDefect(program core.Program, result Execution, ownerOpID string) bool {
	if result.Outcome.Kind != execution.OutcomeDefect || len(result.Events) == 0 {
		return false
	}
	final := result.Events[len(result.Events)-1]
	if final.Kind != "function.defected" || !strings.HasSuffix(final.ID, ":event:defected") {
		return false
	}
	operationID := strings.TrimSuffix(final.ID, ":event:defected")
	return isAbortLikeDefectAt(program, result, ownerOpID, final.FunctionID, operationID, final.Output)
}

func isAbortLikeDefectWithoutCapture(program core.Program, result Execution, ownerOpID string, terminal *terminalDetails) bool {
	if result.Outcome.Kind != execution.OutcomeDefect || terminal == nil {
		return false
	}
	return isAbortLikeDefectAt(program, result, ownerOpID, terminal.functionID, terminal.operationID, terminal.reason)
}

func isAbortLikeDefectAt(program core.Program, result Execution, ownerOpID, functionID, operationID, reason string) bool {
	if !abortLikeAcceptLive(result.LiveResources, ownerOpID) {
		return false
	}
	function, ok := findFunctionByID(program, functionID)
	if !ok || function.Linear == nil {
		return false
	}
	for _, operation := range function.Linear.Operations {
		if operation.ID != operationID {
			continue
		}
		var want string
		switch operation.Kind {
		case core.OpBytesAt:
			want = execution.DefectReasonByteIndexOutOfBounds
		case core.OpAddChecked:
			want = execution.DefectReasonU64AddOverflow
		case core.OpRemainderU64:
			want = execution.DefectReasonU64RemainderByZero
		case core.OpDefect:
			want = operation.Reason
		default:
			return false
		}
		return abortLikeReasonMatches(reason, want)
	}
	return false
}

// terminalLiveResources reports the resources live at a terminal. Ordinary
// runs report the terminating frame only (unchanged). The fixture route
// reports every frame on the stack, because its owner lives in the caller of
// the frame that defects.
func terminalLiveResources(stack []frame, top *frame) []string {
	if top.fileBytes != nil {
		result := []string{}
		for index := range stack {
			result = append(result, frameLiveResourceList(&stack[index])...)
		}
		return result
	}
	if top.fixtureBytes == nil {
		return frameLiveResourceList(top)
	}
	result := []string{}
	for index := range stack {
		result = append(result, frameLiveResourceList(&stack[index])...)
	}
	return result
}

// fixtureForeignCall replays one fixture foreign operation. It returns a
// terminal Execution (done == true) only for the typed acquire failure.
func fixtureForeignCall(program core.Program, top *frame, operation core.LinearOperation, source value, events *[]Event) (Execution, bool, error) {
	contract := operation.Foreign
	if contract == nil {
		return Execution{}, false, fmt.Errorf("foreign operation %q has no checked per-operation contract", operation.ID)
	}
	var called Event
	if top.captureEnabled {
		noteEventConstruction(top)
		called = Event{
			Schema: top.eventSchema(), ID: operation.ID + ":event", Kind: "foreign.called", FunctionID: top.function.ID, Invocation: top.invocation,
			SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
		}
	}
	switch contract.Mode {
	case "acquire":
		if !source.isU64 {
			return Execution{}, false, fmt.Errorf("fixture acquire %q case operand is not U64", operation.ID)
		}
		data, ok := top.fixtureBytes(source.u64)
		if !ok {
			alternative := ""
			for _, dataType := range program.DataTypes {
				if dataType.Name == contract.Fails && len(dataType.Alternatives) > 0 {
					alternative = dataType.Alternatives[0]
				}
			}
			if alternative == "" {
				return Execution{}, false, fmt.Errorf("fixture acquire %q failure type %q has no alternative", operation.ID, contract.Fails)
			}
			if top.captureEnabled {
				called.Kind, called.TypeID = "foreign.failed", contract.Fails
				noteEventConstruction(top)
				*events = appendInterpreterEvents(top.evidence, *events, called, Event{
					Schema: top.eventSchema(), ID: operation.ID + ":event:failed", Kind: "function.failed",
					FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID, TypeID: contract.Fails,
				})
			}
			return Execution{Schema: top.eventSchema(), Outcome: Outcome{Kind: "typed_failure", Value: alternative}, Events: *events, LiveResources: []string{}}, true, nil
		}
		top.values[operation.TargetID] = value{
			bytes: append([]byte{}, data...), isBytes: true,
			ownerOperationID: operation.ID, ownerActivationID: ownerActivationID(top, operation.ID),
		}
		top.live[operation.ID] = true
		top.liveOrder = append(top.liveOrder, operation.ID)
	case "borrow":
		if !source.isBytes || source.ownerOperationID == "" || !top.live[source.ownerOperationID] {
			return Execution{}, false, fmt.Errorf("fixture borrow %q has no live fixture owner", operation.ID)
		}
		// The view shares the owner's bytes and carries no owner identity: it
		// is read-only and discharges nothing.
		top.values[operation.TargetID] = value{bytes: source.bytes, isBytes: true}
	default:
		return Execution{}, false, fmt.Errorf("fixture route does not support foreign mode %q", contract.Mode)
	}
	if top.captureEnabled {
		noteEventConstruction(top)
		*events = appendInterpreterEvents(top.evidence, *events, called)
	}
	top.idx++
	return Execution{}, false, nil
}

func phase24ErrorProgram(program core.Program) bool {
	if program.Module != "phase24.error" {
		return false
	}
	names := map[string]bool{}
	for _, function := range program.Functions {
		names[function.Name] = true
	}
	return names["acquire"] && names["probe"] && names["main"]
}

func sortedOutcomeIDs(outcomes map[string]ForeignOutcome) []string {
	ids := make([]string, 0, len(outcomes))
	for id := range outcomes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func modeledOutcomeFor(f *frame, operation core.LinearOperation) (ForeignOutcome, bool) {
	activationKey := ownerActivationID(f, operation.ID)
	if outcome, ok := f.modeledOutcomes[activationKey]; ok {
		delete(f.modeledOutcomes, activationKey)
		return outcome, true
	}
	outcome, ok := f.modeledOutcomes[operation.ID]
	if !ok {
		return ForeignOutcome{}, false
	}
	if operation.Foreign != nil && operation.Foreign.Mode == "acquire" && f.modeledReusableOutcomes[operation.ID] {
		f.modeledReusableUsed[operation.ID] = true
	} else {
		delete(f.modeledOutcomes, operation.ID)
	}
	return outcome, true
}

func modeledForeignResult(program core.Program, frame *frame, operation core.LinearOperation, source value, outcome ForeignOutcome) (value, bool, error) {
	contract := operation.Foreign
	if contract == nil {
		return value{}, false, fmt.Errorf("foreign operation %q has no checked per-operation contract", operation.ID)
	}
	switch outcome.Kind {
	case "success":
		if outcome.Type != contract.ResultType {
			return value{}, false, fmt.Errorf("foreign operation %q modeled result type %q does not match its checked result type %q", operation.ID, outcome.Type, contract.ResultType)
		}
		switch contract.Mode {
		case "acquire":
			parsed, err := strconv.ParseUint(outcome.Value, 10, 8)
			if err != nil || strconv.FormatUint(parsed, 10) != outcome.Value {
				return value{}, false, fmt.Errorf("foreign acquire %q model value must be one canonical byte", operation.ID)
			}
		case "borrow":
			owner, ok := modeledOwnerForBorrow(frame, operation.SourceID)
			if !ok {
				return value{}, false, fmt.Errorf("foreign borrow %q has no live modeled acquire for source place %q", operation.ID, operation.SourceID)
			}
			if contract.ParameterType != owner.Foreign.ResultType {
				return value{}, false, fmt.Errorf("foreign borrow %q parameter type %q does not match acquired owner type %q", operation.ID, contract.ParameterType, owner.Foreign.ResultType)
			}
			if outcome.Value != source.payload {
				return value{}, false, fmt.Errorf("foreign borrow %q modeled byte %q does not match acquired byte %q", operation.ID, outcome.Value, source.payload)
			}
			if !canonicalModeledU64(outcome.Value) {
				return value{}, false, fmt.Errorf("foreign borrow %q model result must be one canonical U64", operation.ID)
			}
		default:
			return value{}, false, fmt.Errorf("foreign operation %q has unsupported modeled mode %q", operation.ID, contract.Mode)
		}
		return value{payload: outcome.Value}, true, nil
	case "failure":
		if contract.Fails == "" || outcome.Type != contract.Fails || !modeledFailureAlternative(program, outcome.Type, outcome.Value) {
			return value{}, false, fmt.Errorf("foreign operation %q modeled failure does not match its checked failure contract", operation.ID)
		}
		if contract.Mode != "acquire" && contract.Mode != "borrow" {
			return value{}, false, fmt.Errorf("foreign operation %q has unsupported modeled failure mode %q", operation.ID, contract.Mode)
		}
		if contract.Mode == "borrow" {
			if _, ok := modeledOwnerForBorrow(frame, operation.SourceID); !ok {
				return value{}, false, fmt.Errorf("foreign borrow %q has no live modeled owner for its failure path", operation.ID)
			}
			if source.payload == "65" || source.payload == "66" {
				return value{}, false, fmt.Errorf("foreign borrow %q cannot report UnsupportedByte for modeled byte %q", operation.ID, source.payload)
			}
		}
		return value{}, false, nil
	default:
		return value{}, false, fmt.Errorf("foreign operation %q has unsupported modeled outcome kind %q", operation.ID, outcome.Kind)
	}
}

func modeledOwnerForBorrow(frame *frame, sourcePlace string) (core.LinearOperation, bool) {
	ownerValue := frame.values[sourcePlace]
	if ownerValue.ownerActivationID != "" {
		if transferred, ok := frame.transferredOwners[ownerValue.ownerActivationID]; ok && transferred.active && transferred.acquisition.ID == ownerValue.ownerOperationID && transferred.placeID == sourcePlace {
			return transferred.acquisition, true
		}
	}
	for _, operation := range frame.operations {
		if operation.Kind == core.OpForeignCall && operation.TargetID == sourcePlace && operation.Foreign != nil && operation.Foreign.Mode == "acquire" && frame.live[operation.ID] {
			return operation, true
		}
	}
	return core.LinearOperation{}, false
}

func modeledFailureAlternative(program core.Program, typeName, alternative string) bool {
	for _, dataType := range program.DataTypes {
		if dataType.Name != typeName {
			continue
		}
		for _, candidate := range dataType.Alternatives {
			if candidate == alternative {
				return true
			}
		}
		return false
	}
	return false
}

func canonicalModeledU64(text string) bool {
	parsed, err := strconv.ParseUint(text, 10, 64)
	return err == nil && strconv.FormatUint(parsed, 10) == text
}

func validateModeledRelease(frame *frame, operation core.LinearOperation, source value) error {
	acquire, ok := frame.operations[operation.ReleasesOperationID]
	if !ok && source.ownerActivationID != "" {
		if transferred, exists := frame.transferredOwners[source.ownerActivationID]; exists && transferred.active && transferred.acquisition.ID == operation.ReleasesOperationID && transferred.placeID == operation.SourceID {
			acquire, ok = transferred.acquisition, true
		}
	}
	if !ok || acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || acquire.Foreign.Mode != "acquire" {
		return fmt.Errorf("release %q does not name a checked modeled acquisition", operation.ID)
	}
	if source.ownerOperationID != "" && source.ownerOperationID != acquire.ID {
		return fmt.Errorf("release %q names a different acquisition than its owner value", operation.ID)
	}
	if operation.Foreign == nil || operation.Foreign.Mode != "consume" || operation.Foreign.Symbol != acquire.Foreign.Release || operation.Foreign.ParameterType != acquire.Foreign.ResultType || operation.Foreign.Allocator != acquire.Foreign.Allocator {
		return fmt.Errorf("release %q does not match its acquisition's checked consume contract", operation.ID)
	}
	return nil
}

func transferReturnedOwner(from, to *frame, returned value, targetPlace string) error {
	if returned.ownerActivationID == "" || returned.ownerOperationID == "" {
		return nil
	}
	var record transferredOwner
	if acquisition, ok := from.operations[returned.ownerOperationID]; ok && from.live[returned.ownerOperationID] && acquisition.Kind == core.OpForeignCall && acquisition.Foreign != nil && acquisition.Foreign.Mode == "acquire" {
		from.live[returned.ownerOperationID] = false
		record = transferredOwner{acquisition: acquisition, placeID: targetPlace, active: true}
	} else if existing, ok := from.transferredOwners[returned.ownerActivationID]; ok && existing.active && existing.acquisition.ID == returned.ownerOperationID {
		existing.active = false
		from.transferredOwners[returned.ownerActivationID] = existing
		record = transferredOwner{acquisition: existing.acquisition, placeID: targetPlace, active: true}
	} else {
		return fmt.Errorf("owning return from %q has no live acquisition for %q", from.function.Name, returned.ownerOperationID)
	}
	if to.transferredOwners == nil {
		to.transferredOwners = map[string]transferredOwner{}
	}
	if _, duplicate := to.transferredOwners[returned.ownerActivationID]; duplicate {
		return fmt.Errorf("owning return duplicated live acquisition %q", returned.ownerActivationID)
	}
	to.transferredOwners[returned.ownerActivationID] = record
	to.transferredOwnerOrder = append(to.transferredOwnerOrder, returned.ownerActivationID)
	return nil
}

func frameLiveResourceList(f *frame) []string {
	result := liveResourceList(f.live, f.liveOrder)
	for _, id := range f.transferredOwnerOrder {
		if owner, ok := f.transferredOwners[id]; ok && owner.active {
			result = append(result, id)
		}
	}
	return result
}

func frameLiveResourcePlaces(f *frame) []string {
	result := liveResourcePlaces(f.operations, f.live, f.liveOrder)
	for _, id := range f.transferredOwnerOrder {
		if owner, ok := f.transferredOwners[id]; ok && owner.active {
			result = append(result, owner.placeID)
		}
	}
	return result
}

func Run(program core.Program, functionName, input string) (Execution, error) {
	phase40ProductWorkObservedForTest.Store(0)
	rawProductCells, closureCells := 0, 0
	if err := preflightProductFacts(program, &rawProductCells, &closureCells); err != nil {
		return Execution{}, err
	}
	var productWork *core.ProductWorkMeter
	defer func() {
		if productWork != nil {
			phase40ProductWorkObservedForTest.Store(int64(productWork.Observed()))
		}
	}()
	if !disablePhase40LocalProductAdmissionForTest {
		work, err := validateLocalProductFactsWithLimit(program, rawProductCells, closureCells, phase40ProductWorkLimitForTest)
		if err != nil {
			phase40ProductWorkObservedForTest.Store(int64(work.Observed()))
			return Execution{}, err
		}
		productWork = &work
	}
	if !bypassPhase40CoreValidationForTest {
		validated := corevalidate.Validate(program)
		if !validated.Valid {
			return Execution{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
		}
		program = validated.Program()
	}
	function, ok := findFunction(program, functionName)
	if !ok {
		return Execution{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	if !function.HasClosedBody() {
		return Execution{}, fmt.Errorf("function %q has invalid body union", functionName)
	}
	if function.Linear != nil && function.Match == nil {
		return runLinear(program, function, input, productWork)
	}
	if function.Match != nil && function.Linear != nil && len(function.Linear.Blocks) > 0 && len(function.Linear.Blocks[0].OperationIDs) > 0 {
		return runLinearBlocks(program, function, input, productWork)
	}
	for _, arm := range function.Match.Arms {
		if arm.Pattern != input {
			continue
		}
		if arm.BlockID == "" {
			schema, invocation, err := entryIdentity(program, function.ID, Schema)
			if err != nil {
				return Execution{}, err
			}
			event := Event{
				Schema: schema, ID: arm.ID + ":event:returned", Kind: "function.returned", Invocation: invocation,
				FunctionID: function.ID, Input: input, Output: arm.Value,
			}
			if function.Parameter.Type != function.ReturnType {
				event.ID = function.ID + ":match:return"
				event.Input, event.Output = "", ""
				event.SourcePlace, event.TypeID = function.Parameter.ID, function.Parameter.Type
			}
			return Execution{
				Schema: schema, Outcome: Outcome{Kind: "returned", Value: arm.Value},
				Events: []Event{event}, LiveResources: []string{},
			}, nil
		}
		return runBranchArm(program, function, arm, input, productWork)
	}
	return Execution{}, fmt.Errorf("checked match %q has no arm for %q", function.Match.ID, input)
}

// These two seams are only armed by Phase40 owner-route tests. Production
// callers keep both independent admission layers enabled.
var (
	bypassPhase40CoreValidationForTest         bool
	disablePhase40LocalProductAdmissionForTest bool
)

// validateLocalProductFacts is filled by the interpreter's independent
// product admission peer; the initial no-op keeps its test seam explicit.
func validateLocalProductFacts(program core.Program) error {
	_, err := validateLocalProductFactsWithLimit(program, 0, 0, 0)
	return err
}

func preflightProductFacts(program core.Program, rawCells, closureCells *int) error {
	cells, metadata, visits, closureWork := 0, 0, 0, 0
	addCell := func() bool {
		if cells >= core.MaxProductRawCells || !core.ProductWorkWithin(core.MaxProductChargedWork, visits, 1) {
			return false
		}
		cells++
		visits++
		return true
	}
	addMetadata := func(value string) bool {
		if len(value) > core.MaxProductMetadataBytes-metadata {
			return false
		}
		metadata += len(value)
		return true
	}
	addClosureCell := func() bool {
		if closureWork >= core.MaxProductRawCells || !core.ProductWorkWithin(core.MaxProductChargedWork, visits, 1) {
			return false
		}
		closureWork++
		visits++
		return true
	}
	productRef := func(value string) bool { return strings.HasPrefix(value, "s1:") && strings.Contains(value, ":record:") }
	productCallResultRef := func(function core.Function, typeID string) bool {
		linear := function.Linear
		prefix := function.ID + ":type:"
		if linear == nil || len(typeID) > core.MaxProductMetadataBytes || !strings.HasPrefix(typeID, prefix) {
			return false
		}
		index, err := strconv.Atoi(strings.TrimPrefix(typeID, prefix))
		if err != nil || index < 0 || index >= len(linear.Types) || function.ID+":type:"+strconv.Itoa(index) != typeID {
			return false
		}
		fact := linear.Types[index]
		return fact.ID == typeID && productRef(fact.Shape.Constructor)
	}
	limit := func() error {
		return fmt.Errorf("interp.product_limit: product metadata, cells, or work exceed the bound")
	}
	for _, product := range program.ProductTypes {
		if !addCell() || !addMetadata(product.ID) || !addMetadata(product.Module) || !addMetadata(product.Name) {
			return limit()
		}
		if len(product.Fields) > core.MaxProductFields {
			return fmt.Errorf("interp.product_field_limit: record exceeds %d fields", core.MaxProductFields)
		}
		for _, field := range product.Fields {
			if !addCell() || !addMetadata(field.Name) || !addMetadata(field.Type) {
				return limit()
			}
		}
	}
	for _, imported := range program.TypeImports {
		if !addCell() || !addMetadata(imported.From) || !addMetadata(imported.Module) || !addMetadata(imported.Name) || !addMetadata(imported.TypeID) {
			return limit()
		}
	}
	for _, function := range program.Functions {
		if !addClosureCell() {
			return limit()
		}
		if productRef(function.Parameter.Type) && (!addCell() || !addMetadata(function.Parameter.Type)) {
			return limit()
		}
		if productRef(function.ReturnType) && (!addCell() || !addMetadata(function.ReturnType)) {
			return limit()
		}
		if function.Linear == nil {
			continue
		}
		for range function.Linear.Blocks {
			if !addClosureCell() {
				return limit()
			}
		}
		for range function.Linear.Edges {
			if !addClosureCell() {
				return limit()
			}
		}
		for factIndex, fact := range function.Linear.Types {
			if productRef(fact.Shape.Constructor) {
				if !addCell() || !addMetadata(fact.ID) || !addMetadata(fact.Shape.Constructor) {
					return limit()
				}
				suffix := ":type:" + strconv.Itoa(factIndex)
				if len(function.ID) > len(fact.ID) || len(fact.ID)-len(function.ID) != len(suffix) || !strings.HasPrefix(fact.ID, function.ID) || fact.ID[len(function.ID):] != suffix {
					return limit()
				}
			}
		}
		for _, operation := range function.Linear.Operations {
			if !addClosureCell() {
				return limit()
			}
			productPayload := operation.ProductID != "" || operation.ProductField != "" || len(operation.ProductFields) > 0
			construct := operation.Kind == core.OpConstructProduct
			project := operation.Kind == core.OpProjectProduct
			if construct || project || productPayload {
				if !addCell() {
					return limit()
				}
			}
			if !addMetadata(operation.ProductID) || !addMetadata(operation.ProductField) {
				return limit()
			}
			if productRef(operation.TypeID) && (!addCell() || !addMetadata(operation.TypeID)) {
				return limit()
			}
			if operation.Kind == core.OpCall && productCallResultRef(function, operation.TypeID) && (!addCell() || !addMetadata(operation.TypeID)) {
				return limit()
			}
			for _, field := range operation.ProductFields {
				if !addCell() || !addMetadata(field.Name) || !addMetadata(field.PlaceID) {
					return limit()
				}
			}
			if productPayload && !(construct || project) || construct && operation.ProductField != "" || project && len(operation.ProductFields) > 0 {
				return fmt.Errorf("interp.product_payload_kind: product fields do not match operation %q", operation.Kind)
			}
		}
	}
	workLimit := core.ProductWorkLimit(cells + closureWork)
	if !core.ProductWorkWithin(workLimit, 0, visits) {
		return limit()
	}
	if rawCells != nil {
		*rawCells = cells
	}
	if closureCells != nil {
		*closureCells = closureWork
	}
	return nil
}

// RunApplication interprets the retained U64 application boundary. Explicit
// writes stream into Output, while a U64 return keeps the application's
// historical automatic decimal line. Unit returns do not add output.
func RunApplication(program core.Program, functionName, input string) (ApplicationResult, error) {
	return runApplicationWithOutputLimit(program, functionName, input, execution.MaxApplicationOutputBytes)
}

type applicationOutputSink struct {
	bytes         []byte
	limit         int
	limitExceeded bool
}

func (sink *applicationOutputSink) write(chunk []byte) bool {
	if sink == nil {
		return true
	}
	used := len(sink.bytes)
	if sink.limit < 0 || used > sink.limit || len(chunk) > sink.limit-used {
		sink.limitExceeded = true
		return false
	}
	sink.bytes = append(sink.bytes, chunk...)
	return true
}

func runApplicationWithOutputLimit(program core.Program, functionName, input string, outputLimit int) (ApplicationResult, error) {
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return ApplicationResult{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
	}
	program = validated.Program()
	function, ok := findFunction(program, functionName)
	if !ok {
		return ApplicationResult{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	if !function.HasClosedBody() || function.Linear == nil || function.Match != nil {
		return ApplicationResult{}, fmt.Errorf("application function %q must have a linear body", functionName)
	}
	if function.Parameter.Type != "U64" || (function.ReturnType != "U64" && function.ReturnType != "Unit") {
		return ApplicationResult{}, fmt.Errorf("application function %q must be U64-to-U64 or U64-to-Unit", functionName)
	}
	initial, err := inputValue(program, function, input)
	if err != nil {
		return ApplicationResult{}, err
	}
	sink := &applicationOutputSink{bytes: []byte{}, limit: outputLimit}
	base := newFlatFrame(function, map[string]value{function.Parameter.ID: initial})
	if len(function.Linear.Blocks) > 0 {
		base = newBlockFrame(function, map[string]value{function.Parameter.ID: initial}, function.ID+":block:entry")
	}
	base.applicationOutput = sink
	if hasScalarValueCalls(program) {
		base.evidence = newInterpreterEvidence()
	}
	execution, err := runProgramFrameStack(program, base)
	capacityErr := errors.Is(err, ErrEvidenceCapacityExhausted)
	if err != nil && !capacityErr {
		return ApplicationResult{}, err
	}
	if execution.Outcome.Kind == "returned" && function.ReturnType == "U64" {
		var returnOperation core.LinearOperation
		for _, operation := range function.Linear.Operations {
			if operation.Kind == core.OpReturn {
				returnOperation = operation
			}
		}
		if !sink.write([]byte(execution.Outcome.Value)) || !sink.write([]byte{'\n'}) {
			if len(execution.Events) > 0 && execution.Events[len(execution.Events)-1].Kind == "function.returned" {
				execution.Events = execution.Events[:len(execution.Events)-1]
			}
			execution = applicationOutputLimitExecution(execution.Schema, returnOperation.ID, function.ID, "", returnOperation.SourceID, returnOperation.TypeID, execution.Events, execution.LiveResources, base.evidence)
		}
	}
	if base.evidence != nil && base.evidence.exhausted {
		capacityErr = true
	}
	if capacityErr {
		return ApplicationResult{Execution: execution, Output: sink.bytes, OutputLimitExceeded: sink.limitExceeded}, base.evidence.capacityError()
	}
	return ApplicationResult{Execution: execution, Output: sink.bytes, OutputLimitExceeded: sink.limitExceeded}, nil
}

// runBranchArm executes the selected match arm's own block on interp's
// explicit frame stack (D-10-21/D-10-39): the unselected arms' operations
// are never visited, so they produce no events (03-01-02's behavior
// clause). Its own core.OpCall arm now routes through partitionFrameForCall
// and runFrameStack -- the same helper and driver runLinear uses -- rather
// than a hand-copied loop (D-10-39 permits this ONE in-package helper
// across all three execution paths).
func runBranchArm(program core.Program, function core.Function, arm core.MatchArm, input string, productWork ...*core.ProductWorkMeter) (Execution, error) {
	found := false
	for _, candidate := range function.Linear.Blocks {
		if candidate.ID == arm.BlockID {
			found = true
			break
		}
	}
	if !found {
		return Execution{}, fmt.Errorf("branch arm %q references unknown block %q", arm.ID, arm.BlockID)
	}
	initial, err := inputValue(program, function, input)
	if err != nil {
		return Execution{}, err
	}
	base := newArmFrame(function, map[string]value{function.Parameter.ID: initial}, arm.BlockID)
	return runProgramFrameStack(program, base, productWork...)
}

// runLinearBlocks executes a fallible-call function's Blocks/Edges
// (D-04-04) on interp's explicit frame stack (D-10-21/D-10-39), starting at
// the entry block. An OpForeignCall never terminates its block by itself --
// per Claude's Discretion (04-PATTERNS Pattern 3 note), the interpreter
// cannot actually call C, so it models the call as a fixed literal-outcome
// stub that always succeeds this phase, unconditionally following the ok
// edge. Its own core.OpCall arm routes through the SAME
// partitionFrameForCall helper and runFrameStack driver runLinear and
// runBranchArm use, rather than a third hand-copied loop.
func runLinearBlocks(program core.Program, function core.Function, input string, productWork ...*core.ProductWorkMeter) (Execution, error) {
	initial, err := inputValue(program, function, input)
	if err != nil {
		return Execution{}, err
	}
	base := newBlockFrame(function, map[string]value{function.Parameter.ID: initial}, function.ID+":block:entry")
	return runProgramFrameStack(program, base, productWork...)
}

// nonlocalExitDefectReason is the stable Phase 4 interpreter probe result.
// Its wording preserves the historical native-emitter fixture convention;
// current whole-program native emission refuses foreign-call bodies.
const nonlocalExitDefectReason = "foreign nonlocal exit detected at process-root landing pad"

// liveResourcePlaces projects the live-tracking map into the acquisition's
// own TARGET PLACE id, not its operation id -- the identifier convention
// preserved by the historical native-emitter witness for its
// schway_resource_ids array. This is a narrower, DIFFERENT convention than
// liveResourceList's operation-id shape (used by every OTHER terminator
// this phase), scoped only to the nonlocal-exit path this plan adds.
func liveResourcePlaces(operations map[string]core.LinearOperation, live map[string]bool, order []string) []string {
	result := []string{}
	for _, id := range order {
		if live[id] {
			result = append(result, operations[id].TargetID)
		}
	}
	return result
}

// liveResourceList projects the live-tracking map into the deterministic
// slice Execution.LiveResources carries: acquisition op IDs still marked
// live, in first-acquired order. Returns an empty (never nil) slice when
// nothing is live, matching every pre-plan-02 terminal record's shape.
func liveResourceList(live map[string]bool, order []string) []string {
	result := []string{}
	for _, id := range order {
		if live[id] {
			result = append(result, id)
		}
	}
	return result
}

// RunLinearBlockDirect (task 04-07-02's narrow, test-only entry point) and
// its foreignFailureLiteralDirect helper moved to the interptestdirect
// package (WR-02 of the Phase 4 code review): the function's own doc
// comment stated plainly that it "is not used by any production CLI path",
// so it should not ship as an exported, discoverable member of interp's
// real production API surface. See interp/interptestdirect's package doc
// for the full rationale and the moved implementation.

func CanonicalBytes(execution Execution) ([]byte, error) {
	return execution2bytes(execution)
}

func execution2bytes(value Execution) ([]byte, error) { return execution.CanonicalBytes(value) }

func runLinear(program core.Program, function core.Function, input string, productWork ...*core.ProductWorkMeter) (Execution, error) {
	// A straight-line body that carries Blocks/Edges is Phase 4's fallible-
	// call shape (D-04-04): the flat Operations list alone is not enough to
	// know which edge to follow, so it is walked block-by-block instead.
	// Every pre-Phase-4 linear (non-Match) function leaves Blocks empty --
	// only checkFallibleLinear ever populates it for a Match-less function --
	// so this branch changes nothing for any existing program.
	if len(function.Linear.Blocks) > 0 {
		return runLinearBlocks(program, function, input, productWork...)
	}
	initial, err := inputValue(program, function, input)
	if err != nil {
		return Execution{}, err
	}
	base := newFlatFrame(function, map[string]value{function.Parameter.ID: initial})
	return runProgramFrameStack(program, base, productWork...)
}

// RunByteViewForTest is the harness entry for Stage A and evidence tests: it
// runs the named function with its single ByteView parameter bound to a copy
// of bytes. It is not a public input route and is reachable from no CLI path
// (D-14).
func RunByteViewForTest(program core.Program, functionName string, bytes []byte) (Execution, error) {
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return Execution{}, fmt.Errorf("core validation failed: %s", validated.Problems[0].Code)
	}
	program = validated.Program()
	function, ok := findFunction(program, functionName)
	if !ok {
		return Execution{}, fmt.Errorf("function %q is absent from checked core", functionName)
	}
	if function.Linear == nil || function.Match != nil || function.Parameter.Type != "ByteView" {
		return Execution{}, fmt.Errorf("function %q does not take a ByteView parameter", functionName)
	}
	initial := value{bytes: append([]byte{}, bytes...), isBytes: true}
	values := map[string]value{function.Parameter.ID: initial}
	var base frame
	if len(function.Linear.Blocks) > 0 {
		base = newBlockFrame(function, values, function.ID+":block:entry")
	} else {
		base = newFlatFrame(function, values)
	}
	return runProgramFrameStack(program, base)
}

// inputValue mirrors the production emitter's closed test-input convention:
// data parameters receive the requested alternative and the same canonical
// payload bytes that native main initializes for that alternative.
func inputValue(program core.Program, function core.Function, input string) (value, error) {
	if function.Parameter.Type == "U64" {
		parsed, err := strconv.ParseUint(input, 10, 64)
		if err != nil {
			return value{}, fmt.Errorf("function %q: invalid U64 input %q", function.ID, input)
		}
		return value{u64: parsed, isU64: true}, nil
	}
	if function.Parameter.Type == "Bool" {
		if input == "true" {
			return value{boolean: true, isBool: true}, nil
		}
		if input == "false" {
			return value{boolean: false, isBool: true}, nil
		}
		return value{}, fmt.Errorf("function %q: invalid Bool input %q", function.ID, input)
	}
	for _, dataType := range program.DataTypes {
		if dataType.Name != function.Parameter.Type {
			continue
		}
		for _, alternative := range dataType.AlternativeDetails {
			if alternative.Name != input || alternative.PayloadType == "" {
				continue
			}
			switch alternative.PayloadType {
			case "Buffer":
				return value{tag: input, payload: "01020304"}, nil
			case "Byte":
				return value{tag: input, payload: "7"}, nil
			default:
				for _, nested := range program.DataTypes {
					if nested.Name != alternative.PayloadType || len(nested.Alternatives) == 0 {
						continue
					}
					return value{tag: input, payload: nested.Alternatives[0]}, nil
				}
				return value{tag: input, payload: input}, nil
			}
		}
	}
	return value{payload: input}, nil
}

// frame is one activation record on interp's own explicit call stack
// (D-10-21): a heap-allocated slice element standing in for what would
// otherwise be a native Go call, so Lang-level call depth costs O(1) Go
// stack regardless of how deeply a Lang program nests calls -- the same
// iterative, explicit-stack discipline this compiler already applies to
// its own whole-program traversals elsewhere (the SHAPE is reused, never
// the code: this package imports nothing from that traversal, D-10-39).
//
// Run's own top-level single-frame execution becomes the base element of
// this stack (D-10-26), never a special case: the base frame is simply
// the one frame with hasCaller == false.
type frame struct {
	function            core.Function
	productByID         map[string]core.ProductType
	productFieldIndexes map[string]map[string]int
	productWork         *core.ProductWorkMeter
	// captureEnabled is explicit execution policy. Ordinary interpreter frames
	// retain historical evidence; fixed file applications turn it off before
	// any evidence or invocation identity is constructed.
	captureEnabled bool
	terminal       *terminalDetails
	captureProbe   *capturePolicyProbe
	// applicationOutput is non-nil only for RunApplication. The same sink is
	// inherited by callees so writes remain ordered on the application stream.
	applicationOutput *applicationOutputSink

	// schema and invocation are activation-local evidence context. They are
	// intentionally carried by every frame rather than reconstructed from a
	// function ID or stack depth, either of which collides at a shared leaf.
	schema     string
	invocation string
	entryID    string
	segments   []execution.InvocationSegment
	// nextCallOrdinals is activation-local. Scalar helper calls at one static
	// site advance independently, while a newly pushed frame starts fresh.
	nextCallOrdinals map[string]uint64
	evidence         *interpreterEvidence

	// values is this frame's OWN place map (D-10-26): a moved-from place
	// in a caller's frame is genuinely absent from this map -- not merely
	// hidden -- and a callee's frame starts as a disjoint namespace seeded
	// only by partitionFrameForCall.
	values    map[string]value
	live      map[string]bool
	liveOrder []string

	// returnTarget is the place ID in this frame's OWN CALLER that the
	// callee's returned value binds into when this frame pops on a
	// core.OpReturn. Only meaningful when hasCaller is true.
	returnTarget string
	returnOkEdge string
	errorTarget  string
	errorEdge    string
	hasCaller    bool

	// transferredOwners carries an acquisition-derived owner obligation after
	// an owning return crosses a call frame. Its key includes the acquisition
	// operation and that frame's call activation, so repeated calls to one
	// helper cannot collapse distinct resources into one map entry.
	transferredOwners     map[string]transferredOwner
	transferredOwnerOrder []string

	// operations, blocks, and edges index this frame's OWN function body
	// by ID, built once when the frame is pushed. blocks/edges are nil
	// for a flat (non-block) body.
	operations map[string]core.LinearOperation
	blocks     map[string]core.Block
	edges      map[string]core.Edge

	// Execution cursor. For a flat body (blocks == nil), ids holds the
	// function's own ordered operation ID list and idx indexes into it
	// directly. For a block-based body, currentBlockID names the active
	// block and idx indexes into that block's own OperationIDs.
	ids            []string
	idx            int
	currentBlockID string
	// singleBlockOnly is true only for a match-arm frame: such a frame
	// never follows a block successor -- exhausting its one block without
	// a terminator is an error, exactly as before this plan.
	singleBlockOnly bool

	// tracked/nonlocalExitPolicy/nonlocalExitCalls are runLinearBlocks' own
	// fallible-call resource bookkeeping (D-04-07), carried per-frame so a
	// callee's own resource accounting never leaks into its caller's.
	// Zero-valued and unused by a flat or single-block-arm frame.
	tracked                 map[string]bool
	nonlocalExitPolicy      bool
	nonlocalExitCalls       int
	modeledOutcomes         map[string]ForeignOutcome
	modeledFailure          *ForeignOutcome
	modeledReusableOutcomes map[string]bool
	modeledReusableUsed     map[string]bool
	// fixtureBytes is non-nil only for RunWithFixtureBytes; callee frames
	// inherit it so a defect anywhere on the stack sees every live owner.
	fixtureBytes func(caseID uint64) ([]byte, bool)
	// fileBytes is non-nil only for RunWithFileBytes (Phase 31, D-07); callee
	// frames inherit it.
	fileBytes func(path string) ([]byte, string)
	// copyFileBytes preserves injected-reader ownership semantics. The fixed
	// production reader returns a fresh owned slice and can transfer it directly.
	copyFileBytes bool

	// placeTypes and types index this frame's OWN function's declared
	// places and type facts by ID -- present on every frame shape (not
	// just a block-based one), since partitionFrameForCall consults them
	// on every core.OpCall to decide whether the argument place is
	// consumed (D-07-11: a copyable argument is COPIED, the caller's
	// place stays live; a non-copyable one is MOVED).
	placeTypes map[string]string
	types      map[string]core.TypeFact
}

type terminalDetails struct {
	functionID  string
	operationID string
	reason      string
}

func noteTerminalDetails(f *frame, operation core.LinearOperation, reason string) {
	if f != nil && f.terminal != nil && reason != "" {
		f.terminal.functionID = f.function.ID
		f.terminal.operationID = operation.ID
		f.terminal.reason = reason
	}
}

// value is Phase 12's D-12-17 widened place value: tag names the
// alternative a payload-carrying value was constructed as ("" for every
// ordinary, non-payload value), and payload carries either the whole
// scalar value (when tag == "") or the extracted/carried payload content.
// D-12-18: every non-payload write sets tag: "", and String() below
// special-cases tag == "" to return payload bare -- a scalar value's own
// serialized-facing representation is therefore byte-identical to today's
// plain string BY CONSTRUCTION. Never encode tag and payload into one
// string (D-12-20's named in-band-signalling anti-pattern: the literal
// "err" sentinel at this file's OpForeignCall case already shares this
// same string namespace) and never add parallel tags/payloads maps (the
// named parallel-map anti-pattern) -- this single struct is the one
// widened representation every frame.values entry uses.
type value struct {
	tag           string
	payload       string
	u64           uint64
	isU64         bool
	boolean       bool
	isBool        bool
	productID     string
	productValues []uint64
	isProduct     bool
	// bytes is the read-only payload of a ByteView value (Phase 29); isBytes
	// distinguishes an empty view from a non-view value.
	bytes             []byte
	isBytes           bool
	ownerOperationID  string
	ownerActivationID string
}

// transferredOwner keeps the acquisition contract and the owner's current
// receiving place together after OpReturn transfers it across a frame.
type transferredOwner struct {
	acquisition core.LinearOperation
	placeID     string
	active      bool
}

func ownerActivationID(f *frame, operationID string) string {
	if !f.captureEnabled {
		// The bounded FileBytes entry has one statically admitted acquisition;
		// its operation ID is sufficient for semantic ownership bookkeeping.
		return operationID
	}
	activation := f.invocation
	if activation == "" {
		activation = f.entryID
		for _, segment := range f.segments {
			activation += "/" + segment.OpCallID + ":" + strconv.Itoa(segment.Ordinal)
		}
	}
	return operationID + "@" + activation
}

// disableEmptyTagSerializationSeamForTest is Phase 12 plan 04 Task 2's own
// D-12-38-shaped mutation-kill seam (mirroring cgen's
// SetOpCallGroupedArmForTest / check's callReturnTypeDerivationSeam shape):
// when true, value.String() below skips D-12-18's tag=="" special case
// entirely, so a SCALAR value's own serialized-facing projection stops being
// byte-identical to today's plain string. This exists to prove
// TestPayloadCorpusCharacterizationReplay is genuinely load-bearing rather
// than a self-comparison that would pass regardless of what this file does:
// disabling the seam must turn the replay red. Exposed to the external
// session_test package via interp/export_test.go's
// SetDisableEmptyTagSerializationForTest; never called from any production
// code path. false (the production default) means "apply D-12-18's
// special case for real".
var disableEmptyTagSerializationSeamForTest = false

// SetDisableEmptyTagSerializationForTest installs/restores
// disableEmptyTagSerializationSeamForTest. Callers MUST defer the returned
// restore func immediately. Following corevalidate.SetDisableCyclePeerForTest's
// own D-07-42 precedent exactly: this is production-visible (so the
// cross-package session_test package can reach it -- a _test.go-only export
// is invisible outside interp's own test binary), but a documented,
// clearly-named, test-only no-op unless a test explicitly calls it. Never
// called from any production code path in this repository.
func SetDisableEmptyTagSerializationForTest(disabled bool) (restore func()) {
	previous := disableEmptyTagSerializationSeamForTest
	disableEmptyTagSerializationSeamForTest = disabled
	return func() { disableEmptyTagSerializationSeamForTest = previous }
}

// String returns value's own plain-string projection: tag when the value
// is payload-tagged, otherwise payload verbatim (D-12-18).
func (v value) String() string {
	if disableEmptyTagSerializationSeamForTest {
		// Seam engaged: every value's projection carries both fields, so a
		// scalar's serialized bytes move even though nothing else about the
		// program changed -- exactly the drift
		// TestPayloadCorpusCharacterizationReplay must catch.
		return "tag=" + v.tag + "|payload=" + v.payload
	}
	if v.tag != "" {
		return v.tag
	}
	if v.isU64 {
		return strconv.FormatUint(v.u64, 10)
	}
	if v.isBool {
		return strconv.FormatBool(v.boolean)
	}
	return v.payload
}

// terminalString preserves a returned payload alongside its selected
// alternative. Scrutinee dispatch continues to use String(), which remains
// the tag-only representation for payload-bearing ADTs.
func (v value) terminalString() string {
	if v.tag != "" && v.payload != "" {
		return v.tag + ":" + v.payload
	}
	return v.String()
}

// newFlatFrame builds a frame for a flat (non-block) linear body: the
// function's own Operations list, walked once, in order.
func newFlatFrame(function core.Function, values map[string]value) frame {
	ops := make(map[string]core.LinearOperation, len(function.Linear.Operations))
	ids := make([]string, len(function.Linear.Operations))
	for i, operation := range function.Linear.Operations {
		ops[operation.ID] = operation
		ids[i] = operation.ID
	}
	return frame{
		function: function, captureEnabled: true, values: values, live: map[string]bool{}, operations: ops, ids: ids,
		transferredOwners: map[string]transferredOwner{},
		placeTypes:        placeTypeIndex(function), types: typeFactIndex(function),
	}
}

// newBlockFrame builds a frame for a block-based linear body (Blocks/Edges
// populated), starting at startBlockID, with runLinearBlocks' own
// fallible-call resource bookkeeping seeded from the function's own
// declared operations.
func newBlockFrame(function core.Function, values map[string]value, startBlockID string) frame {
	ops := make(map[string]core.LinearOperation, len(function.Linear.Operations))
	for _, operation := range function.Linear.Operations {
		ops[operation.ID] = operation
	}
	blocks := make(map[string]core.Block, len(function.Linear.Blocks))
	for _, block := range function.Linear.Blocks {
		blocks[block.ID] = block
	}
	edges := make(map[string]core.Edge, len(function.Linear.Edges))
	for _, edge := range function.Linear.Edges {
		edges[edge.ID] = edge
	}
	tracked := make(map[string]bool)
	for _, operation := range function.Linear.Operations {
		if operation.Kind == core.OpRelease && operation.ReleasesOperationID != "" {
			tracked[operation.ReleasesOperationID] = true
		}
	}
	nonlocalExitPolicy := function.ForeignContract != nil && function.ForeignContract.NonlocalExit != "" && function.ForeignContract.NonlocalExit != "forbidden"
	return frame{
		function: function, captureEnabled: true, values: values, live: map[string]bool{},
		operations: ops, blocks: blocks, edges: edges, currentBlockID: startBlockID,
		tracked: tracked, nonlocalExitPolicy: nonlocalExitPolicy,
		transferredOwners: map[string]transferredOwner{},
		placeTypes:        placeTypeIndex(function), types: typeFactIndex(function),
	}
}

// placeTypeIndex and typeFactIndex build the ID-keyed lookups every frame
// shape carries: a place's own declared TypeID, and a type ID's own
// TypeFact (abilities included) -- both read off the function's own
// Linear body, never re-derived.
func placeTypeIndex(function core.Function) map[string]string {
	placeTypes := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		placeTypes[place.ID] = place.TypeID
	}
	return placeTypes
}

func typeFactIndex(function core.Function) map[string]core.TypeFact {
	types := make(map[string]core.TypeFact, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact
	}
	return types
}

// runtimeU64SourceTarget independently rechecks the value-operation type
// facts at the interpreter boundary. corevalidate.Validate is the primary
// admission gate, while this guard keeps malformed or future alternate
// producers from reaching Go's operators with a mismatched place type.
func runtimeU64SourceTarget(f *frame, operation core.LinearOperation) bool {
	sourceType, sourceExists := f.placeTypes[operation.SourceID]
	targetType, targetExists := f.placeTypes[operation.TargetID]
	typeFact, typeExists := f.types[operation.TypeID]
	return sourceExists && targetExists && typeExists && operation.TypeID != "" &&
		sourceType == operation.TypeID && targetType == operation.TypeID &&
		typeFact.Shape.Constructor == "U64"
}

// runtimeShiftAmount checks the immediate again at the execution boundary;
// shifts never read a second place or mask an out-of-range count.
func runtimeShiftAmount(operation core.LinearOperation) (uint, error) {
	if operation.RightID != "" {
		return 0, fmt.Errorf("shift operation has a right operand place")
	}
	amount, err := strconv.ParseUint(operation.ConstU64, 10, 64)
	if err != nil || amount > 63 || strconv.FormatUint(amount, 10) != operation.ConstU64 {
		return 0, fmt.Errorf("shift operation has a noncanonical or out-of-range immediate")
	}
	return uint(amount), nil
}

// newArmFrame builds a frame for a single selected match arm's own block
// (runBranchArm's shape): the arm's block lives in the same
// function.Linear.Blocks list a full block-based body uses, so this reuses
// newBlockFrame and marks the frame singleBlockOnly -- no successor is
// ever followed past the arm's own block.
func newArmFrame(function core.Function, values map[string]value, blockID string) frame {
	f := newBlockFrame(function, values, blockID)
	f.singleBlockOnly = true
	return f
}

func entryIdentity(program core.Program, entryID, legacySchema string) (string, string, error) {
	schema := schemaForProgram(program, legacySchema)
	if schema != execution.Schema2 {
		return schema, "", nil
	}
	invocation, err := execution.FormatInvocation(entryID, nil)
	if err != nil {
		return "", "", fmt.Errorf("entry invocation: %w", err)
	}
	return schema, invocation, nil
}

func hasScalarValueCalls(program core.Program) bool {
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if operation.Kind != core.OpCall {
				continue
			}
			callee, ok := findFunctionByID(program, operation.CalleeID)
			if ok && scalarValueFunction(callee) {
				return true
			}
		}
	}
	return false
}

func runProgramFrameStack(program core.Program, base frame, productWork ...*core.ProductWorkMeter) (Execution, error) {
	if len(productWork) > 0 {
		base.productWork = productWork[0]
	}
	if base.productWork == nil && !disablePhase40LocalProductAdmissionForTest && (len(program.ProductTypes) > 0 || len(program.TypeImports) > 0) {
		rawProductCells, closureCells := 0, 0
		if err := preflightProductFacts(program, &rawProductCells, &closureCells); err != nil {
			return Execution{}, err
		}
		work, err := validateLocalProductFactsWithLimit(program, rawProductCells, closureCells, 0)
		if err != nil {
			return Execution{}, err
		}
		base.productWork = &work
	}
	if len(program.ProductTypes) > 0 {
		if base.productWork != nil && !base.productWork.Observe(len(program.ProductTypes)) {
			return Execution{}, fmt.Errorf("interp.product_limit: runtime product index exceeds the charged-work bound")
		}
		base.productByID = make(map[string]core.ProductType, len(program.ProductTypes))
		base.productFieldIndexes = make(map[string]map[string]int, len(program.ProductTypes))
		for _, product := range program.ProductTypes {
			if base.productWork != nil && !base.productWork.Observe(len(product.Fields)) {
				return Execution{}, fmt.Errorf("interp.product_limit: runtime product field index exceeds the charged-work bound")
			}
			base.productByID[product.ID] = product
			fields := make(map[string]int, len(product.Fields))
			for index, field := range product.Fields {
				fields[field.Name] = index
			}
			base.productFieldIndexes[product.ID] = fields
		}
	}
	var schema, invocation string
	var err error
	if !base.captureEnabled {
		schema = schemaForProgram(program, execution.Schema1)
	} else if hasScalarValueCalls(program) {
		if base.evidence == nil {
			base.evidence = newInterpreterEvidence()
			if base.captureProbe != nil {
				base.captureProbe.evidenceCreations++
			}
		}
		schema = schemaForProgram(program, execution.Schema1)
		if base.evidence.rootReserved || base.evidence.reserveRoot(base.function.ID) {
			if base.captureProbe != nil && schema == execution.Schema2 {
				base.captureProbe.invocationBuilds++
			}
			schema, invocation, err = entryIdentity(program, base.function.ID, execution.Schema1)
		}
	} else {
		if base.captureProbe != nil && schemaForProgram(program, execution.Schema1) == execution.Schema2 {
			base.captureProbe.invocationBuilds++
		}
		schema, invocation, err = entryIdentity(program, base.function.ID, execution.Schema1)
	}
	if err != nil {
		return Execution{}, err
	}
	base.schema, base.invocation = schema, invocation
	if base.captureEnabled {
		base.entryID = base.function.ID
	}
	if base.captureProbe != nil {
		base.captureProbe.observeFrame(&base)
	}
	return runFrameStack(program, base)
}

func (f *frame) eventSchema() string {
	if f.schema == "" {
		return execution.Schema1
	}
	return f.schema
}

func (f *frame) configureChild(child *frame, operation core.LinearOperation, segments []execution.InvocationSegment, invocation string) {
	child.productByID = f.productByID
	child.productFieldIndexes = f.productFieldIndexes
	child.productWork = f.productWork
	child.applicationOutput = f.applicationOutput
	child.captureEnabled = f.captureEnabled
	child.terminal = f.terminal
	child.captureProbe = f.captureProbe
	child.evidence = f.evidence
	child.schema = f.eventSchema()
	child.entryID = f.entryID
	child.segments = segments
	child.invocation = invocation
	child.returnOkEdge = operation.OkEdgeID
	child.errorTarget = operation.ErrTargetID
	child.errorEdge = operation.ErrEdgeID
	if child.captureProbe != nil {
		child.captureProbe.observeFrame(child)
	}
}

const applicationOutputLimitDefectReason = "application output limit exceeded"

func applicationOutputLimitExecution(schema, operationID, functionID, invocation, sourcePlace, typeID string, events []Event, liveResources []string, evidence *interpreterEvidence) Execution {
	return applicationOutputLimitExecutionWithCapture(schema, operationID, functionID, invocation, sourcePlace, typeID, events, liveResources, evidence, true)
}

func applicationOutputLimitExecutionWithCapture(schema, operationID, functionID, invocation, sourcePlace, typeID string, events []Event, liveResources []string, evidence *interpreterEvidence, captureEnabled bool) Execution {
	if captureEnabled {
		event := Event{
			Schema: schema, ID: operationID + ":event:defected", Kind: "function.defected",
			FunctionID: functionID, Invocation: invocation, SourcePlace: sourcePlace,
			TypeID: typeID, Output: applicationOutputLimitDefectReason,
		}
		events = appendInterpreterEvents(evidence, events, event)
	}
	return Execution{
		Schema: schema, Outcome: Outcome{Kind: execution.OutcomeDefect, Value: ""},
		Events: events, LiveResources: liveResources,
	}
}

// pushResult is partitionFrameForCall's outcome: either a genuine callee
// frame to push onto the stack (Frame non-nil), or an immediate
// resolution. A bare match arm (core.MatchArm.BlockID == "") needs no
// execution at all -- only its own declared literal value and event,
// exactly mirroring Run's own top-level immediate-arm shortcut -- so a
// callee whose selected arm is bare never grows the stack at all (D-10-26:
// this is not a special case of the frame model; it is simply the zero-
// operations-to-run case, same as the top-level entry point already
// handled before this plan).
type pushResult struct {
	frame          *frame
	immediateValue string
	immediateEvent Event
	calleeID       string
}

// partitionFrameForCall is the ONE frame-partition helper D-10-39 permits
// across all three of interp's execution paths (runBranchArm,
// runLinearBlocks, runLinear): given the CALLER frame and the OpCall
// operation, it resolves the callee, consumes the argument place from the
// caller's own values map -- deleting it only when the argument is NOT
// copyable (D-07-11: a copyable argument is COPIED, so the caller's place
// stays live, mirroring resolveCallBinding's own consume predicate at the
// check layer exactly) -- and dispatches the callee's own body shape
// (flat, block-based, or match-arm-selected) exactly as Run's own
// top-level entry point does. This realizes the OWN-05b ownership-transfer
// fact as observable execution behavior (D-10-26): a genuinely moved-from
// place is gone from the caller for the call's duration, never merely a
// Mode string consulted after the fact.
func partitionFrameForCall(program core.Program, caller *frame, operation core.LinearOperation) (pushResult, error) {
	callee, ok := findFunctionByID(program, operation.CalleeID)
	if !ok {
		return pushResult{}, fmt.Errorf("call to unresolved callee %q", operation.CalleeID)
	}
	if !callee.HasClosedBody() {
		return pushResult{}, fmt.Errorf("callee %q has invalid body union", callee.ID)
	}

	argument := caller.values[operation.SourceID]
	if !moveAsCopyForTest && !argumentIsCopyable(caller, operation) {
		delete(caller.values, operation.SourceID)
	}
	seeded := map[string]value{callee.Parameter.ID: argument}
	var ordinal uint64
	var segments []execution.InvocationSegment
	invocation := ""
	if !caller.captureEnabled {
		// The file-application policy carries no invocation path or call ordinal.
	} else if caller.evidence == nil {
		if caller.captureProbe != nil {
			caller.captureProbe.segmentAllocations++
		}
		segments = []execution.InvocationSegment{}
		segments = append(append([]execution.InvocationSegment{}, caller.segments...), execution.InvocationSegment{OpCallID: operation.ID, Ordinal: 0})
		if caller.eventSchema() == execution.Schema2 {
			if caller.captureProbe != nil {
				caller.captureProbe.invocationBuilds++
			}
			var err error
			invocation, err = execution.FormatInvocation(caller.entryID, segments)
			if err != nil {
				return pushResult{}, fmt.Errorf("operation %q: child invocation: %w", operation.ID, err)
			}
		}
	} else if !caller.evidence.exhausted {
		if caller.nextCallOrdinals == nil {
			caller.nextCallOrdinals = make(map[string]uint64)
			if caller.captureProbe != nil {
				caller.captureProbe.ordinalMapAllocations++
			}
		}
		ordinal = caller.nextCallOrdinals[operation.ID]
		if ordinal > caller.evidence.maxOrdinal {
			caller.evidence.exhaust("")
		} else {
			caller.nextCallOrdinals[operation.ID] = ordinal + 1
			if caller.evidence.reserveChild(caller.invocation, operation.ID, ordinal) {
				if caller.captureProbe != nil {
					caller.captureProbe.segmentAllocations++
				}
				segments = []execution.InvocationSegment{}
				segments = append(append([]execution.InvocationSegment{}, caller.segments...), execution.InvocationSegment{OpCallID: operation.ID, Ordinal: int(ordinal)})
				if caller.eventSchema() == execution.Schema2 {
					if caller.captureProbe != nil {
						caller.captureProbe.invocationBuilds++
					}
					var err error
					invocation, err = execution.FormatInvocation(caller.entryID, segments)
					if err != nil {
						return pushResult{}, fmt.Errorf("operation %q: child invocation: %w", operation.ID, err)
					}
				}
			}
		}
	}

	if callee.Match != nil {
		scrutineeID := callee.Match.ScrutineeID
		if scrutineeID == "" {
			scrutineeID = callee.Parameter.ID
		}
		if scrutineeID != callee.Parameter.ID {
			f := newBlockFrame(callee, seeded, callee.ID+":block:entry")
			f.returnTarget = operation.TargetID
			f.hasCaller = true
			caller.configureChild(&f, operation, segments, invocation)
			return pushResult{frame: &f, calleeID: callee.ID}, nil
		}
		argumentText := argument.String()
		for _, arm := range callee.Match.Arms {
			if arm.Pattern != argumentText {
				continue
			}
			if arm.BlockID == "" {
				var event Event
				if caller.captureEnabled {
					event = Event{
						Schema: caller.eventSchema(), ID: arm.ID + ":event:returned", Kind: "function.returned",
						Invocation: invocation,
						FunctionID: callee.ID, Input: argumentText, Output: arm.Value,
					}
					if callee.Parameter.Type != callee.ReturnType {
						event.ID = callee.ID + ":match:return"
						event.Input, event.Output = "", ""
						event.SourcePlace, event.TypeID = callee.Parameter.ID, callee.Parameter.Type
					}
				}
				return pushResult{
					immediateValue: arm.Value,
					immediateEvent: event,
					calleeID:       callee.ID,
				}, nil
			}
			f := newArmFrame(callee, seeded, arm.BlockID)
			f.returnTarget = operation.TargetID
			f.hasCaller = true
			caller.configureChild(&f, operation, segments, invocation)
			return pushResult{frame: &f, calleeID: callee.ID}, nil
		}
		return pushResult{}, fmt.Errorf("checked match %q has no arm for %q", callee.Match.ID, argumentText)
	}

	var f frame
	if len(callee.Linear.Blocks) > 0 {
		f = newBlockFrame(callee, seeded, callee.ID+":block:entry")
	} else {
		f = newFlatFrame(callee, seeded)
	}
	f.returnTarget = operation.TargetID
	f.hasCaller = true
	caller.configureChild(&f, operation, segments, invocation)
	return pushResult{frame: &f, calleeID: callee.ID}, nil
}

func scalarValueFunction(function core.Function) bool {
	parameter := function.Parameter.Type
	result := function.ReturnType
	return (parameter == "U64" || parameter == "Bool") && (result == "U64" || result == "Bool")
}

// argumentIsCopyable reports whether operation's own SourceID place carries
// core.AbilityCopy in the CALLER's declared type facts -- the exact
// predicate resolveCallBinding (check.go) applies when deciding whether a
// call argument is copied (place stays live) or moved (place consumed). An
// argument whose type fact cannot be resolved at all is treated as
// non-copyable (fail-closed), matching check's own "empty ability list is
// never the permitting default" rule.
func argumentIsCopyable(caller *frame, operation core.LinearOperation) bool {
	typeID, known := caller.placeTypes[operation.SourceID]
	if !known {
		return false
	}
	fact, known := caller.types[typeID]
	if !known {
		return false
	}
	for _, ability := range fact.Abilities {
		if ability == core.AbilityCopy {
			return true
		}
	}
	return false
}

// findFunctionByID resolves an OpCall's CalleeID against the whole
// program's declared functions -- unlike findFunction, which resolves by
// source Name for Run's own top-level entry point.
func findFunctionByID(program core.Program, id string) (core.Function, bool) {
	for _, function := range program.Functions {
		if function.ID == id {
			return function, true
		}
	}
	return core.Function{}, false
}

// currentOperationIDs reports the operation ID sequence the frame is
// currently walking: the flat body's own ordered list, or the active
// block's own OperationIDs for a block-based body.
func currentOperationIDs(f *frame) []string {
	if f.blocks == nil {
		return f.ids
	}
	return f.blocks[f.currentBlockID].OperationIDs
}

// terminalOutcome builds the Outcome and Event a core.OpReturn/OpFail/
// OpDefect terminator produces, attributed to the frame's OWN function ID
// (D-10-32) -- never a depth value, so a callee's events are distinguished
// from its caller's by identity alone, invariant under inlining.
func terminalOutcome(f *frame, operation core.LinearOperation, value string) (Outcome, Event) {
	switch operation.Kind {
	case core.OpFail:
		failureType := operation.TypeID
		if f.modeledFailure != nil {
			value = f.modeledFailure.Value
			failureType = f.modeledFailure.Type
		}
		return Outcome{Kind: "typed_failure", Value: value}, Event{
			Schema: f.eventSchema(), ID: operation.ID + ":event:failed", Kind: "function.failed",
			FunctionID: f.function.ID, Invocation: f.invocation, SourcePlace: operation.SourceID, TypeID: failureType,
		}
	case core.OpDefect:
		noteTerminalDetails(f, operation, operation.Reason)
		return Outcome{Kind: execution.OutcomeDefect, Value: ""}, Event{
			Schema: f.eventSchema(), ID: operation.ID + ":event:defected", Kind: "function.defected",
			FunctionID: f.function.ID, Invocation: f.invocation, SourcePlace: operation.SourceID, TypeID: operation.TypeID, Output: operation.Reason,
		}
	default: // core.OpReturn
		return Outcome{Kind: "returned", Value: value}, Event{
			Schema: f.eventSchema(), ID: operation.ID + ":event:returned", Kind: "function.returned",
			FunctionID: f.function.ID, Invocation: f.invocation, SourcePlace: operation.SourceID, TypeID: operation.TypeID,
		}
	}
}

func terminalOutcomeWithoutEvent(f *frame, operation core.LinearOperation, value string) Outcome {
	switch operation.Kind {
	case core.OpFail:
		if f.modeledFailure != nil {
			value = f.modeledFailure.Value
		}
		return Outcome{Kind: execution.OutcomeTypedFailure, Value: value}
	case core.OpDefect:
		noteTerminalDetails(f, operation, operation.Reason)
		return Outcome{Kind: execution.OutcomeDefect, Value: ""}
	default:
		return Outcome{Kind: execution.OutcomeReturned, Value: value}
	}
}

// runFrameStack drives interp's explicit heap frame stack (D-10-21) with a
// for {} loop, pushing a new frame on core.OpCall and popping on a
// core.OpReturn terminator, binding the popped frame's returned value into
// its caller's own TargetID place. base is the outermost (program-entry)
// frame; every callee frame pushed above it shares this ONE driver, never
// a special case for the entry point (D-10-26). Every ordered output this
// loop produces -- the shared events slice, each frame's own liveOrder --
// comes from an ordered slice, never a Go map range, so repeated runs of
// the same program are byte-identical.
//
// core.OpFail and core.OpDefect always end the WHOLE Execution, even when
// raised from inside a callee frame: Lang has no exception handling this
// phase, so a callee's typed failure or defect is not caught by its
// caller. This is a documented scope limit (a functionality gap, not an
// architectural one) -- no fixture yet raises either from inside a call.
func runFrameStack(program core.Program, base frame) (result Execution, runErr error) {
	defer func() {
		if runErr != nil {
			return
		}
		if base.evidence != nil {
			if base.evidence.exhausted {
				runErr = base.evidence.capacityError()
			}
			return
		}
		if base.captureEnabled {
			if err := assignEventOccurrences(result.Events); err != nil {
				result = Execution{}
				runErr = err
			}
		}
	}()
	stack := []frame{base}
	var events []Event
	if base.captureEnabled {
		capacity := len(base.operations)
		if base.evidence != nil && capacity > base.evidence.maxEvents {
			capacity = base.evidence.maxEvents
		}
		if capacity < 0 {
			capacity = 0
		}
		events = make([]Event, 0, capacity)
	}
	if base.captureProbe != nil {
		base.captureProbe.initialEventCapacity = cap(events)
	}

	for {
		top := &stack[len(stack)-1]
		ids := currentOperationIDs(top)
		if top.idx >= len(ids) {
			if top.blocks == nil {
				return Execution{}, fmt.Errorf("linear body %q has no return operation", top.function.Linear.ID)
			}
			if top.singleBlockOnly {
				return Execution{}, fmt.Errorf("branch arm referencing block %q has no return operation", top.currentBlockID)
			}
			block := top.blocks[top.currentBlockID]
			if top.function.Match != nil && (len(block.Successors) > 1 || block.ID == top.function.ID+":block:entry") {
				scrutineeID := top.function.Match.ScrutineeID
				if scrutineeID == "" {
					for _, place := range top.function.Linear.Places {
						if place.Name == top.function.Match.Scrutinee {
							scrutineeID = place.ID
							break
						}
					}
				}
				scrutinee, initialized := top.values[scrutineeID]
				if !initialized || scrutineeID == "" {
					return Execution{}, fmt.Errorf("match %q scrutinee %q is not initialized at dispatch", top.function.Match.ID, top.function.Match.Scrutinee)
				}
				selected := ""
				for _, edge := range top.edges {
					if edge.FromBlockID == block.ID && edge.Pattern == scrutinee.String() {
						selected = edge.ToBlockID
						break
					}
				}
				if selected == "" {
					return Execution{}, fmt.Errorf("match %q has no edge for %q", top.function.Match.ID, scrutinee.String())
				}
				for _, arm := range top.function.Match.Arms {
					if arm.BlockID == selected && arm.ValuePlaceID != "" {
						top.values[arm.ValuePlaceID] = value{payload: arm.Value}
					}
				}
				top.currentBlockID = selected
				top.idx = 0
				continue
			}
			if len(block.Successors) != 1 {
				return Execution{}, fmt.Errorf("block %q has no terminator and an ambiguous successor set", block.ID)
			}
			top.currentBlockID = block.Successors[0]
			top.idx = 0
			continue
		}

		operationID := ids[top.idx]
		operation, known := top.operations[operationID]
		if !known {
			return Execution{}, fmt.Errorf("block or body references unknown operation %q", operationID)
		}
		var sourceValue value
		modeledFailureContinuation := top.modeledFailure != nil && (operation.Kind == core.OpForeignCall || operation.Kind == core.OpRelease || operation.Kind == core.OpReturn)
		if top.modeledFailure != nil && operation.Kind != core.OpRelease && operation.Kind != core.OpReturn && operation.Kind != core.OpForeignCall && operation.Kind != core.OpFail {
			// A modeled foreign failure has already selected the checked error
			// edge. Do not evaluate successful-path calls or value operations
			// while walking toward cleanup and the enclosing typed failure.
			top.idx++
			continue
		}
		if operation.Kind == core.OpRelease && top.modeledFailure != nil {
			// A failed borrowed use still leaves its transferred owner available
			// for the unconditional cleanup operation. A failed acquisition has
			// no initialized value at this place and remains a no-op release.
			sourceValue = top.values[operation.SourceID]
		} else if operation.Kind != core.OpConst && operation.Kind != core.OpConstructProduct && operation.Kind != core.OpWriteNewline && operation.Kind != core.OpWriteText && !(operation.Kind == core.OpReturn && top.function.ReturnType == "Unit") && !modeledFailureContinuation {
			var initialized bool
			sourceValue, initialized = top.values[operation.SourceID]
			if !initialized {
				return Execution{}, fmt.Errorf("operation %q reads uninitialized place %q", operation.ID, operation.SourceID)
			}
		}

		switch operation.Kind {
		case core.OpWriteU64:
			if !sourceValue.isU64 {
				return Execution{}, fmt.Errorf("operation %q write_u64 operand is not U64", operation.ID)
			}
			if top.applicationOutput != nil {
				chunk := strconv.AppendUint(make([]byte, 0, 20), sourceValue.u64, 10)
				if !top.applicationOutput.write(chunk) {
					drainedEvents, liveResources := drainStackForAbruptExit(stack, top.evidence, events)
					events = drainedEvents
					return applicationOutputLimitExecutionWithCapture(top.eventSchema(), operation.ID, top.function.ID, top.invocation, operation.SourceID, operation.TypeID, events, liveResources, top.evidence, top.captureEnabled), nil
				}
			}
			top.idx++
		case core.OpWriteNewline:
			if top.applicationOutput != nil {
				if !top.applicationOutput.write([]byte{'\n'}) {
					drainedEvents, liveResources := drainStackForAbruptExit(stack, top.evidence, events)
					events = drainedEvents
					return applicationOutputLimitExecutionWithCapture(top.eventSchema(), operation.ID, top.function.ID, top.invocation, "", operation.TypeID, events, liveResources, top.evidence, top.captureEnabled), nil
				}
			}
			top.idx++
		case core.OpWriteText:
			if top.applicationOutput != nil {
				if !top.applicationOutput.write(operation.TextBytes) {
					drainedEvents, liveResources := drainStackForAbruptExit(stack, top.evidence, events)
					events = drainedEvents
					return applicationOutputLimitExecutionWithCapture(top.eventSchema(), operation.ID, top.function.ID, top.invocation, "", operation.TypeID, events, liveResources, top.evidence, top.captureEnabled), nil
				}
			}
			top.idx++
		case core.OpConst:
			parsed, err := strconv.ParseUint(operation.ConstU64, 10, 64)
			if err != nil {
				return Execution{}, fmt.Errorf("operation %q has invalid canonical U64 constant", operation.ID)
			}
			top.values[operation.TargetID] = value{u64: parsed, isU64: true}
			top.idx++
		case core.OpAddChecked:
			right, initialized := top.values[operation.RightID]
			if !initialized || !sourceValue.isU64 || !right.isU64 {
				return Execution{}, fmt.Errorf("operation %q has invalid checked-add operands", operation.ID)
			}
			if ^uint64(0)-sourceValue.u64 < right.u64 {
				noteTerminalDetails(top, operation, execution.DefectReasonU64AddOverflow)
				events = appendFrameEvent(top, events, func() Event {
					return Event{
						Schema: top.eventSchema(), ID: operation.ID + ":event:defected", Kind: "function.defected",
						FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID,
						TypeID: operation.TypeID, Output: execution.DefectReasonU64AddOverflow,
					}
				})
				return Execution{Schema: top.eventSchema(), Outcome: Outcome{Kind: execution.OutcomeDefect, Value: ""}, Events: events, LiveResources: terminalLiveResources(stack, top)}, nil
			}
			top.values[operation.TargetID] = value{u64: sourceValue.u64 + right.u64, isU64: true}
			top.idx++
		case core.OpLessU64:
			right, initialized := top.values[operation.RightID]
			if !initialized || !sourceValue.isU64 || !right.isU64 {
				return Execution{}, fmt.Errorf("operation %q has invalid less-than operands", operation.ID)
			}
			top.values[operation.TargetID] = value{boolean: sourceValue.u64 < right.u64, isBool: true}
			top.idx++
		case core.OpEqualU64:
			right, initialized := top.values[operation.RightID]
			if !initialized || !sourceValue.isU64 || !right.isU64 {
				return Execution{}, fmt.Errorf("operation %q has invalid equality operands", operation.ID)
			}
			top.values[operation.TargetID] = value{boolean: sourceValue.u64 == right.u64, isBool: true}
			top.idx++
		case core.OpRemainderU64:
			right, initialized := top.values[operation.RightID]
			if !initialized || !sourceValue.isU64 || !right.isU64 {
				return Execution{}, fmt.Errorf("operation %q has invalid remainder operands", operation.ID)
			}
			if right.u64 == 0 {
				const reason = execution.DefectReasonU64RemainderByZero
				noteTerminalDetails(top, operation, reason)
				events = appendFrameEvent(top, events, func() Event {
					return Event{
						Schema: top.eventSchema(), ID: operation.ID + ":event:defected", Kind: "function.defected",
						FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID,
						TypeID: operation.TypeID, Output: reason,
					}
				})
				return Execution{Schema: top.eventSchema(), Outcome: Outcome{Kind: execution.OutcomeDefect, Value: ""}, Events: events, LiveResources: terminalLiveResources(stack, top)}, nil
			}
			top.values[operation.TargetID] = value{u64: sourceValue.u64 % right.u64, isU64: true}
			top.idx++
		case core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64:
			right, initialized := top.values[operation.RightID]
			if !initialized || !sourceValue.isU64 || !right.isU64 || !runtimeU64SourceTarget(top, operation) || top.placeTypes[operation.RightID] != operation.TypeID {
				return Execution{}, fmt.Errorf("operation %q has invalid %s operands", operation.ID, operation.Kind)
			}
			var result uint64
			switch operation.Kind {
			case core.OpBitXorU64:
				result = sourceValue.u64 ^ right.u64
			case core.OpBitAndU64:
				result = sourceValue.u64 & right.u64
			case core.OpBitOrU64:
				result = sourceValue.u64 | right.u64
			}
			top.values[operation.TargetID] = value{u64: result, isU64: true}
			top.idx++
		case core.OpShiftLeftU64, core.OpShiftRightU64:
			amount, err := runtimeShiftAmount(operation)
			if err != nil || !sourceValue.isU64 || !runtimeU64SourceTarget(top, operation) {
				return Execution{}, fmt.Errorf("operation %q has invalid %s operands or immediate", operation.ID, operation.Kind)
			}
			var result uint64
			if operation.Kind == core.OpShiftLeftU64 {
				result = sourceValue.u64 << amount
			} else {
				result = sourceValue.u64 >> amount
			}
			top.values[operation.TargetID] = value{u64: result, isU64: true}
			top.idx++
		case core.OpBytesLen:
			if !sourceValue.isBytes {
				return Execution{}, fmt.Errorf("operation %q byte_len operand is not a byte view", operation.ID)
			}
			top.values[operation.TargetID] = value{u64: uint64(len(sourceValue.bytes)), isU64: true}
			top.idx++
		case core.OpBytesAt:
			index, initialized := top.values[operation.RightID]
			if !initialized || !sourceValue.isBytes || !index.isU64 {
				return Execution{}, fmt.Errorf("operation %q has invalid byte_at operands", operation.ID)
			}
			// The bounds comparison precedes every slice index (BYTE-02).
			if index.u64 >= uint64(len(sourceValue.bytes)) {
				const reason = execution.DefectReasonByteIndexOutOfBounds
				noteTerminalDetails(top, operation, reason)
				events = appendFrameEvent(top, events, func() Event {
					return Event{
						Schema: top.eventSchema(), ID: operation.ID + ":event:defected", Kind: "function.defected",
						FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID,
						TypeID: operation.TypeID, Output: reason,
					}
				})
				return Execution{Schema: top.eventSchema(), Outcome: Outcome{Kind: execution.OutcomeDefect, Value: ""}, Events: events, LiveResources: terminalLiveResources(stack, top)}, nil
			}
			// The octet widens as unsigned, never as a code point or signed byte.
			top.values[operation.TargetID] = value{u64: uint64(sourceValue.bytes[index.u64]), isU64: true}
			top.idx++
		case core.OpScalarStore:
			top.values[operation.StoreTargetID] = sourceValue
			top.idx++
		case core.OpBranch:
			if !sourceValue.isBool {
				return Execution{}, fmt.Errorf("operation %q branch condition is not Bool", operation.ID)
			}
			edgeID := operation.FalseEdgeID
			if sourceValue.boolean {
				edgeID = operation.TrueEdgeID
			}
			edge, known := top.edges[edgeID]
			if !known {
				return Execution{}, fmt.Errorf("operation %q references unknown branch edge", operation.ID)
			}
			top.currentBlockID, top.idx = edge.ToBlockID, 0
			continue
		case core.OpCopy:
			top.values[operation.TargetID] = sourceValue
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.copied") })
			top.idx++
		case core.OpConstructProduct:
			declaration, found := top.productByID[operation.ProductID]
			if !found || len(operation.ProductFields) != len(declaration.Fields) {
				return Execution{}, fmt.Errorf("operation %q has invalid product declaration or field count", operation.ID)
			}
			if top.productWork != nil && !top.productWork.Observe(len(operation.ProductFields)) {
				return Execution{}, fmt.Errorf("interp.product_limit: runtime product construction exceeds the charged-work bound")
			}
			values := make([]uint64, len(declaration.Fields))
			for index, field := range declaration.Fields {
				entry := operation.ProductFields[index]
				operand, initialized := top.values[entry.PlaceID]
				if entry.Name != field.Name || !initialized || !operand.isU64 {
					return Execution{}, fmt.Errorf("operation %q has invalid product field %q", operation.ID, entry.Name)
				}
				values[index] = operand.u64
			}
			top.values[operation.TargetID] = value{productID: declaration.ID, productValues: values, isProduct: true}
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.product_constructed") })
			top.idx++
		case core.OpProjectProduct:
			if top.productWork != nil && !top.productWork.Observe(1) {
				return Execution{}, fmt.Errorf("interp.product_limit: runtime product projection exceeds the charged-work bound")
			}
			if !sourceValue.isProduct || sourceValue.productID != operation.ProductID {
				return Execution{}, fmt.Errorf("operation %q projection source has the wrong product identity", operation.ID)
			}
			declaration, found := top.productByID[operation.ProductID]
			if !found || len(sourceValue.productValues) != len(declaration.Fields) {
				return Execution{}, fmt.Errorf("operation %q projection has no matching product layout", operation.ID)
			}
			fieldIndex, fieldFound := top.productFieldIndexes[operation.ProductID][operation.ProductField]
			if !fieldFound {
				return Execution{}, fmt.Errorf("operation %q names unknown product field", operation.ID)
			}
			top.values[operation.TargetID] = value{u64: sourceValue.productValues[fieldIndex], isU64: true}
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.product_projected") })
			top.idx++
		case core.OpMove:
			delete(top.values, operation.SourceID)
			top.values[operation.TargetID] = sourceValue
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.transferred") })
			top.idx++
		case core.OpBorrowShared:
			top.values[operation.TargetID] = sourceValue
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.borrowed") })
			top.idx++
		case core.OpBorrowExclusive:
			top.values[operation.TargetID] = sourceValue
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.borrowed_exclusive") })
			top.idx++
		case core.OpConstructPayload:
			// D-12-05/D-12-14: builds a NEW tagged value from the source
			// payload's own content, wrapped with the alternative name this
			// operation's own PayloadType uniquely resolves to via the ONE
			// shared, ambiguity-detecting derivation core.
			// AlternativeNameForPayloadType (IN-01/CR-01, D-12-25) --
			// interp derives no second, independent notion of "which
			// alternative". Construction consumes its source (the payload
			// the arm's own binder names), mirroring OpMove's delete.
			delete(top.values, operation.SourceID)
			var dataType core.DataType
			var dataTypeKnown bool
			for _, candidate := range program.DataTypes {
				if candidate.Name == top.function.Parameter.Type {
					dataType = candidate
					dataTypeKnown = true
					break
				}
			}
			if !dataTypeKnown {
				return Execution{}, fmt.Errorf("operation %q: no data type named %q", operation.ID, top.function.Parameter.Type)
			}
			altName, altErr := core.AlternativeNameForPayloadType(dataType, operation.PayloadType)
			if altErr != nil {
				return Execution{}, fmt.Errorf("operation %q: %w", operation.ID, altErr)
			}
			top.values[operation.TargetID] = value{tag: altName, payload: sourceValue.payload}
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "value.payload_constructed") })
			top.idx++
		case core.OpDestructurePayload:
			// D-12-05/D-12-14: extracts the source's own payload content
			// into PayloadTargetID (never the ordinary TargetID, which this
			// kind leaves unused), mirroring OpMove's delete of the
			// scrutinee alias it moves the payload out of.
			delete(top.values, operation.SourceID)
			top.values[operation.PayloadTargetID] = value{tag: "", payload: sourceValue.payload}
			events = appendFrameEvent(top, events, func() Event {
				return Event{
					Schema: top.eventSchema(), ID: operation.ID + ":event", Kind: "value.payload_destructured", FunctionID: top.function.ID, Invocation: top.invocation,
					SourcePlace: operation.SourceID, TargetPlace: operation.PayloadTargetID, TypeID: operation.TypeID,
				}
			})
			top.idx++
		case core.OpRelease:
			transferred, hasTransferred := top.transferredOwners[sourceValue.ownerActivationID]
			transferredLive := hasTransferred && transferred.active && transferred.acquisition.ID == operation.ReleasesOperationID && transferred.placeID == operation.SourceID
			if top.modeledOutcomes != nil {
				if !top.live[operation.ReleasesOperationID] && !transferredLive {
					top.idx++
					continue
				}
				if err := validateModeledRelease(top, operation, sourceValue); err != nil {
					return Execution{}, err
				}
			}
			if transferredLive {
				transferred.active = false
				top.transferredOwners[sourceValue.ownerActivationID] = transferred
			}
			top.live[operation.ReleasesOperationID] = false
			if top.captureProbe != nil {
				top.captureProbe.resourceReleases++
			}
			events = appendFrameEvent(top, events, func() Event { return ownedEvent(top, operation, "resource.released") })
			top.idx++
		case core.OpForeignCall:
			if top.fileBytes != nil {
				terminal, done, err := fileForeignCall(program, top, operation, sourceValue, &events)
				if err != nil {
					return Execution{}, err
				}
				if done {
					return terminal, nil
				}
				continue
			}
			if top.fixtureBytes != nil {
				terminal, done, err := fixtureForeignCall(program, top, operation, sourceValue, &events)
				if err != nil {
					return Execution{}, err
				}
				if done {
					return terminal, nil
				}
				continue
			}
			if top.modeledOutcomes != nil {
				if top.modeledFailure != nil {
					top.idx++
					continue
				}
				outcome, supplied := modeledOutcomeFor(top, operation)
				if !supplied {
					return Execution{}, fmt.Errorf("modeled outcome for foreign operation %q is missing", operation.ID)
				}
				modeledValue, succeeded, err := modeledForeignResult(program, top, operation, sourceValue, outcome)
				if err != nil {
					return Execution{}, err
				}
				if !succeeded {
					top.modeledFailure = &outcome
					if operation.ErrTargetID != "" {
						top.values[operation.ErrTargetID] = value{tag: outcome.Type, payload: outcome.Value}
					}
				} else {
					if operation.Foreign != nil && operation.Foreign.Mode == "acquire" {
						modeledValue.ownerOperationID = operation.ID
						modeledValue.ownerActivationID = ownerActivationID(top, operation.ID)
					}
					top.values[operation.TargetID] = modeledValue
					if operation.Foreign != nil && operation.Foreign.Mode == "acquire" {
						top.live[operation.ID] = true
						top.liveOrder = append(top.liveOrder, operation.ID)
					}
				}
				if top.captureEnabled {
					event := Event{
						Schema: top.eventSchema(), ID: operation.ID + ":event", Kind: "foreign.called", FunctionID: top.function.ID, Invocation: top.invocation,
						SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
					}
					if !succeeded {
						event.Kind = "foreign.failed"
						event.TypeID = outcome.Type
					}
					events = appendInterpreterEvents(top.evidence, events, event)
				}
				if top.blocks != nil && operation.OkEdgeID != "" {
					edgeID := operation.OkEdgeID
					if !succeeded {
						edgeID = operation.ErrEdgeID
					}
					edge, ok := top.edges[edgeID]
					if !ok {
						return Execution{}, fmt.Errorf("foreign call %q references unknown modeled result edge %q", operation.ID, edgeID)
					}
					top.currentBlockID = edge.ToBlockID
					top.idx = 0
				} else {
					top.idx++
				}
				continue
			}
			top.nonlocalExitCalls++
			if top.nonlocalExitPolicy && top.nonlocalExitCalls == 2 {
				if top.captureEnabled {
					events = appendInterpreterEvents(top.evidence, events, Event{
						Schema: top.eventSchema(), ID: top.function.ID + ":event:nonlocal_exit", Kind: "foreign.nonlocal_exit", FunctionID: top.function.ID, Invocation: top.invocation,
					})
				}
				// D-10-33: drain EVERY live frame on the stack, not only
				// top -- this landing pad is one of the two constructs
				// (D-10-31) that genuinely skip more than one frame.
				drainedEvents, liveResources := drainStackForAbruptExit(stack, top.evidence, events)
				events = drainedEvents
				if top.captureEnabled {
					events = appendInterpreterEvents(top.evidence, events, Event{
						Schema: top.eventSchema(), ID: top.function.ID + ":event:nonlocal_defect", Kind: "function.defected", FunctionID: top.function.ID, Invocation: top.invocation,
						SourcePlace: top.function.Parameter.ID, TypeID: top.placeTypes[top.function.Parameter.ID], Output: nonlocalExitDefectReason,
					})
				}
				return Execution{Schema: top.eventSchema(), Outcome: Outcome{Kind: execution.OutcomeDefect, Value: ""}, Events: events, LiveResources: liveResources}, nil
			}
			if operation.Foreign != nil && operation.Foreign.Mode == "acquire" {
				sourceValue.ownerOperationID = operation.ID
				sourceValue.ownerActivationID = ownerActivationID(top, operation.ID)
			}
			top.values[operation.TargetID] = sourceValue
			top.values[operation.ErrTargetID] = value{tag: "", payload: "err"}
			if top.captureEnabled {
				events = appendInterpreterEvents(top.evidence, events, Event{
					Schema: top.eventSchema(), ID: operation.ID + ":event", Kind: "foreign.called", FunctionID: top.function.ID, Invocation: top.invocation,
					SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
				})
			}
			if top.tracked[operation.ID] && !top.live[operation.ID] {
				top.live[operation.ID] = true
				top.liveOrder = append(top.liveOrder, operation.ID)
			}
			edge, known := top.edges[operation.OkEdgeID]
			if !known {
				return Execution{}, fmt.Errorf("foreign call %q references unknown ok edge %q", operation.ID, operation.OkEdgeID)
			}
			top.currentBlockID = edge.ToBlockID
			top.idx = 0
		case core.OpCall:
			top.idx++
			result, err := partitionFrameForCall(program, top, operation)
			if err != nil {
				return Execution{}, fmt.Errorf("operation %q: %w", operation.ID, err)
			}
			if result.frame == nil {
				// Immediate arm resolution (a bare match arm): nothing to
				// push, no callee frame ever ran -- bind directly into the
				// caller's own TargetID place.
				if top.captureEnabled && top.eventSchema() == execution.Schema2 {
					events = appendInterpreterEvents(top.evidence, events, calledEvent(top, operation, result.calleeID))
				}
				if top.captureEnabled {
					events = appendInterpreterEvents(top.evidence, events, result.immediateEvent)
				}
				top.values[operation.TargetID] = value{tag: "", payload: result.immediateValue}
				continue
			}
			if len(stack) >= maxCallDepth() {
				// Pushing this callee frame would exceed the depth ceiling
				// (D-10-21/D-10-23): refuse as a named, comparable Outcome
				// rather than growing the stack further. This is checked
				// AFTER partitionFrameForCall resolves the callee (never
				// before), because a bare match-arm callee needs no frame
				// at all and must never be refused for depth it would not
				// actually consume.
				//
				// D-10-33: the depth refusal is the SECOND construct
				// (D-10-31) that skips more than one frame at once -- drain
				// every live frame currently on the stack, same LIFO
				// flattening the nonlocal landing pad uses.
				drainedEvents, liveResources := drainStackForAbruptExit(stack, top.evidence, events)
				events = drainedEvents
				var event Event
				if top.captureEnabled {
					event = Event{
						Schema: top.eventSchema(), ID: operation.ID + ":event:call_depth_exceeded", Kind: "function.defected",
						FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID, TypeID: operation.TypeID, Output: callDepthExceededDefectReason,
					}
				}
				return Execution{
					Schema: top.eventSchema(), Outcome: Outcome{Kind: execution.OutcomeDefect, Value: ""},
					Events: appendFrameEvent(top, events, func() Event { return event }), LiveResources: liveResources,
				}, nil
			}
			if top.modeledOutcomes != nil {
				result.frame.modeledOutcomes = top.modeledOutcomes
				result.frame.modeledReusableOutcomes = top.modeledReusableOutcomes
				result.frame.modeledReusableUsed = top.modeledReusableUsed
			}
			result.frame.fixtureBytes = top.fixtureBytes
			result.frame.fileBytes = top.fileBytes
			if top.captureEnabled && top.eventSchema() == execution.Schema2 {
				events = appendInterpreterEvents(top.evidence, events, calledEvent(top, operation, result.calleeID))
			}
			stack = append(stack, *result.frame)
		case core.OpReturn, core.OpFail, core.OpDefect:
			var outcome Outcome
			if top.captureEnabled {
				var event Event
				outcome, event = terminalOutcome(top, operation, sourceValue.terminalString())
				if operation.Kind == core.OpReturn && top.modeledFailure != nil {
					outcome = Outcome{Kind: execution.OutcomeTypedFailure, Value: top.modeledFailure.Value}
					event = Event{
						Schema: top.eventSchema(), ID: operation.ID + ":event:failed", Kind: "function.failed",
						FunctionID: top.function.ID, Invocation: top.invocation, SourcePlace: operation.SourceID, TypeID: top.modeledFailure.Type,
					}
				}
				events = appendFrameEvent(top, events, func() Event { return event })
			} else {
				outcome = terminalOutcomeWithoutEvent(top, operation, sourceValue.terminalString())
				if operation.Kind == core.OpReturn && top.modeledFailure != nil {
					outcome = Outcome{Kind: execution.OutcomeTypedFailure, Value: top.modeledFailure.Value}
				}
			}
			if operation.Kind == core.OpFail && top.hasCaller && top.errorTarget != "" && top.errorEdge != "" {
				failure := ForeignOutcome{Kind: "failure", Type: operation.TypeID, Value: sourceValue.terminalString()}
				if top.modeledFailure != nil {
					failure = *top.modeledFailure
				}
				callerIndex := len(stack) - 2
				caller := &stack[callerIndex]
				edge, exists := caller.edges[top.errorEdge]
				if !exists {
					return Execution{}, fmt.Errorf("call failure %q references unknown caller error edge %q", operation.ID, top.errorEdge)
				}
				caller.values[top.errorTarget] = value{tag: failure.Type, payload: failure.Value}
				caller.modeledFailure = &failure
				caller.currentBlockID = edge.ToBlockID
				caller.idx = 0
				stack = stack[:len(stack)-1]
				continue
			}
			if operation.Kind == core.OpReturn && top.hasCaller {
				returnTarget := top.returnTarget
				returnOkEdge := top.returnOkEdge
				returnValue := top.values[operation.SourceID]
				if top.modeledFailure != nil {
					returnValue = value{payload: outcome.Value}
				}
				callerIndex := len(stack) - 2
				if err := transferReturnedOwner(top, &stack[callerIndex], returnValue, returnTarget); err != nil {
					return Execution{}, err
				}
				stack = stack[:len(stack)-1]
				caller := &stack[len(stack)-1]
				caller.values[returnTarget] = returnValue
				if returnOkEdge != "" {
					edge, exists := caller.edges[returnOkEdge]
					if !exists {
						return Execution{}, fmt.Errorf("call return %q references unknown caller ok edge %q", operation.ID, returnOkEdge)
					}
					caller.currentBlockID = edge.ToBlockID
					caller.idx = 0
				}
				continue
			}
			liveResources := terminalLiveResources(stack, top)
			return Execution{Schema: top.eventSchema(), Outcome: outcome, Events: events, LiveResources: liveResources}, nil
		default:
			return Execution{}, fmt.Errorf("operation %q has unknown kind %q", operation.ID, operation.Kind)
		}
	}
}

func assignEventOccurrences(events []Event) error {
	next := make(map[string]uint64)
	exhausted := make(map[string]bool)
	for index := range events {
		event := &events[index]
		key := event.Invocation + "\x00" + event.ID
		if exhausted[key] {
			return fmt.Errorf("event occurrence overflow for invocation %q event %q", event.Invocation, event.ID)
		}
		ordinal := next[key]
		event.Occurrence = ordinal
		if ordinal == ^uint64(0) {
			exhausted[key] = true
			continue
		}
		next[key] = ordinal + 1
	}
	return nil
}

func ownedEvent(f *frame, operation core.LinearOperation, kind string) Event {
	return Event{
		Schema: f.eventSchema(), ID: operation.ID + ":event", Kind: kind, FunctionID: f.function.ID, Invocation: f.invocation,
		SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
	}
}

func calledEvent(f *frame, operation core.LinearOperation, calleeID string) Event {
	return Event{
		Schema: f.eventSchema(), ID: operation.ID + ":event:called", Kind: "function.called",
		FunctionID: f.function.ID, Invocation: f.invocation, CalleeFunctionID: calleeID,
		SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
	}
}

// entryModulePreferenceOffForTest restores the pre-Phase-30 first-match
// lookup, so a same-named library function can shadow the entry (T-30-26).
var entryModulePreferenceOffForTest bool

// findFunction resolves a name to the entry-module function (Module "")
// first, so a same-named library function never shadows the entry; any other
// match is the fallback.
func findFunction(program core.Program, name string) (core.Function, bool) {
	if !entryModulePreferenceOffForTest {
		for _, function := range program.Functions {
			if function.Name == name && function.Module == "" {
				return function, true
			}
		}
	}
	for _, function := range program.Functions {
		if function.Name == name {
			return function, true
		}
	}
	return core.Function{}, false
}
