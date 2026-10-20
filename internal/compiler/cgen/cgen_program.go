package cgen

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/szTheory/schway/internal/compiler/callgraph"
	"github.com/szTheory/schway/internal/compiler/check"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
	"github.com/szTheory/schway/internal/compiler/execution"
)

// maxInvocationPathTableNodes is the deliberately fixed D-15-16 ceiling on
// static activation occurrences in a native program. It is not a byte-size
// budget and is intentionally independent of pathoracle.MaxPaths.
const maxInvocationPathTableNodes = 4096

// EmitProgramNativeForTest exposes the direct whole-program native route to
// cross-package differential tests. It deliberately bypasses both public
// dispatchers and invokes exactly emitProgram(program, true), so it cannot
// silently certify the retained N=1 legacy route before Plan 16-09's cutover.
// Callers must supply an already checked and validated core.Program.
func EmitProgramNativeForTest(program core.Program) (string, error) {
	return emitProgram(program, true)
}

var executionOutputLimit = execution.MaxDocumentBytes
var applicationOutputLimit = execution.MaxApplicationOutputBytes
var applicationEvidenceOutputLimit = execution.MaxApplicationEvidenceBytes

// SetApplicationOutputLimitForTest installs a lower boundary for generated
// retained applications. Production callers never mutate this test seam.
// Callers must immediately defer the returned restore function and must not
// run the emitter concurrently while the override is active.
func SetApplicationOutputLimitForTest(limit int) (restore func()) {
	previous := applicationOutputLimit
	applicationOutputLimit = limit
	return func() { applicationOutputLimit = previous }
}

// SetApplicationEvidenceOutputLimitForTest independently lowers the generated
// evidence-document ceiling for a retained application test. It never changes
// the application stdout ceiling. Callers must immediately defer restore and
// must not run the emitter concurrently while the override is active.
func SetApplicationEvidenceOutputLimitForTest(limit int) (restore func()) {
	previous := applicationEvidenceOutputLimit
	applicationEvidenceOutputLimit = limit
	return func() { applicationEvidenceOutputLimit = previous }
}

// These bounds are shared by the terminal writer and its output-size
// preflight. A Buffer payload is rejected above four bytes and Byte payloads
// are emitted as unsigned decimal values.
const (
	maxTerminalBufferPayloadBytes = 4
	maxTerminalBytePayloadValue   = 255
	maxTerminalBytePayloadDigits  = 3
)

type terminalPayloadEncoding uint8

const (
	terminalPayloadOmitted terminalPayloadEncoding = iota
	terminalPayloadBuffer
	terminalPayloadByte
	terminalPayloadNestedTag
)

func terminalPayloadEncodingFor(field programPayloadField, dataTypes []core.DataType) terminalPayloadEncoding {
	if field.cType == "SCHWAY_BUFFER" {
		return terminalPayloadBuffer
	}
	if field.cType == "unsigned char" {
		if _, nested := findProgramDataTypeByName(dataTypes, field.payloadType); nested {
			return terminalPayloadNestedTag
		}
		return terminalPayloadByte
	}
	return terminalPayloadOmitted
}

// programLiveResourcesForTest is a narrow mutation seam for the surviving
// emitter's schema-2 resource tail. Production derivation has no admitted
// resource-owning shapes yet, so it returns an empty collection; the seam
// proves serialization consumes the derivation rather than a fixed literal.
var programLiveResourcesForTest []string

// deriveProgramLiveResources owns the schema-2 resource result for every
// shape emitProgram admits. Foreign-resource accounting remains outside this
// phase: ordinary linear programs currently derive the semantically correct
// empty collection without introducing a resource ledger.
func deriveProgramLiveResources(program core.Program) []string {
	if programLiveResourcesForTest != nil {
		return append([]string(nil), programLiveResourcesForTest...)
	}
	_ = program
	return []string{}
}

type executionOutputExceededError struct {
	limit, observed int
}

func (e *executionOutputExceededError) Error() string {
	return fmt.Sprintf("cgen.execution_output_exceeded: limit %d observed %d", e.limit, e.observed)
}

func (e *executionOutputExceededError) Code() string  { return "cgen.execution_output_exceeded" }
func (e *executionOutputExceededError) Limit() int    { return e.limit }
func (e *executionOutputExceededError) Observed() int { return e.observed }

// ExecutionOutputExceededError recognizes the stable schema-2 byte-bound
// refusal without exposing its representation for mutation.
func ExecutionOutputExceededError(err error) (*executionOutputExceededError, bool) {
	e, ok := err.(*executionOutputExceededError)
	return e, ok
}

// invocationPreflightBypassForTest is a narrowly-scoped mutation seam. It is
// false in every production build; the test-only accessor proves that omitting
// the guard would otherwise let serialization begin for an over-limit graph.
var invocationPreflightBypassForTest bool

// invocationSerializationReachedForTest records the forbidden path reached by
// the mutation control. It is only read through export_test.go.
var invocationSerializationReachedForTest bool

// invocationPathTableExceededError is the stable, witness-carrying refusal
// returned before C serialization when static invocation unfolding would add
// node 4097. The incoming OpCall and parent occurrence make the first rejected
// occurrence auditable without constructing an unbounded path table.
type invocationPathTableExceededError struct {
	entry, callOperationID, calleeFunctionID string
	parentIndex                              int
	limit, observedAtLeast                   int
}

func (e *invocationPathTableExceededError) Error() string {
	return fmt.Sprintf("cgen.invocation_path_table_exceeded: entry %q limit %d observed_at_least %d first_overflow_parent %d call %q callee %q", e.entry, e.limit, e.observedAtLeast, e.parentIndex, e.callOperationID, e.calleeFunctionID)
}

func (e *invocationPathTableExceededError) Code() string {
	return "cgen.invocation_path_table_exceeded"
}
func (e *invocationPathTableExceededError) Entry() string                 { return e.entry }
func (e *invocationPathTableExceededError) Limit() int                    { return e.limit }
func (e *invocationPathTableExceededError) ObservedAtLeast() int          { return e.observedAtLeast }
func (e *invocationPathTableExceededError) FirstOverflowParentIndex() int { return e.parentIndex }
func (e *invocationPathTableExceededError) FirstOverflowCallOperationID() string {
	return e.callOperationID
}
func (e *invocationPathTableExceededError) FirstOverflowCalleeFunctionID() string {
	return e.calleeFunctionID
}

// InvocationPathTableExceededError recognizes this package's bounded native
// unfolding refusal without exposing its representation for mutation.
func InvocationPathTableExceededError(err error) (*invocationPathTableExceededError, bool) {
	e, ok := err.(*invocationPathTableExceededError)
	return e, ok
}

type invocationPreflightNode struct {
	functionID, incomingCallID string
	parentIndex                int
}

// invocationEventCapacity derives the shared event-array size from activation
// occurrences, not unique function declarations. The capacity is the static
// per-activation count of operations over the bounded unfolding; a scalar body
// with a back edge may record more events at runtime, in which case the
// execution/conformance shell exits with the named event-capacity status
// (native.event_capacity_exhausted) and the application shell records overflow
// in schway_event_overflow. The arithmetic is shared by both shells and must
// not change without moving accepted-corpus hashes.
func invocationEventCapacity(nodes []invocationPreflightNode, byID map[string]core.Function) (int, error) {
	capacity := 0
	for index, node := range nodes {
		function, ok := byID[node.functionID]
		if !ok {
			return 0, fmt.Errorf("event-capacity node %d names unknown function %q", index, node.functionID)
		}
		if function.Linear == nil {
			if function.Match != nil {
				capacity++ // A bare match records its one selected-arm return.
				continue
			}
			return 0, fmt.Errorf("function %q: has no linear body", function.ID)
		}
		// Capacity deliberately remains conservative: it counts every source
		// operation, including Phase 35's event-free scalar bitwise operations.
		capacity += len(function.Linear.Operations)
	}
	return capacity, nil
}

// schema2ExecutionDocumentSize calculates a conservative canonical byte bound
// for the straight-line document represented by the bounded occurrence table.
// The event order does not affect JSON length; field presence and spellings
// mirror emitProgramFunction and emitEventSupportSchema2.
func schema2ExecutionDocumentSize(entry core.Function, nodes []invocationPreflightNode, paths invocationPathTable, byID map[string]core.Function, liveResources []string, dataTypes []core.DataType) (int, error) {
	events := make([]execution.Event, 0)
	for index, node := range nodes {
		function, ok := byID[node.functionID]
		if !ok || (function.Linear == nil && function.Match == nil) {
			return 0, fmt.Errorf("execution-size node %d names invalid function %q", index, node.functionID)
		}
		if function.Linear == nil {
			if function.Match != nil {
				events = append(events, execution.Event{
					Schema: execution.Schema2, ID: function.ID + ":match:return", Kind: "function.returned",
					FunctionID: function.ID, Invocation: paths.invocations[index], SourcePlace: function.Parameter.ID, TypeID: function.Parameter.Type,
				})
			}
			continue
		}
		for _, operation := range function.Linear.Operations {
			event := execution.Event{
				Schema: execution.Schema2, FunctionID: function.ID, Invocation: paths.invocations[index],
				SourcePlace: operation.SourceID, TargetPlace: operation.TargetID, TypeID: operation.TypeID,
			}
			switch operation.Kind {
			case core.OpConst:
				// Constants change local state but intentionally add no public event.
				continue
			case core.OpAddChecked:
				// Successful checked addition is event-free, but overflow emits a
				// terminal defect with a fixed reason and operation attribution.
				// Reserve its full representation before C serialization.
				event.ID, event.Kind, event.Output = operation.ID+":event:defected", "function.defected", execution.DefectReasonU64AddOverflow
				event.TargetPlace = ""
			case core.OpRemainderU64:
				// A dynamic zero divisor emits this terminal defect before any C
				// remainder expression is evaluated; reserve it in the evidence bound.
				event.ID, event.Kind, event.Output = operation.ID+":event:defected", "function.defected", execution.DefectReasonU64RemainderByZero
				event.TargetPlace = ""
			case core.OpBytesAt:
				// An index at or past the view length emits this terminal defect
				// before any byte is loaded; reserve it in the evidence bound.
				event.ID, event.Kind, event.Output = operation.ID+":event:defected", "function.defected", execution.DefectReasonByteIndexOutOfBounds
				event.TargetPlace = ""
			case core.OpBytesLen, core.OpLessU64, core.OpEqualU64, core.OpScalarStore, core.OpBranch, core.OpWriteU64, core.OpWriteNewline, core.OpWriteText:
				// Byte length, comparisons, stores, CFG control, and application writes are
				// event-free. Application bytes are tracked by the bounded writer.
				continue
			case core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64:
				// Pure scalar bitwise operations have no causal event or defect path.
				continue
			case core.OpCopy:
				event.ID, event.Kind = operation.ID+":event", "value.copied"
			case core.OpMove:
				event.ID, event.Kind = operation.ID+":event", "value.transferred"
			case core.OpBorrowShared:
				event.ID, event.Kind = operation.ID+":event", "value.borrowed"
			case core.OpBorrowExclusive:
				event.ID, event.Kind = operation.ID+":event", "value.borrowed_exclusive"
			case core.OpCall:
				event.ID, event.Kind, event.CalleeFunctionID = operation.ID+":event:called", "function.called", operation.CalleeID
			case core.OpReturn:
				event.ID, event.Kind, event.TargetPlace = operation.ID+":event:returned", "function.returned", ""
			case core.OpFail:
				event.ID, event.Kind, event.TargetPlace = operation.ID+":event:failed", "function.failed", ""
			case core.OpDestructurePayload:
				event.ID, event.Kind, event.TargetPlace = operation.ID+":event", "value.payload_destructured", operation.PayloadTargetID
			case core.OpConstructPayload:
				event.ID, event.Kind = operation.ID+":event", "value.payload_constructed"
			case core.OpConstructProduct:
				event.ID, event.Kind = operation.ID+":event", "value.product_constructed"
			case core.OpProjectProduct:
				event.ID, event.Kind = operation.ID+":event", "value.product_projected"
			case core.OpDefect:
				event.ID, event.Kind, event.Output = operation.ID+":event:defected", "function.defected", operation.Reason
			case core.OpForeignCall, core.OpRelease:
				// The Phase 23 retained app records model output only. Its
				// operation ABI and cleanup are checked independently; compiler
				// event rows are not physical allocation evidence.
				continue
			default:
				return 0, fmt.Errorf("operation %q has unsupported schema-2 output kind %q", operation.ID, operation.Kind)
			}
			events = append(events, event)
		}
	}
	outcomeValue := ""
	if entry.Match != nil {
		var returnedType core.DataType
		for _, candidate := range dataTypes {
			if candidate.Name == entry.ReturnType {
				returnedType = candidate
				break
			}
		}
		if returnedType.Name == "" {
			return 0, fmt.Errorf("execution-size entry %q has unknown returned data type %q", entry.ID, entry.ReturnType)
		}
		layout := check.PayloadRecordLayout(returnedType)
		for _, alternative := range returnedType.Alternatives {
			value := alternative
			var layoutField *core.LayoutField
			for index := range layout.Fields {
				if layout.Fields[index].Name == "field_"+alternative {
					layoutField = &layout.Fields[index]
					break
				}
			}
			if detail := core.LookupAlternativeDetail(returnedType, alternative); detail.PayloadType != "" && layoutField != nil {
				switch terminalPayloadEncodingFor(programPayloadField{name: layoutField.Name, cType: layoutField.CType, payloadType: detail.PayloadType}, dataTypes) {
				case terminalPayloadBuffer:
					value += ":" + strings.Repeat("f", maxTerminalBufferPayloadBytes*2)
				case terminalPayloadByte:
					value += fmt.Sprintf(":%d", maxTerminalBytePayloadValue)
				case terminalPayloadNestedTag:
					nested, _ := findProgramDataTypeByName(dataTypes, detail.PayloadType)
					for _, nestedAlternative := range nested.Alternatives {
						candidate := value + ":" + nestedAlternative
						if encodedStringContentLength(candidate) > encodedStringContentLength(outcomeValue) {
							outcomeValue = candidate
						}
					}
					continue
				}
			}
			if encodedStringContentLength(value) > encodedStringContentLength(outcomeValue) {
				outcomeValue = value
			}
		}
	} else {
		if entry.ReturnType == "U64" {
			// The canonical decimal representation is at most 20 digits. Use
			// that bound here because the returned place may be an input, a
			// constant, or a copy of either.
			outcomeValue = "18446744073709551615"
		} else {
			var err error
			outcomeValue, _, _, err = linearInput(entry)
			if err != nil {
				return 0, err
			}
		}
	}
	document := execution.Execution{
		Schema: execution.Schema2, Outcome: execution.Outcome{Kind: execution.OutcomeReturned, Value: outcomeValue},
		Events: events, LiveResources: liveResources,
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		return 0, fmt.Errorf("size schema-2 execution document: %w", err)
	}
	return len(encoded) + 1, nil // generated stdout terminates the document with '\n'
}

// encodedStringContentLength bounds the byte expansion in
// schway_write_json_string_content.
// Marshal's additional HTML/U+2028 escaping only makes the estimate more
// conservative for source names containing those characters.
func encodedStringContentLength(value string) int {
	encoded, _ := json.Marshal(value)
	return len(encoded) - 2 // exclude the enclosing quotes
}

// preflightInvocationPathTable unfolds the validated call DAG in the same
// depth-first, declared-operation order native execution uses. It records only
// bounded occurrence ancestry for the later path-table emitter; crucially it
// refuses before a generated-C builder, emitted table, or C serialization can
// be allocated. Entry is occurrence zero (node one to users).
func preflightInvocationPathTable(program core.Program, entry core.Function) ([]invocationPreflightNode, error) {
	byID := make(map[string]core.Function, len(program.Functions))
	for _, function := range program.Functions {
		byID[function.ID] = function
	}
	nodes := []invocationPreflightNode{{functionID: entry.ID, parentIndex: -1}}
	for index := 0; index < len(nodes); index++ {
		function, ok := byID[nodes[index].functionID]
		if !ok {
			return nil, fmt.Errorf("emitProgram: preflight node names unknown function %q", nodes[index].functionID)
		}
		if function.Linear == nil {
			if function.Match != nil {
				continue
			}
			return nil, fmt.Errorf("function %q: has no linear body", function.ID)
		}
		for _, operation := range function.Linear.Operations {
			if operation.Kind != core.OpCall {
				continue
			}
			if len(nodes) == maxInvocationPathTableNodes && !invocationPreflightBypassForTest {
				return nil, &invocationPathTableExceededError{
					entry: entry.ID, limit: maxInvocationPathTableNodes, observedAtLeast: maxInvocationPathTableNodes + 1,
					parentIndex: index, callOperationID: operation.ID, calleeFunctionID: operation.CalleeID,
				}
			}
			nodes = append(nodes, invocationPreflightNode{functionID: operation.CalleeID, incomingCallID: operation.ID, parentIndex: index})
		}
	}
	return nodes, nil
}

// invocationPathTable turns the bounded preorder produced by preflight into
// C literals. A child table is deliberately indexed by the caller occurrence
// rather than by function: the same generated caller can run beneath two
// parents and must select two different child activations (D-15-15).
type invocationPathTable struct {
	invocations []string
	children    map[string][]int
}

func buildInvocationPathTable(entryID string, nodes []invocationPreflightNode) (invocationPathTable, error) {
	table := invocationPathTable{invocations: make([]string, len(nodes)), children: map[string][]int{}}
	segments := make([][]execution.InvocationSegment, len(nodes))
	for index, node := range nodes {
		if node.parentIndex < 0 {
			segments[index] = nil
		} else {
			if node.parentIndex >= index {
				return invocationPathTable{}, fmt.Errorf("invocation node %d has non-preorder parent %d", index, node.parentIndex)
			}
			segments[index] = append(append([]execution.InvocationSegment{}, segments[node.parentIndex]...), execution.InvocationSegment{OpCallID: node.incomingCallID, Ordinal: 0})
			if table.children[node.incomingCallID] == nil {
				table.children[node.incomingCallID] = make([]int, len(nodes))
				for childIndex := range table.children[node.incomingCallID] {
					table.children[node.incomingCallID][childIndex] = -1
				}
			}
			table.children[node.incomingCallID][node.parentIndex] = index
		}
		invocation, err := execution.FormatInvocation(entryID, segments[index])
		if err != nil {
			return invocationPathTable{}, fmt.Errorf("invocation node %d: %w", index, err)
		}
		table.invocations[index] = invocation
	}
	return table, nil
}

// ensureInvocationChildTables keeps every emitted definition compilable,
// including deliberately emitted but unreachable functions. Their rows have
// no reachable child occurrence, yet their static call expression still
// needs a named literal table; it is never selected by a valid invocation.
func ensureInvocationChildTables(table *invocationPathTable, functions []core.Function) {
	for _, function := range functions {
		if function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if operation.Kind != core.OpCall || table.children[operation.ID] != nil {
				continue
			}
			indices := make([]int, len(table.invocations))
			for index := range indices {
				indices[index] = -1
			}
			table.children[operation.ID] = indices
		}
	}
}

func invocationChildTableNames(table invocationPathTable, names *cNames) map[string]string {
	callIDs := make([]string, 0, len(table.children))
	for callID := range table.children {
		callIDs = append(callIDs, callID)
	}
	sort.Strings(callIDs)
	tableNames := make(map[string]string, len(callIDs))
	for ordinal, callID := range callIDs {
		tableNames[callID] = names.allocate("schway_child_index_"+cName(callID), "invocation_child", ordinal)
	}
	return tableNames
}

func emitInvocationPathTable(out *strings.Builder, table invocationPathTable, tableNames map[string]string) {
	out.WriteString("static const char *schway_invocations[] = {\n")
	for _, invocation := range table.invocations {
		fmt.Fprintf(out, "  %s,\n", strconv.Quote(invocation))
	}
	out.WriteString("};\n\n")

	callIDs := make([]string, 0, len(table.children))
	for callID := range table.children {
		callIDs = append(callIDs, callID)
	}
	sort.Strings(callIDs)
	for _, callID := range callIDs {
		tableName := tableNames[callID]
		fmt.Fprintf(out, "static const unsigned int %s[] = {\n", tableName)
		for _, childIndex := range table.children[callID] {
			if childIndex < 0 {
				out.WriteString("  0u,\n")
			} else {
				fmt.Fprintf(out, "  %du,\n", childIndex)
			}
		}
		out.WriteString("};\n\n")
	}
}

// callBoundaryAttributeSetForTest is
// TestEmittedAttributeSetCommentIsDerivedNotLiteral's own fault-injection
// seam (D-04-12): nil (the default, and the ONLY value any production
// caller ever observes) means "use emitCallBoundaryAttributeSet's real,
// always-empty derivation"; a non-nil slice substitutes a counterfactual
// non-empty set so a test can prove the rendered comment tracks the
// derivation itself rather than restating a literal beside it. Exported
// (via export_test.go's SetCallBoundaryAttributeSetForTest) only for the
// external cgen_test package; never set on a production path.
var callBoundaryAttributeSetForTest []string

// emitCallBoundaryAttributeSet is D-11-09's own named derivation point:
// under this package's architecture, emitCall (this file) never mints an
// optimizer-visible attribute at any Lang-to-Lang call boundary (D-11-04),
// so absent the test seam above this always returns an empty, non-nil
// slice. Every caller -- emitCallBoundaryAttributeComment below, and any
// future gate that asks the same question -- reads THIS one derivation,
// so a later change to emitCall's own emission automatically changes what
// every caller reports (D-04-12: no hand-written comment beside a
// generated value that can drift from it).
func emitCallBoundaryAttributeSet(functions []core.Function) []string {
	if callBoundaryAttributeSetForTest != nil {
		return append([]string{}, callBoundaryAttributeSetForTest...)
	}
	_ = functions
	return []string{}
}

// emitCallBoundaryAttributeComment renders
// emitCallBoundaryAttributeSet's own value (sorted, so the statement is
// byte-stable regardless of the program's own function declaration
// order) as a generated C comment naming the set's size, whether it is
// empty, and D-11-09 by identifier -- NAT-05's explicit, visible, empty
// call-boundary attribute set.
func emitCallBoundaryAttributeComment(functions []core.Function) string {
	set := append([]string{}, emitCallBoundaryAttributeSet(functions)...)
	sort.Strings(set)
	if len(set) == 0 {
		return "/* call-boundary attribute set: EMPTY (0 entries). Per D-11-09, cgen.emitCall never mints an optimizer-visible alias or capture attribute at any Lang-to-Lang call boundary this phase -- NAT-05 is satisfied by this explicit, generated empty set, not by silence. */\n"
	}
	return fmt.Sprintf("/* call-boundary attribute set: %d entries: %s (D-11-09). */\n", len(set), strings.Join(set, ", "))
}

// emitCallLookup carries the whole-program name/type tables emitCall needs
// to resolve an OpCall's CalleeID into its already-allocated generated C
// function name and C return-type name (D-11-04/D-11-08). A nil
// *emitCallLookup always fails to resolve -- this is deliberate, not an
// oversight: emitLinear's and emitBranchOperations' own OpCall arms (both
// single-function paths, cgen.go) call resolve on a nil lookup because a
// one-function program can never legally contain an OpCall (self-recursion
// is refused as a call-graph cycle before either arm could run), so those
// two call sites always take the "unresolved" branch. emitProgram (this
// file) is the one caller that ever supplies a real, populated lookup.
type emitCallLookup struct {
	indexByFunctionID map[string]int
	functionNames     []string
	returnTypeNames   []string
	pointerABIFacts   map[string]pointerABIFact
}

func (l *emitCallLookup) takesPointer(calleeID string) bool {
	if l == nil {
		return false
	}
	fact, ok := l.pointerABIFacts[calleeID]
	return ok && fact.PointerParameter
}

func (l *emitCallLookup) resolve(calleeID string) (functionName, returnTypeName string, ok bool) {
	if l == nil {
		return "", "", false
	}
	index, known := l.indexByFunctionID[calleeID]
	if !known {
		return "", "", false
	}
	return l.functionNames[index], l.returnTypeNames[index], true
}

// emitCall is D-11-04's single writer of a Lang-to-Lang call anywhere in
// cgen: it emits ONE C call expression assigning the resolved callee's
// result to the operation's own TargetID local, using the same inline
// provenance comment convention (`/* label: operationID */`) every
// surrounding straight-line arm already uses. It never mints an
// optimizer-visible attribute on either side of the call -- `restrict` is a
// property of a definition and its own prototype (D-05-01..D-05-04), never
// of a call site, and D-11-09 declares Phase 11 emits zero call-boundary
// alias attributes at all.
func emitCall(out *strings.Builder, calleeTypeName, targetLocal, calleeName, argumentLocal string, operation core.LinearOperation) {
	fmt.Fprintf(out, "  %s %s = %s(%s); /* call: %s */\n", calleeTypeName, targetLocal, calleeName, argumentLocal, operation.ID)
	fmt.Fprintf(out, "  (void)%s;\n", targetLocal)
}

func emitProgramCall(out *strings.Builder, calleeTypeName, targetLocal, calleeName, argumentLocal, childIndex string, pointerArgument bool, operation core.LinearOperation) {
	if pointerArgument {
		argumentLocal = "&" + argumentLocal
	}
	fmt.Fprintf(out, "  %s %s = %s(%s, %s); /* call: %s */\n", calleeTypeName, targetLocal, calleeName, argumentLocal, childIndex, operation.ID)
	fmt.Fprintf(out, "  (void)%s;\n", targetLocal)
}

// emitProgram is Phase 11's whole-program C17 translation-unit assembler
// (D-11-01/D-11-03): the additive path Emit and EmitNative dispatch to
// whenever a validated program declares more than one function. Per
// D-11-03 it owns every whole-TU concern itself -- includes, typedefs,
// every support block, the resource ledger, every function's prototype,
// every function's definition, and exactly one `main` invoking the
// program's resolved entry function (callgraph.EntryFunction) -- while
// each function's own body writes statements and events only.
//
// Order of emission: the #include block; the SCHWAY_BUFFER typedef when any
// emitted function's parameter type is Buffer; emitEventSupport (called,
// never forked) sized to the WHOLE program's total operation count, since
// every function shares one events buffer; emitDefectSupport when any
// function contains an OpDefect; every function prototype, in
// callgraph.Order's order; every function definition, in the same order;
// then `main`.
//
// The ordinary whole-program path retains Phase 11's straight-line scope:
// it refuses match bodies, CFG bodies, and function-level foreign contracts.
// Phase 24 adds one separately preflighted exception for the exact
// PathToken -> FileByteOwner acquire helper CFG and its U64 caller; every
// function in that two-function shape is lowered by the dedicated bounded
// methods below. Other multi-function foreign and CFG shapes still refuse
// before serialization.
//
// executionJSON is accepted for signature symmetry with Emit/EmitNative's
// existing emitMatch(program, executionJSON) call convention and for a
// future multi-function branch body; it is unused today because this
// phase's assembler always writes the lang.execution/1 JSON document (the
// single behavior emitLinear's own single-function path already has).
type programEntryShell uint8

const (
	programExecutionShell programEntryShell = iota
	programApplicationShell
)

type cgenProductEmissionIndex struct {
	byID     map[string]core.ProductType
	fieldU64 map[string]map[string]bool
	imports  map[string]bool
}

func emitProgram(program core.Program, executionJSON bool, productWork ...*core.ProductWorkMeter) (string, error) {
	return emitProgramWithShell(program, programExecutionShell, executionJSON, productWork...)
}

func emitProgramWithShell(program core.Program, shell programEntryShell, executionJSON bool, productWork ...*core.ProductWorkMeter) (string, error) {
	var work *core.ProductWorkMeter
	if len(productWork) > 0 {
		work = productWork[0]
	} else if err := preflightProductFacts(program, nil, nil); err != nil {
		return "", err
	}
	_ = executionJSON
	// Every caller observes whether THIS attempt crossed into C
	// serialization; ordered-refusal tests must not inherit a prior success.
	invocationSerializationReachedForTest = false
	phase40SerializationSizingVisitsForTest = 0

	order, err := callgraph.Order(program)
	if err != nil {
		return "", err
	}
	entry, err := callgraph.EntryFunction(program)
	if err != nil {
		return "", err
	}
	if program.Module == "phase24.error" {
		return emitPhase24ErrorApplication(program, entry, shell)
	}
	byID := make(map[string]core.Function, len(program.Functions))
	for _, function := range program.Functions {
		byID[function.ID] = function
	}
	orderedFunctions := make([]core.Function, 0, len(order))
	for _, id := range order {
		function, ok := byID[id]
		if !ok {
			return "", fmt.Errorf("emitProgram: call-graph order names unknown function %q", id)
		}
		orderedFunctions = append(orderedFunctions, function)
	}
	globals := newCNames(linearFixedNames...)
	functionNames := allocateFunctionNames(orderedFunctions)
	for _, name := range functionNames {
		globals.used[name] = struct{}{}
	}
	productCTypes := make(map[string]string, len(program.ProductTypes))
	productCFields := make(map[string]map[string]string, len(program.ProductTypes))
	productIndex := cgenProductEmissionIndex{
		byID:     make(map[string]core.ProductType, len(program.ProductTypes)),
		fieldU64: make(map[string]map[string]bool, len(program.ProductTypes)),
		imports:  make(map[string]bool, len(program.TypeImports)),
	}
	serializationVisits := 0
	for index, product := range program.ProductTypes {
		if !core.ProductWorkWithin(core.MaxProductRawCells, serializationVisits, 1+len(product.Fields)) {
			return "", fmt.Errorf("cgen.product_limit: product serialization exceeds the raw-cell reservation")
		}
		serializationVisits += 1 + len(product.Fields)
		if work != nil && (!work.Observe(1) || !work.Observe(len(product.Fields))) {
			return "", fmt.Errorf("cgen.product_limit: product emitter index exceeds the charged-work bound")
		}
		productCTypes[product.ID] = globals.allocate("schway_"+cName(product.Name), "product", index)
		productIndex.byID[product.ID] = product
		fields := make(map[string]string, len(product.Fields))
		fieldU64 := make(map[string]bool, len(product.Fields))
		fieldNames := newCNames("value")
		for fieldIndex, field := range product.Fields {
			fields[field.Name] = fieldNames.allocate(cLocal("field_"+field.Name), "product_field", fieldIndex)
			fieldU64[field.Name] = field.Type == "U64"
		}
		productCFields[product.ID] = fields
		productIndex.fieldU64[product.ID] = fieldU64
	}
	for _, imported := range program.TypeImports {
		if work != nil && !work.Observe(1) {
			return "", fmt.Errorf("cgen.product_limit: product import index exceeds the charged-work bound")
		}
		key := imported.From + "\x00" + imported.Module + "\x00" + imported.Name + "\x00" + imported.TypeID
		productIndex.imports[key] = true
	}
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if operation.Kind == core.OpCall && (operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "") {
				return "", fmt.Errorf("cgen.fallible_call_shape_unsupported")
			}
		}
	}
	fixtureOwnerProgram, fixtureErr := checkFixtureOwnerProgram(program, entry, shell)
	if fixtureErr != nil {
		return "", fixtureErr
	}
	fileBytesOwnerProgram, fileBytesErr := checkFileBytesOwnerProgramIndexed(program, entry, shell, productIndex, work)
	if fileBytesErr != nil {
		return "", fileBytesErr
	}
	fileBytesUnitApplication := fileBytesOwnerProgram && entry.ReturnType == "Unit"
	transferHelper, transferFileByteProgram, transferErr := localFileByteTransferHelper(program, entry)
	if transferErr != nil {
		return "", transferErr
	}
	localFileByteEntry := isLocalFileByteFunction(entry) || transferFileByteProgram
	if hasLocalOwnerFacts(entry) && !fileBytesOwnerProgram {
		if !localFileByteEntry {
			return "", fmt.Errorf("entry function %q: unsupported local-owner C shape", entry.ID)
		}
		if isLocalFileByteFunction(entry) {
			if err := validateLocalFileByteFunction(entry); err != nil {
				return "", err
			}
		}
	}
	u64Application := entry.Parameter.Type == "U64" && (entry.ReturnType == "U64" || entry.ReturnType == "Unit")
	if shell == programApplicationShell && (entry.Match != nil || entry.Linear == nil || (!u64Application && !fileBytesOwnerProgram && !(localFileByteEntry && entry.ReturnType == "U64"))) {
		return "", fmt.Errorf("application entry %q: only a linear U64-to-U64 or U64-to-Unit entry is supported", entry.ID)
	}

	dynamicInvocationSupport := hasScalarValueCalls(program)
	functions := make([]core.Function, 0, len(order))
	pointerABIFacts := make(map[string]pointerABIFact)
	for _, id := range order {
		function, ok := byID[id]
		if !ok {
			return "", fmt.Errorf("emitProgram: call-graph order names unknown function %q", id)
		}
		if function.Match == nil && function.Linear == nil {
			return "", fmt.Errorf("function %q: has no linear body", function.ID)
		}
		if function.Match == nil && len(function.Linear.Blocks) > 0 && !(transferFileByteProgram && function.ID == transferHelper.ID) &&
			!hasScalarOperations(function) && !(dynamicInvocationSupport && isDynamicScalarFunctionBody(function, byID)) {
			return "", fmt.Errorf("function %q: multi-function foreign-call bodies are not supported by native emission this phase", function.ID)
		}
		// Plan 16-05's human-selected cut-m004 applies to every program
		// cardinality. A legacy pointer-specialized body must not become
		// admissible merely because an otherwise ordinary caller is present.
		if function.Match == nil && selectsByPointerLowering(function, function.Linear) {
			fact, ok := checkedExclusivePointerABIFact(function)
			if !ok {
				return "", fmt.Errorf("function %q: by-pointer bodies are not supported by whole-program native emission this phase", function.ID)
			}
			pointerABIFacts[function.ID] = fact
		} else if function.Match == nil && selectsByPointerLoweringSharedOnly(function, function.Linear) {
			fact, ok := checkedSharedPointerABIFact(function)
			if !ok {
				return "", fmt.Errorf("function %q: by-pointer bodies are not supported by whole-program native emission this phase", function.ID)
			}
			pointerABIFacts[function.ID] = fact
		} else if beginsPointerLoweringCandidate(function, function.Linear) {
			return "", fmt.Errorf("function %q: unsupported pointer-lowering candidate shape", function.ID)
		}
		if function.ForeignContract != nil && !(transferFileByteProgram && function.ID == transferHelper.ID) {
			return "", fmt.Errorf("function %q: multi-function foreign contracts are not supported by native emission this phase", function.ID)
		}
		functions = append(functions, function)
	}
	localFileByteProgram := transferFileByteProgram
	for _, function := range functions {
		if !hasLocalOwnerFacts(function) {
			continue
		}
		if fileBytesOwnerProgram && function.ID == entry.ID {
			continue
		}
		if transferFileByteProgram && (function.ID == transferHelper.ID || function.ID == entry.ID) {
			continue
		}
		if !isLocalFileByteFunction(function) {
			return "", fmt.Errorf("function %q: unsupported local-owner C shape", function.ID)
		}
		if err := validateLocalFileByteFunction(function); err != nil {
			return "", err
		}
		localFileByteProgram = true
	}

	// D-15-18: graph and entry refusal always win. The supported-shape
	// contract above must also be established before schema-2 preflight,
	// whose size estimator assumes every emitted body is linear. Once those
	// checks have succeeded, bound every dynamic activation occurrence before
	// allocating emission tables or beginning generated-C serialization.
	preflightNodes, err := preflightInvocationPathTable(program, entry)
	if err != nil {
		return "", err
	}
	paths, err := buildInvocationPathTable(entry.ID, preflightNodes)
	if err != nil {
		return "", err
	}
	eventCapacity, err := invocationEventCapacity(preflightNodes, byID)
	if err != nil {
		return "", err
	}
	// C17 has no zero-length arrays. A zero-operation match still writes the
	// shared event document with count zero, so reserve one inert slot while
	// retaining the actual count as the sole serialization authority.
	if eventCapacity == 0 {
		eventCapacity = 1
	}
	invocationPathCapacity := executionOutputLimit
	if shell == programApplicationShell {
		invocationPathCapacity = applicationEvidenceOutputLimit
	}
	if dynamicInvocationSupport {
		eventCapacity = invocationPathCapacity / 128
		if eventCapacity < 1 {
			eventCapacity = 1
		}
	}
	liveResources := deriveProgramLiveResources(program)
	executionBytes, err := schema2ExecutionDocumentSize(entry, preflightNodes, paths, byID, liveResources, program.DataTypes)
	if err != nil {
		return "", err
	}
	if executionBytes > executionOutputLimit {
		return "", &executionOutputExceededError{limit: executionOutputLimit, observed: executionBytes}
	}
	ensureInvocationChildTables(&paths, functions)

	parameterTypeNames := make([]string, len(functions))
	returnTypeNames := make([]string, len(functions))
	branchTypes := make(map[string]programBranchType)
	branchTypeOrder := make([]string, 0)
	branchTypeFor := func(typeName, representationType string) (programBranchType, error) {
		if branchType, ok := branchTypes[typeName]; ok {
			return branchType, nil
		}
		branchType, err := newProgramBranchType(typeName, representationType, program.DataTypes, globals)
		if err != nil {
			return programBranchType{}, err
		}
		branchTypes[typeName] = branchType
		branchTypeOrder = append(branchTypeOrder, typeName)
		return branchType, nil
	}
	for index, function := range functions {
		if function.Match != nil {
			parameterBranchType, err := branchTypeFor(function.Parameter.Type, function.Parameter.Type)
			if err != nil {
				return "", fmt.Errorf("function %q: %w", function.ID, err)
			}
			returnBranchType, err := branchTypeFor(function.ReturnType, function.ReturnType)
			if err != nil {
				return "", fmt.Errorf("function %q: %w", function.ID, err)
			}
			parameterTypeNames[index] = parameterBranchType.typeName
			returnTypeNames[index] = returnBranchType.typeName
		} else {
			_, _, typeName, err := linearInput(function)
			if err != nil {
				return "", fmt.Errorf("function %q: %w", function.ID, err)
			}
			parameterTypeNames[index] = typeName
			if fact, ok := pointerABIFacts[function.ID]; ok {
				parameterTypeNames[index] = fact.ParameterCType
			}
			switch function.ReturnType {
			case "Unit":
				if shell != programApplicationShell {
					return "", fmt.Errorf("function %q: Unit C return is supported only by the application shell", function.ID)
				}
				returnTypeNames[index] = "void"
			case "Buffer":
				returnTypeNames[index] = "SCHWAY_BUFFER"
			case "Byte":
				returnTypeNames[index] = "unsigned char"
			case "U64":
				returnTypeNames[index] = "uint64_t"
			case "Bool":
				returnTypeNames[index] = "int"
			case "FileByteOwner":
				returnTypeNames[index] = "schway_file_byte_owner"
			default:
				if productType, ok := productCTypes[function.ReturnType]; ok {
					returnTypeNames[index] = productType
				} else {
					return "", fmt.Errorf("function %q: unsupported linear C return type %q", function.ID, function.ReturnType)
				}
			}
		}
	}
	// globalNames snapshots every name the global allocator has handed out
	// (function names plus the reserved list) so each function's own FRESH
	// per-function cNames (below) is seeded with the reserved list PLUS
	// every globally allocated name -- this is what keeps the second
	// function's places named schway_value_x rather than schway_value_x_2
	// (D-11-08): C block scope already makes locals independent; the seed
	// is what makes shadowing impossible.
	childTableNames := invocationChildTableNames(paths, globals)
	globalNames := make([]string, 0, len(globals.used))
	for name := range globals.used {
		globalNames = append(globalNames, name)
	}
	indexByFunctionID := make(map[string]int, len(functions))
	for index, function := range functions {
		indexByFunctionID[function.ID] = index
	}
	lookup := &emitCallLookup{indexByFunctionID: indexByFunctionID, functionNames: functionNames, returnTypeNames: returnTypeNames, pointerABIFacts: pointerABIFacts}

	needsBuffer := false
	needsByteView := false
	needsByte := false
	needsU64 := len(program.ProductTypes) > 0
	needsDefect := false
	for _, function := range functions {
		switch function.Parameter.Type {
		case "Buffer":
			needsBuffer = true
		case "Byte":
			needsByte = true
		case "U64":
			needsU64 = true
		}
		switch function.ReturnType {
		case "Buffer":
			needsBuffer = true
		case "Byte":
			needsByte = true
		case "U64":
			needsU64 = true
		}
		if function.Parameter.Type == "ByteView" {
			needsByteView = true
			needsU64 = true
		}
		if function.Linear != nil {
			for _, operation := range function.Linear.Operations {
				switch operation.Kind {
				case core.OpConst, core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64:
					needsU64 = true
				}
			}
		}
		if functionHasDefect(function) && !hasScalarOperations(function) {
			needsDefect = true
		}
		if branchType, ok := branchTypes[function.Parameter.Type]; ok && branchType.hasPayload && branchType.hasCType("SCHWAY_BUFFER") {
			needsBuffer = true
		}
	}
	trackEventOccurrences := hasCyclicScalarCopy(program) || dynamicInvocationSupport

	invocationSerializationReachedForTest = true
	var out strings.Builder
	out.WriteString("/* generated by Schway; schema lang.c17/0 */\n")
	out.WriteString("/* Moves below are authority transitions; C value assignment makes no ABI or zero-copy claim. */\n")
	out.WriteString(emitCallBoundaryAttributeComment(functions))
	out.WriteString("#include <stddef.h>\n#include <stdio.h>\n#include <stdlib.h>\n#include <string.h>\n\n")
	if localFileByteProgram || fixtureOwnerProgram || fileBytesOwnerProgram {
		out.WriteString("#include \"local/adapter.h\"\n\n")
	}
	if needsU64 || trackEventOccurrences || dynamicInvocationSupport {
		out.WriteString("#include <stdint.h>\n\n")
		if needsU64 {
			out.WriteString("#if !defined(UINT64_MAX)\n#error \"Schway U64 requires exact-width uint64_t support\"\n#endif\n")
			out.WriteString("#if UINT64_MAX != 18446744073709551615ULL\n#error \"Schway U64 requires an exact 64-bit unsigned type\"\n#endif\n\n")
		} else {
			out.WriteString("#if !defined(UINT64_MAX)\n#error \"Schway execution occurrences require exact-width uint64_t support\"\n#endif\n")
			out.WriteString("#if UINT64_MAX != 18446744073709551615ULL\n#error \"Schway execution occurrences require an exact 64-bit unsigned type\"\n#endif\n\n")
		}
	}
	emitInvocationPathTable(&out, paths, childTableNames)
	if dynamicInvocationSupport {
		emitDynamicInvocationSupport(&out, invocationPathCapacity, shell == programApplicationShell)
	}
	if needsByteView {
		out.WriteString("typedef struct SCHWAY_BYTE_VIEW {\n  const unsigned char *data;\n  uint64_t length;\n} SCHWAY_BYTE_VIEW;\n\n")
	}
	if needsBuffer {
		out.WriteString("typedef struct SCHWAY_BUFFER {\n  unsigned char bytes[4];\n  size_t length;\n} SCHWAY_BUFFER;\n\n")
	}
	if work != nil {
		if !work.Observe(serializationVisits) {
			return "", fmt.Errorf("cgen.product_limit: product serialization exceeds the charged-work bound")
		}
	}
	for _, product := range program.ProductTypes {
		fmt.Fprintf(&out, "typedef struct %s {\n", productCTypes[product.ID])
		for _, field := range product.Fields {
			fmt.Fprintf(&out, "  uint64_t %s;\n", productCFields[product.ID][field.Name])
		}
		fmt.Fprintf(&out, "} %s;\n\n", productCTypes[product.ID])
	}
	for _, typeName := range branchTypeOrder {
		emitProgramBranchType(&out, branchTypes[typeName])
	}
	entryReturnBranch, entryReturnIsBranch := branchTypes[entry.ReturnType]
	needsTerminalJSONContent := entryReturnIsBranch && entryReturnBranch.hasPayload
	cOutputLimit := executionOutputLimit
	if shell == programApplicationShell {
		cOutputLimit = applicationOutputLimit
	}
	emitEventSupportSchema2(&out, eventCapacity, cOutputLimit, needsTerminalJSONContent, shell == programApplicationShell, trackEventOccurrences, applicationEvidenceOutputLimit, dynamicInvocationSupport, fileBytesUnitApplication)
	if needsDefect {
		emitDefectSupport(&out)
	}
	if needsBuffer {
		emitProgramBufferWriter(&out, "SCHWAY_BUFFER")
	}
	if needsByte {
		emitProgramByteWriter(&out)
	}
	if needsU64 {
		emitProgramU64Support(&out)
		if shell == programApplicationShell {
			emitProgramU64ApplicationWriter(&out)
		}
	}
	if err := emitProgramLiveResourcesWriter(&out, liveResources); err != nil {
		return "", err
	}

	// Prototypes before definitions (D-11-03): what makes a forward-
	// referenced callee legal C17.
	for index := range functions {
		fmt.Fprintf(&out, "static %s %s(%s, unsigned int);\n", returnTypeNames[index], functionNames[index], parameterTypeNames[index])
	}
	out.WriteString("\n")

	for index, function := range functions {
		var err error
		if function.Match != nil {
			err = emitProgramBranchFunction(&out, function, branchTypes[function.Parameter.Type], branchTypes[function.ReturnType], functionNames[index], globalNames, lookup, childTableNames)
		} else if transferFileByteProgram && function.ID == transferHelper.ID {
			err = emitProgramTransferredOwnerHelper(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames)
		} else if transferFileByteProgram && function.ID == entry.ID {
			err = emitProgramTransferredOwnerCaller(&out, function, transferHelper, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames, lookup, childTableNames)
		} else if fileBytesOwnerProgram && function.ID == entry.ID {
			if fileBytesUnitApplication {
				err = emitProgramFileBytesUnitFunction(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames, lookup, childTableNames, productCFields, work)
			} else {
				err = emitProgramFileBytesFunction(&out, program.DataTypes, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames, lookup, childTableNames, productCFields, work)
			}
		} else if fixtureOwnerProgram && function.ID == entry.ID {
			err = emitProgramFixtureBytesFunction(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames, lookup, childTableNames)
		} else if isLocalFileByteFunction(function) {
			err = emitProgramLocalFileByteFunction(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames)
		} else if dynamicInvocationSupport && isDynamicScalarFunctionBody(function, byID) {
			err = emitProgramScalarFunction(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], shell, lookup, childTableNames, true, productCTypes, productCFields, work)
		} else if hasScalarOperations(function) && productCTypes[function.ReturnType] == "" {
			err = emitProgramScalarFunction(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], shell, lookup, childTableNames, dynamicInvocationSupport, productCTypes, productCFields, work)
		} else {
			err = emitProgramFunction(&out, function, parameterTypeNames[index], returnTypeNames[index], functionNames[index], globalNames, lookup, childTableNames, pointerABIFacts[function.ID], shell, productCTypes, productCFields, work)
		}
		if err != nil {
			return "", err
		}
	}

	entryIndex, ok := indexByFunctionID[entry.ID]
	if !ok {
		return "", fmt.Errorf("emitProgram: resolved entry %q is absent from the emitted function set", entry.ID)
	}
	input, initializer, entryTypeName, err := linearInput(entry)
	entryBranch, entryIsBranch := branchTypes[entry.Parameter.Type]
	entryIndexType := parameterTypeNames[entryIndex]
	entryOutputType := returnTypeNames[entryIndex]
	if entryReturnIsBranch && entryReturnBranch.hasPayload {
		emitProgramTerminalValueWriter(&out, entryReturnBranch, program.DataTypes)
	}
	if entryIsBranch {
		entryTypeName = entryIndexType
	} else if err != nil {
		return "", err
	}
	out.WriteString("int main(int argc, char **argv) {\n")
	// Task 2 consumes this literal table while recording /2 events. It is
	// already emitted in Task 1 so all internal calls share one stable index;
	// retain an explicit harmless reference until the event writer reads it.
	out.WriteString("  (void)schway_invocations;\n")
	// A nullary match can produce no operation events at all; retain a harmless
	// reference so the shared schema-2 support remains valid under -Werror.
	out.WriteString("  (void)schway_record_event;\n")
	// A declared-but-never-called function (D-11-05's unreachable-function
	// contract: it is still emitted as a real C definition, dead code that
	// does not change entry resolution) would otherwise be flagged
	// unused-function under this project's -Werror build. Taking each
	// function's own address here is a harmless, side-effect-free reference
	// -- never a call -- that keeps every emitted definition provably
	// reachable from a linker's perspective without changing which
	// function `main` actually invokes.
	for index := range functions {
		fmt.Fprintf(&out, "  (void)%s;\n", functionNames[index])
	}
	// A directional ABI can declare a nominal input representation that is
	// intentionally distinct from the entry result. The result name writer is
	// used below; retain harmless references to every other generated name
	// writer so strict C builds do not reject the checked input-only types.
	for _, typeName := range branchTypeOrder {
		branchType := branchTypes[typeName]
		if !entryReturnIsBranch || branchType.nameFunction != entryReturnBranch.nameFunction {
			fmt.Fprintf(&out, "  (void)%s;\n", branchType.nameFunction)
		}
	}
	// schway_write_buffer_hex/schway_write_byte (emitProgramBufferWriter/
	// emitProgramByteWriter above) are emitted whenever ANY function in the
	// program declares that parameter type -- not only when the RESOLVED
	// ENTRY function does. A declared-but-never-called Buffer/Byte
	// function (D-11-05's own unreachable-function contract) whose type
	// differs from the entry's own type would otherwise leave the
	// corresponding writer genuinely unreferenced, failing this project's
	// -Werror -Wunused-function build (Rule 1: a real, reachable bug this
	// gate corpus's own touch function, declared Buffer-typed and never
	// called, first exposed). The same harmless, side-effect-free
	// address-taking reference used for user functions above applies here
	// too.
	if needsBuffer {
		out.WriteString("  (void)schway_write_buffer_hex;\n")
	}
	if needsByte {
		out.WriteString("  (void)schway_write_byte;\n")
	}
	if needsU64 {
		out.WriteString("  (void)schway_parse_u64_decimal;\n  (void)schway_write_u64;\n")
		if shell == programApplicationShell {
			out.WriteString("  (void)schway_write_u64_plain;\n")
		}
	}
	if shell == programApplicationShell {
		// The application keeps semantic event recording in the shared body
		// lowering, but does not serialize those events onto application stdout.
		// Taking the evidence writers' addresses keeps this shared support
		// translation unit valid under the strict -Wunused-function build.
		out.WriteString("  (void)schway_write_events;\n  (void)schway_write_live_resources;\n  (void)schway_application_output_failure;\n")
		if fileBytesUnitApplication {
			out.WriteString("  (void)schway_unit_write_bytes;\n  (void)schway_unit_write_u64;\n  (void)schway_unit_check_write;\n  (void)schway_unit_output_failure;\n")
		}
		if dynamicInvocationSupport {
			out.WriteString("  (void)schway_write_capacity_capture;\n")
		}
	}
	out.WriteString("  if (argc != 2) return 64;\n")
	if shell == programApplicationShell {
		if entry.Parameter.Type == "PathToken" {
			out.WriteString("  if (argv[1][0] == '\\0' || strlen(argv[1]) > 4096u) return 65;\n")
			out.WriteString("  const char *schway_entry_input = argv[1];\n")
		} else {
			out.WriteString("  if (strlen(argv[1]) > 4096u) return 65;\n")
			out.WriteString("  uint64_t schway_entry_input;\n")
			out.WriteString("  if (!schway_parse_u64_decimal(argv[1], &schway_entry_input)) return 65;\n")
		}
		if dynamicInvocationSupport {
			out.WriteString("  const char *schway_evidence_path = getenv(\"SCHWAY_APP_EVIDENCE_PATH\");\n")
			out.WriteString("  schway_capture_active = schway_evidence_path != NULL && schway_evidence_path[0] != '\\0';\n")
		}
		entryArgument := "schway_entry_input"
		if fact, ok := pointerABIFacts[entry.ID]; ok && fact.PointerParameter {
			entryArgument = "&" + entryArgument
		}
		if entry.ReturnType == "Unit" {
			fmt.Fprintf(&out, "  %s(%s, 0u);\n", functionNames[entryIndex], entryArgument)
			if fileBytesUnitApplication {
				out.WriteString("  schway_unit_finish_output();\n")
			}
		} else {
			fmt.Fprintf(&out, "  %s schway_entry_output = %s(%s, 0u);\n", entryOutputType, functionNames[entryIndex], entryArgument)
			out.WriteString("  if (!schway_write_u64_plain(schway_entry_output) || !schway_write_literal(\"\\n\")) schway_application_output_failure();\n")
		}
		if !dynamicInvocationSupport {
			out.WriteString("  const char *schway_evidence_path = getenv(\"SCHWAY_APP_EVIDENCE_PATH\");\n")
		}
		out.WriteString("  if (schway_evidence_path != NULL && schway_evidence_path[0] != '\\0') {\n")
		out.WriteString("    FILE *schway_evidence_file = fopen(schway_evidence_path, \"wb\");\n")
		out.WriteString("    if (schway_evidence_file != NULL) {\n      schway_output_stream = schway_evidence_file;\n      schway_output_limit = SCHWAY_EVIDENCE_OUTPUT_LIMIT;\n      schway_output_count = 0u;\n")
		if dynamicInvocationSupport {
			out.WriteString("      if (schway_event_overflow || !schway_capture_active) {\n        (void)schway_write_literal(\"{\\\"schema\\\":\\\"lang.app-capture/1\\\",\\\"status\\\":\\\"capacity_exhausted\\\"}\\n\");\n      } else {\n")
		} else {
			out.WriteString("      if (schway_event_overflow) {\n        (void)schway_write_literal(\"{\\\"schema\\\":\\\"lang.app-capture/1\\\",\\\"status\\\":\\\"capacity_exhausted\\\"}\\n\");\n      } else {\n")
		}
		out.WriteString("        (void)schway_write_literal(\"{\\\"schema\\\":\\\"lang.app-capture/1\\\",\\\"status\\\":\\\"complete\\\",\\\"execution\\\":{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"outcome\\\":{\\\"kind\\\":\\\"returned\\\",\\\"value\\\":\");\n")
		if entry.ReturnType == "Unit" {
			out.WriteString("        (void)schway_write_literal(\"\\\"\\\"\");\n")
		} else {
			out.WriteString("        (void)schway_write_u64(schway_entry_output);\n")
		}
		out.WriteString("        (void)schway_write_literal(\"},\\\"events\\\":[\");\n        (void)schway_write_events();\n")
		out.WriteString("        (void)schway_write_literal(\"],\\\"live_resources\\\":\");\n        (void)schway_write_live_resources();\n")
		out.WriteString("        (void)schway_write_literal(\"}}\\n\");\n      }\n      (void)fclose(schway_evidence_file);\n")
		out.WriteString("      if (schway_evidence_output_overflow) {\n        FILE *schway_overflow_file = fopen(schway_evidence_path, \"wb\");\n        if (schway_overflow_file != NULL) {\n          static const char schway_capacity_capture[] = \"{\\\"schema\\\":\\\"lang.app-capture/1\\\",\\\"status\\\":\\\"capacity_exhausted\\\"}\\n\";\n          (void)fwrite(schway_capacity_capture, 1u, sizeof schway_capacity_capture - 1u, schway_overflow_file);\n          (void)fclose(schway_overflow_file);\n        }\n      }\n    }\n  }\n")
		out.WriteString("  return schway_application_output_failed ? 65 : 0;\n}\n")
		return out.String(), nil
	}
	if entryIsBranch {
		fmt.Fprintf(&out, "  %s schway_entry_input;\n", entryTypeName)
		for index, alternative := range entryBranch.alternatives {
			prefix := "if"
			if index > 0 {
				prefix = "else if"
			}
			if entryBranch.hasPayload {
				if field, ok := entryBranch.fields[alternative.source]; ok && field.payloadType != "" {
					fmt.Fprintf(&out, "  %s (strcmp(argv[1], %s) == 0) { schway_entry_input.tag = %s; schway_entry_input.%s = %s; }\n", prefix, strconv.Quote(alternative.source), alternative.cName, field.name, payloadCannedInitializer(field.payloadType))
				} else {
					fmt.Fprintf(&out, "  %s (strcmp(argv[1], %s) == 0) { schway_entry_input.tag = %s; }\n", prefix, strconv.Quote(alternative.source), alternative.cName)
				}
			} else {
				fmt.Fprintf(&out, "  %s (strcmp(argv[1], %s) == 0) schway_entry_input = %s;\n", prefix, strconv.Quote(alternative.source), alternative.cName)
			}
		}
		out.WriteString("  else return 65;\n")
	} else if entryTypeName == "uint64_t" {
		out.WriteString("  uint64_t schway_entry_input;\n")
		out.WriteString("  if (!schway_parse_u64_decimal(argv[1], &schway_entry_input)) return 65;\n")
	} else {
		fmt.Fprintf(&out, "  if (strcmp(argv[1], %s) != 0) return 65;\n", strconv.Quote(input))
		fmt.Fprintf(&out, "  %s schway_entry_input = %s;\n", entryTypeName, initializer)
	}
	entryArgument := "schway_entry_input"
	if fact, ok := pointerABIFacts[entry.ID]; ok && fact.PointerParameter {
		entryArgument = "&" + entryArgument
	}
	fmt.Fprintf(&out, "  %s schway_entry_output = %s(%s, 0u);\n", entryOutputType, functionNames[entryIndex], entryArgument)
	if entryReturnIsBranch {
		fmt.Fprintf(&out, "  const char *schway_entry_name = %s(schway_entry_output);\n", entryReturnBranch.nameFunction)
		out.WriteString("  if (schway_entry_name == NULL) return 70;\n")
		out.WriteString("  if (!schway_write_literal(\"{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"outcome\\\":{\\\"kind\\\":\\\"returned\\\",\\\"value\\\":\")) return 74;\n")
		if entryReturnBranch.hasPayload {
			out.WriteString("  if (!schway_write_terminal_value(schway_entry_output)) return 74;\n")
		} else {
			out.WriteString("  if (!schway_write_json_string(schway_entry_name)) return 74;\n")
		}
	} else if entryOutputType == "SCHWAY_BUFFER" {
		out.WriteString("  if (!schway_write_literal(\"{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"outcome\\\":{\\\"kind\\\":\\\"returned\\\",\\\"value\\\":\\\"\")) return 74;\n")
		out.WriteString("  if (!schway_write_buffer_hex(&schway_entry_output)) return 74;\n")
	} else if entryOutputType == "uint64_t" {
		out.WriteString("  if (!schway_write_literal(\"{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"outcome\\\":{\\\"kind\\\":\\\"returned\\\",\\\"value\\\":\")) return 74;\n")
		out.WriteString("  if (!schway_write_u64(schway_entry_output)) return 74;\n")
	} else {
		out.WriteString("  if (!schway_write_literal(\"{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"outcome\\\":{\\\"kind\\\":\\\"returned\\\",\\\"value\\\":\\\"\")) return 74;\n")
		out.WriteString("  if (!schway_write_byte(schway_entry_output)) return 74;\n")
	}
	if entryIsBranch || entryOutputType == "uint64_t" {
		out.WriteString("  if (!schway_write_literal(\"},\\\"events\\\":[\")) return 74;\n")
	} else {
		out.WriteString("  if (!schway_write_literal(\"\\\"},\\\"events\\\":[\")) return 74;\n")
	}
	out.WriteString("  if (!schway_write_events()) return 74;\n")
	out.WriteString("  if (!schway_write_literal(\"],\\\"live_resources\\\":\")) return 74;\n")
	out.WriteString("  if (!schway_write_live_resources()) return 74;\n")
	out.WriteString("  if (!schway_write_literal(\"}\\n\")) return 74;\n")
	out.WriteString("  return 0;\n}\n")

	return out.String(), nil
}

// emitProgramBufferWriter/emitProgramByteWriter are the multi-function
// assembler's own copies of emitLinearOutputSupport's scalar-value writer
// selection (cgen.go): a Buffer-parameterized program needs
// schway_write_buffer_hex, a Byte-parameterized one needs schway_write_byte.
// Kept here (not shared with emitLinearOutputSupport) because that
// function also unconditionally calls emitEventSupport, which emitProgram
// has already called once for the whole program (D-11-01: calling the
// single-function helper a second time would duplicate every SCHWAY_EVENT
// declaration it contains).
func emitProgramBufferWriter(out *strings.Builder, typeName string) {
	fmt.Fprintf(out, "static int schway_write_buffer_hex(const %s *value) {\n", typeName)
	out.WriteString("  static const char hex[] = \"0123456789abcdef\";\n  size_t index;\n")
	out.WriteString("  if (value->length > sizeof value->bytes) return 0;\n")
	out.WriteString("  for (index = 0u; index < value->length; index++) {\n")
	out.WriteString("    char encoded[2] = {hex[value->bytes[index] >> 4u], hex[value->bytes[index] & 0x0fu]};\n")
	out.WriteString("    if (!schway_write_bytes(encoded, sizeof encoded)) return 0;\n  }\n  return 1;\n}\n\n")
}

func isLocalFileByteFunction(function core.Function) bool {
	if function.Name != "main" || function.Parameter.Type != "PathToken" || function.ReturnType != "U64" || function.Linear == nil || len(function.Linear.Blocks) != 0 || len(function.Linear.Operations) != 4 {
		return false
	}
	operations := function.Linear.Operations
	acquire, use, release, returned := operations[0], operations[1], operations[2], operations[3]
	return acquire.Kind == core.OpForeignCall && acquire.Foreign != nil && acquire.Foreign.Mode == "acquire" && acquire.Foreign.Symbol == "schway_file_byte_acquire" &&
		use.Kind == core.OpForeignCall && use.Foreign != nil && use.Foreign.Mode == "borrow" && use.Foreign.Symbol == "schway_file_byte_use" && use.SourceID == acquire.TargetID &&
		release.Kind == core.OpRelease && release.Foreign != nil && release.Foreign.Mode == "consume" && release.Foreign.Symbol == acquire.Foreign.Release && release.SourceID == acquire.TargetID && release.ReleasesOperationID == acquire.ID &&
		returned.Kind == core.OpReturn && returned.SourceID == use.TargetID && returned.TypeID != "" && acquire.Foreign.Allocator == "libc_malloc" && release.Foreign.Allocator == acquire.Foreign.Allocator
}

// localFileByteTransferHelper recognizes the one bounded Phase 24 whole-program
// shape and sends every candidate through independent contract and place checks
// before the emitter allocates names or serializes C.
func emitPhase24ErrorApplication(program core.Program, entry core.Function, shell programEntryShell) (string, error) {
	invocationSerializationReachedForTest = false
	if shell != programApplicationShell {
		return "", fmt.Errorf("cgen.phase24_error_application_shell_unsupported")
	}
	if err := validatePhase24ErrorApplication(program, entry); err != nil {
		return "", err
	}
	invocationSerializationReachedForTest = true
	var out strings.Builder
	out.WriteString("/* generated by Schway; bounded Phase 24 typed-error application */\n")
	out.WriteString("#include <inttypes.h>\n#include <stdint.h>\n#include <stdio.h>\n#include <string.h>\n#include \"local/adapter.h\"\n\n")
	out.WriteString("static int schway_phase24_acquire(const char *path, schway_file_byte_owner *owner, const char **error) {\n")
	out.WriteString("  schway_file_byte_acquire_result result = schway_file_byte_acquire(path);\n")
	out.WriteString("  if (result.status != 0) { *error = \"AcquireError.AcquireFailed\"; return 0; }\n")
	out.WriteString("  if (result.owner.data == NULL || result.owner.length != UINT64_C(1)) { schway_file_byte_release(result.owner); *error = \"AcquireError.AcquireFailed\"; return 0; }\n")
	out.WriteString("  *owner = result.owner;\n  return 1;\n}\n\n")
	out.WriteString("static int schway_phase24_probe(const char *path, uint64_t *value, const char **error) {\n")
	out.WriteString("  schway_file_byte_owner schway_owner_c;\n")
	out.WriteString("  if (!schway_phase24_acquire(path, &schway_owner_c, error)) return 1;\n")
	out.WriteString("  schway_file_byte_use_result use = schway_file_byte_use(schway_owner_c);\n")
	out.WriteString("  if (use.status != SCHWAY_FILE_BYTE_USE_OK) { schway_file_byte_release(schway_owner_c); *error = \"UseError.UnsupportedByte\"; return 2; }\n")
	out.WriteString("  schway_file_byte_release(schway_owner_c);\n")
	out.WriteString("  *value = use.value;\n  return 0;\n}\n\n")
	out.WriteString("int main(int argc, char **argv) {\n")
	out.WriteString("  if (argc != 2 || argv[1][0] == '\\0' || strlen(argv[1]) > 4096u) return 64;\n")
	out.WriteString("  const char *error = NULL;\n  schway_file_byte_owner schway_owner_a;\n  schway_file_byte_owner schway_owner_b;\n")
	out.WriteString("  if (!schway_phase24_acquire(argv[1], &schway_owner_a, &error)) { fprintf(stderr, \"%s\\n\", error); return 65; }\n")
	out.WriteString("  if (!schway_phase24_acquire(argv[1], &schway_owner_b, &error)) { schway_file_byte_release(schway_owner_a); fprintf(stderr, \"%s\\n\", error); return 65; }\n")
	out.WriteString("  uint64_t value = UINT64_C(0);\n")
	out.WriteString("  if (schway_phase24_probe(argv[1], &value, &error) != 0) { schway_file_byte_release(schway_owner_b); schway_file_byte_release(schway_owner_a); fprintf(stderr, \"%s\\n\", error); return 65; }\n")
	out.WriteString("  schway_file_byte_release(schway_owner_b);\n  schway_file_byte_release(schway_owner_a);\n")
	out.WriteString("  if (printf(\"%\" PRIu64 \"\\n\", value) < 0) return 74;\n  return 0;\n}\n")
	return out.String(), nil
}

func validatePhase24ErrorApplication(program core.Program, entry core.Function) error {
	validated := corevalidate.Validate(program)
	if !validated.Valid {
		return fmt.Errorf("cgen.phase24_error_core_invalid: %s", validated.Problems[0].Code)
	}
	if program.Module != "phase24.error" || len(program.Functions) != 3 || entry.Name != "main" || entry.Parameter.Type != "PathToken" || entry.ReturnType != "U64" {
		return fmt.Errorf("cgen.phase24_error_program_shape_unsupported")
	}
	byName := map[string]core.Function{}
	for _, function := range program.Functions {
		byName[function.Name] = function
	}
	helper, probe, main := byName["acquire"], byName["probe"], byName["main"]
	if helper.Linear == nil || probe.Linear == nil || main.Linear == nil || helper.ReturnType != "FileByteOwner" || probe.ReturnType != "U64" || main.ID != entry.ID {
		return fmt.Errorf("cgen.phase24_error_functions_invalid")
	}
	var acquisition core.LinearOperation
	acquireCount := 0
	for _, operation := range helper.Linear.Operations {
		if operation.Foreign != nil && operation.Foreign.Mode == "acquire" {
			acquisition = operation
			acquireCount++
		}
	}
	if acquireCount != 1 || acquisition.Foreign.Symbol != "schway_file_byte_acquire" || acquisition.Foreign.Release != "schway_file_byte_release" || acquisition.Allocator != "libc_malloc" {
		return fmt.Errorf("cgen.phase24_error_acquisition_invalid")
	}
	helperReturn := false
	for _, operation := range helper.Linear.Operations {
		if operation.Kind == core.OpReturn && operation.SourceID == acquisition.TargetID {
			helperReturn = true
		}
	}
	if !helperReturn {
		return fmt.Errorf("cgen.phase24_error_owner_transfer_invalid")
	}
	probeAcquire := phase24Calls(probe, helper.ID)
	mainAcquire := phase24Calls(main, helper.ID)
	mainProbe := phase24Calls(main, probe.ID)
	if len(probeAcquire) != 1 || len(mainAcquire) != 2 || len(mainProbe) != 1 {
		return fmt.Errorf("cgen.phase24_error_call_shape_unsupported")
	}
	if !phase24NativeCallEdge(probe, probeAcquire[0], "ResourceError") || !phase24NativeCallEdge(main, mainAcquire[0], "ResourceError") || !phase24NativeCallEdge(main, mainAcquire[1], "ResourceError") || !phase24NativeCallEdge(main, mainProbe[0], "ResourceError") {
		return fmt.Errorf("cgen.phase24_error_call_edges_invalid")
	}
	var use core.LinearOperation
	for _, operation := range probe.Linear.Operations {
		if operation.Foreign != nil && operation.Foreign.Mode == "borrow" {
			if use.ID != "" {
				return fmt.Errorf("cgen.phase24_error_duplicate_use")
			}
			use = operation
		}
	}
	if use.ID == "" || use.Foreign.Symbol != "schway_file_byte_use" || use.Foreign.Fails != "UseError" || use.SourceID != probeAcquire[0].TargetID || use.ErrTargetID == "" || use.OkEdgeID == "" || use.ErrEdgeID == "" {
		return fmt.Errorf("cgen.phase24_error_use_contract_invalid")
	}
	if !phase24NativeCleanup(probe, phase24NativeEdgeTarget(probe, use.OkEdgeID), []string{probeAcquire[0].TargetID}, use.TargetID, core.OpReturn, acquisition.ID) ||
		!phase24NativeCleanup(probe, phase24NativeEdgeTarget(probe, use.ErrEdgeID), []string{probeAcquire[0].TargetID}, use.ErrTargetID, core.OpFail, acquisition.ID) ||
		!phase24NativeCleanup(probe, phase24NativeEdgeTarget(probe, probeAcquire[0].ErrEdgeID), nil, probeAcquire[0].ErrTargetID, core.OpFail, acquisition.ID) {
		return fmt.Errorf("cgen.phase24_error_probe_cleanup_invalid")
	}
	if !phase24NativeCleanup(main, phase24NativeEdgeTarget(main, mainAcquire[0].ErrEdgeID), nil, mainAcquire[0].ErrTargetID, core.OpFail, acquisition.ID) ||
		!phase24NativeCleanup(main, phase24NativeEdgeTarget(main, mainAcquire[1].ErrEdgeID), []string{mainAcquire[0].TargetID}, mainAcquire[1].ErrTargetID, core.OpFail, acquisition.ID) ||
		!phase24NativeCleanup(main, phase24NativeEdgeTarget(main, mainProbe[0].ErrEdgeID), []string{mainAcquire[1].TargetID, mainAcquire[0].TargetID}, mainProbe[0].ErrTargetID, core.OpFail, acquisition.ID) ||
		!phase24NativeCleanup(main, phase24NativeEdgeTarget(main, mainProbe[0].OkEdgeID), []string{mainAcquire[1].TargetID, mainAcquire[0].TargetID}, mainProbe[0].TargetID, core.OpReturn, acquisition.ID) {
		return fmt.Errorf("cgen.phase24_error_caller_cleanup_invalid")
	}
	return nil
}

func phase24Calls(function core.Function, callee string) []core.LinearOperation {
	var result []core.LinearOperation
	for _, operation := range function.Linear.Operations {
		if operation.Kind == core.OpCall && operation.CalleeID == callee {
			result = append(result, operation)
		}
	}
	return result
}

func phase24NativeCallEdge(function core.Function, call core.LinearOperation, errorType string) bool {
	if call.Kind != core.OpCall || call.ErrTargetID == "" || call.OkEdgeID == "" || call.ErrEdgeID == "" {
		return false
	}
	for _, place := range function.Linear.Places {
		if place.ID != call.ErrTargetID {
			continue
		}
		for _, fact := range function.Linear.Types {
			if fact.ID == place.TypeID && fact.Shape.Constructor == errorType {
				return phase24NativeEdgeTarget(function, call.OkEdgeID) != "" && phase24NativeEdgeTarget(function, call.ErrEdgeID) != ""
			}
		}
	}
	return false
}

func phase24NativeEdgeTarget(function core.Function, edgeID string) string {
	for _, edge := range function.Linear.Edges {
		if edge.ID == edgeID {
			return edge.ToBlockID
		}
	}
	return ""
}

func phase24NativeCleanup(function core.Function, blockID string, owners []string, terminalSource string, terminal core.OperationKind, acquireID string) bool {
	for _, block := range function.Linear.Blocks {
		if block.ID != blockID {
			continue
		}
		if len(block.OperationIDs) != len(owners)+1 {
			return false
		}
		byID := map[string]core.LinearOperation{}
		for _, operation := range function.Linear.Operations {
			byID[operation.ID] = operation
		}
		for index, owner := range owners {
			release := byID[block.OperationIDs[index]]
			if release.Kind != core.OpRelease || release.SourceID != owner || release.ReleasesOperationID != acquireID || release.Foreign == nil || release.Foreign.Mode != "consume" || release.Allocator != "libc_malloc" {
				return false
			}
		}
		last := byID[block.OperationIDs[len(block.OperationIDs)-1]]
		return last.Kind == terminal && (terminalSource == "" || last.SourceID == terminalSource)
	}
	return false
}

func localFileByteTransferHelper(program core.Program, entry core.Function) (core.Function, bool, error) {
	if (len(program.Functions) != 2 && len(program.Functions) != 4) || entry.Name != "main" || entry.Parameter.Type != "PathToken" || entry.ReturnType != "U64" {
		return core.Function{}, false, nil
	}
	var helper core.Function
	for _, candidate := range program.Functions {
		if candidate.ID != entry.ID && candidate.ReturnType == "FileByteOwner" {
			if helper.ID != "" {
				return core.Function{}, false, fmt.Errorf("program: multiple FileByteOwner-returning helpers are not supported by native emission this phase")
			}
			helper = candidate
		}
	}
	if helper.ID == "" {
		return core.Function{}, false, nil
	}
	if err := validateLocalFileByteTransferProgram(program, entry, helper); err != nil {
		return core.Function{}, false, err
	}
	return helper, true, nil
}

func validateLocalFileByteTransferProgram(program core.Program, entry, helper core.Function) error {
	phase25Utility := len(program.Functions) == 4
	if (!phase25Utility && len(program.Functions) != 2) || entry.ID == helper.ID || entry.Linear == nil || helper.Linear == nil || entry.Match != nil || helper.Match != nil || entry.ForeignContract != nil || len(entry.Linear.Blocks) != 0 || len(entry.Linear.Edges) != 0 {
		return fmt.Errorf("program: unsupported transferred FileByteOwner function shape")
	}
	if helper.Parameter.Type != "PathToken" || helper.ReturnType != "FileByteOwner" || len(helper.Linear.Operations) != 3 || len(helper.Linear.Places) != 3 || len(helper.Linear.Types) != 3 || len(helper.Linear.Blocks) != 3 || len(helper.Linear.Edges) != 2 {
		return fmt.Errorf("function %q: unsupported FileByteOwner acquisition helper shape", helper.ID)
	}
	wantOperationCount, wantPlaceCount := 4, 3
	if phase25Utility {
		wantOperationCount, wantPlaceCount = 6, 5
	}
	if entry.Name != "main" || entry.Parameter.Type != "PathToken" || entry.ReturnType != "U64" || len(entry.Linear.Operations) != wantOperationCount || len(entry.Linear.Places) != wantPlaceCount || len(entry.Linear.Types) != 3 {
		return fmt.Errorf("function %q: unsupported transferred-owner entry shape", entry.ID)
	}
	acquire, returned, failed := helper.Linear.Operations[0], helper.Linear.Operations[1], helper.Linear.Operations[2]
	call, use := entry.Linear.Operations[0], entry.Linear.Operations[1]
	var sharedCall, exclusiveCall core.LinearOperation
	var release, entryReturn core.LinearOperation
	if phase25Utility {
		sharedCall, exclusiveCall, release, entryReturn = entry.Linear.Operations[2], entry.Linear.Operations[3], entry.Linear.Operations[4], entry.Linear.Operations[5]
	} else {
		release, entryReturn = entry.Linear.Operations[2], entry.Linear.Operations[3]
	}
	wantAcquire := core.ForeignOperationContract{
		Symbol: "schway_file_byte_acquire", ABIType: "schway_file_byte_acquire_fn", Mode: "acquire",
		ParameterType: "PathToken", ResultType: "FileByteOwner", Fails: "AcquireError",
		Allocator: "libc_malloc", Release: "schway_file_byte_release", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantUse := core.ForeignOperationContract{
		Symbol: "schway_file_byte_use", ABIType: "schway_file_byte_use_fn", Mode: "borrow",
		ParameterType: "FileByteOwner", ResultType: "U64", Fails: "UseError",
		Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantRelease := core.ForeignOperationContract{
		Symbol: "schway_file_byte_release", ABIType: "schway_file_byte_release_fn", Mode: "consume",
		ParameterType: "FileByteOwner", ResultType: "Unit", Allocator: "libc_malloc",
		Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || *acquire.Foreign != wantAcquire || acquire.ID == "" || acquire.SourceID != helper.Parameter.ID || acquire.TargetID == "" || acquire.Allocator != wantAcquire.Allocator || acquire.ErrTargetID == "" || acquire.OkEdgeID == "" || acquire.ErrEdgeID == "" ||
		returned.Kind != core.OpReturn || returned.ID == "" || returned.SourceID != acquire.TargetID || returned.TypeID != acquire.TypeID ||
		failed.Kind != core.OpFail || failed.ID == "" || failed.SourceID != acquire.ErrTargetID {
		return fmt.Errorf("function %q: helper acquisition and owning return facts do not match the selected FileByteOwner ABI", helper.ID)
	}
	if !validTransferHelperForeignSummary(helper.ForeignContract, wantAcquire) || !validTransferHelperCFG(helper, acquire, returned, failed) {
		return fmt.Errorf("function %q: helper foreign summary or failure control flow does not match its acquisition", helper.ID)
	}
	if call.Kind != core.OpCall || call.Foreign != nil || call.ID == "" || call.CalleeID != helper.ID || call.SourceID != entry.Parameter.ID || call.TargetID == "" ||
		use.Kind != core.OpForeignCall || use.Foreign == nil || *use.Foreign != wantUse || use.SourceID != call.TargetID || use.TargetID == "" ||
		release.Kind != core.OpRelease || release.Foreign == nil || *release.Foreign != wantRelease || release.SourceID != call.TargetID || release.ReleasesOperationID != acquire.ID || release.Allocator != wantRelease.Allocator ||
		entryReturn.Kind != core.OpReturn || entryReturn.TypeID != use.TypeID {
		return fmt.Errorf("function %q: caller use and release facts do not discharge the transferred acquisition", entry.ID)
	}
	if phase25Utility {
		if sharedCall.Kind != core.OpCall || sharedCall.ID == "" || sharedCall.CalleeID == "" || sharedCall.SourceID != use.TargetID || sharedCall.TargetID == "" || sharedCall.TypeID != use.TypeID ||
			exclusiveCall.Kind != core.OpCall || exclusiveCall.ID == "" || exclusiveCall.CalleeID == "" || exclusiveCall.CalleeID == sharedCall.CalleeID || exclusiveCall.SourceID != sharedCall.TargetID || exclusiveCall.TargetID == "" || exclusiveCall.TypeID != sharedCall.TypeID ||
			entryReturn.SourceID != exclusiveCall.TargetID || entryReturn.TypeID != exclusiveCall.TypeID {
			return fmt.Errorf("function %q: pointer-successor call chain does not return the exclusive result", entry.ID)
		}
		if err := validatePhase25PointerUtilityFunctions(program, entry, use, sharedCall, exclusiveCall); err != nil {
			return err
		}
	} else if entryReturn.SourceID != use.TargetID || entryReturn.TypeID != use.TypeID {
		return fmt.Errorf("function %q: direct Phase 24 caller must return the byte-use result", entry.ID)
	}
	if err := validateTransferPlaces(helper, entry, acquire, call, use, release, returned, failed, entryReturn); err != nil {
		return err
	}
	return nil
}

func validatePhase25PointerUtilityFunctions(program core.Program, entry core.Function, use, sharedCall, exclusiveCall core.LinearOperation) error {
	byID := make(map[string]core.Function, len(program.Functions))
	for _, function := range program.Functions {
		byID[function.ID] = function
	}
	shared, sharedOK := byID[sharedCall.CalleeID]
	exclusive, exclusiveOK := byID[exclusiveCall.CalleeID]
	if !sharedOK || !exclusiveOK || shared.ID == exclusive.ID || shared.ID == entry.ID || exclusive.ID == entry.ID ||
		shared.ReturnType != "U64" || shared.Parameter.Type != "U64" || shared.ForeignContract != nil ||
		exclusive.ReturnType != "U64" || exclusive.Parameter.Type != "U64" || exclusive.ForeignContract != nil {
		return fmt.Errorf("function %q: Phase 25 pointer-successor callees do not match the U64 helper ABI", entry.ID)
	}
	if _, ok := checkedSharedPointerABIFact(shared); !ok {
		return fmt.Errorf("function %q: shared callee does not match the checked U64 borrow-copy-return ABI", entry.ID)
	}
	if _, ok := checkedExclusivePointerABIFact(exclusive); !ok {
		return fmt.Errorf("function %q: exclusive callee does not match the checked U64 borrow-copy-return ABI", entry.ID)
	}
	if len(entry.Linear.Places) != 5 || len(entry.Linear.Types) != 3 {
		return fmt.Errorf("function %q: Phase 25 caller must contain exactly five places and three type facts", entry.ID)
	}
	places := make(map[string]core.Place, len(entry.Linear.Places))
	types := make(map[string]core.TypeFact, len(entry.Linear.Types))
	for _, place := range entry.Linear.Places {
		if _, duplicate := places[place.ID]; duplicate {
			return fmt.Errorf("function %q: Phase 25 caller repeats a place identity", entry.ID)
		}
		places[place.ID] = place
	}
	for _, fact := range entry.Linear.Types {
		if _, duplicate := types[fact.ID]; duplicate {
			return fmt.Errorf("function %q: Phase 25 caller repeats a type identity", entry.ID)
		}
		types[fact.ID] = fact
	}
	parameter, parameterOK := places[entry.Parameter.ID]
	value, valueOK := places[use.TargetID]
	sharedResult, sharedResultOK := places[sharedCall.TargetID]
	exclusiveResult, exclusiveResultOK := places[exclusiveCall.TargetID]
	if !parameterOK || !valueOK || !sharedResultOK || !exclusiveResultOK || parameter.TypeID == value.TypeID ||
		value.TypeID != sharedResult.TypeID || value.TypeID != exclusiveResult.TypeID ||
		types[parameter.TypeID].Shape.Constructor != "PathToken" || types[value.TypeID].Shape.Constructor != "U64" ||
		use.TypeID != value.TypeID || sharedCall.TypeID != value.TypeID || exclusiveCall.TypeID != value.TypeID {
		return fmt.Errorf("function %q: Phase 25 pointer-successor places and U64 types do not agree", entry.ID)
	}
	return nil
}

func validTransferHelperForeignSummary(contract *core.ForeignContract, acquire core.ForeignOperationContract) bool {
	if contract == nil || contract.Symbol != acquire.Symbol || contract.Allocator != acquire.Allocator || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" || contract.Fails != acquire.Fails || contract.InitializedState != "fully" || contract.Capture != "none" || contract.Retention != "none" || contract.Aliasing != "none" || contract.Alias != "" || contract.Layout == nil {
		return false
	}
	layout := contract.Layout
	if layout.Size != 1 || layout.Alignment != 1 || layout.ForeignTypeName != "schway_foreign_resource_block" || len(layout.Fields) != 1 {
		return false
	}
	return layout.Fields[0] == (core.LayoutField{Name: "payload", Size: 1, Alignment: 1, Offset: 0, CType: "unsigned char"})
}

func validTransferHelperCFG(function core.Function, acquire, returned, failed core.LinearOperation) bool {
	linear := function.Linear
	if linear == nil || len(linear.Blocks) != 3 || len(linear.Edges) != 2 {
		return false
	}
	entry, okBlock, errBlock := linear.Blocks[0], linear.Blocks[1], linear.Blocks[2]
	if entry.ID == "" || okBlock.ID == "" || errBlock.ID == "" || entry.ID == okBlock.ID || entry.ID == errBlock.ID || okBlock.ID == errBlock.ID ||
		len(entry.OperationIDs) != 1 || entry.OperationIDs[0] != acquire.ID || len(entry.Successors) != 2 || entry.Successors[0] != okBlock.ID || entry.Successors[1] != errBlock.ID ||
		len(okBlock.OperationIDs) != 1 || okBlock.OperationIDs[0] != returned.ID || len(okBlock.Successors) != 0 ||
		len(errBlock.OperationIDs) != 1 || errBlock.OperationIDs[0] != failed.ID || len(errBlock.Successors) != 0 {
		return false
	}
	okEdge, errEdge := linear.Edges[0], linear.Edges[1]
	return okEdge.ID == acquire.OkEdgeID && okEdge.FromBlockID == entry.ID && okEdge.ToBlockID == okBlock.ID && okEdge.Pattern == "ok" &&
		errEdge.ID == acquire.ErrEdgeID && errEdge.FromBlockID == entry.ID && errEdge.ToBlockID == errBlock.ID && errEdge.Pattern == "err"
}

func validateTransferPlaces(helper, entry core.Function, acquire, call, use, release, helperReturn, failed, entryReturn core.LinearOperation) error {
	lookup := func(function core.Function) (map[string]core.Place, map[string]core.TypeFact) {
		places := make(map[string]core.Place, len(function.Linear.Places))
		for _, place := range function.Linear.Places {
			places[place.ID] = place
		}
		types := make(map[string]core.TypeFact, len(function.Linear.Types))
		for _, fact := range function.Linear.Types {
			types[fact.ID] = fact
		}
		return places, types
	}
	helperPlaces, helperTypes := lookup(helper)
	entryPlaces, entryTypes := lookup(entry)
	helperParam, hp := helperPlaces[helper.Parameter.ID]
	helperOwner, ho := helperPlaces[acquire.TargetID]
	helperError, he := helperPlaces[acquire.ErrTargetID]
	entryParam, ep := entryPlaces[entry.Parameter.ID]
	entryOwner, eo := entryPlaces[call.TargetID]
	entryValue, ev := entryPlaces[use.TargetID]
	if !hp || !ho || !he || !ep || !eo || !ev || helperParam.TypeID == helperOwner.TypeID || helperOwner.TypeID == helperError.TypeID || entryParam.TypeID == entryOwner.TypeID || entryOwner.TypeID == entryValue.TypeID ||
		helperTypes[helperParam.TypeID].Shape.Constructor != "PathToken" || helperTypes[helperOwner.TypeID].Shape.Constructor != "FileByteOwner" || helperTypes[helperError.TypeID].Shape.Constructor != "AcquireError" ||
		entryTypes[entryParam.TypeID].Shape.Constructor != "PathToken" || entryTypes[entryOwner.TypeID].Shape.Constructor != "FileByteOwner" || entryTypes[entryValue.TypeID].Shape.Constructor != "U64" ||
		acquire.TypeID != helperOwner.TypeID || helperReturn.TypeID != helperOwner.TypeID || failed.TypeID != helperError.TypeID || call.TypeID != entryOwner.TypeID || use.TypeID != entryValue.TypeID || release.TypeID != entryOwner.TypeID || entryReturn.TypeID != entryValue.TypeID {
		return fmt.Errorf("program: transferred owner places and type facts do not agree")
	}
	return nil
}

// hasLocalOwnerFacts keeps malformed local-owner candidates on the admission
// path even when a mutation removes an operation or contract from the complete
// success shape. PathToken and FileByteOwner facts identify this deliberately
// narrow feature; an unrelated foreign operation or release is not evidence
// that a function uses the Phase 23 local-owner ABI.
func hasLocalOwnerFacts(function core.Function) bool {
	if function.Parameter.Type == "PathToken" || function.ReturnType == "FileByteOwner" {
		return true
	}
	if function.Linear == nil {
		return false
	}
	for _, typeFact := range function.Linear.Types {
		if typeFact.Shape.Constructor == "PathToken" || typeFact.Shape.Constructor == "FileByteOwner" {
			return true
		}
	}
	return false
}

// validateLocalFileByteFunction rechecks the narrow source/emission contract
// from candidate core immediately before any C serialization. The function
// shape alone is not enough: each emitted symbol, ABI typedef, operand and
// result type, status type, allocator, destructor pairing, and exit policy is
// pinned independently at the sole serializer boundary.
func validateLocalFileByteFunction(function core.Function) error {
	if !isLocalFileByteFunction(function) || function.Linear == nil || len(function.Linear.Edges) != 0 {
		return fmt.Errorf("function %q: unsupported local-owner C shape", function.ID)
	}
	operations := function.Linear.Operations
	acquire, use, release, returned := operations[0], operations[1], operations[2], operations[3]
	wantAcquire := core.ForeignOperationContract{
		Symbol: "schway_file_byte_acquire", ABIType: "schway_file_byte_acquire_fn", Mode: "acquire",
		ParameterType: "PathToken", ResultType: "FileByteOwner", Fails: "AcquireError",
		Allocator: "libc_malloc", Release: "schway_file_byte_release", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantUse := core.ForeignOperationContract{
		Symbol: "schway_file_byte_use", ABIType: "schway_file_byte_use_fn", Mode: "borrow",
		ParameterType: "FileByteOwner", ResultType: "U64", Fails: "UseError",
		Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantRelease := core.ForeignOperationContract{
		Symbol: "schway_file_byte_release", ABIType: "schway_file_byte_release_fn", Mode: "consume",
		ParameterType: "FileByteOwner", ResultType: "Unit", Allocator: "libc_malloc",
		Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	if acquire.Foreign == nil || *acquire.Foreign != wantAcquire {
		return fmt.Errorf("function %q: acquire operation contract does not match the selected FileByteOwner ABI", function.ID)
	}
	if use.Foreign == nil || *use.Foreign != wantUse {
		return fmt.Errorf("function %q: borrowed-use operation contract does not match the selected FileByteOwner ABI", function.ID)
	}
	if release.Foreign == nil || *release.Foreign != wantRelease {
		return fmt.Errorf("function %q: consuming-release operation contract does not match the selected FileByteOwner ABI", function.ID)
	}
	if acquire.ID == "" || use.ID == "" || release.ID == "" || returned.ID == "" ||
		acquire.SourceID != function.Parameter.ID || acquire.TargetID == "" ||
		use.SourceID != acquire.TargetID || use.TargetID == "" ||
		release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID ||
		returned.SourceID != use.TargetID || acquire.TypeID != release.TypeID ||
		use.TypeID != returned.TypeID {
		return fmt.Errorf("function %q: local-owner operation places and discharge facts do not agree", function.ID)
	}
	if len(function.Linear.Types) != 3 || len(function.Linear.Places) != 3 {
		return fmt.Errorf("function %q: local-owner facts must contain exactly the path, owner, and byte-result places", function.ID)
	}
	types := make(map[string]core.TypeFact, len(function.Linear.Types))
	for _, typeFact := range function.Linear.Types {
		if typeFact.ID == "" {
			return fmt.Errorf("function %q: local-owner type fact has no identity", function.ID)
		}
		if _, duplicate := types[typeFact.ID]; duplicate {
			return fmt.Errorf("function %q: local-owner type fact identity is duplicated", function.ID)
		}
		types[typeFact.ID] = typeFact
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		if place.ID == "" || place.TypeID == "" {
			return fmt.Errorf("function %q: local-owner place is missing its identity or type", function.ID)
		}
		if _, duplicate := places[place.ID]; duplicate {
			return fmt.Errorf("function %q: local-owner place identity is duplicated", function.ID)
		}
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	owner, ownerOK := places[acquire.TargetID]
	value, valueOK := places[use.TargetID]
	if !parameterOK || !ownerOK || !valueOK || parameter.TypeID == owner.TypeID || owner.TypeID == value.TypeID || parameter.TypeID == value.TypeID ||
		types[parameter.TypeID].Shape.Constructor != "PathToken" ||
		types[owner.TypeID].Shape.Constructor != "FileByteOwner" ||
		types[value.TypeID].Shape.Constructor != "U64" ||
		acquire.TypeID != owner.TypeID || use.TypeID != value.TypeID || release.TypeID != owner.TypeID || returned.TypeID != value.TypeID {
		return fmt.Errorf("function %q: local-owner path, owner, and result type facts do not agree", function.ID)
	}
	return nil
}

func emitProgramTransferredOwnerHelper(out *strings.Builder, function core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string) error {
	if function.Linear == nil || len(function.Linear.Operations) != 3 {
		return fmt.Errorf("function %q: unsupported transferred-owner helper C shape", function.ID)
	}
	acquire, returned := function.Linear.Operations[0], function.Linear.Operations[1]
	if acquire.Foreign == nil || !validForeignSymbol(acquire.Foreign.Symbol) || !validForeignSymbol(acquire.Foreign.ABIType) || acquire.Foreign.Mode != "acquire" || returned.Kind != core.OpReturn {
		return fmt.Errorf("function %q: transferred-owner helper ABI is not a closed acquisition shape", function.ID)
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	owner, ownerOK := places[acquire.TargetID]
	if !parameterOK || !ownerOK || returned.SourceID != owner.ID {
		return fmt.Errorf("function %q: transferred-owner helper places do not agree", function.ID)
	}
	reserved := append(append([]string(nil), linearFixedNames...), globalNames...)
	names := newCNames(reserved...)
	parameterName := names.allocate(cLocal(parameter.Name), "place", 0)
	ownerName := names.allocate(cLocal(owner.Name), "place", 1)
	acquireResultName := names.allocate("schway_transfer_acquire_result", "ffi", 0)
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, parameterName)
	fmt.Fprintf(out, "  schway_file_byte_acquire_result %s = %s(%s);\n", acquireResultName, acquire.Foreign.Symbol, parameterName)
	fmt.Fprintf(out, "  if (%s.status != 0) exit(65);\n", acquireResultName)
	fmt.Fprintf(out, "  schway_file_byte_owner %s = %s.owner;\n", ownerName, acquireResultName)
	fmt.Fprintf(out, "  if (%s.data == NULL || %s.length != UINT64_C(1)) { schway_file_byte_release(%s); exit(65); }\n", ownerName, ownerName, ownerName)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n",
		strconv.Quote("function.returned"), strconv.Quote(returned.ID+":event:returned"), strconv.Quote(function.ID), strconv.Quote(returned.SourceID), strconv.Quote(returned.TypeID))
	fmt.Fprintf(out, "  return %s;\n", ownerName)
	out.WriteString("}\n\n")
	return nil
}

func emitProgramTransferredOwnerCaller(out *strings.Builder, function, helper core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string, lookup *emitCallLookup, childTableNames map[string]string) error {
	if function.Linear == nil || (len(function.Linear.Operations) != 4 && len(function.Linear.Operations) != 6) {
		return fmt.Errorf("function %q: unsupported transferred-owner caller C shape", function.ID)
	}
	phase25Utility := len(function.Linear.Operations) == 6
	call, use := function.Linear.Operations[0], function.Linear.Operations[1]
	var sharedCall, exclusiveCall, release, returned core.LinearOperation
	if phase25Utility {
		sharedCall, exclusiveCall, release, returned = function.Linear.Operations[2], function.Linear.Operations[3], function.Linear.Operations[4], function.Linear.Operations[5]
	} else {
		release, returned = function.Linear.Operations[2], function.Linear.Operations[3]
	}
	calleeName, calleeTypeName, ok := lookup.resolve(call.CalleeID)
	if !ok || call.CalleeID != helper.ID {
		return fmt.Errorf("operation %q: unresolved transferred-owner helper", call.ID)
	}
	childTable, ok := childTableNames[call.ID]
	if !ok {
		return fmt.Errorf("operation %q has no invocation child table", call.ID)
	}
	var sharedName, sharedTypeName, exclusiveName, exclusiveTypeName, sharedChildTable, exclusiveChildTable string
	if phase25Utility {
		sharedName, sharedTypeName, ok = lookup.resolve(sharedCall.CalleeID)
		if !ok || !lookup.takesPointer(sharedCall.CalleeID) {
			return fmt.Errorf("operation %q: unresolved checked shared-copy helper", sharedCall.ID)
		}
		exclusiveName, exclusiveTypeName, ok = lookup.resolve(exclusiveCall.CalleeID)
		if !ok || !lookup.takesPointer(exclusiveCall.CalleeID) {
			return fmt.Errorf("operation %q: unresolved checked exclusive-copy helper", exclusiveCall.ID)
		}
		sharedChildTable, ok = childTableNames[sharedCall.ID]
		if !ok {
			return fmt.Errorf("operation %q has no invocation child table", sharedCall.ID)
		}
		exclusiveChildTable, ok = childTableNames[exclusiveCall.ID]
		if !ok {
			return fmt.Errorf("operation %q has no invocation child table", exclusiveCall.ID)
		}
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	owner, ownerOK := places[call.TargetID]
	value, valueOK := places[use.TargetID]
	var sharedValue, exclusiveValue core.Place
	var sharedValueOK, exclusiveValueOK bool
	if phase25Utility {
		sharedValue, sharedValueOK = places[sharedCall.TargetID]
		exclusiveValue, exclusiveValueOK = places[exclusiveCall.TargetID]
	}
	if !parameterOK || !ownerOK || !valueOK || (phase25Utility && (!sharedValueOK || !exclusiveValueOK)) {
		return fmt.Errorf("function %q: transferred-owner caller places do not agree", function.ID)
	}
	reserved := append(append([]string(nil), linearFixedNames...), globalNames...)
	names := newCNames(reserved...)
	parameterName := names.allocate(cLocal(parameter.Name), "place", 0)
	ownerName := names.allocate(cLocal(owner.Name), "place", 1)
	valueName := names.allocate(cLocal(value.Name), "place", 2)
	sharedValueName, exclusiveValueName := "", ""
	if phase25Utility {
		sharedValueName = names.allocate(cLocal(sharedValue.Name), "place", 3)
		exclusiveValueName = names.allocate(cLocal(exclusiveValue.Name), "place", 4)
	}
	useResultName := names.allocate("schway_transfer_use_result", "ffi", 0)
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, parameterName)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
		strconv.Quote("function.called"), strconv.Quote(call.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(call.SourceID), strconv.Quote(call.TargetID), strconv.Quote(call.TypeID), strconv.Quote(helper.ID))
	fmt.Fprintf(out, "  %s %s = %s(%s, %s[invocation_index]); /* call: %s */\n", calleeTypeName, ownerName, calleeName, parameterName, childTable, call.ID)
	fmt.Fprintf(out, "  %s %s = %s(%s); /* borrow: %s */\n", "schway_file_byte_use_result", useResultName, use.Foreign.Symbol, ownerName, use.ID)
	if !phase25Utility {
		fmt.Fprintf(out, "  %s(%s); /* paired release: %s -> %s */\n", release.Foreign.Symbol, ownerName, release.ID, release.ReleasesOperationID)
		fmt.Fprintf(out, "  if (%s.status != 0) { fputs(\"schway_file_byte_use: UnsupportedByte\\n\", stderr); exit(65); }\n", useResultName)
	}
	fmt.Fprintf(out, "  uint64_t %s = %s.value;\n", valueName, useResultName)
	if phase25Utility {
		callExclusiveResultName := names.allocate("schway_transfer_exclusive_result", "ffi", 1)
		fmt.Fprintf(out, "  uint64_t %s = UINT64_C(0);\n", exclusiveValueName)
		fmt.Fprintf(out, "  if (%s.status == 0) {\n", useResultName)
		fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
			strconv.Quote("function.called"), strconv.Quote(sharedCall.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(sharedCall.SourceID), strconv.Quote(sharedCall.TargetID), strconv.Quote(sharedCall.TypeID), strconv.Quote(sharedCall.CalleeID))
		emitProgramCall(out, sharedTypeName, sharedValueName, sharedName, valueName, sharedChildTable+"[invocation_index]", true, sharedCall)
		fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
			strconv.Quote("function.called"), strconv.Quote(exclusiveCall.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(exclusiveCall.SourceID), strconv.Quote(exclusiveCall.TargetID), strconv.Quote(exclusiveCall.TypeID), strconv.Quote(exclusiveCall.CalleeID))
		emitProgramCall(out, exclusiveTypeName, callExclusiveResultName, exclusiveName, sharedValueName, exclusiveChildTable+"[invocation_index]", true, exclusiveCall)
		fmt.Fprintf(out, "  %s = %s;\n", exclusiveValueName, callExclusiveResultName)
		out.WriteString("  }\n")
		fmt.Fprintf(out, "  %s(%s); /* paired release: %s -> %s */\n", release.Foreign.Symbol, ownerName, release.ID, release.ReleasesOperationID)
		fmt.Fprintf(out, "  if (%s.status != 0) { fputs(\"UseError.UnsupportedByte\\n\", stderr); exit(65); }\n", useResultName)
	}
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n",
		strconv.Quote("function.returned"), strconv.Quote(returned.ID+":event:returned"), strconv.Quote(function.ID), strconv.Quote(returned.SourceID), strconv.Quote(returned.TypeID))
	if phase25Utility {
		fmt.Fprintf(out, "  return %s;\n", exclusiveValueName)
	} else {
		fmt.Fprintf(out, "  return %s;\n", valueName)
	}
	out.WriteString("}\n\n")
	return nil
}

func emitProgramLocalFileByteFunction(out *strings.Builder, function core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string) error {
	if !isLocalFileByteFunction(function) {
		return fmt.Errorf("function %q: unsupported local-owner C shape", function.ID)
	}
	operations := function.Linear.Operations
	acquire, use, release := operations[0], operations[1], operations[2]
	for _, contract := range []*core.ForeignOperationContract{acquire.Foreign, use.Foreign, release.Foreign} {
		if !validForeignSymbol(contract.Symbol) || !validForeignSymbol(contract.ABIType) || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" {
			return fmt.Errorf("function %q: local-owner ABI contract is not a closed C identifier shape", function.ID)
		}
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	owner, ownerOK := places[acquire.TargetID]
	value, valueOK := places[use.TargetID]
	releaseOwner, releaseOwnerOK := places[release.SourceID]
	returned := operations[3]
	if !parameterOK || !ownerOK || !valueOK || !releaseOwnerOK || owner.TypeID != release.TypeID || releaseOwner.ID != owner.ID || value.TypeID != returned.TypeID {
		return fmt.Errorf("function %q: local-owner operation places do not agree", function.ID)
	}
	reserved := append(append([]string(nil), linearFixedNames...), globalNames...)
	names := newCNames(reserved...)
	parameterName := names.allocate(cLocal(parameter.Name), "place", 0)
	ownerName := names.allocate(cLocal(owner.Name), "place", 1)
	valueName := names.allocate(cLocal(value.Name), "place", 2)
	acquireResultName := names.allocate("schway_local_acquire_result", "ffi", 0)
	useResultName := names.allocate("schway_local_use_result", "ffi", 1)
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, parameterName)
	fmt.Fprintf(out, "  schway_file_byte_acquire_result %s = %s(%s);\n", acquireResultName, acquire.Foreign.Symbol, parameterName)
	fmt.Fprintf(out, "  if (%s.status != 0) exit(65);\n", acquireResultName)
	fmt.Fprintf(out, "  schway_file_byte_owner %s = %s.owner;\n", ownerName, acquireResultName)
	fmt.Fprintf(out, "  if (%s.data == NULL || %s.length != UINT64_C(1)) { %s(%s); exit(65); }\n", ownerName, ownerName, release.Foreign.Symbol, ownerName)
	fmt.Fprintf(out, "  schway_file_byte_use_result %s = %s(%s);\n", useResultName, use.Foreign.Symbol, ownerName)
	fmt.Fprintf(out, "  %s(%s);\n", release.Foreign.Symbol, ownerName)
	fmt.Fprintf(out, "  if (%s.status != 0) { fputs(\"schway_file_byte_use: UnsupportedByte\\n\", stderr); exit(65); }\n", useResultName)
	fmt.Fprintf(out, "  uint64_t %s = %s.value;\n", valueName, useResultName)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n",
		strconv.Quote("function.returned"), strconv.Quote(returned.ID+":event:returned"), strconv.Quote(function.ID),
		strconv.Quote(returned.SourceID), strconv.Quote(returned.TypeID))
	fmt.Fprintf(out, "  return %s;\n", valueName)
	out.WriteString("}\n\n")
	return nil
}

func emitProgramByteWriter(out *strings.Builder) {
	out.WriteString("static int schway_write_byte(unsigned char value) {\n")
	out.WriteString("  char encoded[3];\n  int length = snprintf(encoded, sizeof encoded, \"%u\", (unsigned int)value);\n")
	out.WriteString("  return length > 0 && (size_t)length < sizeof encoded && schway_write_bytes(encoded, (size_t)length);\n}\n\n")
}

// emitProgramU64Support parses decimal command-line inputs without relying on
// host-sized integer conversions and writes the canonical U64 decimal value
// as a bounded JSON string through the shared output-limit writer.
func emitProgramU64Support(out *strings.Builder) {
	out.WriteString("static int schway_parse_u64_decimal(const char *text, uint64_t *out) {\n")
	out.WriteString("  uint64_t value = UINT64_C(0);\n  const unsigned char *cursor = (const unsigned char *)text;\n")
	out.WriteString("  if (cursor == NULL || *cursor == 0u) return 0;\n")
	out.WriteString("  for (; *cursor != 0u; ++cursor) {\n    unsigned int digit;\n    if (*cursor < (unsigned char)'0' || *cursor > (unsigned char)'9') return 0;\n    digit = (unsigned int)(*cursor - (unsigned char)'0');\n    if (value > (UINT64_MAX - digit) / UINT64_C(10)) return 0;\n    value = value * UINT64_C(10) + digit;\n  }\n  *out = value;\n  return 1;\n}\n\n")
	out.WriteString("static int schway_write_u64(uint64_t value) {\n  char digits[20];\n  size_t length = 0u;\n  size_t index;\n  do { digits[length++] = (char)('0' + (value % UINT64_C(10))); value /= UINT64_C(10); } while (value != 0u && length < sizeof digits);\n  if (value != 0u || !schway_write_bytes(\"\\\"\", 1u)) return 0;\n  for (index = length; index > 0u; --index) if (!schway_write_bytes(&digits[index - 1u], 1u)) return 0;\n  return schway_write_bytes(\"\\\"\", 1u);\n}\n\n")
}

// emitProgramU64ApplicationWriter emits the plain decimal result path used by
// retained applications. The conformance shell keeps schway_write_u64's JSON
// string encoding unchanged.
func emitProgramU64ApplicationWriter(out *strings.Builder) {
	out.WriteString("static int schway_write_u64_plain(uint64_t value) {\n  char reversed[20];\n  char digits[20];\n  size_t length = 0u;\n  size_t index;\n  do { reversed[length++] = (char)('0' + (value % UINT64_C(10))); value /= UINT64_C(10); } while (value != 0u && length < sizeof reversed);\n  if (value != 0u) return 0;\n  for (index = 0u; index < length; index++) digits[index] = reversed[length - index - 1u];\n  return schway_write_bytes(digits, length);\n}\n\n")
}

// emitProgramTerminalValueWriter makes a returned payload-bearing ADT value
// observable at the schema-2 terminal boundary. The tag and payload are read
// from the returned C value, so a wrong-slot construction cannot hide behind
// a compile-time alternative name.
func emitProgramTerminalValueWriter(out *strings.Builder, branchType programBranchType, dataTypes []core.DataType) {
	fmt.Fprintf(out, "static int schway_write_terminal_value(%s value) {\n", branchType.typeName)
	fmt.Fprintf(out, "  const char *tag_name = %s(value);\n  if (tag_name == NULL) return 0;\n", branchType.nameFunction)
	needsBufferScratch, needsByteScratch := false, false
	for _, alternative := range branchType.alternatives {
		field, ok := branchType.fields[alternative.source]
		if !ok {
			continue
		}
		encoding := terminalPayloadEncodingFor(field, dataTypes)
		needsBufferScratch = needsBufferScratch || encoding == terminalPayloadBuffer
		needsByteScratch = needsByteScratch || encoding == terminalPayloadByte
	}
	if needsBufferScratch {
		fmt.Fprintf(out, "  char payload_hex[%d];\n", maxTerminalBufferPayloadBytes*2)
	}
	if needsByteScratch {
		fmt.Fprintf(out, "  char payload_decimal[%d];\n  int payload_length;\n", maxTerminalBytePayloadDigits+1)
	}
	out.WriteString("  if (!schway_write_bytes(\"\\\"\", 1u) || !schway_write_json_string_content(tag_name)) return 0;\n  switch (value.tag) {\n")
	for _, alternative := range branchType.alternatives {
		field, hasPayload := branchType.fields[alternative.source]
		fmt.Fprintf(out, "    case %s:\n", alternative.cName)
		if !hasPayload {
			out.WriteString("      break;\n")
			continue
		}
		encoding := terminalPayloadEncodingFor(field, dataTypes)
		if nestedType, nested := findProgramDataTypeByName(dataTypes, field.payloadType); nested && encoding == terminalPayloadNestedTag {
			fmt.Fprintf(out, "      switch (value.%s) {\n", field.name)
			for index, nestedAlternative := range nestedType.Alternatives {
				fmt.Fprintf(out, "        case %du: if (!schway_write_bytes(\":\", 1u) || !schway_write_json_string_content(%s)) return 0; break;\n", index, strconv.Quote(nestedAlternative))
			}
			out.WriteString("        default: return 0;\n      }\n      break;\n")
			continue
		}
		switch encoding {
		case terminalPayloadBuffer:
			fmt.Fprintf(out, "      if (value.%s.length > %du) return 0;\n      static const char hex[] = \"0123456789abcdef\";\n      for (size_t i = 0u; i < value.%s.length; ++i) {\n        payload_hex[i * 2u] = hex[value.%s.bytes[i] >> 4u];\n        payload_hex[i * 2u + 1u] = hex[value.%s.bytes[i] & 15u];\n      }\n      if (!schway_write_bytes(\":\", 1u) || !schway_write_bytes(payload_hex, value.%s.length * 2u)) return 0;\n      break;\n", field.name, maxTerminalBufferPayloadBytes, field.name, field.name, field.name, field.name)
		case terminalPayloadByte:
			fmt.Fprintf(out, "      payload_length = snprintf(payload_decimal, sizeof payload_decimal, \"%%u\", (unsigned int)value.%s);\n      if (payload_length < 1 || (size_t)payload_length >= sizeof payload_decimal || !schway_write_bytes(\":\", 1u) || !schway_write_bytes(payload_decimal, (size_t)payload_length)) return 0;\n      break;\n", field.name)
		default:
			// Nested data payload serialization is outside this phase's
			// admitted witness; preserve existing tag semantics for it.
			out.WriteString("      break;\n")
		}
	}
	out.WriteString("    default: return 0;\n  }\n  return schway_write_bytes(\"\\\"\", 1u);\n}\n\n")
}

func isProgramNestedBytePayload(field programPayloadField, dataTypes []core.DataType) bool {
	if field.cType != "unsigned char" {
		return false
	}
	_, ok := findProgramDataTypeByName(dataTypes, field.payloadType)
	return ok
}

func findProgramDataTypeByName(dataTypes []core.DataType, name string) (core.DataType, bool) {
	for _, candidate := range dataTypes {
		if candidate.Name == name {
			return candidate, true
		}
	}
	return core.DataType{}, false
}

// emitProgramLiveResourcesWriter serializes the collection derived by
// emitProgram. The C writer receives canonical JSON computed from that one
// collection, so the output-size preflight and document tail share the same
// result without adding a resource ledger for unsupported foreign shapes.
func emitProgramLiveResourcesWriter(out *strings.Builder, liveResources []string) error {
	encoded, err := json.Marshal(liveResources)
	if err != nil {
		return fmt.Errorf("encode derived live resources: %w", err)
	}
	fmt.Fprintf(out, "static int schway_write_live_resources(void) {\n  return schway_write_literal(%s);\n}\n\n", strconv.Quote(string(encoded)))
	return nil
}

type programBranchAlternative struct {
	source, cName string
}

type programPayloadField struct {
	name, cType, payloadType string
}

// programBranchType carries the checked nominal branch layout into the one
// whole-program writer. Phase 16 admits only nullary alternatives here; the
// payload record lowering remains behind its existing unsupported boundary.
type programBranchType struct {
	typeName, nameFunction string
	alternatives           []programBranchAlternative
	bySource               map[string]string
	fields                 map[string]programPayloadField
	hasPayload             bool
	dataType               core.DataType
}

func newProgramBranchType(typeName, representationType string, dataTypes []core.DataType, names *cNames) (programBranchType, error) {
	var dataType core.DataType
	for _, candidate := range dataTypes {
		if candidate.Name == representationType {
			dataType = candidate
			break
		}
	}
	if dataType.Name == "" || len(dataType.Alternatives) == 0 {
		return programBranchType{}, fmt.Errorf("branch C emitter cannot find alternatives for representation %q", representationType)
	}
	result := programBranchType{
		typeName:     names.allocate(cName(typeName), "type", 0),
		bySource:     make(map[string]string, len(dataType.Alternatives)),
		alternatives: make([]programBranchAlternative, 0, len(dataType.Alternatives)),
		fields:       make(map[string]programPayloadField, len(dataType.Alternatives)),
		dataType:     dataType,
	}
	for _, detail := range dataType.AlternativeDetails {
		if detail.PayloadType != "" {
			result.hasPayload = true
		}
	}
	if result.hasPayload {
		layout := check.PayloadRecordLayout(dataType)
		if len(layout.Fields) != len(dataType.Alternatives)+1 || layout.Fields[0].Name != "tag" || layout.Fields[0].CType != "unsigned char" {
			return programBranchType{}, fmt.Errorf("branch payload layout for data type %q is invalid", dataType.Name)
		}
		for index, alternative := range dataType.Alternatives {
			detail := core.LookupAlternativeDetail(dataType, alternative)
			field := layout.Fields[index+1]
			result.fields[alternative] = programPayloadField{name: field.Name, cType: field.CType, payloadType: detail.PayloadType}
		}
	}
	for index, alternative := range dataType.Alternatives {
		cAlternative := names.allocate(result.typeName+"_"+cName(alternative), "alternative", index)
		result.alternatives = append(result.alternatives, programBranchAlternative{source: alternative, cName: cAlternative})
		result.bySource[alternative] = cAlternative
	}
	result.nameFunction = names.allocate(result.typeName+"_name", "type_name", 0)
	return result, nil
}

func (t programBranchType) hasCType(cType string) bool {
	for _, field := range t.fields {
		if field.cType == cType {
			return true
		}
	}
	return false
}

func emitProgramBranchType(out *strings.Builder, branchType programBranchType) {
	if branchType.hasPayload {
		fmt.Fprintf(out, "typedef struct %s {\n  unsigned char tag;\n", branchType.typeName)
		for _, alternative := range branchType.alternatives {
			field := branchType.fields[alternative.source]
			fmt.Fprintf(out, "  %s %s;\n", field.cType, field.name)
		}
		fmt.Fprintf(out, "} %s;\n\n", branchType.typeName)
		for index, alternative := range branchType.alternatives {
			fmt.Fprintf(out, "#define %s %d\n", alternative.cName, index)
		}
		out.WriteString("\n")
	} else {
		fmt.Fprintf(out, "typedef enum %s {\n", branchType.typeName)
		for index, alternative := range branchType.alternatives {
			fmt.Fprintf(out, "  %s = %d,\n", alternative.cName, index)
		}
		fmt.Fprintf(out, "} %s;\n\n", branchType.typeName)
	}
	switchValue := "value"
	if branchType.hasPayload {
		switchValue = "value.tag"
	}
	fmt.Fprintf(out, "static const char *%s(%s value) {\n  switch (%s) {\n", branchType.nameFunction, branchType.typeName, switchValue)
	for _, alternative := range branchType.alternatives {
		fmt.Fprintf(out, "    case %s: return %s;\n", alternative.cName, strconv.Quote(alternative.source))
	}
	out.WriteString("  }\n  return NULL;\n}\n\n")
}

// emitProgramBranchFunction lowers a match/branch body into the same shared
// schema-2 event buffer and bare-return ABI as ordinary emitProgram functions.
// It intentionally never writes an execution document: main owns that once.
func emitProgramBranchFunction(out *strings.Builder, function core.Function, parameterBranchType, returnBranchType programBranchType, functionName string, globalNames []string, lookup *emitCallLookup, childTableNames map[string]string) error {
	if function.Match == nil {
		return fmt.Errorf("function %q: branch writer requires a match body", function.ID)
	}
	if function.Linear == nil {
		fmt.Fprintf(out, "static %s %s(%s value, unsigned int invocation_index) {\n  switch (value) {\n", returnBranchType.typeName, functionName, parameterBranchType.typeName)
		for _, arm := range function.Match.Arms {
			pattern, known := parameterBranchType.bySource[arm.Pattern]
			valueName, valueKnown := returnBranchType.bySource[arm.Value]
			if !known || !valueKnown {
				return fmt.Errorf("function %q: match arm %q names unknown alternative", function.ID, arm.ID)
			}
			fmt.Fprintf(out, "    case %s:\n      if (!schway_record_event(\"function.returned\", %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n      return %s;\n", pattern, strconv.Quote(function.ID+":match:return"), strconv.Quote(function.ID), strconv.Quote(function.Parameter.ID), strconv.Quote(function.Parameter.Type), valueName)
		}
		out.WriteString("  }\n  abort();\n}\n\n")
		return nil
	}

	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, ok := places[function.Parameter.ID]
	if !ok {
		return fmt.Errorf("function %q: branch parameter place is absent", function.ID)
	}
	reserved := append(append([]string{}, linearFixedNames...), globalNames...)
	names := newCNames(reserved...)
	locals := make(map[string]string, len(function.Linear.Places))
	for index, place := range function.Linear.Places {
		locals[place.ID] = names.allocate(cLocal(place.Name), "place", index)
	}
	operations := make(map[string]core.LinearOperation, len(function.Linear.Operations))
	for _, operation := range function.Linear.Operations {
		operations[operation.ID] = operation
	}
	blocks := make(map[string]core.Block, len(function.Linear.Blocks))
	for _, block := range function.Linear.Blocks {
		blocks[block.ID] = block
	}

	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnBranchType.typeName, functionName, parameterBranchType.typeName, locals[parameter.ID])
	declaredPrefix := map[string]bool{parameter.ID: true}
	entryBlock, hasEntry := blocks[function.ID+":block:entry"]
	if !hasEntry {
		return fmt.Errorf("function %q: branch entry block is absent", function.ID)
	}
	for _, operationID := range entryBlock.OperationIDs {
		operation, known := operations[operationID]
		if !known {
			return fmt.Errorf("entry block references unknown operation %q", operationID)
		}
		if err := emitProgramBranchOperation(out, function, operation, parameterBranchType, returnBranchType, locals, places, declaredPrefix, lookup, childTableNames); err != nil {
			return err
		}
	}
	scrutineeID := function.Match.ScrutineeID
	if scrutineeID == "" {
		scrutineeID = parameter.ID
	}
	if function.Match.ScrutineeID == "" && function.Match.Scrutinee != parameter.Name {
		for _, place := range function.Linear.Places {
			if place.Name == function.Match.Scrutinee {
				scrutineeID = place.ID
				break
			}
		}
	}
	switchPlace, known := places[scrutineeID]
	if !known || switchPlace.Name != function.Match.Scrutinee {
		return fmt.Errorf("function %q: match scrutinee place %q is absent", function.ID, function.Match.Scrutinee)
	}
	scrutineeBranchType := parameterBranchType
	for _, fact := range function.Linear.Types {
		if fact.ID == switchPlace.TypeID && fact.Shape.Constructor == function.ReturnType {
			scrutineeBranchType = returnBranchType
			break
		}
	}
	switchValue := locals[scrutineeID]
	if scrutineeBranchType.hasPayload {
		switchValue += ".tag"
	}
	fmt.Fprintf(out, "  switch (%s) {\n", switchValue)
	for _, arm := range function.Match.Arms {
		block, known := blocks[arm.BlockID]
		if !known {
			return fmt.Errorf("arm %q references unknown block %q", arm.ID, arm.BlockID)
		}
		pattern, known := scrutineeBranchType.bySource[arm.Pattern]
		if !known {
			return fmt.Errorf("arm %q names unknown alternative %q", arm.ID, arm.Pattern)
		}
		fmt.Fprintf(out, "    case %s: {\n", pattern)
		declared := make(map[string]bool, len(declaredPrefix))
		for placeID, isDeclared := range declaredPrefix {
			declared[placeID] = isDeclared
		}
		if arm.ValuePlaceID != "" {
			if _, exists := places[arm.ValuePlaceID]; !exists {
				return fmt.Errorf("arm %q references unknown value place %q", arm.ID, arm.ValuePlaceID)
			}
			if declared[arm.ValuePlaceID] {
				return fmt.Errorf("arm %q value place %q was already declared", arm.ID, arm.ValuePlaceID)
			}
			valueName, exists := returnBranchType.bySource[arm.Value]
			if !exists {
				return fmt.Errorf("arm %q names unknown return alternative %q", arm.ID, arm.Value)
			}
			fmt.Fprintf(out, "      %s %s = %s; /* selected arm value */\n", returnBranchType.typeName, locals[arm.ValuePlaceID], valueName)
			declared[arm.ValuePlaceID] = true
		}
		for _, operationID := range block.OperationIDs {
			operation, known := operations[operationID]
			if !known {
				return fmt.Errorf("block references unknown operation %q", operationID)
			}
			if err := emitProgramBranchOperation(out, function, operation, parameterBranchType, returnBranchType, locals, places, declared, lookup, childTableNames); err != nil {
				return err
			}
		}
		out.WriteString("    }\n")
	}
	out.WriteString("  }\n  abort();\n}\n\n")
	return nil
}

func emitProgramBranchOperation(out *strings.Builder, function core.Function, operation core.LinearOperation, parameterBranchType, returnBranchType programBranchType, locals map[string]string, places map[string]core.Place, declared map[string]bool, lookup *emitCallLookup, childTableNames map[string]string) error {
	if operation.Kind != core.OpConst {
		if _, known := places[operation.SourceID]; !known {
			return fmt.Errorf("operation %q has invalid source", operation.ID)
		}
	}
	switch operation.Kind {
	case core.OpConst:
		target, exists := places[operation.TargetID]
		if !exists || declared[operation.TargetID] {
			return fmt.Errorf("operation %q has invalid target", operation.ID)
		}
		fmt.Fprintf(out, "      uint64_t %s = UINT64_C(%s); /* constant: %s */\n      (void)%s;\n", locals[target.ID], operation.ConstU64, operation.ID, locals[target.ID])
		declared[operation.TargetID] = true
	case core.OpCopy, core.OpMove, core.OpBorrowShared, core.OpBorrowExclusive:
		if _, exists := places[operation.TargetID]; !exists || declared[operation.TargetID] {
			return fmt.Errorf("operation %q has invalid target", operation.ID)
		}
		label, eventKind := "copy", "value.copied"
		if operation.Kind == core.OpMove {
			label, eventKind = "authority transfer", "value.transferred"
		} else if operation.Kind == core.OpBorrowShared {
			label, eventKind = "shared borrow representation", "value.borrowed"
		} else if operation.Kind == core.OpBorrowExclusive {
			label, eventKind = "exclusive borrow representation", "value.borrowed_exclusive"
		}
		valueType := programBranchTypeForTypeID(function, operation.TypeID, parameterBranchType, returnBranchType)
		fmt.Fprintf(out, "      %s %s = %s; /* %s: %s */\n      (void)%s;\n", valueType.typeName, locals[operation.TargetID], locals[operation.SourceID], label, operation.ID, locals[operation.TargetID])
		fmt.Fprintf(out, "      if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote(eventKind), strconv.Quote(operation.ID+":event"), strconv.Quote(function.ID), strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID))
		declared[operation.TargetID] = true
	case core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64:
		target, exists := places[operation.TargetID]
		if !exists || declared[operation.TargetID] {
			return fmt.Errorf("operation %q has invalid target", operation.ID)
		}
		switch operation.Kind {
		case core.OpBitXorU64:
			fmt.Fprintf(out, "      uint64_t %s = (uint64_t)(%s ^ %s); /* pure scalar: %s */\n", locals[target.ID], locals[operation.SourceID], locals[operation.RightID], operation.ID)
		case core.OpBitAndU64:
			fmt.Fprintf(out, "      uint64_t %s = (uint64_t)(%s & %s); /* pure scalar: %s */\n", locals[target.ID], locals[operation.SourceID], locals[operation.RightID], operation.ID)
		case core.OpBitOrU64:
			fmt.Fprintf(out, "      uint64_t %s = (uint64_t)(%s | %s); /* pure scalar: %s */\n", locals[target.ID], locals[operation.SourceID], locals[operation.RightID], operation.ID)
		case core.OpShiftLeftU64:
			fmt.Fprintf(out, "      uint64_t %s = (uint64_t)((unsigned long long)%s << %s); /* pure scalar: %s */\n", locals[target.ID], locals[operation.SourceID], operation.ConstU64, operation.ID)
		case core.OpShiftRightU64:
			fmt.Fprintf(out, "      uint64_t %s = (uint64_t)((unsigned long long)%s >> %s); /* pure scalar: %s */\n", locals[target.ID], locals[operation.SourceID], operation.ConstU64, operation.ID)
		}
		declared[operation.TargetID] = true
	case core.OpReturn:
		returnValue := locals[operation.SourceID]
		fmt.Fprintf(out, "      if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n      return %s;\n", strconv.Quote("function.returned"), strconv.Quote(operation.ID+":event:returned"), strconv.Quote(function.ID), strconv.Quote(operation.SourceID), strconv.Quote(operation.TypeID), returnValue)
	case core.OpCall:
		if _, exists := places[operation.TargetID]; !exists || declared[operation.TargetID] {
			return fmt.Errorf("operation %q has invalid target", operation.ID)
		}
		calleeName, calleeTypeName, ok := lookup.resolve(operation.CalleeID)
		if !ok {
			return fmt.Errorf("operation %q: call to unresolved callee %q", operation.ID, operation.CalleeID)
		}
		childTable, ok := childTableNames[operation.ID]
		if !ok {
			return fmt.Errorf("operation %q has no invocation child table", operation.ID)
		}
		fmt.Fprintf(out, "      if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n", strconv.Quote("function.called"), strconv.Quote(operation.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID), strconv.Quote(operation.CalleeID))
		emitProgramCall(out, calleeTypeName, locals[operation.TargetID], calleeName, locals[operation.SourceID], childTable+"[invocation_index]", lookup.takesPointer(operation.CalleeID), operation)
		declared[operation.TargetID] = true
	case core.OpDestructurePayload:
		target, exists := places[operation.PayloadTargetID]
		if !exists || declared[operation.PayloadTargetID] {
			return fmt.Errorf("operation %q has invalid payload target", operation.ID)
		}
		alternative, err := branchPayloadAlternative(parameterBranchType, operation)
		if err != nil {
			return err
		}
		field, ok := parameterBranchType.fields[alternative]
		if !ok {
			return fmt.Errorf("operation %q: no checker-derived field for alternative %q", operation.ID, alternative)
		}
		fmt.Fprintf(out, "      %s %s = %s.%s; /* payload destructure: %s */\n      (void)%s;\n", field.cType, locals[target.ID], locals[operation.SourceID], field.name, operation.ID, locals[target.ID])
		fmt.Fprintf(out, "      if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote("value.payload_destructured"), strconv.Quote(operation.ID+":event"), strconv.Quote(function.ID), strconv.Quote(operation.SourceID), strconv.Quote(operation.PayloadTargetID), strconv.Quote(operation.TypeID))
		declared[operation.PayloadTargetID] = true
	case core.OpConstructPayload:
		target, exists := places[operation.TargetID]
		if !exists || declared[operation.TargetID] {
			return fmt.Errorf("operation %q has invalid target", operation.ID)
		}
		alternative, err := branchPayloadAlternative(parameterBranchType, operation)
		if err != nil {
			return err
		}
		field, ok := parameterBranchType.fields[alternative]
		if !ok {
			return fmt.Errorf("operation %q: no checker-derived field for alternative %q", operation.ID, alternative)
		}
		tag, ok := parameterBranchType.bySource[alternative]
		if !ok {
			return fmt.Errorf("operation %q: unknown alternative %q", operation.ID, alternative)
		}
		fmt.Fprintf(out, "      %s %s = {0}; /* payload construct: %s */\n      %s.tag = %s;\n", parameterBranchType.typeName, locals[target.ID], operation.ID, locals[target.ID], tag)
		if payloadSlotSwapForTest {
			// Keep D-12-38's test-only mutation seam on the whole-program
			// emitter path.  Leaving it only in emitBranchOperations made the
			// quality control silently inject nothing after Phase 16 routed
			// admitted branch programs through emitProgram.
			wrongField, wrongType, swapped := programWrongPayloadSlot(parameterBranchType, alternative)
			if swapped {
				payloadSlotSwapInjectedWriteCount++
				sourceType := payloadCTypeName(operation.PayloadType)
				switch {
				case wrongType == sourceType:
					fmt.Fprintf(out, "      %s.%s = %s; /* D-12-38 mutation: wrong-slot write */\n", locals[target.ID], wrongField, locals[operation.SourceID])
				case wrongType == "SCHWAY_BUFFER":
					fmt.Fprintf(out, "      %s.%s = (SCHWAY_BUFFER){{%s}, 1u}; /* D-12-38 mutation: wrong-slot write, widened */\n", locals[target.ID], wrongField, locals[operation.SourceID])
				default:
					fmt.Fprintf(out, "      %s.%s = %s.bytes[0]; /* D-12-38 mutation: wrong-slot write, truncated */\n", locals[target.ID], wrongField, locals[operation.SourceID])
				}
			} else {
				fmt.Fprintf(out, "      %s.%s = %s;\n", locals[target.ID], field.name, locals[operation.SourceID])
			}
		} else {
			fmt.Fprintf(out, "      %s.%s = %s;\n", locals[target.ID], field.name, locals[operation.SourceID])
		}
		fmt.Fprintf(out, "      (void)%s;\n", locals[target.ID])
		fmt.Fprintf(out, "      if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote("value.payload_constructed"), strconv.Quote(operation.ID+":event"), strconv.Quote(function.ID), strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID))
		declared[operation.TargetID] = true
	case core.OpDefect:
		emitProgramDefectTerminal(out, function, operation)
		fmt.Fprintf(out, "      schway_defect(%s);\n", strconv.Quote(operation.Reason))
	case core.OpForeignCall, core.OpFail:
		return fmt.Errorf("operation %q: unsupported branch operation kind %q in whole-program native emission", operation.ID, operation.Kind)
	default:
		return fmt.Errorf("operation %q has unknown kind %q", operation.ID, operation.Kind)
	}
	return nil
}

func programBranchTypeForTypeID(function core.Function, typeID string, parameterType, returnType programBranchType) programBranchType {
	for _, fact := range function.Linear.Types {
		if fact.ID == typeID && fact.Shape.Constructor == function.ReturnType {
			return returnType
		}
	}
	return parameterType
}

func branchPayloadAlternative(branchType programBranchType, operation core.LinearOperation) (string, error) {
	alternative, err := core.AlternativeNameForPayloadType(branchType.dataType, operation.PayloadType)
	if err != nil {
		return "", fmt.Errorf("operation %q: %w", operation.ID, err)
	}
	return alternative, nil
}

// programWrongPayloadSlot finds a different payload-bearing alternative for
// D-12-38's test-only wrong-slot mutation.  It deliberately derives the
// target from the same checker-derived branch type that emission uses.
func programWrongPayloadSlot(branchType programBranchType, alternative string) (field, cType string, ok bool) {
	for _, detail := range branchType.dataType.AlternativeDetails {
		if detail.Name == alternative || detail.PayloadType == "" {
			continue
		}
		if candidate, exists := branchType.fields[detail.Name]; exists {
			return candidate.name, candidate.cType, true
		}
	}
	return "", "", false
}

// emitProgramDefectTerminal writes the schema-2 document before the only
// generated _Noreturn helper aborts. The common buffered event representation
// intentionally has no Output member, so the defect's reason-bearing event is
// appended directly instead of broadening every ordinary event's ABI.
func emitProgramDefectTerminal(out *strings.Builder, function core.Function, operation core.LinearOperation) {
	out.WriteString("      if (!schway_write_literal(\"{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"outcome\\\":{\\\"kind\\\":\\\"defect\\\",\\\"value\\\":\\\"\\\"},\\\"events\\\":[\")) abort();\n")
	out.WriteString("      if (!schway_write_events()) abort();\n")
	out.WriteString("      if (schway_event_count != 0u && !schway_write_bytes(\",\", 1u)) abort();\n")
	out.WriteString("      if (!schway_write_literal(\"{\\\"schema\\\":\\\"lang.execution/2\\\",\\\"id\\\":\")) abort();\n")
	fmt.Fprintf(out, "      if (!schway_write_json_string(%s)) abort();\n", strconv.Quote(operation.ID+":event:defected"))
	out.WriteString("      if (!schway_write_literal(\",\\\"kind\\\":\\\"function.defected\\\",\\\"function_id\\\":\")) abort();\n")
	fmt.Fprintf(out, "      if (!schway_write_json_string(%s)) abort();\n", strconv.Quote(function.ID))
	out.WriteString("      if (!schway_write_literal(\",\\\"output\\\":\")) abort();\n")
	emitProgramDefectReasonJSON(out, operation.Reason)
	out.WriteString("      if (!schway_write_literal(\",\\\"source_place\\\":\")) abort();\n")
	fmt.Fprintf(out, "      if (!schway_write_json_string(%s)) abort();\n", strconv.Quote(operation.SourceID))
	out.WriteString("      if (!schway_write_literal(\",\\\"type_id\\\":\")) abort();\n")
	fmt.Fprintf(out, "      if (!schway_write_json_string(%s)) abort();\n", strconv.Quote(operation.TypeID))
	out.WriteString("      if (!schway_write_literal(\",\\\"invocation\\\":\")) abort();\n")
	out.WriteString("      if (!schway_write_json_string(schway_invocations[invocation_index])) abort();\n")
	out.WriteString("      if (!schway_write_literal(\"}],\\\"live_resources\\\":\")) abort();\n")
	out.WriteString("      if (!schway_write_live_resources()) abort();\n")
	out.WriteString("      if (!schway_write_literal(\"}\\n\")) abort();\n")
	// stdout is fully buffered when the native runner captures a pipe, and the
	// next operation aborts the process. Flush the complete terminal record now
	// so defect evidence cannot be lost in libc's buffer.
	out.WriteString("      if (fflush(stdout) != 0) abort();\n")
}

// emitProgramDefectReasonJSON keeps the common printable-ASCII path identical
// to the existing C string writer. Other valid UTF-8 reasons are JSON-escaped
// at generation time and emitted as counted bytes, avoiding C hex-escape
// greediness and NUL-terminated runtime string handling.
func emitProgramDefectReasonJSON(out *strings.Builder, reason string) {
	if phase371PrintableASCII(reason) {
		fmt.Fprintf(out, "      if (!schway_write_json_string(%s)) abort();\n", strconv.Quote(reason))
		return
	}
	encoded, _ := json.Marshal(reason) // Core admission guarantees valid UTF-8.
	out.WriteString("      { static const unsigned char schway_defect_reason_json_bytes[] = {")
	emitProgramByteConstants(out, encoded)
	out.WriteString("}; if (!schway_write_bytes((const char *)schway_defect_reason_json_bytes, sizeof schway_defect_reason_json_bytes)) abort(); }\n")
}

func phase371PrintableASCII(text string) bool {
	for _, value := range []byte(text) {
		if value < 0x20 || value > 0x7e {
			return false
		}
	}
	return true
}

func emitProgramByteConstants(out *strings.Builder, data []byte) {
	for index, value := range data {
		if index > 0 {
			out.WriteString(", ")
		}
		fmt.Fprintf(out, "0x%02xu", value)
	}
}

// emitProgramFunction writes ONE function's own C definition: its own
// fresh, per-function cNames (D-11-08: seeded with the reserved list plus
// every globally allocated name) locals allocator, its straight-line
// operations, and a bare C `return` -- never the whole-TU
// lang.execution/1 JSON tail emitLinear's own single-function path writes,
// since that tail belongs to `main` alone in the multi-function assembler
// (a non-entry callee's own return value is consumed by its caller's own
// OpCall, never written to stdout directly; the entry function's own
// return value is written to stdout exactly once, by `main`, after it
// returns).
func emitProgramFunction(out *strings.Builder, function core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string, lookup *emitCallLookup, childTableNames map[string]string, pointerABI pointerABIFact, shell programEntryShell, productCTypes map[string]string, productCFields map[string]map[string]string, productWork *core.ProductWorkMeter) error {
	if hasScalarOperations(function) {
		if productCTypes[function.ReturnType] == "" {
			return emitProgramScalarFunction(out, function, parameterTypeName, returnTypeName, functionName, shell, nil, nil, false, productCTypes, productCFields, productWork)
		}
		// Branch-free owner-product bodies can contain scalar byte operations
		// while remaining on the established straight-line product emitter.
		// Only product-returning CFGs enter the new post-loop-tail route.
		if function.Linear != nil && len(function.Linear.Blocks) > 0 {
			if !programScalarProductTail(function, productCTypes) {
				return fmt.Errorf("function %q: unsupported scalar product tail", function.ID)
			}
			return emitProgramScalarFunction(out, function, parameterTypeName, returnTypeName, functionName, shell, nil, nil, false, productCTypes, productCFields, productWork)
		}
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, ok := places[function.Parameter.ID]
	if !ok {
		return fmt.Errorf("function %q: linear parameter place is absent", function.ID)
	}

	reserved := make([]string, 0, len(linearFixedNames)+len(globalNames))
	reserved = append(reserved, linearFixedNames...)
	reserved = append(reserved, globalNames...)
	names := newCNames(reserved...)

	locals := make(map[string]string, len(function.Linear.Places))
	locals[parameter.ID] = names.allocate(cLocal(parameter.Name), "place", 0)
	for index, place := range function.Linear.Places {
		if place.ID == parameter.ID {
			continue
		}
		locals[place.ID] = names.allocate(cLocal(place.Name), "place", index)
	}

	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, locals[parameter.ID])
	// Leaf functions do not consult a child table, but every internal
	// function still receives the occurrence index. Keep generated C clean
	// under -Werror while preserving the uniform ABI.
	out.WriteString("  (void)invocation_index;\n")
	for _, operation := range function.Linear.Operations {
		if operation.Kind == core.OpConst {
			fmt.Fprintf(out, "  (void)%s;\n", locals[parameter.ID])
			break
		}
	}
	declared := map[string]bool{parameter.ID: true}
	returned := false
	for _, operation := range function.Linear.Operations {
		var source core.Place
		if operation.Kind != core.OpConst && operation.Kind != core.OpConstructProduct && operation.Kind != core.OpWriteNewline && operation.Kind != core.OpWriteText && !(operation.Kind == core.OpReturn && function.ReturnType == "Unit") {
			var sourceKnown bool
			source, sourceKnown = places[operation.SourceID]
			if !sourceKnown {
				return fmt.Errorf("operation %q has invalid source", operation.ID)
			}
		}
		switch operation.Kind {
		case core.OpWriteU64:
			if shell == programApplicationShell {
				fmt.Fprintf(out, "  if (!schway_write_u64_plain(%s)) schway_application_output_failure();\n", locals[source.ID])
			}
		case core.OpWriteNewline:
			if shell == programApplicationShell {
				out.WriteString("  if (!schway_write_literal(\"\\n\")) schway_application_output_failure();\n")
			}
		case core.OpWriteText:
			if shell == programApplicationShell {
				emitProgramTextWrite(out, operation)
			}
		case core.OpBytesLen:
			target, exists := places[operation.TargetID]
			if !exists || declared[operation.TargetID] {
				return fmt.Errorf("operation %q has invalid byte-length target", operation.ID)
			}
			fmt.Fprintf(out, "  uint64_t %s = %s.length; /* byte length: %s */\n  (void)%s;\n", locals[target.ID], locals[source.ID], operation.ID, locals[target.ID])
			declared[target.ID] = true
		case core.OpConst:
			target, exists := places[operation.TargetID]
			if !exists || declared[operation.TargetID] {
				return fmt.Errorf("operation %q has invalid target", operation.ID)
			}
			fmt.Fprintf(out, "  uint64_t %s = UINT64_C(%s); /* constant: %s */\n  (void)%s;\n", locals[target.ID], operation.ConstU64, operation.ID, locals[target.ID])
			declared[target.ID] = true
		case core.OpCopy, core.OpMove, core.OpBorrowShared, core.OpBorrowExclusive:
			target, exists := places[operation.TargetID]
			if !exists || declared[operation.TargetID] {
				return fmt.Errorf("operation %q has invalid target", operation.ID)
			}
			label := "copy"
			marker := ""
			if operation.Kind == core.OpMove {
				label = "authority transfer"
				marker = " /* schway:mutation-site */"
			} else if operation.Kind == core.OpBorrowShared {
				label = "shared borrow representation"
			} else if operation.Kind == core.OpBorrowExclusive {
				label = "exclusive borrow representation"
			}
			valueTypeName := cTypeForProductPlace(function.Linear, target.TypeID, parameterTypeName, productCTypes)
			sourceValue := locals[source.ID]
			if pointerABI.PointerParameter {
				valueTypeName = pointerABI.ValueCType
				if (operation.Kind == core.OpBorrowShared || operation.Kind == core.OpBorrowExclusive) && operation.SourceID == function.Parameter.ID {
					sourceValue = "*" + sourceValue
				}
			}
			fmt.Fprintf(out, "  %s %s = %s; /* %s: %s */%s\n", valueTypeName, locals[target.ID], sourceValue, label, operation.ID, marker)
			fmt.Fprintf(out, "  (void)%s;\n", locals[target.ID])
			eventKind := "value.copied"
			if operation.Kind == core.OpMove {
				eventKind = "value.transferred"
			} else if operation.Kind == core.OpBorrowShared {
				eventKind = "value.borrowed"
			} else if operation.Kind == core.OpBorrowExclusive {
				eventKind = "value.borrowed_exclusive"
			}
			fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n",
				strconv.Quote(eventKind), strconv.Quote(operation.ID+":event"), strconv.Quote(function.ID),
				strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID))
			declared[operation.TargetID] = true
		case core.OpConstructProduct:
			if productWork != nil && (!productWork.Observe(1) || !productWork.Observe(len(operation.ProductFields))) {
				return fmt.Errorf("cgen.product_limit: product construction emission exceeds the charged-work bound")
			}
			target, exists := places[operation.TargetID]
			productCType, knownProduct := productCTypes[operation.ProductID]
			fields := productCFields[operation.ProductID]
			if !exists || !knownProduct || declared[operation.TargetID] {
				return fmt.Errorf("operation %q has invalid product target", operation.ID)
			}
			fmt.Fprintf(out, "  %s %s = {0}; /* product construct: %s */\n", productCType, locals[target.ID], operation.ID)
			for _, field := range operation.ProductFields {
				fieldName, knownField := fields[field.Name]
				if !knownField {
					return fmt.Errorf("operation %q has unknown product field %q", operation.ID, field.Name)
				}
				fmt.Fprintf(out, "  %s.%s = %s;\n", locals[target.ID], fieldName, locals[field.PlaceID])
			}
			fmt.Fprintf(out, "  (void)%s;\n", locals[target.ID])
			fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, NULL, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote("value.product_constructed"), strconv.Quote(operation.ID+":event"), strconv.Quote(function.ID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID))
			declared[operation.TargetID] = true
		case core.OpProjectProduct:
			if productWork != nil && !productWork.Observe(1) {
				return fmt.Errorf("cgen.product_limit: product projection emission exceeds the charged-work bound")
			}
			target, exists := places[operation.TargetID]
			fieldName, knownField := productCFields[operation.ProductID][operation.ProductField]
			if !exists || !knownField || declared[operation.TargetID] {
				return fmt.Errorf("operation %q has invalid product projection", operation.ID)
			}
			fmt.Fprintf(out, "  uint64_t %s = %s.%s; /* product projection: %s */\n  (void)%s;\n", locals[target.ID], locals[operation.SourceID], fieldName, operation.ID, locals[target.ID])
			fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote("value.product_projected"), strconv.Quote(operation.ID+":event"), strconv.Quote(function.ID), strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID))
			declared[operation.TargetID] = true
		case core.OpCall:
			target, exists := places[operation.TargetID]
			if !exists || declared[operation.TargetID] {
				return fmt.Errorf("operation %q has invalid target", operation.ID)
			}
			calleeName, calleeTypeName, ok := lookup.resolve(operation.CalleeID)
			if !ok {
				return fmt.Errorf("operation %q: call to unresolved callee %q", operation.ID, operation.CalleeID)
			}
			childTable, ok := childTableNames[operation.ID]
			if !ok {
				return fmt.Errorf("operation %q has no invocation child table", operation.ID)
			}
			fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
				strconv.Quote("function.called"), strconv.Quote(operation.ID+":event:called"), strconv.Quote(function.ID),
				strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID), strconv.Quote(operation.CalleeID))
			emitProgramCall(out, calleeTypeName, locals[target.ID], calleeName, locals[source.ID], childTable+"[invocation_index]", lookup.takesPointer(operation.CalleeID), operation)
			declared[operation.TargetID] = true
		case core.OpReturn:
			// Unlike emitLinear's single-function OpReturn arm, this never
			// writes the lang.execution/1 JSON tail: that belongs to
			// `main` alone (emitProgram), written exactly once after the
			// resolved entry function returns. A callee's own event is
			// still recorded here, attributed to ITS OWN function ID
			// (interp.terminalOutcome's identical rule, D-10-32), so the
			// caller's own events and the callee's own function.returned
			// event both land in the shared events buffer in execution
			// order regardless of call depth.
			sourcePlace := "NULL"
			if operation.SourceID != "" {
				sourcePlace = strconv.Quote(operation.SourceID)
			}
			fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort(); /* returned place: %s */\n",
				strconv.Quote("function.returned"), strconv.Quote(operation.ID+":event:returned"), strconv.Quote(function.ID),
				sourcePlace, strconv.Quote(operation.TypeID), operation.ID)
			if function.ReturnType == "Unit" {
				out.WriteString("  return;\n")
			} else {
				fmt.Fprintf(out, "  return %s;\n", locals[source.ID])
			}
			returned = true
		default:
			return fmt.Errorf("operation %q has unknown kind %q", operation.ID, operation.Kind)
		}
	}
	if !returned {
		return fmt.Errorf("function %q: linear body has no return operation", function.ID)
	}
	out.WriteString("}\n\n")
	return nil
}

func cTypeForProductPlace(linear *core.LinearBody, typeID, fallback string, products map[string]string) string {
	for _, fact := range linear.Types {
		if fact.ID != typeID {
			continue
		}
		if fact.Shape.Constructor == "U64" {
			return "uint64_t"
		}
		if fact.Shape.Constructor == "Bool" {
			return "int"
		}
		if product, ok := products[fact.Shape.Constructor]; ok {
			return product
		}
		return fallback
	}
	return fallback
}

// hasScalarOperations classifies a function as a scalar CFG body. Besides the
// operation-kind loop below, a structural clause admits branch-free scalar
// bodies (Const, Copy, Return and the write operations) that carry blocks and
// no ownership, foreign or loan facts (D-27.2-04). The peer classifiers
// corevalidate.hasScalarCFG and originvalidate.originHasScalarCFG keep their
// own operation sets; the sets are deliberately copied, not shared (no shared
// package, D-27-07 copy-over-dep), so drift stays visible.
func hasScalarOperations(function core.Function) bool {
	if function.Linear == nil {
		return false
	}
	if isStraightLineScalarBody(function) {
		return true
	}
	for _, operation := range function.Linear.Operations {
		if operation.Kind == core.OpAddChecked || operation.Kind == core.OpLessU64 || operation.Kind == core.OpEqualU64 || operation.Kind == core.OpRemainderU64 || operation.Kind == core.OpBytesLen || operation.Kind == core.OpBytesAt || operation.Kind == core.OpScalarStore || operation.Kind == core.OpBranch || operation.Kind == core.OpBitXorU64 || operation.Kind == core.OpBitAndU64 || operation.Kind == core.OpBitOrU64 || operation.Kind == core.OpShiftLeftU64 || operation.Kind == core.OpShiftRightU64 {
			return true
		}
	}
	return false
}

// hasScalarValueCalls selects the additive dynamic invocation branch only
// when a checked OpCall crosses one of the four admitted U64/Bool signatures.
// Existing non-scalar call routes and programs without these calls keep their
// prior emitted text.
func hasScalarValueCalls(program core.Program) bool {
	byID := make(map[string]core.Function, len(program.Functions))
	for _, function := range program.Functions {
		byID[function.ID] = function
	}
	found := false
	for _, function := range program.Functions {
		linear := function.Linear
		if linear == nil {
			continue
		}
		for _, operation := range linear.Operations {
			if operation.Kind != core.OpCall {
				continue
			}
			callee, ok := byID[operation.CalleeID]
			if !ok || !isDynamicScalarFunctionBody(function, byID) || !isDynamicScalarCall(function, operation, callee) {
				// Legacy calls keep their established emitters, including the
				// owning wrapper's ByteView call. They must not disable dynamic
				// scalar calls in another, borrowed-view body in the same graph.
				continue
			}
			found = true
		}
	}
	return found
}

func isDynamicScalarCall(caller core.Function, operation core.LinearOperation, callee core.Function) bool {
	if (callee.Parameter.Type != "U64" && callee.Parameter.Type != "Bool") || (callee.ReturnType != "U64" && callee.ReturnType != "Bool") {
		return false
	}
	places := make(map[string]core.Place, len(caller.Linear.Places))
	for _, place := range caller.Linear.Places {
		places[place.ID] = place
	}
	source, sourceOK := places[operation.SourceID]
	target, targetOK := places[operation.TargetID]
	if !sourceOK || !targetOK || source.TypeID == "" || target.TypeID == "" || target.TypeID != operation.TypeID {
		return false
	}
	return placesTypeName(caller.Linear, source.TypeID) == callee.Parameter.Type && placesTypeName(caller.Linear, target.TypeID) == callee.ReturnType
}

// isDynamicScalarFunctionBody is the checked-core shape admitted by the
// additive scalar call emitter. In particular, a U64 signature alone does
// not move ownership, foreign, or other legacy call bodies onto this branch.
func isDynamicScalarFunctionBody(function core.Function, byID map[string]core.Function) bool {
	linear := function.Linear
	if function.Match != nil || linear == nil || len(linear.Blocks) == 0 || function.ForeignContract != nil || len(linear.LoanEndpoints) != 0 {
		return false
	}
	byteViewCaller := function.Parameter.Type == "ByteView" && (function.ReturnType == "U64" || function.ReturnType == "Unit")
	unusedByteCaller := function.Parameter.Type == "Byte" && function.ReturnType == "U64"
	if (function.Parameter.Type != "U64" && function.Parameter.Type != "Bool" && !byteViewCaller && !unusedByteCaller) ||
		(function.ReturnType != "U64" && function.ReturnType != "Bool" && !((function.Parameter.Type == "U64" || byteViewCaller) && function.ReturnType == "Unit")) {
		return false
	}
	for _, place := range linear.Places {
		if byteViewCaller && place.ID == function.Parameter.ID && placesTypeName(linear, place.TypeID) == "ByteView" {
			continue
		}
		if unusedByteCaller && place.ID == function.Parameter.ID && placesTypeName(linear, place.TypeID) == "Byte" {
			continue
		}
		if name := placesTypeName(linear, place.TypeID); name != "U64" && name != "Bool" {
			return false
		}
	}
	for _, operation := range linear.Operations {
		if unusedByteCaller {
			// This existing entry bridge may feed a helper only from scalar
			// expressions; it must never read or overwrite its Byte formal.
			for _, reference := range []string{operation.SourceID, operation.RightID, operation.TargetID, operation.StoreTargetID, operation.ErrTargetID, operation.PayloadTargetID} {
				if reference == function.Parameter.ID {
					return false
				}
			}
		}
		switch operation.Kind {
		case core.OpConst, core.OpCopy, core.OpAddChecked, core.OpLessU64, core.OpEqualU64,
			core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64,
			core.OpBytesLen, core.OpBytesAt,
			core.OpRemainderU64, core.OpScalarStore, core.OpBranch, core.OpWriteU64, core.OpWriteNewline,
			core.OpWriteText, core.OpReturn, core.OpDefect:
		case core.OpCall:
			callee, ok := byID[operation.CalleeID]
			if !ok || !isDynamicScalarCall(function, operation, callee) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func isStraightLineScalarBody(function core.Function) bool {
	linear := function.Linear
	if function.Match != nil || len(linear.Blocks) == 0 || function.ForeignContract != nil || len(linear.LoanEndpoints) != 0 {
		return false
	}
	if (function.Parameter.Type != "U64" && function.Parameter.Type != "Bool") ||
		(function.ReturnType != "U64" && function.ReturnType != "Bool" && !(function.Parameter.Type == "U64" && function.ReturnType == "Unit")) {
		return false
	}
	for _, place := range linear.Places {
		if name := placesTypeName(linear, place.TypeID); name != "U64" && name != "Bool" {
			return false
		}
	}
	for _, operation := range linear.Operations {
		switch operation.Kind {
		case core.OpConst, core.OpCopy, core.OpReturn, core.OpWriteU64, core.OpWriteNewline, core.OpWriteText,
			core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64:
		default:
			return false
		}
	}
	return true
}

func programScalarProductTail(function core.Function, productCTypes map[string]string) bool {
	linear := function.Linear
	if function.Match != nil || linear == nil || function.Parameter.Type != "ByteView" || productCTypes[function.ReturnType] == "" || len(linear.Blocks) == 0 || len(linear.Edges) == 0 {
		return false
	}
	types := make(map[string]string, len(linear.Types))
	places := make(map[string]core.Place, len(linear.Places))
	for _, fact := range linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	for _, place := range linear.Places {
		places[place.ID] = place
		constructor := types[place.TypeID]
		if constructor != "U64" && constructor != "Bool" && !(place.ID == function.Parameter.ID && constructor == "ByteView") && !(constructor == function.ReturnType && place.ID != function.Parameter.ID) {
			return false
		}
		if constructor == function.ReturnType && place.Mutable {
			return false
		}
	}
	operations := make(map[string]core.LinearOperation, len(linear.Operations))
	constructors := []core.LinearOperation{}
	for _, operation := range linear.Operations {
		operations[operation.ID] = operation
		switch operation.Kind {
		case core.OpConst, core.OpCopy, core.OpAddChecked, core.OpLessU64, core.OpEqualU64,
			core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64,
			core.OpBytesLen, core.OpBytesAt, core.OpScalarStore, core.OpBranch, core.OpReturn:
		case core.OpConstructProduct:
			constructors = append(constructors, operation)
		default:
			return false
		}
	}
	if len(constructors) != 1 {
		return false
	}
	construct := constructors[0]
	if construct.ProductID != function.ReturnType || types[construct.TypeID] != function.ReturnType || places[construct.TargetID].TypeID != construct.TypeID {
		return false
	}
	// The owning product-admission peer already checked the complete ordered
	// field-to-U64-place mapping. This shape selector only derives the CFG tail.
	operationBlock := map[string]string{}
	blocks := map[string]core.Block{}
	for _, block := range linear.Blocks {
		blocks[block.ID] = block
		for _, operationID := range block.OperationIDs {
			operationBlock[operationID] = block.ID
		}
	}
	tailID := operationBlock[construct.ID]
	tail := blocks[tailID]
	if tailID == "" || len(tail.OperationIDs) != 2 || tail.OperationIDs[0] != construct.ID || len(tail.Successors) != 0 {
		return false
	}
	returned := operations[tail.OperationIDs[1]]
	if returned.Kind != core.OpReturn || returned.SourceID != construct.TargetID || returned.TypeID != construct.TypeID {
		return false
	}
	var back core.Edge
	backCount := 0
	edgesByID := map[string]core.Edge{}
	adjacency := map[string][]core.Edge{}
	for _, edge := range linear.Edges {
		edgesByID[edge.ID] = edge
		adjacency[edge.FromBlockID] = append(adjacency[edge.FromBlockID], edge)
		if edge.Pattern == "back" {
			back, backCount = edge, backCount+1
		}
	}
	if backCount != 1 {
		return false
	}
	condition := blocks[back.ToBlockID]
	if len(condition.OperationIDs) == 0 {
		return false
	}
	branch := operations[condition.OperationIDs[len(condition.OperationIDs)-1]]
	trueEdge, trueOK := edgesByID[branch.TrueEdgeID]
	falseEdge, falseOK := edgesByID[branch.FalseEdgeID]
	if branch.Kind != core.OpBranch || !trueOK || !falseOK || trueEdge.FromBlockID != condition.ID || falseEdge.FromBlockID != condition.ID || trueEdge.Pattern != "true" || falseEdge.Pattern != "false" {
		return false
	}
	reaches := func(start, target, omitted string) bool {
		seen := map[string]bool{}
		queue := []string{start}
		for head := 0; head < len(queue) && len(seen) <= len(blocks); head++ {
			current := queue[head]
			if current == target {
				return true
			}
			if seen[current] {
				continue
			}
			seen[current] = true
			for _, edge := range adjacency[current] {
				if edge.ID != omitted && !seen[edge.ToBlockID] {
					queue = append(queue, edge.ToBlockID)
				}
			}
		}
		return false
	}
	entryID := ""
	for _, block := range linear.Blocks {
		if block.PointID == function.EntryPointID {
			entryID = block.ID
			break
		}
	}
	return entryID != "" && reaches(trueEdge.ToBlockID, back.FromBlockID, "") && reaches(falseEdge.ToBlockID, tailID, "") && !reaches(entryID, tailID, falseEdge.ID)
}

func hasCyclicScalarCopy(program core.Program) bool {
	for _, function := range program.Functions {
		linear := function.Linear
		if linear == nil || len(linear.Blocks) == 0 || len(linear.Edges) == 0 {
			continue
		}
		adjacency := make(map[string][]string, len(linear.Blocks))
		for _, edge := range linear.Edges {
			adjacency[edge.FromBlockID] = append(adjacency[edge.FromBlockID], edge.ToBlockID)
		}
		places := make(map[string]core.Place, len(linear.Places))
		for _, place := range linear.Places {
			places[place.ID] = place
		}
		types := make(map[string]string, len(linear.Types))
		for _, fact := range linear.Types {
			types[fact.ID] = fact.Shape.Constructor
		}
		operations := make(map[string]core.LinearOperation, len(linear.Operations))
		for _, operation := range linear.Operations {
			operations[operation.ID] = operation
		}
		for _, block := range linear.Blocks {
			cyclic := false
			for _, successor := range adjacency[block.ID] {
				if cfgBlockReachable(adjacency, successor, block.ID) {
					cyclic = true
					break
				}
			}
			if !cyclic {
				continue
			}
			for _, operationID := range block.OperationIDs {
				operation, ok := operations[operationID]
				if !ok || operation.Kind != core.OpCopy || operation.LoanID != "" || operation.TypeID == "" {
					continue
				}
				source, sourceOK := places[operation.SourceID]
				target, targetOK := places[operation.TargetID]
				if !sourceOK || !targetOK || source.TypeID != target.TypeID || source.TypeID != operation.TypeID {
					continue
				}
				shape := types[source.TypeID]
				if shape != "U64" && shape != "Bool" {
					continue
				}
				loanDerived := false
				for _, endpoint := range linear.LoanEndpoints {
					if endpoint.AfterOperationID == operation.ID {
						loanDerived = true
						break
					}
				}
				if !loanDerived {
					return true
				}
			}
		}
	}
	return false
}

func cfgBlockReachable(adjacency map[string][]string, from, target string) bool {
	queue := []string{from}
	visited := make(map[string]bool)
	for len(queue) > 0 {
		block := queue[0]
		queue = queue[1:]
		if block == target {
			return true
		}
		if visited[block] {
			continue
		}
		visited[block] = true
		queue = append(queue, adjacency[block]...)
	}
	return false
}

func emitProgramScalarFunction(out *strings.Builder, function core.Function, parameterTypeName, returnTypeName, functionName string, shell programEntryShell, lookup *emitCallLookup, childTableNames map[string]string, dynamicInvocationSupport bool, productCTypes map[string]string, productCFields map[string]map[string]string, productWork *core.ProductWorkMeter) error {
	places := make(map[string]core.Place, len(function.Linear.Places))
	locals := make(map[string]string, len(function.Linear.Places))
	for index, place := range function.Linear.Places {
		places[place.ID] = place
		locals[place.ID] = fmt.Sprintf("schway_scalar_%d", index)
	}
	parameter, ok := places[function.Parameter.ID]
	if !ok {
		return fmt.Errorf("function %q: scalar parameter place is absent", function.ID)
	}
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n  (void)invocation_index;\n", returnTypeName, functionName, parameterTypeName, locals[parameter.ID])
	dynamicCallNames := map[string]dynamicCallSiteNames{}
	if dynamicInvocationSupport {
		names := newCNames(linearFixedNames...)
		for _, local := range locals {
			names.used[local] = struct{}{}
		}
		for index, operation := range function.Linear.Operations {
			if operation.Kind != core.OpCall {
				continue
			}
			ordinal := names.allocate("schway_call_ordinal_"+strconv.Itoa(index), "call_ordinal", index)
			child := names.allocate("schway_child_invocation_"+strconv.Itoa(index), "child_invocation", index)
			dynamicCallNames[operation.ID] = dynamicCallSiteNames{ordinal: ordinal, child: child}
			fmt.Fprintf(out, "  uint64_t %s = 0u;\n  const char *%s = NULL;\n", ordinal, child)
		}
	}
	parameterRead := false
	for _, op := range function.Linear.Operations {
		if op.SourceID == parameter.ID || op.RightID == parameter.ID {
			parameterRead = true
			break
		}
	}
	if !parameterRead {
		fmt.Fprintf(out, "  (void)%s;\n", locals[parameter.ID])
	}
	for _, place := range function.Linear.Places {
		if place.ID == parameter.ID {
			continue
		}
		typeName := placesTypeName(function.Linear, place.TypeID)
		ctype := "uint64_t"
		if typeName == "Bool" {
			ctype = "int"
		} else if productType := productCTypes[typeName]; productType != "" {
			ctype = productType
		}
		initial := "0"
		if productCTypes[typeName] != "" {
			initial = "{0}"
		}
		fmt.Fprintf(out, "  %s %s = %s;\n  (void)%s;\n", ctype, locals[place.ID], initial, locals[place.ID])
	}
	label := func(id string) string {
		return "schway_block_" + strconv.Itoa(blockOrdinal(function.Linear.Blocks, id))
	}
	fmt.Fprintf(out, "  if (0) goto %s;\n", label(function.ID+":block:entry"))
	operations := make(map[string]core.LinearOperation, len(function.Linear.Operations))
	for _, op := range function.Linear.Operations {
		operations[op.ID] = op
	}
	for _, block := range function.Linear.Blocks {
		fmt.Fprintf(out, "%s:\n", label(block.ID))
		terminated := false
		for _, id := range block.OperationIDs {
			op := operations[id]
			switch op.Kind {
			case core.OpConst:
				fmt.Fprintf(out, "  %s = UINT64_C(%s);\n", locals[op.TargetID], op.ConstU64)
			case core.OpCopy:
				fmt.Fprintf(out, "  %s = %s;\n", locals[op.TargetID], locals[op.SourceID])
				fmt.Fprintf(out, "  if (!schway_record_event(\"value.copied\", %s, %s, %s, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n",
					strconv.Quote(op.ID+":event"), strconv.Quote(function.ID), strconv.Quote(op.SourceID), strconv.Quote(op.TargetID), strconv.Quote(op.TypeID))
			case core.OpAddChecked:
				fmt.Fprintf(out, "  if (UINT64_MAX - %s < %s) {\n", locals[op.SourceID], locals[op.RightID])
				if shell == programApplicationShell {
					emitProgramApplicationScalarFailure(out, "    ", "schway: "+execution.DefectReasonU64AddOverflow, dynamicInvocationSupport)
				} else {
					overflow := op
					overflow.Reason = execution.DefectReasonU64AddOverflow
					emitProgramDefectTerminal(out, function, overflow)
					out.WriteString("    exit(0);\n")
				}
				out.WriteString("  }\n")
				fmt.Fprintf(out, "  %s = %s + %s;\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpLessU64:
				fmt.Fprintf(out, "  %s = (%s < %s);\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpEqualU64:
				fmt.Fprintf(out, "  %s = (%s == %s);\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpBitXorU64:
				fmt.Fprintf(out, "  %s = (uint64_t)(%s ^ %s);\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpBitAndU64:
				fmt.Fprintf(out, "  %s = (uint64_t)(%s & %s);\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpBitOrU64:
				fmt.Fprintf(out, "  %s = (uint64_t)(%s | %s);\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpShiftLeftU64:
				fmt.Fprintf(out, "  %s = (uint64_t)((unsigned long long)%s << %s);\n", locals[op.TargetID], locals[op.SourceID], op.ConstU64)
			case core.OpShiftRightU64:
				fmt.Fprintf(out, "  %s = (uint64_t)((unsigned long long)%s >> %s);\n", locals[op.TargetID], locals[op.SourceID], op.ConstU64)
			case core.OpRemainderU64:
				fmt.Fprintf(out, "  if (%s == UINT64_C(0)) {\n", locals[op.RightID])
				if shell == programApplicationShell {
					emitProgramApplicationScalarFailure(out, "    ", "schway: "+execution.DefectReasonU64RemainderByZero, dynamicInvocationSupport)
				} else {
					defect := op
					defect.Reason = execution.DefectReasonU64RemainderByZero
					emitProgramDefectTerminal(out, function, defect)
					out.WriteString("    exit(0);\n")
				}
				out.WriteString("  }\n")
				fmt.Fprintf(out, "  %s = (%s %% %s);\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpBytesLen:
				fmt.Fprintf(out, "  %s = %s.length;\n", locals[op.TargetID], locals[op.SourceID])
			case core.OpBytesAt:
				// The bounds test is an ordinary if before the load in both
				// shells: never assert, never elided, even under a loop guard.
				fmt.Fprintf(out, "  if (%s >= %s.length) {\n", locals[op.RightID], locals[op.SourceID])
				if shell == programApplicationShell {
					emitProgramApplicationScalarFailure(out, "    ", "schway: "+execution.DefectReasonByteIndexOutOfBounds, dynamicInvocationSupport)
				} else {
					defect := op
					defect.Reason = execution.DefectReasonByteIndexOutOfBounds
					emitProgramDefectTerminal(out, function, defect)
					out.WriteString("    exit(0);\n")
				}
				out.WriteString("  }\n")
				fmt.Fprintf(out, "  %s = (uint64_t)%s.data[%s];\n", locals[op.TargetID], locals[op.SourceID], locals[op.RightID])
			case core.OpConstructProduct:
				if productWork != nil && (!productWork.Observe(1) || !productWork.Observe(len(op.ProductFields))) {
					return fmt.Errorf("cgen.product_limit: scalar product emission exceeds the charged-work bound")
				}
				productCType := productCTypes[op.ProductID]
				fields := productCFields[op.ProductID]
				if productCType == "" || op.TargetID == "" || places[op.TargetID].TypeID != op.TypeID || placesTypeName(function.Linear, op.TypeID) != op.ProductID {
					return fmt.Errorf("operation %q: invalid scalar product construction", op.ID)
				}
				fmt.Fprintf(out, "  %s = (%s){0}; /* product construct: %s */\n", locals[op.TargetID], productCType, op.ID)
				for _, field := range op.ProductFields {
					fieldName, exists := fields[field.Name]
					if !exists || placesTypeName(function.Linear, places[field.PlaceID].TypeID) != "U64" {
						return fmt.Errorf("operation %q: invalid scalar product field %q", op.ID, field.Name)
					}
					fmt.Fprintf(out, "  %s.%s = %s;\n", locals[op.TargetID], fieldName, locals[field.PlaceID])
				}
				fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, NULL, %s, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote("value.product_constructed"), strconv.Quote(op.ID+":event"), strconv.Quote(function.ID), strconv.Quote(op.TargetID), strconv.Quote(op.TypeID))
			case core.OpScalarStore:
				fmt.Fprintf(out, "  %s = %s;\n", locals[op.StoreTargetID], locals[op.SourceID])
			case core.OpCall:
				if !dynamicInvocationSupport || lookup == nil {
					return fmt.Errorf("operation %q: scalar call emission requires dynamic invocation support", op.ID)
				}
				target, exists := places[op.TargetID]
				if !exists {
					return fmt.Errorf("operation %q has invalid call target", op.ID)
				}
				calleeName, _, ok := lookup.resolve(op.CalleeID)
				if !ok {
					return fmt.Errorf("operation %q: call to unresolved callee %q", op.ID, op.CalleeID)
				}
				childTable, ok := childTableNames[op.ID]
				if !ok {
					return fmt.Errorf("operation %q has no invocation child table", op.ID)
				}
				callNames, ok := dynamicCallNames[op.ID]
				if !ok {
					return fmt.Errorf("operation %q has no activation-local invocation counter", op.ID)
				}
				emitProgramDynamicCall(out, "  ", function.ID, locals[target.ID], calleeName, locals[op.SourceID], childTable+"[invocation_index]", lookup.takesPointer(op.CalleeID), op, callNames)
			case core.OpBranch:
				var yes, no core.Edge
				for _, edge := range function.Linear.Edges {
					if edge.ID == op.TrueEdgeID {
						yes = edge
					}
					if edge.ID == op.FalseEdgeID {
						no = edge
					}
				}
				fmt.Fprintf(out, "  if (%s) goto %s; else goto %s;\n", locals[op.SourceID], label(yes.ToBlockID), label(no.ToBlockID))
				terminated = true
			case core.OpWriteU64:
				if shell == programApplicationShell {
					fmt.Fprintf(out, "  if (!schway_write_u64_plain(%s)) schway_application_output_failure();\n", locals[op.SourceID])
				}
			case core.OpWriteNewline:
				if shell == programApplicationShell {
					out.WriteString("  if (!schway_write_literal(\"\\n\")) schway_application_output_failure();\n")
				}
			case core.OpWriteText:
				if shell == programApplicationShell {
					emitProgramTextWrite(out, op)
				}
			case core.OpReturn:
				sourcePlace := "NULL"
				if op.SourceID != "" {
					sourcePlace = strconv.Quote(op.SourceID)
				}
				fmt.Fprintf(out, "  if (!schway_record_event(\"function.returned\", %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote(op.ID+":event:returned"), strconv.Quote(function.ID), sourcePlace, strconv.Quote(op.TypeID))
				if function.ReturnType == "Unit" {
					out.WriteString("  return;\n")
				} else {
					fmt.Fprintf(out, "  return %s;\n", locals[op.SourceID])
				}
				terminated = true
			case core.OpDefect:
				if shell == programApplicationShell {
					emitProgramApplicationScalarFailure(out, "  ", "schway app: "+op.Reason, dynamicInvocationSupport)
				} else {
					emitProgramDefectTerminal(out, function, op)
					out.WriteString("  exit(0);\n")
				}
				terminated = true
			default:
				return fmt.Errorf("operation %q has unsupported scalar kind %q", op.ID, op.Kind)
			}
		}
		if !terminated && len(block.Successors) == 1 {
			fmt.Fprintf(out, "  goto %s;\n", label(block.Successors[0]))
		}
	}
	out.WriteString("}\n\n")
	return nil
}

func emitProgramApplicationScalarFailure(out *strings.Builder, indent, message string, dynamicInvocationSupport bool) {
	if dynamicInvocationSupport {
		fmt.Fprintf(out, "%sif (!schway_capture_active) schway_write_capacity_capture();\n", indent)
	}
	if !phase371PrintableASCII(message) {
		messageBytes := []byte(message + "\n")
		fmt.Fprintf(out, "%s{ static const unsigned char schway_application_failure_bytes[] = {", indent)
		emitProgramByteConstants(out, messageBytes)
		fmt.Fprintf(out, "}; if (fwrite(schway_application_failure_bytes, 1u, sizeof schway_application_failure_bytes, stderr) != sizeof schway_application_failure_bytes) exit(74); }\n")
		fmt.Fprintf(out, "%sexit(65);\n", indent)
		return
	}
	fmt.Fprintf(out, "%sfputs(%s, stderr);\n%sexit(65);\n", indent, strconv.Quote(message+"\n"), indent)
}

// emitProgramTextWrite preserves every admitted byte, including NUL and
// non-ASCII bytes, by passing an unsigned-byte compound literal and its
// independently checked length to the counted application writer.
func emitProgramTextWrite(out *strings.Builder, operation core.LinearOperation) {
	out.WriteString("  if (!schway_write_bytes((const char *)(const unsigned char[]){")
	if len(operation.TextBytes) == 0 {
		out.WriteString("0u")
	} else {
		for index, value := range operation.TextBytes {
			if index > 0 {
				out.WriteString(", ")
			}
			fmt.Fprintf(out, "0x%02xu", value)
		}
	}
	fmt.Fprintf(out, "}, (size_t)UINT64_C(%d))) schway_application_output_failure();\n", operation.TextLength)
}

func placesTypeName(linear *core.LinearBody, typeID string) string {
	for _, fact := range linear.Types {
		if fact.ID == typeID {
			return fact.Shape.Constructor
		}
	}
	return ""
}

func blockOrdinal(blocks []core.Block, id string) int {
	for index, block := range blocks {
		if block.ID == id {
			return index
		}
	}
	return -1
}

type dynamicCallSiteNames struct {
	ordinal string
	child   string
}

func emitProgramDynamicCall(out *strings.Builder, indent, functionID, targetLocal, calleeName, argumentLocal, childTable string, pointerArgument bool, operation core.LinearOperation, names dynamicCallSiteNames) {
	if pointerArgument {
		argumentLocal = "&" + argumentLocal
	}
	fmt.Fprintf(out, "%sif (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
		indent, strconv.Quote("function.called"), strconv.Quote(operation.ID+":event:called"), strconv.Quote(functionID),
		strconv.Quote(operation.SourceID), strconv.Quote(operation.TargetID), strconv.Quote(operation.TypeID), strconv.Quote(operation.CalleeID))
	fmt.Fprintf(out, "%sif (!schway_reserve_invocation(schway_invocations[invocation_index], %s, &%s, &%s)) abort();\n",
		indent, strconv.Quote(escapeInvocationComponent(operation.ID)), names.ordinal, names.child)
	fmt.Fprintf(out, "%sschway_invocations[%s] = %s;\n", indent, childTable, names.child)
	fmt.Fprintf(out, "%s%s = %s(%s, %s); /* call: %s */\n", indent, targetLocal, calleeName, argumentLocal, childTable, operation.ID)
	fmt.Fprintf(out, "%s(void)%s;\n", indent, targetLocal)
}

func escapeInvocationComponent(value string) string {
	const hex = "0123456789ABCDEF"
	var escaped strings.Builder
	for _, b := range []byte(value) {
		if b == ':' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '.' || b == '_' || b == '~' {
			escaped.WriteByte(b)
			continue
		}
		escaped.WriteByte('%')
		escaped.WriteByte(hex[b>>4])
		escaped.WriteByte(hex[b&0x0f])
	}
	return escaped.String()
}

// hasFixtureOwnerFacts routes any function that borrows a Phase 29 fixture
// marker (the schway_fixture_bytes_ symbol prefix or the FixtureBytes type
// name) to the fixture validator, so a malformed candidate is refused there
// and never reaches a Phase 23-25 emitter.
func hasFixtureOwnerFacts(function core.Function) bool {
	if function.Linear == nil {
		return false
	}
	for _, operation := range function.Linear.Operations {
		contract := operation.Foreign
		if contract != nil && (strings.HasPrefix(contract.Symbol, "schway_fixture_bytes_") || contract.ParameterType == "FixtureBytes" || contract.ResultType == "FixtureBytes") {
			return true
		}
	}
	return false
}

// checkFixtureOwnerProgram reports whether the program is the Phase 29
// fixture-owner application. The conformance shell refuses it with a typed
// error: the fixture owner is lowered only by the application shell.
func checkFixtureOwnerProgram(program core.Program, entry core.Function, shell programEntryShell) (bool, error) {
	found := false
	for _, function := range program.Functions {
		if !hasFixtureOwnerFacts(function) {
			continue
		}
		if shell != programApplicationShell {
			return false, fmt.Errorf("cgen.fixture_owner_shell_unsupported: function %q is lowered only by the application shell", function.ID)
		}
		if found || function.ID != entry.ID {
			return false, fmt.Errorf("function %q: unsupported fixture-owner C shape", function.ID)
		}
		if err := validateFixtureOwnerFunction(function); err != nil {
			return false, err
		}
		found = true
	}
	return found, nil
}

// validateFixtureOwnerFunction pins the fixture main at the serializer
// boundary: acquire from the U64 parameter, a borrowed ByteView, one call
// consuming that view, the release naming that acquisition, and a return of
// the call result. Every contract is compared whole.
func validateFixtureOwnerFunction(function core.Function) error {
	fail := func(reason string) error {
		return fmt.Errorf("function %q: unsupported fixture-owner C shape: %s", function.ID, reason)
	}
	if function.Linear == nil || function.Parameter.Type != "U64" || function.ReturnType != "U64" || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 || len(function.Linear.Operations) != 5 {
		return fail("entry is not a five-operation U64-to-U64 body")
	}
	operations := function.Linear.Operations
	acquire, view, call, release, returned := operations[0], operations[1], operations[2], operations[3], operations[4]
	wantAcquire := core.ForeignOperationContract{
		Symbol: "schway_fixture_bytes_acquire", ABIType: "schway_fixture_bytes_acquire_fn", Mode: "acquire",
		ParameterType: "U64", ResultType: "FixtureBytes", Fails: "FixtureError",
		Allocator: "libc_malloc", Release: "schway_fixture_bytes_release", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantView := core.ForeignOperationContract{
		Symbol: "schway_fixture_bytes_view", ABIType: "schway_fixture_bytes_view_fn", Mode: "borrow",
		ParameterType: "FixtureBytes", ResultType: "ByteView", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantRelease := core.ForeignOperationContract{
		Symbol: "schway_fixture_bytes_release", ABIType: "schway_fixture_bytes_release_fn", Mode: "consume",
		ParameterType: "FixtureBytes", ResultType: "Unit", Allocator: "libc_malloc", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || *acquire.Foreign != wantAcquire {
		return fail("acquire contract does not match the fixture owner ABI")
	}
	if view.Kind != core.OpForeignCall || view.Foreign == nil || *view.Foreign != wantView {
		return fail("view contract does not match the fixture owner ABI")
	}
	if release.Kind != core.OpRelease || release.Foreign == nil || *release.Foreign != wantRelease {
		return fail("release contract does not match the fixture owner ABI")
	}
	if acquire.ID == "" || view.ID == "" || call.ID == "" || release.ID == "" || returned.ID == "" ||
		acquire.SourceID != function.Parameter.ID || acquire.TargetID == "" ||
		view.SourceID != acquire.TargetID || view.TargetID == "" ||
		call.Kind != core.OpCall || call.CalleeID == "" || call.SourceID != view.TargetID || call.TargetID == "" ||
		release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID ||
		returned.Kind != core.OpReturn || returned.SourceID != call.TargetID ||
		acquire.Allocator != wantAcquire.Allocator || release.Allocator != wantRelease.Allocator {
		return fail("operation sources, targets or order do not form the acquire-view-call-release-return path")
	}
	return nil
}

// hasFileBytesOwnerFacts routes any function that borrows a Phase 31 file-bytes
// marker (the plural schway_file_bytes_ symbol prefix or the FileBytes type
// name) to the file-bytes validator, so a malformed candidate is refused there
// and never reaches a Phase 23-25 or Phase 29 emitter.
func hasFileBytesOwnerFacts(function core.Function) bool {
	if function.Linear == nil {
		return false
	}
	for _, operation := range function.Linear.Operations {
		contract := operation.Foreign
		if contract != nil && (strings.HasPrefix(contract.Symbol, "schway_file_bytes_") || contract.ParameterType == "FileBytes" || contract.ResultType == "FileBytes") {
			return true
		}
	}
	return false
}

// checkFileBytesOwnerProgram reports whether the program is the Phase 31
// file-bytes application. The conformance shell refuses it with a typed error.
func checkFileBytesOwnerProgram(program core.Program, entry core.Function, shell programEntryShell) (bool, error) {
	return checkFileBytesOwnerProgramIndexed(program, entry, shell, fileBytesProductIndexForTest(program), nil)
}

func checkFileBytesOwnerProgramIndexed(program core.Program, entry core.Function, shell programEntryShell, productIndex cgenProductEmissionIndex, productWork *core.ProductWorkMeter) (bool, error) {
	found := false
	for _, function := range program.Functions {
		if !hasFileBytesOwnerFacts(function) {
			continue
		}
		if shell != programApplicationShell {
			return false, fmt.Errorf("cgen.file_bytes_owner_shell_unsupported: function %q is lowered only by the application shell", function.ID)
		}
		if found || function.ID != entry.ID {
			return false, fmt.Errorf("function %q: unsupported file-bytes owner C shape", function.ID)
		}
		if function.ReturnType == "Unit" {
			if err := validateFileBytesUnitOwnerProgram(program, function, productIndex, productWork); err != nil {
				return false, err
			}
			found = true
			continue
		}
		if err := validateFileBytesOwnerFunction(function); err != nil {
			return false, err
		}
		if err := validateFileBytesTrailingCallee(program, function, productIndex, productWork); err != nil {
			return false, err
		}
		found = true
	}
	return found, nil
}

func fileBytesProductIndexForTest(program core.Program) cgenProductEmissionIndex {
	index := cgenProductEmissionIndex{
		byID:     make(map[string]core.ProductType, len(program.ProductTypes)),
		fieldU64: make(map[string]map[string]bool, len(program.ProductTypes)),
		imports:  make(map[string]bool, len(program.TypeImports)),
	}
	for _, product := range program.ProductTypes {
		index.byID[product.ID] = product
		fields := make(map[string]bool, len(product.Fields))
		for _, field := range product.Fields {
			fields[field.Name] = field.Type == "U64"
		}
		index.fieldU64[product.ID] = fields
	}
	for _, imported := range program.TypeImports {
		index.imports[imported.From+"\x00"+imported.Module+"\x00"+imported.Name+"\x00"+imported.TypeID] = true
	}
	return index
}

// validateFileBytesOwnerFunction pins the file-bytes main at the serializer
// boundary: acquire from the PathToken parameter, a borrowed ByteView, one call
// consuming that view, the release naming that acquisition, an optional single
// trailing call over the call result, and a return of the last result. Every
// contract is compared whole.
func validateFileBytesOwnerFunction(function core.Function) error {
	if function.ReturnType == "Unit" {
		return validateFileBytesUnitOwnerFunction(function)
	}
	fail := func(reason string) error {
		return fmt.Errorf("function %q: unsupported file-bytes owner C shape: %s", function.ID, reason)
	}
	if function.Linear == nil || function.Parameter.Type != "PathToken" || function.ReturnType != "U64" || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 || (len(function.Linear.Operations) != 5 && len(function.Linear.Operations) != 6 && len(function.Linear.Operations) != 7) {
		return fail("entry is not a bounded PathToken-to-U64 owner body")
	}
	operations := function.Linear.Operations
	productRoute := len(operations) >= 6 && operations[3].Kind == core.OpProjectProduct
	if productRoute && disableFileBytesProductRouteEmitterForTest {
		return nil
	}
	if productRoute && len(operations) != 6 && len(operations) != 7 || !productRoute && len(operations) != 5 && len(operations) != 6 {
		return fail("entry operation count is outside the bounded owner route")
	}
	releaseIndex := 3
	if productRoute {
		releaseIndex = 4
	}
	acquire, view, call, release := operations[0], operations[1], operations[2], operations[releaseIndex]
	returned := operations[len(operations)-1]
	wantAcquire := core.ForeignOperationContract{
		Symbol: "schway_file_bytes_acquire", ABIType: "schway_file_bytes_acquire_fn", Mode: "acquire",
		ParameterType: "PathToken", ResultType: "FileBytes", Fails: "FileError",
		Allocator: "libc_malloc", Release: "schway_file_bytes_release", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantView := core.ForeignOperationContract{
		Symbol: "schway_file_bytes_view", ABIType: "schway_file_bytes_view_fn", Mode: "borrow",
		ParameterType: "FileBytes", ResultType: "ByteView", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	wantRelease := core.ForeignOperationContract{
		Symbol: "schway_file_bytes_release", ABIType: "schway_file_bytes_release_fn", Mode: "consume",
		ParameterType: "FileBytes", ResultType: "Unit", Allocator: "libc_malloc", Unwind: "forbidden", NonlocalExit: "forbidden",
	}
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || *acquire.Foreign != wantAcquire {
		return fail("acquire contract does not match the file bytes owner ABI")
	}
	if view.Kind != core.OpForeignCall || view.Foreign == nil || *view.Foreign != wantView {
		return fail("view contract does not match the file bytes owner ABI")
	}
	if release.Kind != core.OpRelease || release.Foreign == nil || *release.Foreign != wantRelease {
		return fail("release contract does not match the file bytes owner ABI")
	}
	last := call.TargetID
	if productRoute {
		projection := operations[3]
		placeTypes := make(map[string]string, len(function.Linear.Places))
		typeShapes := make(map[string]string, len(function.Linear.Types))
		for _, fact := range function.Linear.Types {
			typeShapes[fact.ID] = fact.Shape.Constructor
		}
		for _, place := range function.Linear.Places {
			placeTypes[place.ID] = typeShapes[place.TypeID]
		}
		if projection.Kind != core.OpProjectProduct || projection.SourceID != call.TargetID || projection.ProductID == "" || placeTypes[call.TargetID] != projection.ProductID || placeTypes[projection.TargetID] != "U64" {
			return fail("call result is not followed by one named U64 product projection")
		}
		last = projection.TargetID
	} else if call.TypeID == "" {
		return fail("call result has no checked type")
	}
	if productRoute && len(operations) == 7 || !productRoute && len(operations) == 6 {
		trailing := operations[releaseIndex+1]
		if trailing.Kind != core.OpCall || trailing.ID == "" || trailing.CalleeID == "" || trailing.SourceID != last || trailing.TargetID == "" || trailing.Foreign != nil {
			return fail("trailing operation is not a call over the library result")
		}
		last = trailing.TargetID
	}
	if acquire.ID == "" || view.ID == "" || call.ID == "" || release.ID == "" || returned.ID == "" ||
		acquire.SourceID != function.Parameter.ID || acquire.TargetID == "" ||
		view.SourceID != acquire.TargetID || view.TargetID == "" ||
		call.Kind != core.OpCall || call.CalleeID == "" || call.SourceID != view.TargetID || call.TargetID == "" ||
		release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID ||
		returned.Kind != core.OpReturn || returned.SourceID != last ||
		acquire.Allocator != wantAcquire.Allocator || release.Allocator != wantRelease.Allocator {
		return fail("operation sources, targets or order do not form the acquire-view-call-release-return path")
	}
	return nil
}

func validateFileBytesUnitOwnerFunction(function core.Function) error {
	fail := func(reason string) error {
		return fmt.Errorf("function %q: unsupported Unit file-bytes owner C shape: %s", function.ID, reason)
	}
	if function.Linear == nil || function.Parameter.Type != "PathToken" || function.ReturnType != "Unit" || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 || len(function.Linear.Operations) < 6 {
		return fail("entry is not a straight PathToken-to-Unit owner body")
	}
	ops := function.Linear.Operations
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = types[place.TypeID]
	}
	acquire, view, call := ops[0], ops[1], ops[2]
	wantAcquire := core.ForeignOperationContract{Symbol: "schway_file_bytes_acquire", ABIType: "schway_file_bytes_acquire_fn", Mode: "acquire", ParameterType: "PathToken", ResultType: "FileBytes", Fails: "FileError", Allocator: "libc_malloc", Release: "schway_file_bytes_release", Unwind: "forbidden", NonlocalExit: "forbidden"}
	wantView := core.ForeignOperationContract{Symbol: "schway_file_bytes_view", ABIType: "schway_file_bytes_view_fn", Mode: "borrow", ParameterType: "FileBytes", ResultType: "ByteView", Unwind: "forbidden", NonlocalExit: "forbidden"}
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || *acquire.Foreign != wantAcquire || acquire.SourceID != function.Parameter.ID || places[acquire.TargetID] != "FileBytes" {
		return fail("acquire contract does not match the fixed FileBytes ABI")
	}
	if view.Kind != core.OpForeignCall || view.Foreign == nil || *view.Foreign != wantView || view.SourceID != acquire.TargetID || places[view.TargetID] != "ByteView" {
		return fail("view contract does not borrow from the acquired owner")
	}
	if call.Kind != core.OpCall || call.Foreign != nil || call.SourceID != view.TargetID || call.TargetID == "" || places[call.TargetID] == "" || places[call.TargetID] == "U64" || places[call.TargetID] == "Unit" {
		return fail("consumer result is not a product derived from the borrowed view")
	}
	index, seen := 3, map[string]bool{}
	for index < len(ops) && ops[index].Kind == core.OpProjectProduct {
		op := ops[index]
		if op.SourceID != call.TargetID || op.ProductID != places[call.TargetID] || places[op.TargetID] != "U64" || op.ProductField == "" || seen[op.ProductField] {
			return fail("consumer projections are not distinct named U64 fields")
		}
		seen[op.ProductField] = true
		index++
	}
	if len(seen) == 0 || index >= len(ops) {
		return fail("consumer product is not projected before release")
	}
	release := ops[index]
	wantRelease := core.ForeignOperationContract{Symbol: "schway_file_bytes_release", ABIType: "schway_file_bytes_release_fn", Mode: "consume", ParameterType: "FileBytes", ResultType: "Unit", Allocator: "libc_malloc", Unwind: "forbidden", NonlocalExit: "forbidden"}
	if release.Kind != core.OpRelease || release.Foreign == nil || *release.Foreign != wantRelease || release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID {
		return fail("release does not discharge the acquired owner")
	}
	for index++; index < len(ops)-1; index++ {
		op := ops[index]
		switch op.Kind {
		case core.OpWriteU64:
			if places[op.SourceID] != "U64" {
				return fail("write_u64 operand is not U64")
			}
		case core.OpWriteText, core.OpWriteNewline:
		default:
			return fail("only explicit output operations may follow release")
		}
	}
	ret := ops[len(ops)-1]
	if ret.Kind != core.OpReturn || ret.SourceID != "" || types[ret.TypeID] != "Unit" {
		return fail("entry does not complete with Unit")
	}
	return nil
}

func validateFileBytesUnitOwnerProgram(program core.Program, function core.Function, productIndex cgenProductEmissionIndex, work *core.ProductWorkMeter) error {
	if work != nil && function.Linear != nil && !work.Observe(len(function.Linear.Operations)) {
		return fmt.Errorf("cgen.product_limit: Unit owner route operations exceed the charged-work bound")
	}
	if err := validateFileBytesUnitOwnerFunction(function); err != nil {
		return err
	}
	ops := function.Linear.Operations
	call := ops[2]
	var callee *core.Function
	for index := range program.Functions {
		if work != nil && !work.Observe(1) {
			return fmt.Errorf("cgen.product_limit: Unit owner callee lookup exceeds the charged-work bound")
		}
		if program.Functions[index].ID == call.CalleeID {
			callee = &program.Functions[index]
			break
		}
	}
	if callee == nil || callee.Parameter.Type != "ByteView" {
		return fmt.Errorf("function %q: Unit owner consumer is not a declared ByteView function", function.ID)
	}
	product, found := productIndex.byID[callee.ReturnType]
	if !found || !productIndex.imports[function.Module+"\x00"+product.Module+"\x00"+product.Name+"\x00"+product.ID] {
		return fmt.Errorf("function %q: Unit owner consumer product is not explicitly imported", function.ID)
	}
	for _, field := range product.Fields {
		if work != nil && !work.Observe(1) {
			return fmt.Errorf("cgen.product_limit: Unit product fields exceed the charged-work bound")
		}
		if field.Type != "U64" {
			return fmt.Errorf("function %q: Unit owner consumer product is not flat all-U64", function.ID)
		}
	}
	places := make(map[string]string, len(function.Linear.Places))
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	for _, place := range function.Linear.Places {
		places[place.ID] = types[place.TypeID]
	}
	fields := map[string]bool{}
	for _, field := range product.Fields {
		fields[field.Name] = true
	}
	for index := 3; index < len(ops) && ops[index].Kind == core.OpProjectProduct; index++ {
		if work != nil && !work.Observe(1) {
			return fmt.Errorf("cgen.product_limit: Unit projections exceed the charged-work bound")
		}
		op := ops[index]
		if !fields[op.ProductField] || places[op.TargetID] != "U64" {
			return fmt.Errorf("operation %q: Unit projection is not a declared U64 product field", op.ID)
		}
	}
	byID := make(map[string]*core.Function, len(program.Functions))
	for index := range program.Functions {
		byID[program.Functions[index].ID] = &program.Functions[index]
	}
	visited, active := map[string]bool{}, map[string]bool{}
	closureWorkExceeded := false
	var visit func(string) bool
	visit = func(id string) bool {
		if work != nil && !work.Observe(1) {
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
			if work != nil && !work.Observe(1) {
				closureWorkExceeded = true
				delete(active, id)
				return false
			}
			switch op.Kind {
			case core.OpWriteU64, core.OpWriteText, core.OpWriteNewline, core.OpForeignCall, core.OpRelease:
				delete(active, id)
				return false
			case core.OpCall:
				if work != nil && !work.Observe(1) {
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
			return fmt.Errorf("cgen.product_limit: Unit owner helper closure exceeds the charged-work bound")
		}
		return fmt.Errorf("function %q: reachable pre-release helper closure contains output/resource effects or a recursive/unresolved call", function.ID)
	}
	return nil
}

var disableFileBytesProductRouteEmitterForTest bool

// validateFileBytesTrailingCallee resolves the optional trailing call (D-16)
// in the program and refuses a callee that is not a U64 -> U64 function
// defined in the entry module. validateFileBytesOwnerFunction sees one
// function only, so the callee facts need the program.
func validateFileBytesTrailingCallee(program core.Program, function core.Function, productIndex cgenProductEmissionIndex, productWork *core.ProductWorkMeter) error {
	operations := function.Linear.Operations
	productRoute := len(operations) > 3 && operations[3].Kind == core.OpProjectProduct
	call := operations[2]
	callee, found := core.Function{}, false
	for _, candidate := range program.Functions {
		if productRoute && productWork != nil && !productWork.Observe(1) {
			return fmt.Errorf("cgen.product_limit: file-bytes product callee lookup exceeded the charged-work bound")
		}
		if candidate.ID == call.CalleeID {
			callee, found = candidate, true
		}
	}
	if !found || callee.Parameter.Type != "ByteView" {
		return fmt.Errorf("function %q: unsupported file-bytes owner C shape: view consumer is not a declared ByteView function", function.ID)
	}
	trailingIndex := 4
	if productRoute {
		projection := operations[3]
		if productWork != nil && !productWork.Observe(3) {
			return fmt.Errorf("cgen.product_limit: file-bytes product route exceeded the charged-work bound")
		}
		product, productFound := productIndex.byID[callee.ReturnType]
		imported := productIndex.imports[function.Module+"\x00"+product.Module+"\x00"+product.Name+"\x00"+product.ID]
		placeTypes := make(map[string]string, len(function.Linear.Places))
		typeShapes := make(map[string]string, len(function.Linear.Types))
		for _, fact := range function.Linear.Types {
			typeShapes[fact.ID] = fact.Shape.Constructor
		}
		for _, place := range function.Linear.Places {
			placeTypes[place.ID] = typeShapes[place.TypeID]
		}
		fieldFound := productIndex.fieldU64[product.ID][projection.ProductField]
		if callee.ReturnType == "U64" || !productFound || !imported || placeTypes[call.TargetID] != product.ID || projection.ProductID != product.ID || projection.SourceID != call.TargetID || placeTypes[projection.TargetID] != "U64" || !fieldFound {
			return fmt.Errorf("function %q: unsupported file-bytes owner C shape: call result is not an imported product with a declared U64 projection", function.ID)
		}
		if len(operations) == 6 {
			return nil
		}
		trailingIndex = 5
	} else {
		if callee.ReturnType != "U64" {
			return fmt.Errorf("function %q: unsupported file-bytes owner C shape: legacy view consumer does not return U64", function.ID)
		}
		if len(operations) == 5 {
			return nil
		}
	}
	trailing := operations[trailingIndex]
	entryPrefix := strings.TrimSuffix(function.ID, function.Name)
	for _, candidate := range program.Functions {
		if productRoute && productWork != nil && !productWork.Observe(1) {
			return fmt.Errorf("cgen.product_limit: file-bytes product tail lookup exceeded the charged-work bound")
		}
		if candidate.ID != trailing.CalleeID {
			continue
		}
		if entryPrefix == function.ID || candidate.ID != entryPrefix+candidate.Name || candidate.Parameter.Type != "U64" || candidate.ReturnType != "U64" {
			return fmt.Errorf("function %q: unsupported file-bytes owner C shape: trailing callee %q is not a U64 -> U64 entry-module function", function.ID, trailing.CalleeID)
		}
		return nil
	}
	return fmt.Errorf("function %q: unsupported file-bytes owner C shape: trailing callee %q is not defined in the program", function.ID, trailing.CalleeID)
}

func emitProgramFileBytesUnitFunction(out *strings.Builder, function core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string, lookup *emitCallLookup, childTableNames map[string]string, productCFields map[string]map[string]string, productWork *core.ProductWorkMeter) error {
	if err := validateFileBytesUnitOwnerFunction(function); err != nil {
		return err
	}
	if returnTypeName != "void" {
		return fmt.Errorf("function %q: Unit application entry has a non-void C result", function.ID)
	}
	ops := function.Linear.Operations
	acquire, view, call := ops[0], ops[1], ops[2]
	// The fixed FileError alternatives are pinned by this application emitter.
	calleeName, calleeType, ok := lookup.resolve(call.CalleeID)
	if !ok || childTableNames[call.ID] == "" {
		return fmt.Errorf("operation %q: unresolved Unit owner consumer", call.ID)
	}
	childTable := childTableNames[call.ID]
	if productWork != nil && !productWork.Observe(1) {
		return fmt.Errorf("cgen.product_limit: Unit owner call emission exceeds the charged-work bound")
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	shapes := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		shapes[fact.ID] = fact.Shape.Constructor
	}
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	var parameter, owner, viewPlace, resultPlace core.Place
	for _, place := range function.Linear.Places {
		switch place.ID {
		case function.Parameter.ID:
			parameter = place
		case acquire.TargetID:
			owner = place
		case view.TargetID:
			viewPlace = place
		case call.TargetID:
			resultPlace = place
		}
	}
	if parameter.ID == "" || owner.ID == "" || viewPlace.ID == "" || resultPlace.ID == "" {
		return fmt.Errorf("function %q: Unit owner places are incomplete", function.ID)
	}
	// Keep the emitter's field check independent from the checker: every
	// projection is resolved by its nominal product ID and generated field.
	names := newCNames(append(append([]string(nil), linearFixedNames...), globalNames...)...)
	parameterName := names.allocate(cLocal(parameter.Name), "place", 0)
	ownerName := names.allocate(cLocal(owner.Name), "place", 1)
	viewName := names.allocate(cLocal(viewPlace.Name), "place", 2)
	productName := names.allocate(cLocal(resultPlace.Name), "place", 3)
	acquireResult := names.allocate("schway_unit_file_acquire_result", "ffi", 0)
	viewResult := names.allocate("schway_unit_file_view_result", "ffi", 1)
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, parameterName)
	fmt.Fprintf(out, "  schway_file_bytes_acquire_result %s = %s(%s);\n", acquireResult, acquire.Foreign.Symbol, parameterName)
	for index, name := range []string{"FileTooLarge", "FileUnavailable", "AllocFailed"} {
		fmt.Fprintf(out, "  if (%s.status == %d) { fputs(%s, stderr); fputc('\\n', stderr); exit(65); }\n", acquireResult, index+1, strconv.Quote("FileError."+name))
	}
	fmt.Fprintf(out, "  if (%s.status != 0) exit(65);\n  schway_file_bytes_owner %s = %s.owner;\n", acquireResult, ownerName, acquireResult)
	fmt.Fprintf(out, "  schway_file_bytes_view_result %s = %s(%s); /* borrow: %s */\n  SCHWAY_BYTE_VIEW %s;\n  %s.data = %s.data;\n  %s.length = %s.length;\n", viewResult, view.Foreign.Symbol, ownerName, view.ID, viewName, viewName, viewResult, viewName, viewResult)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n", strconv.Quote("function.called"), strconv.Quote(call.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(call.SourceID), strconv.Quote(call.TargetID), strconv.Quote(call.TypeID), strconv.Quote(call.CalleeID))
	fmt.Fprintf(out, "  %s %s = %s(%s, %s[invocation_index]); /* call: %s */\n", calleeType, productName, calleeName, viewName, childTable, call.ID)
	declared := map[string]string{call.TargetID: productName}
	index := 3
	for index < len(ops) && ops[index].Kind == core.OpProjectProduct {
		op := ops[index]
		if productWork != nil && !productWork.Observe(1) {
			return fmt.Errorf("cgen.product_limit: Unit product field emission exceeds the charged-work bound")
		}
		projectionPlace, placeFound := places[op.TargetID]
		fieldName, fieldFound := productCFields[op.ProductID][op.ProductField]
		if !placeFound || !fieldFound || shapes[projectionPlace.TypeID] != "U64" || op.SourceID != call.TargetID || op.ProductID != shapes[resultPlace.TypeID] {
			return fmt.Errorf("operation %q: unresolved Unit product projection", op.ID)
		}
		local := names.allocate(cLocal(projectionPlace.Name), "place", index)
		fmt.Fprintf(out, "  uint64_t %s = %s.%s; /* product projection: %s */\n  (void)%s;\n", local, productName, fieldName, op.ID, local)
		declared[op.TargetID] = local
		index++
	}
	release := ops[index]
	fmt.Fprintf(out, "  %s(%s); /* paired release: %s -> %s */\n", release.Foreign.Symbol, ownerName, release.ID, release.ReleasesOperationID)
	index++
	for ; index < len(ops)-1; index++ {
		op := ops[index]
		if productWork != nil && !productWork.Observe(1) {
			return fmt.Errorf("cgen.product_limit: Unit output emission exceeds the charged-work bound")
		}
		switch op.Kind {
		case core.OpWriteU64:
			value := declared[op.SourceID]
			if value == "" {
				place, found := places[op.SourceID]
				if !found {
					return fmt.Errorf("operation %q: unresolved Unit write source", op.ID)
				}
				value = names.allocate(cLocal(place.Name), "place", index)
			}
			fmt.Fprintf(out, "  schway_unit_check_write(schway_unit_write_u64(%s)); /* explicit U64 output: %s */\n", value, op.ID)
		case core.OpWriteText:
			fmt.Fprintf(out, "  schway_unit_check_write(schway_unit_write_bytes((const unsigned char[]){")
			for byteIndex, value := range op.TextBytes {
				if byteIndex > 0 {
					out.WriteString(", ")
				}
				fmt.Fprintf(out, "0x%02xu", value)
			}
			if len(op.TextBytes) == 0 {
				out.WriteString("0u")
			}
			fmt.Fprintf(out, "}, %du)); /* explicit text output: %s */\n", len(op.TextBytes), op.ID)
		case core.OpWriteNewline:
			fmt.Fprintf(out, "  schway_unit_check_write(schway_unit_write_bytes((const unsigned char[]){0x0au}, 1u)); /* explicit LF output: %s */\n", op.ID)
		default:
			return fmt.Errorf("operation %q: unexpected Unit output operation", op.ID)
		}
	}
	returned := ops[len(ops)-1]
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, NULL, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n", strconv.Quote("function.returned"), strconv.Quote(returned.ID+":event:returned"), strconv.Quote(function.ID), strconv.Quote(returned.TypeID))
	out.WriteString("  return;\n}\n\n")
	return nil
}

func emitProgramFileBytesFunction(out *strings.Builder, dataTypes []core.DataType, function core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string, lookup *emitCallLookup, childTableNames map[string]string, productCFields map[string]map[string]string, productWork *core.ProductWorkMeter) error {
	if err := validateFileBytesOwnerFunction(function); err != nil {
		return err
	}
	operations := function.Linear.Operations
	productRoute := operations[3].Kind == core.OpProjectProduct
	releaseIndex := 3
	if productRoute {
		releaseIndex = 4
	}
	acquire, view, call, release := operations[0], operations[1], operations[2], operations[releaseIndex]
	returned := operations[len(operations)-1]
	for _, contract := range []*core.ForeignOperationContract{acquire.Foreign, view.Foreign, release.Foreign} {
		if !validForeignSymbol(contract.Symbol) || !validForeignSymbol(contract.ABIType) {
			return fmt.Errorf("function %q: file-bytes owner ABI contract is not a closed C identifier shape", function.ID)
		}
	}
	var failure *core.DataType
	for index := range dataTypes {
		if dataTypes[index].Name == acquire.Foreign.Fails {
			failure = &dataTypes[index]
		}
	}
	if failure == nil {
		return fmt.Errorf("function %q: file-bytes owner failure type %q is not declared", function.ID, acquire.Foreign.Fails)
	}
	// The adapter statuses 1..3 are emitted positionally below, so the
	// declaration must be exactly the closed ordered table (WR-02). This is
	// cgen's own copy of check's refusal, not an import of it.
	if !slices.Equal(failure.Alternatives, []string{"FileTooLarge", "FileUnavailable", "AllocFailed"}) {
		return fmt.Errorf("function %q: file-bytes owner failure type %q must declare exactly FileTooLarge, FileUnavailable, AllocFailed in that order, got %v", function.ID, failure.Name, failure.Alternatives)
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	owner, ownerOK := places[acquire.TargetID]
	viewPlace, viewOK := places[view.TargetID]
	value, valueOK := places[call.TargetID]
	if !parameterOK || !ownerOK || !viewOK || !valueOK {
		return fmt.Errorf("function %q: file-bytes owner operation places do not agree", function.ID)
	}
	type callStep struct {
		operation core.LinearOperation
		name      string
		typeName  string
		table     string
	}
	steps := []callStep{{operation: call}}
	if productRoute && len(operations) == 7 || !productRoute && len(operations) == 6 {
		steps = append(steps, callStep{operation: operations[releaseIndex+1]})
	}
	for index := range steps {
		name, typeName, ok := lookup.resolve(steps[index].operation.CalleeID)
		if !ok || lookup.takesPointer(steps[index].operation.CalleeID) {
			return fmt.Errorf("operation %q: unresolved file-bytes owner callee", steps[index].operation.ID)
		}
		table, ok := childTableNames[steps[index].operation.ID]
		if !ok {
			return fmt.Errorf("operation %q has no invocation child table", steps[index].operation.ID)
		}
		steps[index].name, steps[index].typeName, steps[index].table = name, typeName, table
	}
	names := newCNames(append(append([]string(nil), linearFixedNames...), globalNames...)...)
	parameterName := names.allocate(cLocal(parameter.Name), "place", 0)
	ownerName := names.allocate(cLocal(owner.Name), "place", 1)
	viewName := names.allocate(cLocal(viewPlace.Name), "place", 2)
	valueName := names.allocate(cLocal(value.Name), "place", 3)
	acquireResultName := names.allocate("schway_file_acquire_result", "ffi", 0)
	viewResultName := names.allocate("schway_file_view_result", "ffi", 1)
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, parameterName)
	fmt.Fprintf(out, "  schway_file_bytes_acquire_result %s = %s(%s);\n", acquireResultName, acquire.Foreign.Symbol, parameterName)
	for alternative, name := range failure.Alternatives {
		fmt.Fprintf(out, "  if (%s.status == %d) { fputs(%s, stderr); fputc('\\n', stderr); exit(65); }\n", acquireResultName, alternative+1, strconv.Quote("FileError."+name))
	}
	fmt.Fprintf(out, "  if (%s.status != 0) exit(65);\n", acquireResultName)
	fmt.Fprintf(out, "  schway_file_bytes_owner %s = %s.owner;\n", ownerName, acquireResultName)
	fmt.Fprintf(out, "  schway_file_bytes_view_result %s = %s(%s); /* borrow: %s */\n", viewResultName, view.Foreign.Symbol, ownerName, view.ID)
	fmt.Fprintf(out, "  SCHWAY_BYTE_VIEW %s;\n  %s.data = %s.data;\n  %s.length = %s.length;\n", viewName, viewName, viewResultName, viewName, viewResultName)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
		strconv.Quote("function.called"), strconv.Quote(call.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(call.SourceID), strconv.Quote(call.TargetID), strconv.Quote(call.TypeID), strconv.Quote(call.CalleeID))
	fmt.Fprintf(out, "  %s %s = %s(%s, %s[invocation_index]); /* call: %s */\n", steps[0].typeName, valueName, steps[0].name, viewName, steps[0].table, call.ID)
	result := valueName
	if productRoute {
		if productWork != nil && !productWork.Observe(1) {
			return fmt.Errorf("cgen.product_limit: file-bytes product projection exceeds the charged-work bound")
		}
		projection := operations[3]
		projectionPlace, ok := places[projection.TargetID]
		fieldName, fieldOK := productCFields[projection.ProductID][projection.ProductField]
		if !ok || !fieldOK {
			return fmt.Errorf("operation %q: unresolved product projection field", projection.ID)
		}
		result = names.allocate(cLocal(projectionPlace.Name), "place", 4)
		fmt.Fprintf(out, "  uint64_t %s = %s.%s; /* product projection: %s */\n  (void)%s;\n", result, valueName, fieldName, projection.ID, result)
	}
	fmt.Fprintf(out, "  %s(%s); /* paired release: %s -> %s */\n", release.Foreign.Symbol, ownerName, release.ID, release.ReleasesOperationID)
	if len(steps) == 2 {
		tail := steps[1].operation
		tailPlace, tailOK := places[tail.TargetID]
		if !tailOK {
			return fmt.Errorf("function %q: file-bytes owner trailing place does not agree", function.ID)
		}
		argument := result
		result = names.allocate(cLocal(tailPlace.Name), "place", 5)
		fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
			strconv.Quote("function.called"), strconv.Quote(tail.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(tail.SourceID), strconv.Quote(tail.TargetID), strconv.Quote(tail.TypeID), strconv.Quote(tail.CalleeID))
		fmt.Fprintf(out, "  %s %s = %s(%s, %s[invocation_index]); /* call: %s */\n", steps[1].typeName, result, steps[1].name, argument, steps[1].table, tail.ID)
	}
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n",
		strconv.Quote("function.returned"), strconv.Quote(returned.ID+":event:returned"), strconv.Quote(function.ID), strconv.Quote(returned.SourceID), strconv.Quote(returned.TypeID))
	fmt.Fprintf(out, "  return %s;\n}\n\n", result)
	return nil
}

func emitProgramFixtureBytesFunction(out *strings.Builder, function core.Function, parameterTypeName, returnTypeName, functionName string, globalNames []string, lookup *emitCallLookup, childTableNames map[string]string) error {
	if err := validateFixtureOwnerFunction(function); err != nil {
		return err
	}
	operations := function.Linear.Operations
	acquire, view, call, release, returned := operations[0], operations[1], operations[2], operations[3], operations[4]
	for _, contract := range []*core.ForeignOperationContract{acquire.Foreign, view.Foreign, release.Foreign} {
		if !validForeignSymbol(contract.Symbol) || !validForeignSymbol(contract.ABIType) {
			return fmt.Errorf("function %q: fixture-owner ABI contract is not a closed C identifier shape", function.ID)
		}
	}
	calleeName, calleeTypeName, ok := lookup.resolve(call.CalleeID)
	if !ok || lookup.takesPointer(call.CalleeID) {
		return fmt.Errorf("operation %q: unresolved fixture-owner callee", call.ID)
	}
	childTable, ok := childTableNames[call.ID]
	if !ok {
		return fmt.Errorf("operation %q has no invocation child table", call.ID)
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	owner, ownerOK := places[acquire.TargetID]
	viewPlace, viewOK := places[view.TargetID]
	value, valueOK := places[call.TargetID]
	if !parameterOK || !ownerOK || !viewOK || !valueOK {
		return fmt.Errorf("function %q: fixture-owner operation places do not agree", function.ID)
	}
	names := newCNames(append(append([]string(nil), linearFixedNames...), globalNames...)...)
	parameterName := names.allocate(cLocal(parameter.Name), "place", 0)
	ownerName := names.allocate(cLocal(owner.Name), "place", 1)
	viewName := names.allocate(cLocal(viewPlace.Name), "place", 2)
	valueName := names.allocate(cLocal(value.Name), "place", 3)
	acquireResultName := names.allocate("schway_fixture_acquire_result", "ffi", 0)
	viewResultName := names.allocate("schway_fixture_view_result", "ffi", 1)
	fmt.Fprintf(out, "static %s %s(%s %s, unsigned int invocation_index) {\n", returnTypeName, functionName, parameterTypeName, parameterName)
	fmt.Fprintf(out, "  schway_fixture_bytes_acquire_result %s = %s(%s);\n", acquireResultName, acquire.Foreign.Symbol, parameterName)
	fmt.Fprintf(out, "  if (%s.status != 0) exit(65);\n", acquireResultName)
	fmt.Fprintf(out, "  schway_fixture_bytes_owner %s = %s.owner;\n", ownerName, acquireResultName)
	fmt.Fprintf(out, "  schway_fixture_bytes_view_result %s = %s(%s); /* borrow: %s */\n", viewResultName, view.Foreign.Symbol, ownerName, view.ID)
	fmt.Fprintf(out, "  SCHWAY_BYTE_VIEW %s;\n  %s.data = %s.data;\n  %s.length = %s.length;\n", viewName, viewName, viewResultName, viewName, viewResultName)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, %s, %s, schway_invocations[invocation_index], %s)) abort();\n",
		strconv.Quote("function.called"), strconv.Quote(call.ID+":event:called"), strconv.Quote(function.ID), strconv.Quote(call.SourceID), strconv.Quote(call.TargetID), strconv.Quote(call.TypeID), strconv.Quote(call.CalleeID))
	fmt.Fprintf(out, "  %s %s = %s(%s, %s[invocation_index]); /* call: %s */\n", calleeTypeName, valueName, calleeName, viewName, childTable, call.ID)
	fmt.Fprintf(out, "  %s(%s); /* paired release: %s -> %s */\n", release.Foreign.Symbol, ownerName, release.ID, release.ReleasesOperationID)
	fmt.Fprintf(out, "  if (!schway_record_event(%s, %s, %s, %s, NULL, %s, schway_invocations[invocation_index], NULL)) abort();\n",
		strconv.Quote("function.returned"), strconv.Quote(returned.ID+":event:returned"), strconv.Quote(function.ID), strconv.Quote(returned.SourceID), strconv.Quote(returned.TypeID))
	fmt.Fprintf(out, "  return %s;\n}\n\n", valueName)
	return nil
}

// importedFirstForTest swaps the two allocation passes of
// allocateFunctionNames so imported functions contend for names before entry
// functions. It is false in production; the injectivity test engages it to
// observe that the entry-first order is what protects an entry function whose
// name literally equals a mangled module name (D-12).
var importedFirstForTest bool

// skipCanonicalImportSortForTest makes the imported pass allocate in input
// order instead of canonical (Module, Name) order. It is the armed control for
// order independence and is false in production.
var skipCanonicalImportSortForTest bool

// allocateFunctionNames assigns every function its C name in two passes
// (D-12). Entry functions (Module == "") are allocated first, in input order,
// with the ordinal equal to their position among entry functions, so a program
// with no imports keeps today's names byte for byte and an entry function wins
// a contested name. Imported functions are allocated second in canonical
// (Module, Name) order with the ordinal equal to their position in that
// order, under moduleCName; import declaration order therefore never changes
// the generated C. The module and bare name come straight from
// core.Function.Module and core.Function.Name, never from the function ID.
func allocateFunctionNames(functions []core.Function) []string {
	names := newCNames(linearFixedNames...)
	result := make([]string, len(functions))
	entry := func() {
		ordinal := 0
		for index, function := range functions {
			if function.Module != "" {
				continue
			}
			result[index] = names.allocate(cName(function.Name), "function", ordinal)
			ordinal++
		}
	}
	imported := func() {
		var indexes []int
		for index, function := range functions {
			if function.Module != "" {
				indexes = append(indexes, index)
			}
		}
		if !skipCanonicalImportSortForTest {
			sort.SliceStable(indexes, func(i, j int) bool {
				left, right := functions[indexes[i]], functions[indexes[j]]
				if left.Module != right.Module {
					return left.Module < right.Module
				}
				return left.Name < right.Name
			})
		}
		for position, index := range indexes {
			function := functions[index]
			result[index] = names.allocate(moduleCName(function.Module, function.Name), "function", position)
		}
	}
	if importedFirstForTest {
		imported()
		entry()
	} else {
		entry()
		imported()
	}
	return result
}
