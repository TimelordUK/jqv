package pick

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"github.com/TimelordUK/jqv/internal/doc"
	"github.com/itchyny/gojq"
)

// SplitPrelude cuts a program into its prelude, the leading stages that keep the document a
// document (DESIGN §37, Q-082), and the rest, the stages that make rows. A program it can't
// split safely has no prelude.
func SplitPrelude(program string) (prelude []string, rest string) {
	program = strings.TrimSpace(program)
	parts, ok := split(program)
	if !ok || program == "" {
		return nil, program
	}
	n := 0
	for n < len(parts) && IsPrelude(parts[n]) {
		n++
	}
	return parts[:n], strings.Join(parts[n:], " | ")
}

// IsPrelude says whether one stage reshapes the document rather than making rows: an update
// or assignment to a path (`.payload |= fromjson`, `.a = 1`, `.n += 1`), a merge onto the
// document (`. + {…}`), or a deletion (`del(.a)`).
func IsPrelude(part string) bool {
	q, err := gojq.Parse(part)
	if err != nil || len(q.FuncDefs) > 0 {
		return false
	}
	switch q.Op {
	case gojq.OpAssign, gojq.OpModify, gojq.OpUpdateAdd, gojq.OpUpdateSub, gojq.OpUpdateMul,
		gojq.OpUpdateDiv, gojq.OpUpdateMod, gojq.OpUpdateAlt:
		return true
	case gojq.OpAdd:
		l, r := q.Left, q.Right
		return l.Op == 0 && l.Term != nil && l.Term.Type == gojq.TermTypeIdentity && len(l.Term.SuffixList) == 0 &&
			r.Op == 0 && r.Term != nil && r.Term.Type == gojq.TermTypeObject
	case 0:
		return q.Term != nil && q.Term.Type == gojq.TermTypeFunc && q.Term.Func.Name == "del" && len(q.Term.SuffixList) == 0
	}
	return false
}

// Decode is the prelude stage that turns the string at n into the JSON it holds (Q-081,
// DESIGN §37.3): `PATH |= fromjson`, or `PATH |= (@base64d | fromjson)` when it is base64 of
// JSON. On a path through an array (`.[].payload`) every element is decoded, and one that
// isn't JSON is left as it was: `.[].payload |= (fromjson? // .)`.
func Decode(n *doc.Node) (string, error) {
	if n.Kind != doc.String {
		return "", errors.New("@ decodes a string that holds JSON, or base64 of JSON")
	}
	f := ""
	switch {
	case holdsJSON(n.Raw):
		f = "fromjson"
	case holdsBase64JSON(n.Raw):
		f = "@base64d | fromjson"
	default:
		return "", errors.New("@: this string isn't JSON, or base64 of JSON")
	}
	if f != "fromjson" {
		f = "(" + f + ")"
	}
	p := DecodePath(n)
	if strings.Contains(p, "[]") { // some elements may not hold JSON: leave those be
		f = "(" + f + "? // .)"
	}
	return p + " |= " + f, nil
}

// DecodePath is the path to n from the document's root with every array index made `[]`, so
// a gesture on one record's field reaches the field in every record: `.[3].payload` is
// `.[].payload`.
func DecodePath(n *doc.Node) string {
	var segs []string
	for c := n; c.Parent != nil; c = c.Parent {
		if c.Parent.Kind == doc.Array {
			segs = append(segs, "[]")
		} else {
			segs = append(segs, "."+key(c.Key))
		}
	}
	if len(segs) == 0 {
		return "."
	}
	var b strings.Builder
	for i := len(segs) - 1; i >= 0; i-- {
		if segs[i] == "[]" && b.Len() == 0 {
			b.WriteString(".")
		}
		b.WriteString(segs[i])
	}
	return b.String()
}

// holdsJSON says whether s is an object or array written as JSON.
func holdsJSON(s string) bool {
	t := strings.TrimSpace(s)
	return (strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[")) && json.Valid([]byte(t))
}

// holdsBase64JSON says whether s is base64 of an object or array written as JSON.
func holdsBase64JSON(s string) bool {
	t := strings.TrimSpace(s)
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding} {
		if b, err := enc.DecodeString(t); err == nil && holdsJSON(string(b)) {
			return true
		}
	}
	return false
}
