package surfacemanifest

import (
	"fmt"
	"strings"
	"testing"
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
		"Unit-entry-refused", "product-parameter-refused", "interleaving-refused", "stale-route-copy-control", "overstated-route-control",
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
			if issues := phase40ProductOwnerSurfaceIssues(manifest); len(issues) != 0 {
				t.Fatalf("owner-route surface is inaccurate for %s: %s", child, strings.Join(issues, "; "))
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("owner-route surface subjects=%d seen=%d", len(children), len(seen))
	}
}
