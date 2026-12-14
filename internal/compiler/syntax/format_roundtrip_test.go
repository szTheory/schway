package syntax

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Idempotence alone accepts output that no longer parses. Every clean source
// must format to a clean source with the same non-trivia tokens.
func TestFormatPreservesParsedSource(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	sources := map[string][]byte{
		"record-two-field": []byte("module a.b\nexport {}\nrecord Pair { left: U64\nright: U64 }\n"),
		"record-comments":  []byte("module a.b\nexport {}\nrecord Pair {\n  // lead\n  left: U64 // trailing\n  // own line\n  right: U64\n}\n"),
	}
	for _, top := range []string{"examples", "testdata"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".schway") {
				return err
			}
			data, err := os.ReadFile(path)
			sources[path] = data
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	tokens := func(tree Tree) string {
		var out bytes.Buffer
		for _, token := range tree.Tokens {
			if token.Kind != TokenWhitespace && token.Kind != TokenEOF {
				out.WriteString(strings.TrimRight(token.Text, " \t\r") + "\x00")
			}
		}
		return out.String()
	}
	for _, name := range []string{"record-two-field", "record-comments"} {
		if problems := Parse(sources[name]).Diagnostics; len(problems) != 0 {
			t.Fatalf("fixture %s does not parse: %v", name, problems)
		}
	}
	clean := 0
	for name, source := range sources {
		parsed := Parse(source)
		if len(parsed.Diagnostics) != 0 {
			continue
		}
		clean++
		formatted := Format(parsed.Tree)
		again := Parse(formatted)
		if len(again.Diagnostics) != 0 {
			t.Errorf("%s: formatted output does not parse: %s\n%s", name, again.Diagnostics[0].Code, formatted)
			continue
		}
		if tokens(parsed.Tree) != tokens(again.Tree) {
			t.Errorf("%s: formatting changed the token stream\n%s", name, formatted)
		}
		if !bytes.Equal(formatted, Format(again.Tree)) {
			t.Errorf("%s: formatting is not idempotent", name)
		}
	}
	if clean < 100 {
		t.Fatalf("only %d clean sources were checked", clean)
	}
	want := "record Pair {\n  // lead\n  left: U64 // trailing\n  // own line\n  right: U64\n}\n"
	if got := string(Format(Parse(sources["record-comments"]).Tree)); !strings.HasSuffix(got, want) {
		t.Errorf("record layout = %q, want suffix %q", got, want)
	}
}
