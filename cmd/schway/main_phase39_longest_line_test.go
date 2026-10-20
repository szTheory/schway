package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase39RunFixture() (string, string) {
	return testsupport.ProjectPath("examples", "longest_line", "longest_line.schway"),
		testsupport.ProjectPath("examples", "longest_line", "file_bytes.bindings.json")
}

func phase39WriteBytes(t *testing.T, dir, name string, contents []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func phase39CopySourceClosure(t *testing.T, mutateLibrary func(string) string) (string, string) {
	t.Helper()
	source, _ := phase39RunFixture()
	root := t.TempDir()
	entryBytes, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	libraryPath := filepath.Join(filepath.Dir(source), "lib", "longest_line.schway")
	libraryBytes, err := os.ReadFile(libraryPath)
	if err != nil {
		t.Fatal(err)
	}
	if mutateLibrary != nil {
		libraryBytes = []byte(mutateLibrary(string(libraryBytes)))
	}
	entry := filepath.Join(root, "longest_line.schway")
	library := filepath.Join(root, "lib", "longest_line.schway")
	if err := os.MkdirAll(filepath.Dir(library), 0o700); err != nil {
		t.Fatal(err)
	}
	phase39WriteBytes(t, root, "longest_line.schway", entryBytes)
	phase39WriteBytes(t, filepath.Dir(library), "longest_line.schway", libraryBytes)
	for _, name := range []string{"adapter.c", "adapter.h", "file_bytes.bindings.json"} {
		canonical := testsupport.ProjectPath("examples", "longest_line", name)
		contents, err := os.ReadFile(canonical)
		if err != nil {
			t.Fatal(err)
		}
		phase39WriteBytes(t, root, name, contents)
	}
	return entry, filepath.Join(root, "file_bytes.bindings.json")
}

func phase39ReplaceUnique(t *testing.T, source, anchor, replacement string) string {
	t.Helper()
	if count := strings.Count(source, anchor); count != 1 {
		t.Fatalf("mutation anchor occurs %d times, want exactly once: %q", count, anchor)
	}
	return strings.Replace(source, anchor, replacement, 1)
}

func phase39TrackedSnapshot(t *testing.T) map[string][]byte {
	t.Helper()
	source, _ := phase39RunFixture()
	root := filepath.Dir(source)
	paths := []string{
		source,
		filepath.Join(root, "lib", "longest_line.schway"),
		filepath.Join(root, "adapter.c"),
		filepath.Join(root, "adapter.h"),
		filepath.Join(root, "file_bytes.bindings.json"),
	}
	snapshot := make(map[string][]byte, len(paths))
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		snapshot[path] = contents
	}
	return snapshot
}

func phase39AssertSnapshot(t *testing.T, snapshot map[string][]byte) {
	t.Helper()
	for path, before := range snapshot {
		after, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("read tracked file after private mutation: %s: %v", path, err)
			continue
		}
		if !bytes.Equal(after, before) {
			t.Errorf("private mutation changed tracked bytes: %s", path)
		}
	}
}

func phase39AssertPublicAnswer(t *testing.T, engine, source, manifest, path, want string) {
	t.Helper()
	manifestArg := ""
	if engine == "native" {
		manifestArg = manifest
	}
	code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, source, manifestArg, path))
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("%s file result = (%d,%q,%q), want (0,%q,empty)", engine, code, stdout, stderr, want)
	}
}

func TestPhase39LongestLinePublicFileRunTracer(t *testing.T) {
	source, manifest := phase39RunFixture()
	inputDir := t.TempDir()
	path := filepath.Join(inputDir, "longest-line input.bin")
	if err := os.WriteFile(path, []byte("x\nlast"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("interpreter-with-clang-unavailable", func(t *testing.T) {
		bin := t.TempDir()
		sentinel := filepath.Join(t.TempDir(), "clang-was-invoked")
		clang := filepath.Join(bin, "clang")
		script := "#!/bin/sh\n: > " + sentinel + "\nexit 99\n"
		if err := os.WriteFile(clang, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("interpreter", source, "", path))
		if code != 0 || stdout != "4\n" || stderr != "" {
			t.Fatalf("interpreter longest-line run = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
		}
		if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
			t.Fatalf("interpreter invoked Clang; sentinel stat err=%v", err)
		}
	})

	t.Run("native-private-one-shot", func(t *testing.T) {
		tempRoot := t.TempDir()
		t.Setenv("TMPDIR", tempRoot)
		code, stdout, stderr := captureLangRun(t, phase37RunArgs("native", source, manifest, path))
		if code != 0 || stdout != "4\n" || stderr != "" {
			t.Fatalf("native longest-line run = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
		}
		entries, err := os.ReadDir(tempRoot)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("native private build artifacts leaked: %v", entries)
		}
	})
}

func TestPhase39LongestLinePublicFileMatrix(t *testing.T) {
	type vector struct {
		name  string
		input []byte
		want  string
	}
	cases := []vector{
		{name: "empty", input: []byte{}, want: "0\n"},
		{name: "lf-only", input: []byte("\n"), want: "0\n"},
		{name: "two-lf", input: []byte("\n\n"), want: "0\n"},
		{name: "one-byte-lf", input: []byte("a\n"), want: "1\n"},
		{name: "crlf", input: []byte("\r\n"), want: "1\n"},
		{name: "nul-byte", input: []byte{'a', 0x00, 'b', 'c'}, want: "4\n"},
		{name: "unterminated-suffix", input: []byte("x\nlast"), want: "4\n"},
		{name: "high-bytes", input: []byte{0xc3, 0xa9}, want: "2\n"},
		{name: "middle-shorter", input: []byte("ab\nc"), want: "2\n"},
		{name: "two-equal-lines", input: []byte("ab\ncd\n"), want: "2\n"},
	}
	if len(cases) != 10 {
		t.Fatalf("literal answer rows = %d, want 10", len(cases))
	}
	source, manifest := phase39RunFixture()
	inputs := t.TempDir()
	subjects := 0
	for _, test := range cases {
		path := phase39WriteBytes(t, inputs, test.name+".bin", test.input)
		for _, engine := range []string{"interpreter", "native"} {
			t.Run(test.name+"/"+engine, func(t *testing.T) {
				phase39AssertPublicAnswer(t, engine, source, manifest, path, test.want)
				subjects++
			})
		}
	}
	if subjects != 20 {
		t.Fatalf("successful public matrix subjects = %d, want 20", subjects)
	}
}

func TestPhase39LongestLinePublicMutationControls(t *testing.T) {
	snapshot := phase39TrackedSnapshot(t)
	t.Cleanup(func() { phase39AssertSnapshot(t, snapshot) })
	path := phase39WriteBytes(t, t.TempDir(), "x-lf-last.bin", []byte("x\nlast"))
	source, manifest := phase39RunFixture()
	faithfulSubjects := 0
	for _, engine := range []string{"interpreter", "native"} {
		t.Run("faithful/"+engine, func(t *testing.T) {
			phase39AssertPublicAnswer(t, engine, source, manifest, path, "4\n")
			faithfulSubjects++
		})
	}
	if faithfulSubjects != 2 {
		t.Fatalf("faithful public subjects = %d, want 2", faithfulSubjects)
	}

	delimiterAnchor := "byte_at(bytes, index) == 10"
	finalSuffixAnchor := "  let retained_after_loop = maximum\n  if maximum < current {\n    maximum = current\n  } else {\n    maximum = retained_after_loop\n  }\n  maximum"
	mutations := []struct {
		name  string
		apply func(string) string
	}{
		{
			name: "wrong-delimiter",
			apply: func(source string) string {
				return phase39ReplaceUnique(t, source, delimiterAnchor, "byte_at(bytes, index) == 13")
			},
		},
		{
			name: "drop-final-suffix",
			apply: func(source string) string {
				return phase39ReplaceUnique(t, source, finalSuffixAnchor, "  maximum")
			},
		},
	}
	mutantSubjects := 0
	for _, mutation := range mutations {
		mutantSource, mutantManifest := phase39CopySourceClosure(t, mutation.apply)
		for _, engine := range []string{"interpreter", "native"} {
			t.Run(mutation.name+"/"+engine, func(t *testing.T) {
				manifestArg := ""
				if engine == "native" {
					manifestArg = mutantManifest
				}
				code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, mutantSource, manifestArg, path))
				if code != 0 || stderr != "" || !strings.HasSuffix(stdout, "\n") || strings.Count(stdout, "\n") != 1 {
					t.Fatalf("%s mutant did not execute cleanly: (%d,%q,%q)", mutation.name, code, stdout, stderr)
				}
				value, err := strconv.ParseUint(strings.TrimSuffix(stdout, "\n"), 10, 64)
				if err != nil {
					t.Fatalf("%s mutant output is not a decimal U64: %q: %v", mutation.name, stdout, err)
				}
				if value == 4 {
					t.Fatalf("%s mutant returned independent answer 4", mutation.name)
				}
				mutantSubjects++
			})
		}
	}
	if mutantSubjects != 4 {
		t.Fatalf("reached public mutation subjects = %d, want 4", mutantSubjects)
	}
}
