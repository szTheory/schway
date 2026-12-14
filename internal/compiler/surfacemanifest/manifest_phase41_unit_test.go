package surfacemanifest

import (
	"strings"
	"testing"
)

const phase41UnitRouteSyntax = "PathToken -> Unit main { acquire FileBytes; borrow ByteView; call unary function returning an imported flat U64 record; project required U64 locals; release; write*; return Unit }"

func phase41UnitOwnerRouteSurfaceIssues(manifest Manifest) []string {
	var issues []string
	route, found := phase40ProductSurfaceEntry(manifest.Restrictions, "unit_file_output_route")
	if !found {
		return []string{"unit_file_output_route is absent"}
	}
	if route.Syntax != phase41UnitRouteSyntax {
		issues = append(issues, "Unit file route syntax is stale or overbroad")
	}
	if !contains(route.Contexts, "specialized file-owner Unit output route") {
		issues = append(issues, "Unit file route context is absent")
	}
	for _, required := range []string{
		"Only the root PathToken -> Unit main entry may acquire one bounded FileBytes owner",
		"call one unary ByteView -> flat all-U64 record function whose record type is imported from a library module",
		"The imported record type must be explicitly named from its defining module",
		"projected fields must bind U64 locals",
		"Helper functions retain existing scalar loops and branches; the entry body itself cannot loop or branch",
		"Release follows the last ByteView read and precedes the first output write",
		"Only explicit write_text literal, write_u64 bound-local and write_newline operations contribute output",
		"Unit adds no implicit value serialization or trailing newline",
		"Extra foreign or scalar calls, owner-live output, post-release ByteView use, authority-bearing results and nested/resource products remain refused staging limits",
		"The checked FileBytes binding chooses its input cap; this route does not make that cap universal",
		"Application output uses the current 65,536-byte bound",
	} {
		if !phase40HasSurfaceText(route.Constraints, required) {
			issues = append(issues, "Unit file route omits "+required)
		}
	}
	for _, overstatement := range []string{
		"entry loops or branches are admitted",
		"extra foreign or scalar calls are admitted",
		"output while the owner is live is admitted",
		"post-release ByteView use is admitted",
		"authority-bearing or nested/resource products are admitted",
		"Unit output adds an implicit newline",
	} {
		if phase40HasSurfaceText(route.Constraints, overstatement) {
			issues = append(issues, "Unit file route overstates "+overstatement)
		}
	}

	legacy, legacyFound := phase40ProductSurfaceEntry(manifest.Restrictions, "product_owner_route")
	if !legacyFound || legacy.Syntax != "PathToken -> U64 main { acquire FileBytes; borrow ByteView; unary scan(ByteView) returning an imported record; project record.field; release; return U64 }" ||
		!phase40HasSurfaceText(legacy.Constraints, "ordinary decimal value followed by one newline") {
		issues = append(issues, "legacy U64 owner route or decimal-plus-LF output description changed")
	}
	unit, unitFound := phase40ProductSurfaceType(manifest.Types, "unit")
	if !unitFound || !contains(unit.Contexts, "specialized file-owner Unit output route") ||
		!phase40HasSurfaceText(unit.Constraints, "no implicit value serialization or trailing newline") {
		issues = append(issues, "Unit type omits its explicit file-output behavior")
	}
	fileLimit, fileLimitFound := phase40ProductSurfaceEntry(manifest.Restrictions, "filebytes_limit")
	if !fileLimitFound || !phase40HasSurfaceText(fileLimit.Constraints, "does not publish a universal 65536-byte FileBytes language limit") {
		issues = append(issues, "file input cap is incorrectly described as universal")
	}
	outputLimit, outputLimitFound := phase40ProductSurfaceLimit(manifest.Limits, "application.output_bytes")
	if !outputLimitFound || outputLimit.Value != 65536 {
		issues = append(issues, "application output bound is not 65536 bytes")
	}
	return issues
}

func TestPhase41UnitOwnerRouteSurface(t *testing.T) {
	manifest := Current()
	if issues := phase41UnitOwnerRouteSurfaceIssues(manifest); len(issues) != 0 {
		t.Fatalf("current Unit owner route surface is inaccurate: %s", strings.Join(issues, "; "))
	}

	children := []string{"stale-route", "overstated-route", "missing-refusal", "wrong-cap"}
	seen := make(map[string]bool, len(children))
	for _, child := range children {
		child := child
		t.Run(child, func(t *testing.T) {
			if seen[child] {
				t.Fatalf("duplicate Unit owner-route surface subject %q", child)
			}
			seen[child] = true
			candidate := manifest
			candidate.Restrictions = append([]Entry(nil), manifest.Restrictions...)
			candidate.Limits = append([]Limit(nil), manifest.Limits...)
			routeIndex := -1
			for index := range candidate.Restrictions {
				if candidate.Restrictions[index].ID == "unit_file_output_route" {
					routeIndex = index
					break
				}
			}
			if routeIndex < 0 {
				t.Fatal("current Unit owner route is missing")
			}
			switch child {
			case "stale-route":
				candidate.Restrictions[routeIndex].Syntax = "PathToken -> U64 main { acquire; borrow; project one field; release; return U64 }"
			case "overstated-route":
				candidate.Restrictions[routeIndex].Constraints = append(candidate.Restrictions[routeIndex].Constraints, "Entry loops or branches are admitted, including output while the owner is live.")
			case "missing-refusal":
				constraints := candidate.Restrictions[routeIndex].Constraints
				kept := constraints[:0]
				for _, constraint := range constraints {
					if !strings.Contains(constraint, "authority-bearing results and nested/resource products remain refused") {
						kept = append(kept, constraint)
					}
				}
				candidate.Restrictions[routeIndex].Constraints = kept
			case "wrong-cap":
				candidate.Restrictions[routeIndex].Constraints = append(candidate.Restrictions[routeIndex].Constraints, "Application output uses an 18-byte bound.")
				for index := range candidate.Limits {
					if candidate.Limits[index].ID == "application.output_bytes" {
						candidate.Limits[index].Value = 18
					}
				}
			}
			if issues := phase41UnitOwnerRouteSurfaceIssues(candidate); len(issues) == 0 {
				t.Fatalf("%s surface mutation passed independent Unit route controls", child)
			}
		})
	}
	if len(seen) != len(children) {
		t.Fatalf("Unit owner-route subjects = %d, want %d", len(seen), len(children))
	}
}
