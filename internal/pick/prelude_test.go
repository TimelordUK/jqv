package pick

import (
	"os"
	"strings"
	"testing"

	"github.com/TimelordUK/jqv/internal/doc"
)

// The prelude is the leading stages that keep the document a document (DESIGN §37.1).
func TestSplitPrelude(t *testing.T) {
	for _, c := range []struct {
		in, rest string
		prelude  []string
	}{
		{`.payload |= fromjson`, ``, []string{`.payload |= fromjson`}},
		{`.payload |= fromjson | {type}`, `{type}`, []string{`.payload |= fromjson`}},
		{`.[].payload |= (fromjson? // .) | del(.x) | .[] | {a}`, `.[] | {a}`, []string{`.[].payload |= (fromjson? // .)`, `del(.x)`}},
		{`. + {p: (.payload | fromjson)} | .p`, `.p`, []string{`. + {p: (.payload | fromjson)}`}},
		{`.n += 1`, ``, []string{`.n += 1`}},
		{`.[] | {a} | .b |= 1`, `.[] | {a} | .b |= 1`, nil}, // only leading stages
		{`.a + .b`, `.a + .b`, nil},
		{`.[] | {Job}`, `.[] | {Job}`, nil},
		{``, ``, nil},
	} {
		pre, rest := SplitPrelude(c.in)
		if rest != c.rest || strings.Join(pre, "|") != strings.Join(c.prelude, "|") {
			t.Errorf("%s\n  got %q + %q\n  want %q + %q", c.in, pre, rest, c.prelude, c.rest)
		}
	}
}

// @ writes the decode for a string holding JSON, or base64 of it, at the cursor's path with
// array indexes made [] (Q-081, DESIGN §37.3).
func TestDecode(t *testing.T) {
	b, err := os.ReadFile("../../testdata/devops-message.json")
	if err != nil {
		t.Fatal(err)
	}
	msg, err := doc.ParseBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	field := func(root *doc.Node, k string) *doc.Node {
		for _, c := range root.Children {
			if c.Key == k {
				return c
			}
		}
		t.Fatalf("no %s", k)
		return nil
	}
	for _, c := range []struct{ k, want string }{
		{"payload", `.payload |= fromjson`},
		{"payloadBase64", `.payloadBase64 |= (@base64d | fromjson)`},
	} {
		if got, err := Decode(field(msg, c.k)); err != nil || got != c.want {
			t.Errorf("%s: %q %v, want %q", c.k, got, err, c.want)
		}
	}
	for _, k := range []string{"namespace", "headers", "sequence"} {
		if _, err := Decode(field(msg, k)); err == nil {
			t.Errorf("%s decoded", k)
		}
	}

	many, _ := doc.ParseBytes([]byte(`[{"m":{"p":"{\"a\":1}"}},{"m":{"p":"text"}}]`))
	p := field(many.Children[0], "m").Children[0]
	if got, _ := Decode(p); got != `.[].m.p |= (fromjson? // .)` {
		t.Errorf("through an array: %q", got)
	}
	if got := DecodePath(many.Children[1]); got != `.[]` {
		t.Errorf("a record: %q", got)
	}
}
