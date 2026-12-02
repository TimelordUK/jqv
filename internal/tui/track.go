package tui

import (
	"encoding/json"
	"reflect"

	"github.com/TimelordUK/jqv/internal/doc"
)

// reveal puts the tree's cursor where the table's cursor row came from (DESIGN §33.2, T-032),
// like VS Code's reveal in explorer: on the record, and on the cell's field when the column
// is one there. Only while the table has focus, so picking in the tree never moves it. What
// it opens it closes again on the next row, as the finder's preview does. A lookup in the
// sources the run brought back, never a run.
func (m *Model) reveal() {
	m.table.untracked = false
	if !m.track || m.layout != pickLayout || m.focus != focusTable || m.prompt != "" || m.help {
		return
	}
	out := m.ws.Result()
	if out.Running || m.table.layout == nil || m.table.rows() == 0 {
		return
	}
	if len(out.Srcs) != m.table.rows() {
		m.table.untracked = true // not from picks: no record to follow
		return
	}
	n := m.source(out)
	if n == nil {
		return
	}
	m.tree.Unpeek(m.tracked)
	row, opened := m.tree.Peek(n)
	m.tracked = opened
	m.place(row)
}

// cell is enter, y and Y on the table's cursor cell (T-009): the viewer on its value, or its
// path or value copied, as in the tree. The path is the document's, found through the row's
// source, when the cell is a value there as it is; a value the program made has none.
func (m *Model) cell(k string) {
	if m.table.layout == nil || m.table.rows() == 0 {
		return
	}
	v := m.table.layout.Rows.Row(m.table.row)[m.table.layout.Columns[m.table.col].Name]
	path := ""
	if out := m.ws.Result(); m.onDocument() && len(out.Srcs) == m.table.rows() {
		if n := m.source(out); n != nil && reflect.DeepEqual(n.Value(), v) {
			path = n.Path()
		}
	}
	switch k {
	case "enter":
		m.openValue(path, v)
	case "y":
		if path == "" {
			m.status = "no path: this value was made by the program"
			return
		}
		m.yank(path, "path")
	case "Y":
		s, ok := v.(string)
		if !ok {
			b, err := json.MarshalIndent(v, "", "  ")
			if err != nil {
				m.status = err.Error()
				return
			}
			s = string(b)
		}
		m.yank(s, "value")
	}
}

// source is the node in the tree that the table's cursor row and column came from, or nil.
func (m *Model) source(out Run) *doc.Node {
	row := m.table.row
	col := m.table.layout.Columns[m.table.col].Name
	if m.onDocument() {
		src := out.Srcs[row]
		n := at(m.doc.Root, src.Record)
		if n == nil {
			return nil
		}
		f, _ := m.ws.Form()
		// A join's columns are in its element (§34): a sub-join's inner fields, or the value
		// itself. The inner object wins a clash of names, as `+` does.
		if el := at(n, src.Join); src.Join != nil && el != nil {
			if f.Sub != nil {
				for _, c := range f.Sub.Columns {
					if c.Name == col {
						if v := keyed(el, c.Path); v != nil {
							return v
						}
						return el
					}
				}
			}
			for _, c := range f.Columns {
				if c.Name == col && c.Join != nil {
					return el
				}
			}
		}
		for _, c := range f.Columns {
			if c.Name == col && c.Path != nil {
				if v := keyed(n, c.Path); v != nil {
					return v
				}
			}
		}
		return n // a record without the field: the record
	}
	// The tree is what goes into the cursor's stage, a value per row (§28.2): at the end the
	// rows themselves, else the rows going in, the one with the same source.
	_, in := m.ws.Input()
	j := row
	if in.Program != out.Program {
		j = match(in, out, row)
	}
	kids := m.tree.Root.Children
	if j < 0 || j >= len(kids) {
		return nil
	}
	if v := keyed(kids[j], []string{col}); v != nil {
		return v
	}
	return kids[j]
}

// match is the row going in that out's row came from: the first with its source and the same
// value (a filter keeps rows whole), else the first with its source; -1 for none.
func match(in, out Run, row int) int {
	first := -1
	for j, src := range in.Srcs {
		if !reflect.DeepEqual(src, out.Srcs[row]) {
			continue
		}
		if j < len(in.Values) && reflect.DeepEqual(in.Values[j], out.Values[row]) {
			return j
		}
		if first < 0 {
			first = j
		}
	}
	return first
}

// at is the node at a jq path, as path() gives it: ints into arrays, strings into objects.
func at(n *doc.Node, path []any) *doc.Node {
	for _, step := range path {
		switch s := step.(type) {
		case int:
			if n.Kind != doc.Array || s < 0 || s >= len(n.Children) {
				return nil
			}
			n = n.Children[s]
		case float64:
			if n.Kind != doc.Array || s < 0 || int(s) >= len(n.Children) {
				return nil
			}
			n = n.Children[int(s)]
		case string:
			if n = keyed(n, []string{s}); n == nil {
				return nil
			}
		default:
			return nil
		}
	}
	return n
}

// keyed is the node at keys from n, or nil.
func keyed(n *doc.Node, keys []string) *doc.Node {
	for _, k := range keys {
		var next *doc.Node
		if n.Kind == doc.Object {
			for _, c := range n.Children {
				if c.Key == k {
					next = c
					break
				}
			}
		}
		if next == nil {
			return nil
		}
		n = next
	}
	return n
}
