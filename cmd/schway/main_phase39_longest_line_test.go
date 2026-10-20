package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/szTheory/schway/internal/compiler/testsupport"
)

func phase39RunFixture() (string, string) {
	return testsupport.ProjectPath("examples", "longest_line", "longest_line.schway"),
		testsupport.ProjectPath("examples", "crc32", "file_bytes.bindings.json")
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
