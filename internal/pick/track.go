package pick

import (
	"slices"
	"strings"
)

// srcVar is the variable the tracked run binds each record's path to. Only that run has it,
// so a name no one types is enough.
const srcVar = "$__jqv_src"

// Tracked is the program of the first n stages written so that each output comes back as
// {row, src}: the row, and the path of the record it came from (DESIGN §33.1, T-032). The
// grain is bound once, `path(.[]) as $src | getpath($src) | {…}`, and the variable lives
// through every stage after, as each works a row at a time. ok is false when the program
// doesn't start with picks, so there is no grain to bind. The program on show is untouched.
func (p Pipeline) Tracked(n int) (string, bool) {
	if n < 1 || n > len(p) || p[0].Kind != Picks {
		return "", false
	}
	f := p[0].Form
	first := "path(" + iterate(append(slices.Clone(f.Within), f.Grain)) + ") as " + srcVar +
		" | getpath(" + srcVar + ") | " + object(f.Columns)
	if f.Sub != nil {
		first += " + (" + joinPath(f.Sub.Join) + " | " + object(f.Sub.Columns) + ")"
	}
	texts := []string{first}
	for _, s := range p[1:n] {
		texts = append(texts, s.Text)
	}
	// Not bracketed: the binding must reach the end, and | binds loosest, so `.a, .b` and a
	// stage that binds (`.x as $p`) still take the wrapping after them as their own.
	return strings.Join(texts, " | ") + " | {row: ., src: " + srcVar + "}", true
}

// Untrack splits a tracked run's outputs into the rows and each row's source path.
func Untrack(vs []any) (rows []any, srcs [][]any) {
	rows, srcs = make([]any, 0, len(vs)), make([][]any, 0, len(vs))
	for _, v := range vs {
		m, _ := v.(map[string]any)
		src, _ := m["src"].([]any)
		rows, srcs = append(rows, m["row"]), append(srcs, src)
	}
	return rows, srcs
}
