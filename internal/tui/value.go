package tui

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/TimelordUK/jqv/internal/doc"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// valueView is one value read whole (T-009): a long string, a payload, wrapped to the screen
// and scrolled like the help. b decodes base64 and J lays JSON in a string out, one on the
// other, so a Solace message's payloadBase64 reads as the document it carries; Y copies what
// is on show.
type valueView struct {
	path string // the jq path, "" when not known
	kind string // string, number, …
	raw  string // a string's own text, anything else as JSON
	b64  bool   // decoded from base64
	json bool   // laid out as JSON
	top  int    // first line on screen

	// the lines for a width, made when first wanted after a change
	wrapped []string
	width   int
}

// newValueView opens v, a value from the document or a cell, at path.
func newValueView(path string, v any) *valueView {
	vv := &valueView{path: path, kind: kindOf(v)}
	if s, ok := v.(string); ok {
		vv.raw = s
	} else {
		b, _ := json.MarshalIndent(v, "", "  ")
		vv.raw = string(b)
	}
	return vv
}

func kindOf(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	}
	return "number"
}

// hint says what b and J would make of the value, for the status line on opening.
func (v *valueView) hint() string {
	if v.kind != "string" {
		return ""
	}
	var can []string
	if _, err := decode64(v.raw); err == nil {
		can = append(can, "b decodes it")
	}
	if _, err := pretty(v.raw); err == nil {
		can = append(can, "J lays it out")
	}
	return strings.Join(can, " · ")
}

// text is the value as on show: decoded, laid out, both, or as it is.
func (v *valueView) text() (string, error) {
	s := v.raw
	if v.b64 {
		d, err := decode64(s)
		if err != nil {
			return "", err
		}
		s = d
	}
	if v.json {
		p, err := pretty(s)
		if err != nil {
			return "", err
		}
		s = p
	}
	return s, nil
}

// decode64 is s decoded from any of base64's forms, when it is text.
func decode64(s string) (string, error) {
	s = strings.TrimSpace(s)
	for _, e := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		b, err := e.DecodeString(s)
		if err != nil {
			continue
		}
		if !utf8.Valid(b) {
			return "", fmt.Errorf("decodes to %d bytes that aren't text", len(b))
		}
		return string(b), nil
	}
	return "", errors.New("not base64")
}

// pretty is JSON text laid out two spaces to a level, its keys in the order written.
func pretty(s string) (string, error) {
	n, err := doc.ParseBytes([]byte(s))
	if err != nil {
		return "", errors.New("not JSON: " + err.Error())
	}
	var b bytes.Buffer
	if err := n.WriteJSON(&b, "  "); err != nil {
		return "", err
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// lines is the text on show cut to width: its own lines, each broken where it reaches the
// edge, as base64 has no spaces to wrap at.
func (v *valueView) lines(width int) []string {
	if v.wrapped != nil && v.width == width {
		return v.wrapped
	}
	s, err := v.text()
	if err != nil {
		s = err.Error()
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\t", "    ")
	var out []string
	for _, l := range strings.Split(s, "\n") {
		out = append(out, strings.Split(ansi.Hardwrap(l, max(1, width), true), "\n")...)
	}
	v.wrapped, v.width = out, width
	return out
}

// toggle turns b or J on or off, refused when the text won't take it.
func (v *valueView) toggle(flag *bool) error {
	*flag = !*flag
	v.wrapped = nil
	if _, err := v.text(); err != nil {
		*flag = !*flag
		return err
	}
	v.top = 0
	return nil
}

// openValue opens the viewer on v at path, saying what b and J would do with it.
func (m *treePane) openValue(path string, v any) {
	m.value = newValueView(path, v)
	m.status = m.value.hint()
}

// valueKey is a key while the viewer is open: it takes them all.
func (m *treePane) valueKey(k string) tea.Cmd {
	v := m.value
	h := m.valueHeight()
	switch k {
	case "esc", "q", "enter":
		m.value = nil
		return nil
	case "ctrl+c":
		return tea.Quit
	case "j", "down":
		v.top++
	case "k", "up":
		v.top--
	case "ctrl+d":
		v.top += max(1, h/2)
	case "ctrl+u":
		v.top -= max(1, h/2)
	case "ctrl+f", "pgdown", " ":
		v.top += max(1, h-2)
	case "ctrl+b", "pgup":
		v.top -= max(1, h-2)
	case "g", "home":
		v.top = 0
	case "G", "end":
		v.top = len(v.lines(m.width))
	case "b":
		if err := v.toggle(&v.b64); err != nil {
			m.status = err.Error()
		}
	case "J":
		if err := v.toggle(&v.json); err != nil {
			m.status = err.Error()
		}
	case "Y":
		s, err := v.text()
		if err != nil {
			m.status = err.Error()
			break
		}
		m.yank(s, "value")
	case "y":
		if v.path == "" {
			m.status = "no path: this value was made by the program"
			break
		}
		m.yank(v.path, "path")
	}
	v.top = max(0, min(v.top, len(v.lines(m.width))-h))
	return nil
}

// valueHeight is the viewer's lines of text: the pane less its title and status lines.
func (m treePane) valueHeight() int { return max(1, m.height-2) }

// valueLines draws the viewer: a title, the text, and the status line.
func (m treePane) valueLines() string {
	v := m.value
	ls := v.lines(m.width)
	title := " " + v.path
	if v.path == "" {
		title = " (a computed value)"
	}
	title += " · " + v.kind
	if v.kind == "string" {
		title += " · " + thousands(utf8.RuneCountInString(v.raw)) + " chars"
	}
	switch {
	case v.b64 && v.json:
		title += " · base64 → JSON"
	case v.b64:
		title += " · base64 decoded"
	case v.json:
		title += " · as JSON"
	}
	var b strings.Builder
	b.WriteString(styleHelpTitle.Render(ansi.Truncate(title, m.width, "…")) + "\n")
	h := m.valueHeight()
	for i := v.top; i < v.top+h; i++ {
		if i < len(ls) {
			b.WriteString(ls[i])
		}
		b.WriteString("\n")
	}
	where := "all"
	if len(ls) > h {
		where = fmt.Sprintf("%d–%d of %d", v.top+1, min(v.top+h, len(ls)), len(ls))
	}
	left := " esc close · Y copy · y path · b base64 · J JSON · j k g G scroll"
	if m.status != "" {
		left = " " + m.status
	}
	b.WriteString(styleStatus.Render(pad(left, where+" ", m.width)))
	return b.String()
}

// thousands writes n with commas: 1,112.
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
