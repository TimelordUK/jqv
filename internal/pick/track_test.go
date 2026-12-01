package pick

import (
	"reflect"
	"testing"

	"github.com/TimelordUK/jqv/internal/query"
)

// DESIGN §33.1: the run that fills the table binds the grain's path, so every row comes back
// with the record it came from, through filters and opaque stages alike.
func TestTracked(t *testing.T) {
	in := map[string]any{"orders": []any{
		map[string]any{"id": 1.0, "s": "a", "tags": []any{"x", "y"}, "fills": []any{map[string]any{"q": 5.0}, map[string]any{"q": 6.0}}},
		map[string]any{"id": 2.0, "s": "b", "fills": []any{}},
		map[string]any{"id": 3.0, "s": "a", "tags": []any{"z"}, "fills": []any{map[string]any{"q": 7.0}}},
	}}
	o := func(i int) []any { return []any{"orders", i} }
	rec := func(is ...int) []Source {
		var s []Source
		for _, i := range is {
			s = append(s, Source{Record: o(i)})
		}
		return s
	}
	for _, c := range []struct {
		program string
		upto    int
		want    []Source // each row's source
	}{
		{`.orders[] | {id}`, 1, rec(0, 1, 2)},
		{`.orders[] | {id, s} | select(.s == "a")`, 2, rec(0, 2)},
		{`.orders[] | {id, s} | select(.s == "a")`, 1, rec(0, 1, 2)},
		{`.orders[] | {id} | .id += 1`, 2, rec(0, 1, 2)},
		{`.orders[] | {id} | .id, .id`, 2, rec(0, 0, 1, 1, 2, 2)},
		{`.orders[] | {id} | .id as $i | {i: $i}`, 3, rec(0, 1, 2)},
		// §34, V-028: a join brings back the element's own path inside the record
		{`.orders[] | {id} + (.fills[]? | {q})`, 1, []Source{
			{o(0), []any{"fills", 0}}, {o(0), []any{"fills", 1}}, {o(2), []any{"fills", 0}}}},
		{`.orders[] | {id, s} + (.fills[]? | {q}) | select(.q > 5)`, 2, []Source{
			{o(0), []any{"fills", 1}}, {o(2), []any{"fills", 0}}}},
		{`.orders[] | {id, tags: .tags[]?, s}`, 1, []Source{
			{o(0), []any{"tags", 0}}, {o(0), []any{"tags", 1}}, {o(2), []any{"tags", 0}}}},
	} {
		p := Parse(c.program)
		tr, ok := p.Tracked(c.upto)
		if !ok {
			t.Errorf("%s: not tracked", c.program)
			continue
		}
		r := query.Run(tr, in, nil, query.Options{})
		if r.Err != nil {
			t.Errorf("%s: %s: %v", c.program, tr, r.Err)
			continue
		}
		rows, srcs := Untrack(r.Values)
		plain := query.Run(p.Upto(c.upto), in, nil, query.Options{})
		if !reflect.DeepEqual(rows, plain.Values) {
			t.Errorf("%s: rows %v, the program alone gives %v", c.program, rows, plain.Values)
		}
		if !reflect.DeepEqual(srcs, c.want) {
			t.Errorf("%s: sources %v, want %v", c.program, srcs, c.want)
		}
	}
}

// V-028: the gutter's label is the index into each array on the way down.
func TestSourceLabel(t *testing.T) {
	for _, c := range []struct {
		src  Source
		want string
	}{
		{Source{Record: []any{37}}, "37"},
		{Source{Record: []any{"orders", 4.0}}, "4"},
		{Source{Record: []any{"prizes", 3, "laureates", 1}}, "3·1"},
		{Source{Record: []any{12}, Join: []any{"direct_reports", 2}}, "12·2"},
		{Source{}, ""},
	} {
		if got := c.src.Label(); got != c.want {
			t.Errorf("%v: %q, want %q", c.src, got, c.want)
		}
	}
}

// A program that doesn't start with picks has no grain to bind: tracking is off (§33.1).
func TestTrackedOff(t *testing.T) {
	for _, program := range []string{"", ".[] | .Job", "[.[] | {a}] | group_by(.a)"} {
		if tr, ok := Parse(program).Tracked(len(Parse(program))); ok {
			t.Errorf("%q tracked as %s", program, tr)
		}
	}
}
