package surfacemanifest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase40ProductSurfaceEntry(entries []Entry, id string) (Entry, bool) {
	for _, item := range entries {
		if item.ID == id {
			return item, true
		}
	}
	return Entry{}, false
}

func phase40ProductSurfaceType(entries []TypeEntry, id string) (TypeEntry, bool) {
	for _, item := range entries {
		if item.ID == id {
			return item, true
		}
	}
	return TypeEntry{}, false
}

func phase40ProductSurfaceLimit(entries []Limit, id string) (Limit, bool) {
	for _, item := range entries {
		if item.ID == id {
			return item, true
		}
	}
	return Limit{}, false
}

func phase40HasSurfaceText(values []string, needle string) bool {
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func phase40ProductSurfaceIssues(manifest Manifest) []string {
	var issues []string
	product, ok := phase40ProductSurfaceType(manifest.Types, "u64_record")
	if !ok {
		issues = append(issues, "u64_record type is absent")
	} else {
		if product.Syntax != "record Name { field: U64 }" || product.Arity != 0 {
			issues = append(issues, "record syntax or arity is inaccurate")
		}
		for _, context := range []string{"local named-field construction", "by-value local return", "local field projection"} {
			if !contains(product.Contexts, context) {
				issues = append(issues, "record type omits context "+context)
			}
		}
		if !phase40HasSurfaceText(product.Constraints, "all fields") || !phase40HasSurfaceText(product.Constraints, "U64") {
			issues = append(issues, "record type does not state complete U64 field requirements")
		}
		for _, context := range product.Contexts {
			lower := strings.ToLower(context)
			if strings.Contains(lower, "parameter") || strings.Contains(lower, "owner") || strings.Contains(lower, "unit") {
				issues = append(issues, "record type overstates an unadmitted context: "+context)
			}
		}
	}
	let, ok := phase40ProductSurfaceEntry(manifest.Statements, "let")
	if !ok || !contains(let.Contexts, "local record values") {
		issues = append(issues, "let does not publish local record bindings")
	}
	values, ok := phase40ProductSurfaceEntry(manifest.Restrictions, "local_record_values")
	if !ok {
		issues = append(issues, "local record value restriction is absent")
	} else {
		for _, required := range []string{"declaration-order fields", "complete initialization", "source order"} {
			if !phase40HasSurfaceText(values.Constraints, required) {
				issues = append(issues, "local record restriction omits "+required)
			}
		}
		if phase40HasSurfaceText(values.Contexts, "general product parameter") || phase40HasSurfaceText(values.Contexts, "imported record") || phase40HasSurfaceText(values.Contexts, "owner route") {
			issues = append(issues, "local record restriction advertises an unadmitted context")
		}
	}
	for id, want := range map[string]int64{
		"product.fields_per_record":   64,
		"product.source_cells":        16384,
		"product.raw_cells":           65536,
		"product.metadata_bytes":      4194304,
		"product.charged_work":        262160,
		"product.merged_source_cells": 65536,
	} {
		got, found := phase40ProductSurfaceLimit(manifest.Limits, id)
		if !found || got.Value != want {
			issues = append(issues, fmt.Sprintf("limit %s = %+v, want %d", id, got, want))
		}
	}
	unit, ok := phase40ProductSurfaceType(manifest.Types, "unit")
	if !ok || phase40HasSurfaceText(unit.Contexts, "record") || phase40HasSurfaceText(unit.Constraints, "product result") {
		issues = append(issues, "Unit overstates a record result or entry context")
	}
	refusal := false
	for _, item := range manifest.Refusals {
		if item.Code == "surface.unsupported_product_form" && strings.Contains(item.Hint, "product parameters") && strings.Contains(item.Hint, "resource") {
			refusal = true
		}
	}
	if !refusal {
		issues = append(issues, "unsupported product-form refusal is absent or not actionable")
	}
	return issues
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func TestPhase40LocalProductSurface(t *testing.T) {
	children := []string{
		"complete-construction", "let-projection", "bound-local-return", "arbitrary-field-order", "current-budgets",
		"product-parameters-refused", "nested-authority-refused", "explicit-type-imports", "owner-product-route",
		"Unit-entry-absent", "stale-manifest-control", "overstated-form-control",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate surface subject %q", child)
			}
			seen[child] = true
			manifest := Current()
			switch child {
			case "complete-construction", "let-projection", "bound-local-return", "arbitrary-field-order", "current-budgets", "product-parameters-refused", "nested-authority-refused", "explicit-type-imports", "owner-product-route", "Unit-entry-absent":
				if issues := phase40ProductSurfaceIssues(manifest); len(issues) != 0 {
					t.Fatalf("current product surface is inaccurate: %s", strings.Join(issues, "; "))
				}
			case "stale-manifest-control":
				for index := range manifest.Limits {
					if manifest.Limits[index].ID == "product.raw_cells" {
						manifest.Limits[index].Value--
					}
				}
				if issues := phase40ProductSurfaceIssues(manifest); len(issues) == 0 {
					t.Fatal("stale raw-cell cap did not invalidate the surface contract")
				}
			case "overstated-form-control":
				for index := range manifest.Types {
					if manifest.Types[index].ID == "u64_record" {
						manifest.Types[index].Contexts = append(manifest.Types[index].Contexts, "general product parameters")
					}
				}
				if issues := phase40ProductSurfaceIssues(manifest); len(issues) == 0 {
					t.Fatal("overstated parameter support did not invalidate the surface contract")
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("surface subjects=%d seen=%d", len(children), len(seen))
	}
}

func TestPhase40ProductWorkManifestUsesExactContract(t *testing.T) {
	limit, ok := phase40ProductSurfaceLimit(Current().Limits, "product.charged_work")
	if !ok || limit.Value != 262160 || !strings.Contains(limit.Meaning, "min(4*C+16,262160)") ||
		!strings.Contains(limit.Meaning, "plus one cell per function, block, edge and operation") {
		t.Fatalf("manifest does not publish the exact per-peer work contract: %+v", limit)
	}
}

func phase40TypeImportSurfaceIssues(manifest Manifest) []string {
	var issues []string
	product, found := phase40ProductSurfaceType(manifest.Types, "u64_record")
	if !found {
		return []string{"u64_record type is absent"}
	}
	if !contains(product.Contexts, "explicitly imported product types") {
		issues = append(issues, "record type omits explicit imported-type context")
	}
	if !phase40HasSurfaceText(product.Constraints, "all fields") || !phase40HasSurfaceText(product.Constraints, "projection") || !phase40HasSurfaceText(product.Constraints, "no per-field privacy") {
		issues = append(issues, "record type does not expose all fields for construction and projection")
	}
	imports, found := phase40ProductSurfaceEntry(manifest.Restrictions, "product_type_imports")
	if !found {
		issues = append(issues, "product type import rule is absent")
		return issues
	}
	if !strings.Contains(imports.Syntax, "type Name") || !strings.Contains(imports.Syntax, "fn name") || !phase40HasSurfaceText(imports.Contexts, "explicit product type import") {
		issues = append(issues, "type/function import syntax or visibility context is missing")
	}
	if phase40HasSurfaceText(imports.Constraints, "not admitted") || phase40HasSurfaceText(imports.Constraints, "inferred result imports its type implicitly") || !phase40HasSurfaceText(imports.Constraints, "inferred result") || !phase40HasSurfaceText(imports.Constraints, "re-export") || !phase40HasSurfaceText(imports.Constraints, "ABI") {
		issues = append(issues, "import constraints omit inferred-result, re-export or ABI boundaries")
	}
	return issues
}

func TestPhase40TypeImportSurface(t *testing.T) {
	children := []string{"type-and-function-items", "explicit-inferred-result-type-import", "complete-field-visibility", "re-export-absent", "privacy-absent", "no-ABI-claim", "stale-manifest-control", "overstated-form-control"}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			seen[child] = true
			manifest := Current()
			switch child {
			case "stale-manifest-control":
				for index := range manifest.Restrictions {
					if manifest.Restrictions[index].ID == "product_type_imports" {
						manifest.Restrictions[index].Constraints = nil
					}
				}
				if issues := phase40TypeImportSurfaceIssues(manifest); len(issues) == 0 {
					t.Fatal("stale product-type import restriction passed surface controls")
				}
			case "overstated-form-control":
				for index := range manifest.Restrictions {
					if manifest.Restrictions[index].ID == "product_type_imports" {
						manifest.Restrictions[index].Constraints = append(manifest.Restrictions[index].Constraints, "An inferred result imports its type implicitly.")
					}
				}
				if issues := phase40TypeImportSurfaceIssues(manifest); len(issues) == 0 {
					t.Fatal("overstated inferred type visibility passed surface controls")
				}
			default:
				if issues := phase40TypeImportSurfaceIssues(manifest); len(issues) != 0 {
					t.Fatalf("current type-import surface is inaccurate: %s", strings.Join(issues, "; "))
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("type-import surface subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40ProductOwnerSurfaceIssues(manifest Manifest) []string {
	var issues []string
	route, found := phase40ProductSurfaceEntry(manifest.Restrictions, "product_owner_route")
	if !found {
		return []string{"product_owner_route is absent"}
	}
	for _, text := range []string{"PathToken", "ByteView", "U64", "imported", "projection", "release"} {
		if !strings.Contains(route.Syntax, text) && !phase40HasSurfaceText(route.Constraints, text) {
			issues = append(issues, "owner route omits "+text)
		}
	}
	if !contains(route.Contexts, "specialized file-owner route") {
		issues = append(issues, "owner route context is absent")
	}
	if !phase40HasSurfaceText(route.Constraints, "one named U64 projection") || !phase40HasSurfaceText(route.Constraints, "release after the final ByteView read") || !phase40HasSurfaceText(route.Constraints, "current U64 stdout behavior") {
		issues = append(issues, "owner route does not describe projection, release order and U64 output")
	}
	for _, prohibited := range []string{"Unit entry is admitted", "product parameters are admitted", "general owner/scalar interleaving is admitted"} {
		if phase40HasSurfaceText(route.Constraints, prohibited) || phase40HasSurfaceText(route.Contexts, prohibited) {
			issues = append(issues, "owner route overstates "+prohibited)
		}
	}
	unit, unitFound := phase40ProductSurfaceType(manifest.Types, "unit")
	if !unitFound || phase40HasSurfaceText(unit.Contexts, "file-owner product entry") || phase40HasSurfaceText(unit.Constraints, "product result") {
		issues = append(issues, "Unit entry remains outside the owner route")
	}
	return issues
}

func TestPhase40OwnerRouteSurface(t *testing.T) {
	children := []string{
		"valid-route", "ordinary-U64-file-entry", "imported-type-and-function", "projection-before-release", "current-U64-stdout",
		"Unit-entry-separate-output-route", "product-parameter-refused", "interleaving-refused", "stale-route-copy-control", "overstated-route-control",
	}
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate owner-route surface subject %q", child)
			}
			seen[child] = true
			manifest := Current()
			if child == "stale-route-copy-control" {
				for index := range manifest.Restrictions {
					if manifest.Restrictions[index].ID == "product_owner_route" {
						manifest.Restrictions[index].Syntax = "PathToken -> U64 main calls scan and releases"
						manifest.Restrictions[index].Constraints = []string{"Product values are not admitted on a file-owner route."}
					}
				}
				if issues := phase40ProductOwnerSurfaceIssues(manifest); len(issues) == 0 {
					t.Fatal("stale route copy did not invalidate the owner surface")
				}
				return
			}
			if child == "overstated-route-control" {
				for index := range manifest.Restrictions {
					if manifest.Restrictions[index].ID == "product_owner_route" {
						manifest.Restrictions[index].Constraints = append(manifest.Restrictions[index].Constraints, "Unit entry is admitted.")
					}
				}
				if issues := phase40ProductOwnerSurfaceIssues(manifest); len(issues) == 0 {
					t.Fatal("overstated Unit entry did not invalidate the owner surface")
				}
				return
			}
			if child == "Unit-entry-separate-output-route" {
				if issues := phase41UnitOwnerRouteSurfaceIssues(manifest); len(issues) != 0 {
					t.Fatalf("separate Unit output route is inaccurate: %s", strings.Join(issues, "; "))
				}
				return
			}
			if issues := phase40ProductOwnerSurfaceIssues(manifest); len(issues) != 0 {
				t.Fatalf("owner-route surface is inaccurate for %s: %s", child, strings.Join(issues, "; "))
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("owner-route surface subjects=%d seen=%d", len(children), len(seen))
	}
}

func phase40SharedScanSurfaceIssues(manifest Manifest) []string {
	issues := append([]string(nil), phase40ProductSurfaceIssues(manifest)...)
	issues = append(issues, phase40TypeImportSurfaceIssues(manifest)...)
	issues = append(issues, phase40ProductOwnerSurfaceIssues(manifest)...)
	scan, found := phase40ProductSurfaceEntry(manifest.Restrictions, "shared_scan_result")
	if !found {
		return append(issues, "shared_scan_result is absent")
	}
	if scan.Syntax != "fn scan(ByteView) -> ScanStats" {
		issues = append(issues, "shared scan syntax does not name the actual imported product API")
	}
	for _, context := range []string{"imported lib.scan consumer", "specialized file-owner route"} {
		if !contains(scan.Contexts, context) {
			issues = append(issues, "shared scan omits context "+context)
		}
	}
	for _, constraint := range []string{
		"one scalar loop", "each byte once", "constructed after the loop", "lines field counts LF",
		"words count", "bytes count every raw byte", "longest_line_bytes excludes LF", "final unterminated suffix",
	} {
		if !phase40HasSurfaceText(scan.Constraints, constraint) {
			issues = append(issues, "shared scan omits constraint "+constraint)
		}
	}
	for _, value := range append(append([]string(nil), scan.Contexts...), scan.Constraints...) {
		lower := strings.ToLower(value)
		if strings.Contains(lower, "unit output") || strings.Contains(lower, "product parameter") || strings.Contains(lower, "external abi") {
			issues = append(issues, "shared scan overstates an unadmitted context: "+value)
		}
	}
	return issues
}

func phase40InstalledSurface(t *testing.T) Manifest {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "run", "./cmd/schway", "surface", "--json")
	command.Dir = testsupport.ProjectPath()
	command.Env = append(os.Environ(), "GOCACHE=/tmp/ai-lang-verification-gocache")
	output, stderr, err := testsupport.RunBounded(command)
	if err != nil {
		t.Fatalf("run public schway surface --json route: %v\n%s", err, stderr)
	}
	var manifest Manifest
	if err := json.Unmarshal(output, &manifest); err != nil {
		t.Fatalf("decode public surface --json manifest: %v\n%s", err, output)
	}
	if manifest.Schema != Schema {
		t.Fatalf("public surface schema = %q, want %q", manifest.Schema, Schema)
	}
	return manifest
}

func TestPhase40InstalledProductSurface(t *testing.T) {
	children := []string{
		"installed-json-route", "complete-record", "explicit-type-import", "shared-scan", "narrow-owner-route",
		"current-budgets", "refused-neighbors", "stale-manifest-control", "overstated-product-control", "overstated-owner-control",
	}
	manifest := phase40InstalledSurface(t)
	seen := map[string]bool{}
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate installed surface subject %q", child)
			}
			seen[child] = true
			candidate := manifest
			candidate.Restrictions = append([]Entry(nil), manifest.Restrictions...)
			candidate.Types = append([]TypeEntry(nil), manifest.Types...)
			switch child {
			case "stale-manifest-control":
				for index := range candidate.Restrictions {
					if candidate.Restrictions[index].ID == "shared_scan_result" {
						candidate.Restrictions = append(candidate.Restrictions[:index], candidate.Restrictions[index+1:]...)
						break
					}
				}
				if issues := phase40SharedScanSurfaceIssues(candidate); len(issues) == 0 {
					t.Fatal("stale installed scan manifest passed the copied-surface controls")
				}
				return
			case "overstated-product-control":
				for index := range candidate.Types {
					if candidate.Types[index].ID == "u64_record" {
						candidate.Types[index].Contexts = append(candidate.Types[index].Contexts, "general product parameters")
					}
				}
				if issues := phase40SharedScanSurfaceIssues(candidate); len(issues) == 0 {
					t.Fatal("overstated product parameter support passed the copied-surface controls")
				}
				return
			case "overstated-owner-control":
				for index := range candidate.Restrictions {
					if candidate.Restrictions[index].ID == "product_owner_route" {
						candidate.Restrictions[index].Constraints = append(candidate.Restrictions[index].Constraints, "Unit entry is admitted.")
					}
				}
				if issues := phase40SharedScanSurfaceIssues(candidate); len(issues) == 0 {
					t.Fatal("overstated Unit owner route passed the copied-surface controls")
				}
				return
			default:
				if issues := phase40SharedScanSurfaceIssues(candidate); len(issues) != 0 {
					t.Fatalf("installed product surface is inaccurate for %s: %s", child, strings.Join(issues, "; "))
				}
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("installed surface subjects=%d, want %d", len(seen), len(children))
	}
}
