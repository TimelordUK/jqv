package pick

import (
	"slices"
	"strconv"
	"strings"
)

// srcVar and joinVar are the variables the tracked run binds each record's path, and a join's
// path inside it, to. Only that run has them, so names no one types are enough.
const (
	srcVar  = "$__jqv_src"
	joinVar = "$__jqv_join"
	outVar  = "$__jqv_out"
)

// Source is where a row came from (DESIGN §33.1, §34): the path of its record in the
// document, and with a join, the path of the joined element inside that record. Join is nil
// without one.
type Source struct {
	Record []any
	Join   []any
}

// Tracked is the program of the first n stages written so that each output comes back as
// {row, src, join}: the row, the path of the record it came from (DESIGN §33.1, T-032), and
// the path of the element a join gave it inside that record (§34, V-028). The grain is bound
// once, `path(.[]) as $src | getpath($src) | {…}`, a join's array the same way, and the
// variables live through every stage after, as each works a row at a time. ok is false when
// the program doesn't start with picks, so there is no grain to bind. The program on show is
// untouched.
func (p Pipeline) Tracked(n int) (string, bool) {
	if n < 1 || n > len(p) || p[0].Kind != Picks {
		return "", false
	}
	f := p[0].Form
	first := "path(" + iterate(append(slices.Clone(f.Within), f.Grain)) + ") as " + srcVar +
		" | getpath(" + srcVar + ") | "
	join := "null"
	switch {
	case f.Sub != nil:
		// {outer} + (.laureates[]? | {inner}), the join's path bound on the way through
		first += object(f.Columns) + " as " + outVar + " | path(" + joinPath(f.Sub.Join) + ") as " +
			joinVar + " | getpath(" + joinVar + ") | " + outVar + " + " + object(f.Sub.Columns)
		join = joinVar
	case slices.ContainsFunc(f.Columns, func(c Column) bool { return len(c.Join) > 0 }):
		// {id, direct_reports: .direct_reports[]?}, the element by its path
		cols := make([]string, len(f.Columns))
		for i, c := range f.Columns {
			cols[i] = c.jq()
			if len(c.Join) > 0 {
				first = first + "path(" + joinPath(c.Join) + ") as " + joinVar + " | "
				cols[i] = key(c.Name) + ": getpath(" + joinVar + ")"
			}
		}
		first += "{" + strings.Join(cols, ", ") + "}"
		join = joinVar
	default:
		first += object(f.Columns)
	}
	texts := []string{first}
	for _, s := range p[1:n] {
		texts = append(texts, s.Text)
	}
	// Not bracketed: the binding must reach the end, and | binds loosest, so `.a, .b` and a
	// stage that binds (`.x as $p`) still take the wrapping after them as their own.
	return strings.Join(texts, " | ") + " | {row: ., src: " + srcVar + ", join: " + join + "}", true
}

// Untrack splits a tracked run's outputs into the rows and each row's source.
func Untrack(vs []any) (rows []any, srcs []Source) {
	rows, srcs = make([]any, 0, len(vs)), make([]Source, 0, len(vs))
	for _, v := range vs {
		m, _ := v.(map[string]any)
		src, _ := m["src"].([]any)
		join, _ := m["join"].([]any)
		rows, srcs = append(rows, m["row"]), append(srcs, Source{Record: src, Join: join})
	}
	return rows, srcs
}

// Label is the source as the table's gutter shows it (V-028): the index into each array on
// the way down, outermost first, so `.[37]` is `37`, a laureate `.prizes[3].laureates[1]` is
// `3·1`, and a join's element adds its own.
func (s Source) Label() string {
	var b strings.Builder
	for _, step := range append(slices.Clone(s.Record), s.Join...) {
		var i int
		switch n := step.(type) {
		case int:
			i = n
		case float64:
			i = int(n)
		default:
			continue
		}
		if b.Len() > 0 {
			b.WriteString("·")
		}
		b.WriteString(strconv.Itoa(i))
	}
	return b.String()
}
