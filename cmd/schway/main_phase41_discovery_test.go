package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/szTheory/schway/internal/compiler/surfacemanifest"
	"github.com/szTheory/schway/internal/compiler/testsupport"
)

type phase41InstalledSurface struct {
	Schema       string `json:"schema"`
	Restrictions []struct {
		ID          string   `json:"id"`
		Syntax      string   `json:"syntax"`
		Contexts    []string `json:"contexts"`
		Constraints []string `json:"constraints"`
	} `json:"restrictions"`
}

func phase41RunInstalledSurface(t *testing.T) phase41InstalledSurface {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "run", "./cmd/schway", "surface", "--json")
	command.Dir = testsupport.ProjectPath()
	command.Env = append(os.Environ(), "GOCACHE=/tmp/ai-lang-verification-gocache")
	output, stderr, err := testsupport.RunBounded(command)
	if err != nil {
		t.Fatalf("execute installed schway surface --json: %v\n%s", err, stderr)
	}
	var manifest phase41InstalledSurface
	if err := json.Unmarshal(output, &manifest); err != nil {
		t.Fatalf("decode installed surface JSON: %v\n%s", err, output)
	}
	return manifest
}

func TestPhase41InstalledUnitSurface(t *testing.T) {
	manifest := phase41RunInstalledSurface(t)
	routeFound := false
	for _, route := range manifest.Restrictions {
		if route.ID == "unit_file_output_route" {
			routeFound = route.Syntax == "PathToken -> Unit main { acquire FileBytes; borrow ByteView; call unary function returning an imported flat U64 record; project required U64 locals; release; write*; return Unit }"
			if !routeFound {
				t.Fatalf("installed Unit route syntax is stale: %q", route.Syntax)
			}
			break
		}
	}
	if !routeFound {
		t.Fatal("installed surface omits the bounded Unit file-output route")
	}

	children := []string{"installed-json", "unit-interpreter", "unit-native", "legacy-u64"}
	seen := make(map[string]bool, len(children))
	input := phase39WriteBytes(t, t.TempDir(), "installed-wc.bin", []byte("a b\n"))
	empty := phase39WriteBytes(t, t.TempDir(), "installed-wc-empty.bin", nil)
	wc, wcManifest := phase41WCRunFixture(t)
	run := func(name string, check func(*testing.T)) {
		t.Run(name, check)
		if seen[name] {
			t.Errorf("duplicate installed Unit surface subject %q", name)
			return
		}
		seen[name] = true
	}
	run("installed-json", func(t *testing.T) {
		if manifest.Schema != surfacemanifest.Schema {
			t.Fatalf("installed surface schema=%q, want %q", manifest.Schema, surfacemanifest.Schema)
		}
		found := false
		for _, restriction := range manifest.Restrictions {
			if restriction.ID == "unit_file_output_route" {
				found = strings.Contains(strings.Join(restriction.Contexts, " "), "specialized file-owner Unit output route") &&
					strings.Contains(strings.Join(restriction.Constraints, " "), "no implicit value serialization or trailing newline")
			}
		}
		if !found {
			t.Fatal("installed JSON route omits its bounded explicit-output behavior")
		}
	})
	run("unit-interpreter", func(t *testing.T) {
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("interpreter", wc, "", input))
		if code != 0 || stdout != "1 2 4\n" || stderr != "" {
			t.Fatalf("described interpreter wc tuple=(%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "1 2 4\n")
		}
		code, stdout, stderr = captureLangRun(t, phase37RunArgs("interpreter", wc, "", empty))
		if code != 0 || stdout != "0 0 0\n" || stderr != "" {
			t.Fatalf("described empty interpreter wc tuple=(%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "0 0 0\n")
		}
	})
	run("unit-native", func(t *testing.T) {
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("native", wc, wcManifest, input))
		if code != 0 || stdout != "1 2 4\n" || stderr != "" {
			t.Fatalf("described native wc tuple=(%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "1 2 4\n")
		}
		code, stdout, stderr = captureLangRun(t, phase37RunArgs("native", wc, wcManifest, empty))
		if code != 0 || stdout != "0 0 0\n" || stderr != "" {
			t.Fatalf("described empty native wc tuple=(%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "0 0 0\n")
		}
	})
	run("legacy-u64", func(t *testing.T) {
		longestLine, legacyManifest := phase39RunFixture()
		for _, engine := range []string{"interpreter", "native"} {
			manifestPath := ""
			if engine == "native" {
				manifestPath = legacyManifest
			}
			code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, longestLine, manifestPath, input))
			if code != 0 || stdout != "3\n" || stderr != "" {
				t.Fatalf("legacy %s tuple=(%d,%q,%q), want (0,%q,empty)", engine, code, stdout, stderr, "3\n")
			}
		}
	})
	if len(seen) != len(children) {
		t.Fatalf("installed Unit surface subjects=%d, want %d (seen %v)", len(seen), len(children), seen)
	}
	for _, child := range children {
		if !seen[child] {
			t.Errorf("required installed Unit surface subject %q did not execute", child)
		}
	}
}
