package check

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"github.com/szTheory/schway/internal/compiler/syntax"
)

// ---------------------------------------------------------------------
// Phase 09 Plan 07, Task 1: diagnostic-ordering-stability gate.
//
// D-09-13's risk: `core.Program.Functions` is iterated in declaration
// order today (checkInterproceduralLoanLiveness, check.go:844), and
// `Code + Span + Causes` fold into a published SHA-256 diagnostic
// identity (diagnostic.go:96-112, `Error`/`ErrorWithRepairs`). Moving
// `ownership.move_while_borrowed` / `ownership.borrow_conflict` from a
// per-function early exit (analyzeArmBody:2074, analyzeStraightLine:3287)
// to a single post-assembly pass over the WHOLE program changes WHEN a
// diagnostic is decided, which can change WHICH diagnostic a multi-function
// program reports FIRST -- an ordering change, not a content change, but
// one that still mints a different `diagnostic:<hash>` identity.
//
// A corpus replay cannot catch this: replaying the corpus against a golden
// file and regenerating the golden file the moment it differs absorbs the
// exact change this gate exists to catch. So this file states the RULE
// (declaration order decides which diagnostic is reported first) as an
// explicit assertion, THEN separately commits a literal pre-restructure
// baseline table that plan 09-09 must reproduce, or justify each
// difference for, in writing.
// ---------------------------------------------------------------------

// TestDiagnosticSelectionFollowsFunctionDeclarationOrder states the rule
// directly: given a two-function program where each function carries a
// KNOWN, DIFFERENT error (`name.unknown` in one, `ownership.move_while_borrowed`
// in the other), check.Program's FIRST reported diagnostic code is the one
// belonging to whichever function is declared FIRST in source -- and
// swapping the two functions' declaration order swaps which code is
// reported first. This is deliberately about the RULE (declaration order
// decides), not about one fixture's current output: a golden-file replay of
// either program alone would not distinguish "the rule holds" from "this
// particular ordering happens to still work."
//
// The second half of this test asserts the structural precondition the
// rule rests on: `core.Program.Functions` must be a SLICE (deterministic,
// declaration-ordered iteration), not a Go map (randomized iteration order
// per run) -- Pitfall 4's second, silent ordering hazard. A map here would
// make "declaration order decides" false regardless of what any single run
// happens to observe.
// D-09-08/D-09-09 (plan 09-09): the pre-restructure fixture pair here paired
// a LOWERING-TIME code (name.unknown) against a code
// (ownership.move_while_borrowed) that ALSO used to decide at lowering time.
// After D-09-08's authorized deletion, ownership.move_while_borrowed is
// DEFERRED to the post-assembly pass, which runs only once EVERY function's
// own intraprocedural admission has produced zero diagnostics program-wide
// (D-08-27's interim rule, unchanged by this plan) -- so pairing it against
// a genuinely lowering-time code no longer demonstrates "declaration order
// decides": name.unknown (a per-function lowering failure, present
// regardless of which function declares it first) would ALWAYS mask the
// deferred code's post-assembly pass from ever running, for EITHER
// declaration order, which is a real, understood consequence of the
// precedence rule (D-09-13) rather than a bug. The rule under test is
// re-demonstrated here with TWO functions that BOTH admit cleanly at
// lowering and BOTH carry a deferred code (`first`: ownership.borrow_conflict,
// `second`: ownership.move_while_borrowed) -- checkInterproceduralLoanLiveness
// iterates program.Functions in DECLARATION order and returns one diagnostic
// per offending function without stopping at the first, so result.Diagnostics[0]
// is exactly whichever function is declared first, and swapping declaration
// order swaps which is reported first, precisely as the original rule
// claims.
func TestDiagnosticSelectionFollowsFunctionDeclarationOrder(t *testing.T) {
	const firstThenSecond = `module test.ordering

export {
  fn first
  fn second
}

fn first(buffer: Buffer) -> Buffer {
  let a = borrow buffer
  let b = borrow mut buffer
  let observed = take a
  b
}

fn second(buffer: Buffer) -> Buffer {
  let view = borrow buffer
  let taken = take buffer
  let observed = take view
  taken
}
`
	const secondThenFirst = `module test.ordering

export {
  fn second
  fn first
}

fn second(buffer: Buffer) -> Buffer {
  let view = borrow buffer
  let taken = take buffer
  let observed = take view
  taken
}

fn first(buffer: Buffer) -> Buffer {
  let a = borrow buffer
  let b = borrow mut buffer
  let observed = take a
  b
}
`
	cases := []struct {
		name      string
		source    string
		wantFirst string
	}{
		{"first-declared-first", firstThenSecond, "ownership.borrow_conflict"},
		{"second-declared-first", secondThenFirst, "ownership.move_while_borrowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed := syntax.Parse([]byte(tc.source))
			if len(parsed.Diagnostics) != 0 {
				t.Fatalf("synthetic program failed to parse: %+v", parsed.Diagnostics)
			}
			result := Program(parsed.Program)
			if len(result.Diagnostics) == 0 {
				t.Fatalf("expected at least one diagnostic, got none")
			}
			if got := result.Diagnostics[0].Code; got != tc.wantFirst {
				t.Fatalf("first reported diagnostic = %q, want %q (result.Diagnostics=%+v)", got, tc.wantFirst, result.Diagnostics)
			}
		})
	}

	// Structural precondition: the iterated collection must be a slice, not
	// a map. A reflective check here is what makes the ordering assertion
	// above meaningful across runs, not merely lucky on this one.
	var program core.Program
	field, ok := reflect.TypeOf(program).FieldByName("Functions")
	if !ok {
		t.Fatalf("core.Program has no Functions field")
	}
	if field.Type.Kind() != reflect.Slice {
		t.Fatalf("core.Program.Functions is a %s, not a slice -- declaration-order iteration is only deterministic over a slice", field.Type.Kind())
	}
}

// interproceduralOrderingBaselineDirs is the set of testdata directories
// TestInterproceduralDiagnosticOrderingStability walks. Matches the phase
// directories check_test.go's own corpus-wide tests already enumerate
// (TestCheckerVerdictsUnchanged's phase1..4 set, extended through the
// phase07/phase08 directories those later phases' own corpus-walking tests
// use).
var interproceduralOrderingBaselineDirs = []string{
	"phase1", "phase2", "phase3", "phase4", "phase5", "phase6", "phase07", "phase08",
}

// interproceduralOrderingBaseline is THE PRE-RESTRUCTURE BASELINE captured
// under plan 09-07, before `computeLoanLastUses` (check.go:3743) and its two
// summary-blind call sites are deleted. For every `.schway` fixture under
// testdata/ that check.Program currently REFUSES, this table records the
// exact tuple (fixture path relative to testdata/, first diagnostic Code,
// first diagnostic ID). Generated from the tree at authoring time via a
// throwaway walk over the same corpus TestInterproceduralDiagnosticOrderingStability
// re-walks below; committed here as literal data, not regenerated.
//
// Plan 09-09 (the deletion plan) MUST reproduce this table exactly, or
// justify each difference in its own SUMMARY.md: name the fixture, its old
// and new tuple, classify the difference (a genuinely different defect now
// reported first -- the D-09-13 risk realized -- or the same defect
// carrying a different span/cause list -- an identity change), and state in
// one sentence why the new behavior is correct. A silent regeneration of
// this table is never an acceptable resolution; that is the exact failure
// mode a golden-file replay would have permitted and this literal table is
// built to prevent.
var interproceduralOrderingBaseline = map[string][2]string{
	"phase07/call_argument_used_twice.schway": {"ownership.use_after_move", "diagnostic:8e3116d77bcb23bd6b84396b"},
	// 13-05 Task 3 (D-13-09a): re-pinned once (schema lang.diagnostic/0 ->
	// /1, plus a use_matching_argument repair on the one-match partition).
	// 13-06 (D-13-10a) re-pins it a SECOND time: the use_matching_argument
	// repair was adjudicated empirically to be a byte-identical no-op on
	// every real trigger (never repairs the program) and check.go no
	// longer emits it on any partition, so this diagnostic reverts to
	// carrying zero repairs. Neither the source bytes nor the code
	// changed; only the repair-emission decision, deliberate and
	// documented in 13-06-SUMMARY.md.
	"phase07/call_type_mismatch.schway":       {"check.call_argument_type_mismatch", "diagnostic:ba4d0e27cd0eb33c08abbde9"},
	"phase07/call_uncallable_callee.schway":   {"core.callee_not_callable", "diagnostic:5735171812e7ad4920c3bb72"},
	"phase07/cycle_indirect.schway":           {"core.call_graph_cycle", "diagnostic:1e6c260432c9010ac6a196a9"},
	"phase07/cycle_mutual.schway":             {"core.call_graph_cycle", "diagnostic:39bb0a1a48d08fc9674307a4"},
	"phase07/cycle_self.schway":               {"core.call_graph_cycle", "diagnostic:6e836fd6f98202bf58f1dfdb"},
	"phase07/cycle_through_match_arm.schway":  {"core.call_graph_cycle", "diagnostic:0fe333002fca961ebee8f00a"},
	"phase07/cycle_unreachable.schway":        {"core.call_graph_cycle", "diagnostic:03edcf9d691da106106c2fc0"},
	"phase07/foreign_symbol_shadowing.schway": {"core.call_graph_cycle", "diagnostic:3fa66ee8773176867ffb9b4e"},
	// Updated 13-01 (D-13-09a): re-pinned, not an ordering change. Attaching
	// a repair to check.interprocedural_loan_liveness forces the emission
	// site to switch from diagnostic.Error (schema lang.diagnostic/0) to
	// diagnostic.ErrorWithRepairs (schema lang.diagnostic/1) UNCONDITIONALLY
	// -- the Schema string itself is inside the hashed identity struct, so
	// every fixture of this code churns its ID whether or not a repair
	// actually fires here. This fixture is the FORWARD direction (the loan
	// is propagated THROUGH the call onto `aliased`, itself the function's
	// own returned result) -- swapping the move and call statements does
	// NOT end the conflict (empirically verified: the swapped program still
	// refuses with this same code), so interproceduralLoanLivenessDiagnostic
	// emits zero repairs here; only the schema switch changed this ID.
	"phase07/relay_escort_witness.schway": {"check.interprocedural_loan_liveness", "diagnostic:d2cf7924b65040bc45087f56"},
	// phase08/negative_control_fails.schway and phase08/negative_control_infallible.schway,
	// plan 10-02 (D-09-51 closure): IDENTITY change, code changed. Both
	// fixtures' `relay` declares `-> borrow(buffer) Buffer`, but in EITHER
	// member `leaf` returns a genuinely OWNED value (an ordinary Lang
	// function in the infallible member, a freshly-allocated foreign-call
	// result in the fails member) -- neither leaf's body nor its declared
	// contract derives from a borrow of its own parameter. Before this
	// plan's Task 2, originvalidate.walkReturnOrigin walked TRANSPARENTLY
	// through relay's `leaf(borrowed)` OpCall (D-09-51), so relay's
	// dishonest borrow(buffer) declaration was never independently caught,
	// and check.interprocedural_loan_liveness (a SEPARATE law, trusting
	// relay's declared contract) was the first diagnostic reported. With
	// the fix, originvalidate.PublishProblemsFor correctly re-derives
	// relay's origin as core.origin_understated, so check's own
	// self-consistency gate (SEM-06's verifyCallableRefusal, D-07-31/
	// D-07-34) now refuses `caller`'s call to `relay` with
	// core.callee_not_callable BEFORE the interprocedural loan-liveness
	// law ever runs (check.Program's diagnostic-accumulation order:
	// verifyCallableRefusal always precedes checkInterproceduralLoanLiveness).
	// This is a genuinely correct consequence of closing D-09-51, not a
	// regression: relay's declared origin was never honestly derivable in
	// either fixture. See TestInterproceduralLivenessNegativeControl's own
	// updated doc comment and 10-02-SUMMARY.md for the full account.
	"phase08/negative_control_fails.schway":      {"core.callee_not_callable", "diagnostic:79999a6354e9192f2578c976"},
	"phase08/negative_control_infallible.schway": {"core.callee_not_callable", "diagnostic:d5d34a1946a3587c54c6177f"},
	// Updated 13-01 (D-13-09a): same schema-switch re-pin as
	// relay_escort_witness.schway above. FORWARD direction (loan_extended_by_
	// call named via the returnsBorrowOfParam propagation), zero repairs.
	"phase08/relay_depth2_refuse.schway": {"check.interprocedural_loan_liveness", "diagnostic:fe60f351f59fde945c197f06"},
	// Updated 13-01 (D-13-09a): same schema-switch re-pin. FORWARD
	// direction, zero repairs -- see relay_escort_witness.schway's comment
	// above for why the swap does not end the conflict here.
	"phase08/twin_a_refuse.schway": {"check.interprocedural_loan_liveness", "diagnostic:be6861698bff25a7076dca8f"},
	// phase08/twin_b_accept.schway and phase08/twin_b_refuse.schway, plan 09-09:
	// BOTH now report check.interprocedural_loan_liveness instead of
	// ownership.move_while_borrowed -- an IDENTITY change compounded with a
	// found-but-not-fixed pre-existing defect, not merely an ordering change.
	// D-09-08's authorized deletion correctly stopped the summary-blind
	// lowering-time gate from masking these two fixtures before the real
	// interprocedural pass ever ran (D-08-41's whole point). But Pattern B's
	// promised SPLIT (twin_b_refuse refused, twin_b_accept ADMITTED) does NOT
	// materialize: deriveFunctionUsesParam's `default: usesParam = true`
	// branch (check.go, pre-existing since Phase 08, untouched by this plan)
	// incorrectly treats a plain OpMove/OpCopy forward of the parameter as a
	// "use" even when the chain leads directly to the function's own
	// terminating return -- so twin_b_accept's `probe` (`taken = take
	// buffer; taken`, intended usesParam=false per the fixture's own header)
	// is ALSO derived as usesParam=true, collapsing the interprocedural
	// distinguishing signal Pattern B depends on. Both twins now report the
	// SAME code via the SAME backward-direction (D-08-08) classification.
	// This is a genuine, diagnosed, pre-existing defect this deletion merely
	// stopped masking (never introduced) -- fixing deriveFunctionUsesParam is
	// out of this plan's scope (Task 2 authorizes extending
	// checkInterproceduralLoanLiveness only) and is recorded as new debt
	// (see this plan's SUMMARY and PHASE-09-DEBT.md) rather than adjusted
	// here.
	//
	// Updated 2026-09-11 (Phase 10 plan 10-06, D-10-27/D-10-29): the
	// diagnostic ID here is content-derived and shifted when
	// twin_b_accept.schway's header comment was corrected to state the
	// observed (not intended-split) verdict. The CODE is byte-identical
	// (check.interprocedural_loan_liveness) -- only the source file's bytes
	// changed, never check.go's derivation logic or this fixture's observed
	// verdict.
	// Updated 13-01 (D-13-09a, plus a plan-scope correction): re-pinned.
	// twin_b_accept.schway and twin_b_refuse.schway are the BACKWARD direction
	// (the call IS lastUseIndexByLoan's recorded last use) -- 13-01 Task 1's
	// own plan text named only four rows (relay_escort_witness.schway,
	// relay_depth2_refuse.schway, twin_a_refuse.schway, twin_b_refuse.schway) as
	// expected to churn, omitting this fixture; empirically this row is
	// ALSO code check.interprocedural_loan_liveness and churns identically
	// from the same unconditional schema switch, so it is re-pinned here
	// too (13-01-SUMMARY.md Deviations records the correction). Unlike the
	// three forward-direction fixtures above, both twins here ALSO gain a
	// real move_after_interprocedural_loan repair (RepairKinds itself
	// participates in ErrorWithRepairs' identity) -- verified empirically:
	// splicing each repair's Replacement over its Span re-checks clean.
	"phase08/twin_b_accept.schway":   {"check.interprocedural_loan_liveness", "diagnostic:a1c11e453dc440600ad21235"},
	"phase08/twin_b_refuse.schway":   {"check.interprocedural_loan_liveness", "diagnostic:caa9d8014d5c4260aad15254"},
	"phase1/malformed.schway":        {"syntax.unexpected_byte", "diagnostic:ccb9bcd29f3e8d96fa0368b6"},
	"phase1/non_exhaustive.schway":   {"match.non_exhaustive", "diagnostic:f9582fb8c4ad9f90fbe75fa8"},
	"phase2/ability_shapes.schway":   {"check.unexecutable_shape", "diagnostic:7da7df4418c3945f03ab2d82"},
	"phase2/implicit_noncopy.schway": {"ownership.transfer_requires_take", "diagnostic:040662ef397be67eebb23003"},
	// phase2/move_while_borrowed.schway, plan 09-09: SPAN-only identity change.
	// `let observed = view` (an implicit copy of the borrowed view, Buffer's
	// only source-level way to keep the loan referenced past the move) was
	// rewritten to `let observed = take view`: once lowering stops deciding
	// ownership.move_while_borrowed inline and proceeds through every
	// binding unconditionally (D-09-09), the OLD implicit copy would newly
	// fail with the timing-INDEPENDENT ownership.transfer_requires_take
	// (Buffer withholds Copy) BEFORE the post-assembly pass ever reaches the
	// deferred verdict this fixture exists to demonstrate -- the precedence
	// rule (D-09-13) correctly masking the intended defect with a real but
	// unintended one. `take view` preserves the loan's later reference
	// without requiring Copy, so the SAME code fires; only the source bytes
	// (and therefore the span-derived ID) moved.
	"phase2/move_while_borrowed.schway":  {"ownership.move_while_borrowed", "diagnostic:3c53a97b806dac0a128d2902"},
	"phase2/reborrow_while_moved.schway": {"ownership.move_while_borrowed", "diagnostic:eeddc92047e60cb51c3fd65a"},
	"phase2/use_after_move.schway":       {"ownership.use_after_move", "diagnostic:26c8fdff5f83afd58fb43905"},
	// phase3/branch_one_arm_shared_reject.schway, plan 09-09: IDENTITY change,
	// source untouched. Code stays ownership.move_while_borrowed, but the ID
	// moved because the diagnostic is now built by
	// moveWhileBorrowedDiagnosticPostAssembly (check.go) at the post-assembly
	// decision point instead of inline during analyzeArmBody's lowering-time
	// walk -- the two constructions are believed cause-for-cause equivalent,
	// but a byte-level difference in a reconstructed span or cause Detail
	// string is plausible and is exactly what a hash-based identity is
	// designed to catch rather than let pass silently.
	"phase3/branch_one_arm_shared_reject.schway": {"ownership.move_while_borrowed", "diagnostic:56f0f78afd023dba87d78a24"},
	// phase3/exclusive_exclusive_reject.schway and phase3/shared_exclusive_reject.schway
	// and phase3/exclusive_move_reject.schway, plan 09-09: SPAN-only identity
	// change, same masking-avoidance rewrite as phase2/move_while_borrowed.schway
	// above (`let observed = first`/`let observed = view` -> `let observed =
	// take first`/`let observed = take view`) -- Buffer withholds Copy, and
	// these three fixtures are ALSO consumed directly by
	// internal/compiler/session's TestBorrowConflictMatrix/
	// TestBorrowConflictCauseChain/TestExclusiveMoveRejected (out of this
	// plan's file scope), which independently confirm the intended CODE
	// still fires after the rewrite.
	"phase3/exclusive_exclusive_reject.schway": {"ownership.borrow_conflict", "diagnostic:6a3d8582000b05e32a575ebf"},
	"phase3/exclusive_move_reject.schway":      {"ownership.move_while_borrowed", "diagnostic:8038bd1955c8b4cbd98b445d"},
	"phase3/shared_exclusive_reject.schway":    {"ownership.borrow_conflict", "diagnostic:2ac14b431c0d5a98db75e10d"},
	// 13-05 Task 1/3 (D-13-09a): re-pinned. This code now builds via
	// diagnostic.ErrorWithRepairs unconditionally (schema lang.diagnostic/0
	// -> /1) and carries a wrap_call_in_try repair when the callee name and
	// its single argument name are both non-empty (true here). Source bytes
	// unchanged; only the schema switch and the new repair, both deliberate.
	"phase4/fallible_call_unconsumed.schway":        {"syntax.fallible_call_not_consumed", "diagnostic:7bbbfdcb7eed322ff4e695ca"},
	"phase4/foreign_call_target_not_foreign.schway": {"core.call_target_not_foreign", "diagnostic:8ee0be5e21030f21f990f9f6"},
	"phase4/foreign_policy_value_injection.schway":  {"check.foreign_policy_value_unsafe", "diagnostic:204a40c7d8537f0809622fbb"},
	"phase4/foreign_unwind_undeclared.schway":       {"foreign.unwind_policy_undeclared", "diagnostic:e9e51b10ac76db2d660d791b"},
	"phase5/explain_use_after_move.schway":          {"ownership.use_after_move", "diagnostic:d8b679b47be2fa6555514f78"},
}

// TestInterproceduralDiagnosticOrderingStability re-walks the SAME corpus
// interproceduralOrderingBaseline was generated from and asserts every
// currently-refused fixture's (code, id) tuple matches the committed
// baseline exactly. A fixture that check.Program no longer refuses, or
// refuses with a different code/id than the baseline names, fails this test
// -- which is the point: it converts "the baseline still holds" from an
// assumption into something this test run itself checks, both today (must
// pass, proving the table was transcribed correctly) and after plan 09-09's
// restructure (must pass, or the difference must be justified and the table
// entry updated in that plan's own commit).
// Phase37.2 successor, 2026-10-16: Phase34-04 parser recovery owns only
// surviving lexer error moves to159:160; identity hashing is unchanged. Keep
// the original Phase09 tuple in the frozen table and bind this amendment to
// exact source bytes, old/new tuples and the three independent ownership facts.
//
//157:158 (expected_fat_arrow), removing its duplicate lexer error. The first
func phase372MalformedOrderingSuccessor(path string, source []byte, old, current [2]string, diagnostics []diagnostic.Diagnostic) bool {
	if path != "phase1/malformed.schway" || fmt.Sprintf("%x", sha256.Sum256(source)) != "309bd8935a51ecb20ffb7f028ef523be63c7e21342b35ed867983f38570e2e96" ||
		old != [2]string{"syntax.unexpected_byte", "diagnostic:ccb9bcd29f3e8d96fa0368b6"} ||
		current != [2]string{"syntax.unexpected_byte", "diagnostic:125f788a6a9bb418803ecc05"} {
		return false
	}
	expected := map[int]struct{ code, id string }{
		157: {"syntax.expected_fat_arrow", ""},
		159: {"syntax.unexpected_byte", "diagnostic:125f788a6a9bb418803ecc05"},
		161: {"syntax.unexpected_byte", "diagnostic:ef47f1b1f1524abd6766d9f8"},
	}
	for _, d := range diagnostics {
		if d.Primary.Start == 157 && d.Code == "syntax.unexpected_byte" {
			return false
		}
		if want, ok := expected[d.Primary.Start]; ok {
			if d.Code != want.code || d.Primary.End != d.Primary.Start+1 || (want.id != "" && d.ID != want.id) {
				return false
			}
			delete(expected, d.Primary.Start)
		}
	}
	return len(expected) == 0
}

func TestInterproceduralDiagnosticOrderingStability(t *testing.T) {
	var paths []string
	for _, dir := range interproceduralOrderingBaselineDirs {
		matches, err := filepath.Glob(filepath.Join("../../../testdata", dir, "*.schway"))
		if err != nil {
			t.Fatalf("glob testdata/%s: %v", dir, err)
		}
		paths = append(paths, matches...)
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		t.Fatal("expected at least one fixture under testdata/")
	}

	seen := map[string]bool{}
	for _, path := range paths {
		rel, err := filepath.Rel("../../../testdata", path)
		if err != nil {
			t.Fatalf("rel %s: %v", path, err)
		}
		rel = filepath.ToSlash(rel)

		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		parsed := syntax.Parse(source)
		var code, id string
		if len(parsed.Diagnostics) > 0 {
			code, id = parsed.Diagnostics[0].Code, parsed.Diagnostics[0].ID
		} else {
			result := Program(parsed.Program)
			if len(result.Diagnostics) > 0 {
				code, id = result.Diagnostics[0].Code, result.Diagnostics[0].ID
			}
		}

		want, tracked := interproceduralOrderingBaseline[rel]
		if code == "" {
			if tracked {
				t.Fatalf("%s: baseline expected refusal %+v, but the fixture now checks clean", rel, want)
			}
			continue
		}
		if !tracked {
			t.Fatalf("%s: newly refused with code %q, id %q -- not present in the pre-restructure baseline; if this is expected, this table must be updated with a written justification, never silently", rel, code, id)
		}
		seen[rel] = true
		if rel == "phase1/malformed.schway" {
			current := [2]string{code, id}
			if !phase372MalformedOrderingSuccessor(rel, source, want, current, parsed.Diagnostics) {
				t.Fatalf("%s: exact Phase37.2 ownership successor refused", rel)
			}
			t.Run("successor_discriminates", func(t *testing.T) {
				badOld, badNew := want, current
				badOld[1] = "diagnostic:altered"
				badNew[1] = "diagnostic:altered"
				badSource := append(append([]byte(nil), source...), '\n')
				if phase372MalformedOrderingSuccessor("phase2/malformed.schway", source, want, current, parsed.Diagnostics) ||
					phase372MalformedOrderingSuccessor(rel, badSource, want, current, parsed.Diagnostics) ||
					phase372MalformedOrderingSuccessor(rel, source, badOld, current, parsed.Diagnostics) ||
					phase372MalformedOrderingSuccessor(rel, source, want, badNew, parsed.Diagnostics) ||
					phase372MalformedOrderingSuccessor(rel, source, want, current, nil) {
					t.Fatal("stale/wrong-fixture/missing/altered successor accepted")
				}
				for _, start := range []int{157, 159, 161} {
					changed := append([]diagnostic.Diagnostic(nil), parsed.Diagnostics...)
					for i := range changed {
						if changed[i].Primary.Start == start {
							changed[i].Primary.End++
						}
					}
					if phase372MalformedOrderingSuccessor(rel, source, want, current, changed) {
						t.Fatalf("altered span%d accepted", start)
					}
				}
			})
			want = current
		}
		if code != want[0] || id != want[1] {
			t.Fatalf("%s: baseline mismatch: want (code=%q, id=%q), got (code=%q, id=%q) -- a difference here must be justified in the owning plan's SUMMARY, not silently regenerated", rel, want[0], want[1], code, id)
		}
	}
	for rel := range interproceduralOrderingBaseline {
		if !seen[rel] {
			t.Fatalf("baseline entry %s was not found among the walked fixtures -- corpus shrank or the entry is stale", rel)
		}
	}
}
