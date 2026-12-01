package tui

import (
	"fmt"
	"strings"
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

// DESIGN §34, V-028: after x the gutter shows each row's record and the joined element's
// index, and the tree follows onto the element itself, not just its record.
func TestTrackJoinedValues(t *testing.T) {
	m := do(landOn(t, open(t, "orgchart.json"), ".[1].id"), "space")
	m = do(landOn(t, m, ".[1].direct_reports"), "x f6 $")
	if got := m.table.labels[:3]; got[0] != "0·0" || got[1] != "0·1" || got[2] != "0·2" {
		t.Errorf("gutter %q, want 0·0 0·1 0·2: .[0]'s reports", got)
	}
	if !strings.Contains(m.View(), "src") {
		t.Error("no src header over the gutter")
	}
	if got := m.Cursor().Path(); got != ".[0].direct_reports[0]" {
		t.Fatalf("tree on %s, want .[0].direct_reports[0]", got)
	}
	m = do(m, "G")
	last := m.ws.Result().Srcs[m.table.rows()-1]
	if got, want := m.Cursor().Path(), fmt.Sprintf(".[%v].direct_reports[%v]", last.Record[0], last.Join[1]); got != want {
		t.Errorf("G: tree on %s, want %s", got, want)
	}
	m = do(m, "0")
	if got := m.Cursor().Key; got != "id" {
		t.Errorf("on id: tree on %s, want the record's id", m.Cursor().Path())
	}
}

// A join to records: the inner columns land in the joined record, the outer ones in the prize.
func TestTrackJoinedRecords(t *testing.T) {
	m := do(landOn(t, open(t, "nobel_prize.json"), ".prizes[0].year"), "space")
	m = do(landOn(t, m, ".prizes[0].laureates"), "x")
	m = do(landOn(t, m, ".prizes[0].laureates[0].firstname"), "space f6 $")
	if got := m.Cursor().Path(); got != ".prizes[0].laureates[0].firstname" {
		t.Fatalf("tree on %s, want .prizes[0].laureates[0].firstname", got)
	}
	m = do(m, "j")
	if got := m.Cursor().Path(); got != ".prizes[0].laureates[1].firstname" {
		t.Errorf("j: tree on %s, want Kenso's firstname", got)
	}
	if got := m.table.labels[1]; got != "0·1" {
		t.Errorf("gutter %q, want 0·1", got)
	}
	m = do(m, "0")
	if got := m.Cursor().Path(); got != ".prizes[0].year" {
		t.Errorf("on year: tree on %s, want the prize's", got)
	}
}

// Rows with no sources are numbered from 1 under "row"; :set noindex takes the gutter away.
func TestIndexGutter(t *testing.T) {
	var p tablePane
	p.index = true
	p.setLabels(Run{}, 3)
	if p.head != "row" || strings.Join(p.labels, " ") != "1 2 3" || p.gutter() != 4 {
		t.Errorf("untracked: %q %q gutter %d", p.head, p.labels, p.gutter())
	}
	m := do(onRecord(t), "j space f6")
	if m.table.gutter() == 0 {
		t.Fatal("no gutter by default")
	}
	m = do(m, "f6 : s e t space n o i n d e x enter")
	if m.table.gutter() != 0 || strings.Contains(m.View(), " src ") {
		t.Error(":set noindex left the gutter")
	}
}
