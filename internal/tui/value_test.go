package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TimelordUK/jqv/internal/doc"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// devops is a message from the owner's Solace scraper (redacted): payloadBase64 is base64 of
// JSON, payload the same JSON as a string.
func devops(t *testing.T, size tea.WindowSizeMsg) Model {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "devops-message.json"))
	if err != nil {
		t.Fatal(err)
	}
	root, err := doc.ParseBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	return send(New("devops-message.json", root), size)
}

// body is the viewer's text as on screen, the wrapping taken out again.
func body(m Model) string {
	var b strings.Builder
	for _, l := range m.value.lines(m.width) {
		b.WriteString(l)
	}
	return b.String()
}

// T-009, from daily use: a long value is read whole in the viewer, enter on it, and copied
// whole; b decodes base64 and J lays JSON in a string out, key order kept, and Y copies what
// is on show.
func TestValueViewer(t *testing.T) {
	m := landOn(t, devops(t, tea.WindowSizeMsg{Width: 80, Height: 10}), ".payloadBase64")
	raw := m.Cursor().Raw
	var copied string
	m.Copy = func(s string) error { copied = s; return nil }

	m = press(m, "enter")
	if m.value == nil {
		t.Fatal("enter on a string didn't open the viewer")
	}
	v := ansi.Strip(m.View())
	if !strings.Contains(v, ".payloadBase64") || !strings.Contains(v, thousands(len(raw))+" chars") {
		t.Errorf("the viewer's header lacks the path or the size:\n%s", v)
	}
	if body(m) != raw {
		t.Errorf("the viewer doesn't hold the whole value")
	}
	for _, l := range m.value.lines(m.width) {
		if ansi.StringWidth(l) > m.width {
			t.Fatalf("a line %d wide, past %d", ansi.StringWidth(l), m.width)
		}
	}
	if !strings.Contains(m.status, "b decodes it") {
		t.Errorf("status %q doesn't say b decodes it", m.status)
	}

	m = press(m, "b")
	if !strings.HasPrefix(body(m), `{"$id":"1","$type":`) {
		t.Fatalf("b: %.60s", body(m))
	}
	m = press(m, "J")
	text := strings.Join(m.value.lines(m.width), "\n")
	if !strings.Contains(text, `"$nrbfTypeName": "RequestMessage"`) ||
		strings.Index(text, `"$id"`) > strings.Index(text, `"$type"`) {
		t.Fatalf("J: not laid out with its keys in order:\n%s", text)
	}
	m = press(m, "Y")
	if !strings.HasPrefix(copied, "{\n  \"$id\": \"1\",") || !strings.Contains(copied, "BusMessageBase+<Namespace>k__BackingField") {
		t.Errorf("Y copied %.80q, want the decoded JSON whole", copied)
	}
	m = press(m, "y")
	if copied != ".payloadBase64" {
		t.Errorf("y copied %q", copied)
	}

	m = press(m, "G")
	if !strings.Contains(ansi.Strip(m.View()), "}") || m.value.top == 0 {
		t.Errorf("G: top %d, the end not on show", m.value.top)
	}
	if m = press(m, "esc"); m.value != nil || m.Cursor().Path() != ".payloadBase64" {
		t.Error("esc: the viewer is still open, or the tree moved")
	}
}

// payload is JSON in a string: J lays it out; b refuses, it isn't base64, and nothing changes.
func TestValueViewerJSONString(t *testing.T) {
	m := landOn(t, devops(t, tea.WindowSizeMsg{Width: 80, Height: 20}), ".payload")
	m = press(m, "enter")
	if !strings.Contains(m.status, "J lays it out") {
		t.Errorf("status %q doesn't say J lays it out", m.status)
	}
	before := body(m)
	if m = press(m, "b"); body(m) != before || !strings.Contains(m.status, "not base64") {
		t.Errorf("b on JSON: status %q", m.status)
	}
	m = press(m, "J")
	if !strings.Contains(strings.Join(m.value.lines(m.width), "\n"), "\n  \"$nrbfTypeName\": \"RequestMessage\",") {
		t.Errorf("J: %q", body(m))
	}
	m = press(m, "J") // and back
	if body(m) != before {
		t.Error("J again doesn't go back to the text")
	}
}

// A number opens too; a container still opens and closes.
func TestValueViewerScalarsOnly(t *testing.T) {
	m := landOn(t, devops(t, tea.WindowSizeMsg{Width: 80, Height: 20}), ".payloadSize")
	if m = press(m, "enter"); m.value == nil || body(m) != "649" {
		t.Fatal("enter on a number")
	}
	m = landOn(t, press(m, "q"), ".headers")
	open := m.tree.Expanded(m.Cursor())
	if m = press(m, "enter"); m.value != nil || m.tree.Expanded(m.Cursor()) == open {
		t.Error("enter on an object should toggle it, not open the viewer")
	}
}

// In the table, enter opens the cell and y / Y copy its path and value, without going back to
// the tree.
func TestValueFromTable(t *testing.T) {
	m := do(onRecord(t), "j space f6 j") // Job; the table's row 2
	var copied string
	m.Copy = func(s string) error { copied = s; return nil }
	job := m.ws.Doc().Root.Children[1].Children
	want := ""
	for _, c := range job {
		if c.Key == "Job" {
			want = c.Raw
		}
	}
	if m = do(m, "Y"); copied != want {
		t.Errorf("Y in the table copied %q, want %q", copied, want)
	}
	if m = do(m, "y"); copied != ".[1].Job" {
		t.Errorf("y in the table copied %q", copied)
	}
	if m = do(m, "enter"); m.value == nil || body(m) != want || m.value.path != ".[1].Job" {
		t.Fatal("enter in the table didn't open the cell")
	}
	if m = do(m, "q j"); m.value != nil || m.table.row != 2 {
		t.Errorf("q closes the viewer and the table has its keys back: row %d", m.table.row)
	}
}
