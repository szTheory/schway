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
		"body-match-after-assignment": []byte("module a.b\nexport {}\ndata T = | X | Y\nfn main(t: T) -> T {\n  let a = t\n  a = t\n  match a {\n    X => X\n    Y => Y\n  }\n}\n"),
		"body-one-line":               []byte("module a.b\nexport {}\nrecord Pair { left: U64 right: U64 }\nfn main(input: U64) -> U64 { var a = input var b = 0 b = a a = b let p = Pair { left: a right: b } let l = p.left let r = p.right let q = Pair { left: l right: r } let out = q.left out }\n"),
		"record-two-field":            []byte("module a.b\nexport {}\nrecord Pair { left: U64\nright: U64 }\n"),
		"record-comments":             []byte("module a.b\nexport {}\nrecord Pair {\n  // lead\n  left: U64 // trailing\n  // own line\n  right: U64\n}\n"),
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
	for name := range sources {
		if !strings.HasPrefix(name, "record-") && !strings.HasPrefix(name, "body-") {
			continue
		}
		if problems := Parse(sources[name]).Diagnostics; len(problems) != 0 {
			t.Fatalf("fixture %s does not parse: %v", name, problems)
		}
	}
	// Parsing does not depend on line breaks, so formatting must not either:
	// collapse each clean source and require the same result.
	collapsedSources := map[string][]byte{}
	for name, source := range sources {
		parsed := Parse(source)
		if len(parsed.Diagnostics) != 0 {
			continue
		}
		var out bytes.Buffer
		for _, token := range parsed.Tree.Tokens {
			switch token.Kind {
			case TokenEOF, TokenWhitespace:
			case TokenComment:
				out.WriteString(strings.TrimRight(token.Text, " \t\r\n") + "\n")
			default:
				out.WriteString(token.Text)
				out.WriteByte(' ')
			}
		}
		collapsed := out.Bytes()
		// Adjacent operator characters must stay adjacent.
		for _, pair := range [][2]string{{"< <", "<<"}, {"> >", ">>"}, {"| |", "||"}} {
			collapsed = bytes.ReplaceAll(collapsed, []byte(pair[0]), []byte(pair[1]))
		}
		if len(Parse(collapsed).Diagnostics) == 0 {
			collapsedSources[name+" (collapsed)"] = collapsed
		}
	}
	if len(collapsedSources) < 100 {
		t.Fatalf("only %d sources were checked collapsed", len(collapsedSources))
	}
	for name, source := range collapsedSources {
		sources[name] = source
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
	generic := []byte("module a.b\nexport {}\nrecord Pair { left: Box<Box<U64>> right: U64 }\n")
	if got, want := string(Format(Parse(generic).Tree)), "record Pair {\n  left: Box<Box<U64>>\n  right: U64\n}\n"; !strings.HasSuffix(got, want) {
		t.Errorf("generic field layout = %q, want suffix %q", got, want)
	}
	want := "record Pair {\n  // lead\n  left: U64 // trailing\n  // own line\n  right: U64\n}\n"
	if got := string(Format(Parse(sources["record-comments"]).Tree)); !strings.HasSuffix(got, want) {
		t.Errorf("record layout = %q, want suffix %q", got, want)
	}
}
