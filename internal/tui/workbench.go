package tui

import (
	"strings"

	"github.com/TimelordUK/jqv/internal/doc"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Model is the workbench (DESIGN §25): the Workspace, which owns the state, and the panes that
// draw it. With nothing picked it is the pager, as jqv always was.
type Model struct {
	ws     *Workspace
	width  int
	height int

	layout layout
	focus  focus
	zoom   bool     // F9: the focused pane has the whole screen
	shown  string   // the program the panes were last arranged for
	cols   []string // and its columns

	treePane // the document tree; embedded, so its state and keys read as the model's
	table    tablePane
}

type layout uint8

const (
	readLayout layout = iota // the tree alone, as today
	pickLayout               // the tree beside the program and its table
)

type focus uint8

const (
	focusTree focus = iota
	focusTable
)

// sideBySide is the width from which Pick puts the table beside the tree, not under it.
const sideBySide = 120

// New builds a viewer over a parsed document.
func New(title string, root *doc.Node) Model {
	ws := NewWorkspace(title, root)
	m := Model{ws: ws, treePane: newTreePane(ws), table: tablePane{ws: ws, index: true}}
	m.resize(80, 24)
	return m
}

// Workspace is the state the panes draw from.
func (m Model) Workspace() *Workspace { return m.ws }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
	case preludeMsg:
		next, ok, err := m.ws.ranPrelude(msg)
		if err != nil {
			m.status = err.Error()
		}
		if ok {
			m.reload()
		}
		cmd = next
	case ranMsg:
		if m.ws.ran(msg) {
			m.table.refresh(m.ws.Columns())
			m.showInput()
			m.reveal()
		}
	case tea.KeyMsg:
		cmd = m.key(msg)
		m.follow()
		m.showInput()
		m.arrange()
		m.reveal()
	}
	m.syncIndex()
	return m, cmd
}

// syncIndex hands :set index (an option of the tree's, as every option is) to the table, and
// fits its columns again round the gutter when it changes.
func (m *Model) syncIndex() {
	if m.table.index != m.index {
		m.table.index = m.index
		m.table.scroll()
	}
}

// key handles the workbench's own keys, and hands the rest to the pane with focus. The tree's
// prompt and the help take every key while they are open.
func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	k := msg.String()
	if m.prompt == "" && !m.help && m.value == nil {
		switch k {
		case "f6", "f7", "f8", "f9":
			m.status = ""
			if m.ws.Program() == "" {
				m.status = "nothing picked yet: space on a field in a record picks it"
				return nil
			}
			switch k {
			case "f6":
				if m.layout == pickLayout {
					m.focus = 1 - m.focus
				}
			case "f7": // show or hide the table; the program stays
				m.layout = 1 - m.layout
				m.focus, m.zoom = focusTree, false
			case "f8": // the tree follows the table, or stops (T-032)
				m.track = !m.track
				m.status = "tracking off: f8 for the tree to follow the table again"
				if m.track {
					m.status = "tracking: the tree follows the table's cursor"
				}
			case "f9":
				if m.layout == pickLayout {
					m.zoom = !m.zoom
				}
			}
			return nil
		}
		switch k {
		case "J", "K": // the stage cursor (DESIGN §28.2): down is locking the stage
			m.status = ""
			if m.ws.Program() == "" {
				m.status = "no stages yet: space on a field in a record picks it"
				return nil
			}
			if k == "J" {
				return m.ws.Move(1)
			}
			return m.ws.Move(-1)
		case "u":
			m.status = ""
			cmd, ok := m.ws.Undo()
			if !ok {
				m.status = "nothing to undo"
			}
			return cmd
		case "~": // turn the filter under the cursor round (Q-073)
			m.status = ""
			cmd, err := m.ws.Not()
			if err != nil {
				m.status = err.Error()
			}
			return cmd
		case "D": // delete the stage under the cursor (R-014)
			m.status = ""
			cmd, err := m.ws.Delete()
			if err != nil {
				m.status = err.Error()
			}
			return cmd
		}
		if m.layout == pickLayout && m.focus == focusTable && k != "f1" {
			m.status = ""
			if k == "enter" || k == "y" || k == "Y" {
				m.cell(k)
				return nil
			}
			return m.table.key(k)
		}
	}
	m.tracked = nil // the tree's own keys: what following opened is the user's now
	return m.treePane.update(msg)
}

// follow lays the workbench out for the program, when a pick has changed it: the first pick
// opens Pick, the last unpick goes back to Read (DESIGN §26), and a new column takes the
// table's cursor.
func (m *Model) follow() {
	p := m.ws.Program()
	if p == m.shown {
		return
	}
	before := m.table.layout
	switch {
	case p == "":
		m.layout, m.focus, m.zoom = readLayout, focusTree, false
	case m.shown == "":
		m.layout = pickLayout
	}
	m.shown = p
	cols := m.ws.Columns()
	m.table.refresh(cols)
	if before != nil && len(cols) > len(m.cols) {
		m.table.want = cols[len(cols)-1] // a new column takes the cursor; a filter leaves it be
	}
	m.cols = cols
}

// resize takes the terminal's size.
func (m *Model) resize(w, h int) {
	m.width, m.height = w, h
	m.arrange()
}

// arrange gives each pane its share of the screen under the header.
func (m *Model) arrange() {
	h := max(1, m.height-1)
	t, tb := &m.treePane, &m.table
	switch {
	case m.layout == readLayout || m.help || m.value != nil || (m.zoom && m.focus == focusTree):
		t.width, t.height = m.width, h
	case m.zoom:
		tb.width, tb.height = m.width, h
	case m.width >= sideBySide:
		tw := m.width * 2 / 5
		t.width, t.height = tw, h
		tb.width, tb.height = m.width-tw-1, h
	default:
		th := max(3, h/3)
		t.width, t.height = m.width, th
		tb.width, tb.height = m.width, max(2, h-th)
	}
	t.scrollPick()
	t.scroll()
	tb.scroll()
}

// View draws the header, then the panes under it.
func (m Model) View() string {
	head := m.header() + "\n"
	switch {
	case m.layout == readLayout || m.help || m.value != nil || (m.zoom && m.focus == focusTree):
		return head + m.treePane.view()
	case m.zoom:
		return head + m.table.view()
	case m.width >= sideBySide:
		left := strings.Split(m.treePane.view(), "\n")
		right := strings.Split(m.table.view(), "\n")
		sep := styleGuide.Render("│")
		var b strings.Builder
		for i := range max(len(left), len(right)) {
			l, r := "", ""
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString(l + strings.Repeat(" ", max(0, m.treePane.width-ansi.StringWidth(l))) + sep + r)
		}
		return head + b.String()
	}
	return head + m.treePane.view() + "\n" + m.table.view()
}
