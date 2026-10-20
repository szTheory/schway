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

func phase39CopySourceClosure(t *testing.T, mutateScan func(string) string) (string, string) {
	t.Helper()
	source, _ := phase39RunFixture()
	root := t.TempDir()
	entryBytes, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	legacyLibraryPath := filepath.Join(filepath.Dir(source), "lib", "longest_line.schway")
	legacyLibraryBytes, err := os.ReadFile(legacyLibraryPath)
	if err != nil {
		t.Fatal(err)
	}
	scanPath := filepath.Join(filepath.Dir(source), "lib", "scan.schway")
	scanBytes, err := os.ReadFile(scanPath)
	if err != nil {
		t.Fatal(err)
	}
	if mutateScan != nil {
		scanBytes = []byte(mutateScan(string(scanBytes)))
	}
	entry := filepath.Join(root, "longest_line.schway")
	legacyLibrary := filepath.Join(root, "lib", "longest_line.schway")
	scan := filepath.Join(root, "lib", "scan.schway")
	if err := os.MkdirAll(filepath.Dir(scan), 0o700); err != nil {
		t.Fatal(err)
	}
	phase39WriteBytes(t, root, "longest_line.schway", entryBytes)
	phase39WriteBytes(t, filepath.Dir(legacyLibrary), "longest_line.schway", legacyLibraryBytes)
	phase39WriteBytes(t, filepath.Dir(scan), "scan.schway", scanBytes)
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
		filepath.Join(root, "lib", "scan.schway"),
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

	delimiterAnchor := "if current_byte == 10 {"
	finalSuffixAnchor := "  let retained_after_loop = maximum\n  if maximum < current {\n    maximum = current\n  } else {\n    maximum = retained_after_loop\n  }"
	mutations := []struct {
		name  string
		apply func(string) string
	}{
		{
			name: "wrong-delimiter",
			apply: func(source string) string {
				return phase39ReplaceUnique(t, source, delimiterAnchor, "if current_byte == 13 {")
			},
		},
		{
			name: "drop-final-suffix",
			apply: func(source string) string {
				return phase39ReplaceUnique(t, source, finalSuffixAnchor, "  let retained_after_loop = maximum\n  if current < maximum {\n    maximum = current\n  } else {\n    maximum = retained_after_loop\n  }")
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

func TestPhase39FileRunOutcomes(t *testing.T) {
	type successCase struct {
		name  string
		input []byte
		want  string
	}
	successes := []successCase{
		{name: "zero-non-lf-bytes", input: []byte{}, want: "0\n"},
		{name: "one-non-lf-byte", input: []byte{'x'}, want: "1\n"},
		{name: "maximum-minus-one-non-lf-bytes", input: bytes.Repeat([]byte{'x'}, 65535), want: "65535\n"},
		{name: "maximum-non-lf-bytes", input: bytes.Repeat([]byte{'x'}, 65536), want: "65536\n"},
		{name: "maximum-size-lf-only", input: bytes.Repeat([]byte{'\n'}, 65536), want: "0\n"},
		{name: "maximum-size-ending-lf", input: append(bytes.Repeat([]byte{'x'}, 65535), '\n'), want: "65535\n"},
	}
	if len(successes) != 6 {
		t.Fatalf("fixed successful boundary rows = %d, want 6", len(successes))
	}

	source, manifest := phase39RunFixture()
	inputRoot := t.TempDir()
	makeInput := func(parent, basename string, data []byte) (string, string) {
		t.Helper()
		dir := filepath.Join(inputRoot, parent)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		return phase39WriteBytes(t, dir, basename, data), dir
	}
	assertPrivate := func(stdout, stderr string, markers ...string) {
		t.Helper()
		for _, marker := range markers {
			if marker == "" {
				t.Fatal("private path marker must not be empty")
			}
			if strings.Contains(stdout, marker) || strings.Contains(stderr, marker) {
				t.Fatalf("private path marker %q leaked: stdout=%q stderr=%q", marker, stdout, stderr)
			}
		}
	}

	for _, engine := range []string{"interpreter", "native"} {
		t.Run(engine, func(t *testing.T) {
			manifestArg := ""
			if engine == "native" {
				manifestArg = manifest
			}
			for _, test := range successes {
				t.Run(test.name, func(t *testing.T) {
					path, _ := makeInput("phase39-success-"+test.name, "input.bin", test.input)
					code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, source, manifestArg, path))
					if code != 0 || stdout != test.want || stderr != "" {
						t.Fatalf("%s boundary result = (%d,%q,%q), want (0,%q,empty)", engine, code, stdout, stderr, test.want)
					}
				})
			}

			path, parent := makeInput("phase39 private parent marker", "--json ;$(literal) 雪.bin", []byte("x\nlast"))
			t.Run("opaque-path", func(t *testing.T) {
				code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, source, manifestArg, path))
				if code != 0 || stdout != "4\n" || stderr != "" {
					t.Fatalf("opaque path result = (%d,%q,%q), want (0,%q,empty)", code, stdout, stderr, "4\n")
				}
				assertPrivate(stdout, stderr, filepath.Base(parent), filepath.Base(path))
			})

			t.Run("typed-errors-have-exact-private-tuples", func(t *testing.T) {
				type failureCase struct {
					name   string
					path   string
					parent string
					base   string
					stderr string
				}
				oversize, oversizeParent := makeInput("phase39-private-oversize-parent-marker", "phase39-private-oversize-basename", bytes.Repeat([]byte{'x'}, 65537))
				missingDir := filepath.Join(inputRoot, "phase39-private-missing-parent-marker")
				if err := os.MkdirAll(missingDir, 0o700); err != nil {
					t.Fatal(err)
				}
				missing := filepath.Join(missingDir, "phase39-private-missing-basename")
				unreadable, unreadableParent := makeInput("phase39-private-unreadable-parent-marker", "phase39-private-unreadable-basename", []byte("secret bytes"))
				if err := os.Chmod(unreadable, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := os.Chmod(unreadable, 0o600); err != nil {
						t.Errorf("restore unreadable fixture permissions: %v", err)
					}
				})
				info, err := os.Stat(unreadable)
				if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0 {
					t.Fatalf("unreadable fixture metadata = (%v,%v), want regular mode-000 file", info, err)
				}
				probe, openErr := os.Open(unreadable)
				if openErr == nil {
					_ = probe.Close()
					t.Fatalf("environment blocker: mode-000 regular fixture remained readable on this host: %s", unreadable)
				}
				directory := filepath.Join(inputRoot, "phase39-private-directory-parent-marker", "phase39-private-directory-basename")
				if err := os.MkdirAll(directory, 0o700); err != nil {
					t.Fatal(err)
				}
				failures := []failureCase{
					{name: "cap-plus-one", path: oversize, parent: filepath.Base(oversizeParent), base: filepath.Base(oversize), stderr: "FileError.FileTooLarge\n"},
					{name: "missing-regular-file", path: missing, parent: filepath.Base(missingDir), base: filepath.Base(missing), stderr: "FileError.FileUnavailable\n"},
					{name: "unreadable-regular-file", path: unreadable, parent: filepath.Base(unreadableParent), base: filepath.Base(unreadable), stderr: "FileError.FileUnavailable\n"},
					{name: "directory-policy", path: directory, parent: filepath.Base(filepath.Dir(directory)), base: filepath.Base(directory), stderr: "FileError.FileUnavailable\n"},
				}
				if len(failures) != 4 {
					t.Fatalf("fixed refusal rows = %d, want 4", len(failures))
				}
				for _, test := range failures {
					t.Run(test.name, func(t *testing.T) {
						code, stdout, stderr := captureLangRun(t, phase37RunArgs(engine, source, manifestArg, test.path))
						if code != 65 || stdout != "" || stderr != test.stderr {
							t.Fatalf("%s refusal = (%d,%q,%q), want (65,empty,%q)", engine, code, stdout, stderr, test.stderr)
						}
						assertPrivate(stdout, stderr, test.parent, test.base)
					})
				}
			})
		})
	}
}
