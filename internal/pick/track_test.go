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
		map[string]any{"id": 1.0, "s": "a", "fills": []any{map[string]any{"q": 5.0}, map[string]any{"q": 6.0}}},
		map[string]any{"id": 2.0, "s": "b", "fills": []any{}},
		map[string]any{"id": 3.0, "s": "a", "fills": []any{map[string]any{"q": 7.0}}},
	}}
	for _, c := range []struct {
		program string
		upto    int
		want    [][]any // each row's source path
	}{
		{`.orders[] | {id}`, 1, [][]any{{"orders", 0}, {"orders", 1}, {"orders", 2}}},
		{`.orders[] | {id, s} | select(.s == "a")`, 2, [][]any{{"orders", 0}, {"orders", 2}}},
		{`.orders[] | {id, s} | select(.s == "a")`, 1, [][]any{{"orders", 0}, {"orders", 1}, {"orders", 2}}},
		{`.orders[] | {id} | .id += 1`, 2, [][]any{{"orders", 0}, {"orders", 1}, {"orders", 2}}},
		{`.orders[] | {id} | .id, .id`, 2, [][]any{{"orders", 0}, {"orders", 0}, {"orders", 1}, {"orders", 1}, {"orders", 2}, {"orders", 2}}},
		{`.orders[] | {id} | .id as $i | {i: $i}`, 3, [][]any{{"orders", 0}, {"orders", 1}, {"orders", 2}}},
		{`.orders[] | {id} + (.fills[]? | {q})`, 1, [][]any{{"orders", 0}, {"orders", 0}, {"orders", 2}}},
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

// A program that doesn't start with picks has no grain to bind: tracking is off (§33.1).
func TestTrackedOff(t *testing.T) {
	for _, program := range []string{"", ".[] | .Job", "[.[] | {a}] | group_by(.a)"} {
		if tr, ok := Parse(program).Tracked(len(Parse(program))); ok {
			t.Errorf("%q tracked as %s", program, tr)
		}
	}
}
