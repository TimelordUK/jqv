package tui

import (
	"fmt"
	"testing"
)

// DESIGN §33.2, T-032: with the table focused, the tree's cursor follows it onto the row's
// record and the cell's field, opening only what it must and closing it again on the next
// row. f8 turns it off and on, :set notrack too.
func TestTrackTableToTree(t *testing.T) {
	m := do(onRecord(t), "j space j j j space") // Job, Status; the table's cursor on Status
	m = do(m, "f6")
	if got := m.Cursor().Path(); got != ".[0].Status" {
		t.Fatalf("f6 into the table: tree on %s, want .[0].Status", got)
	}
	m = do(m, "j")
	if got := m.Cursor().Path(); got != ".[1].Status" {
		t.Fatalf("j: tree on %s, want .[1].Status", got)
	}
	if first := m.ws.Doc().Root.Children[0]; m.tree.Expanded(first) {
		t.Error("the record left behind is still open")
	}
	m = do(m, "h")
	if got := m.Cursor().Path(); got != ".[1].Job" {
		t.Fatalf("h: tree on %s, want .[1].Job", got)
	}

	m = do(m, "f8 j")
	if got := m.Cursor().Path(); got != ".[1].Job" {
		t.Errorf("f8 off: the tree moved to %s", got)
	}
	m = do(m, "f8")
	if got := m.Cursor().Path(); got != ".[2].Job" {
		t.Errorf("f8 on again: tree on %s, want .[2].Job", got)
	}
	m = do(m, "f6 : s e t space n o t r a c k enter f6 j") // :set from the tree
	if got := m.Cursor().Path(); got != ".[2].Job" {
		t.Errorf(":set notrack: the tree moved to %s", got)
	}
}

// With the tree in the tree and focus there, a new table keeps its hands off the tree: picking
// a field doesn't send the cursor to row 1.
func TestTrackOnlyFromTheTable(t *testing.T) {
	m := do(onRecord(t), "j space j j j space")
	if got := m.Cursor().Path(); got != ".[3].Status" {
		t.Errorf("picking with focus in the tree moved it to %s", got)
	}
}

// With the stage cursor past the picks the tree shows what goes into the stage (§33.2): at the
// end that is the rows themselves; on a filter, every row going in, found by its source.
func TestTrackThroughStages(t *testing.T) {
	m := do(onRecord(t), "j space j j j space J j j j") // the rows; [0].Status
	status := m.Cursor().Raw
	m = do(m, "= f6 j")
	if got := m.Cursor().Path(); got != ".[1].Status" {
		t.Fatalf("at the end: tree on %s, want the rows' .[1].Status", got)
	}
	var kept []int // the records the filter lets through
	for i, r := range m.ws.Doc().Root.Children {
		for _, c := range r.Children {
			if c.Key == "Status" && c.Raw == status {
				kept = append(kept, i)
			}
		}
	}
	if len(kept) < 2 {
		t.Fatalf("only %d records with Status %s", len(kept), status)
	}
	m = do(m, "K")
	if got, want := m.Cursor().Path(), fmt.Sprintf(".[%d].Status", kept[1]); got != want {
		t.Errorf("on the filter: tree on %s, want %s, the second row's record going in", got, want)
	}
}
