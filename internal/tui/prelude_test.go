package tui

import (
	"strings"
	"testing"
)

// @ on the devops message's payload (Q-081, DESIGN §37): a prelude decodes it, and the tree is
// the decoded document with the cursor on the payload, now an object. u takes it back, and @
// on the decoded payload undoes the decode. A lone object isn't records, so picks still
// refuse there (§37.4).
func TestPreludeDecode(t *testing.T) {
	m := do(landOn(t, open(t, "devops-message.json"), ".payload"), "@")
	if got := strings.Join(m.ws.Prelude(), " | "); got != ".payload |= fromjson" {
		t.Fatalf("prelude %q (status %q)", got, m.status)
	}
	n := m.Cursor()
	if n.Path() != ".payload" || !n.IsContainer() || !m.onDocument() {
		t.Fatalf("cursor on %s, a container %v, on the document %v", n.Path(), n.IsContainer(), m.onDocument())
	}
	if !strings.Contains(m.View(), "prelude: .payload |= fromjson") {
		t.Error("the header doesn't show the prelude")
	}
	if m.ws.Doc().Root.Value() == nil || nodeAt(m.ws.Doc().Root, `.payload."$nrbfTypeName"`) == nil {
		t.Error("the decoded body isn't in the document the stages see")
	}

	m = do(m, "u")
	if len(m.ws.Prelude()) != 0 || m.Cursor().IsContainer() {
		t.Errorf("u: prelude %q, cursor %s a container %v", m.ws.Prelude(), m.Cursor().Path(), m.Cursor().IsContainer())
	}
	m = do(m, "@")
	m = do(m, "@") // on the decoded payload
	if len(m.ws.Prelude()) != 0 || m.Cursor().IsContainer() || m.Cursor().Path() != ".payload" {
		t.Errorf("@ again: prelude %q, cursor %s", m.ws.Prelude(), m.Cursor().Path())
	}

	if m = do(landOn(t, m, ".namespace"), "@"); !strings.Contains(m.status, "isn't JSON") {
		t.Errorf("@ on plain text: status %q", m.status)
	}
	if m = do(landOn(t, m, ".payloadBase64"), "@"); strings.Join(m.ws.Prelude(), "") != ".payloadBase64 |= (@base64d | fromjson)" {
		t.Errorf("@ on base64: prelude %q (status %q)", m.ws.Prelude(), m.status)
	}
}

// A file of messages: @ on one payload decodes every payload; picks then lift from the decoded
// bodies, and the program is the prelude then the picks. The heartbeat's body has no
// <Message>, so its column is null.
func TestPreludeThenPick(t *testing.T) {
	m := do(landOn(t, open(t, "devops-messages.json"), ".[0].payload"), "@")
	if got := strings.Join(m.ws.Prelude(), " | "); got != ".[].payload |= (fromjson? // .)" {
		t.Fatalf("prelude %q (status %q)", got, m.status)
	}
	if n := nodeAt(m.ws.Doc().Root, `.[2].payload."$nrbfTypeName"`); n == nil || n.Raw != "HeartbeatMessage" {
		t.Error("the heartbeat's payload isn't decoded")
	}
	m = do(landOn(t, m, ".[0].namespace"), "space")
	m = do(landOn(t, m, `.[0].payload."<Message>k__BackingField"."$nrbfTypeName"`), "space")
	text := m.ws.Text()
	if !strings.HasPrefix(text, ".[].payload |= (fromjson? // .) | .[] | {namespace, ") || !strings.Contains(text, `."$nrbfTypeName"`) {
		t.Fatalf("program %q (status %q)", text, m.status)
	}
	if m.table.rows() != 3 {
		r := m.ws.Result()
		t.Errorf("%d rows, want the 3 messages (run %q: %d values, err %v, running %v)", m.table.rows(), r.Program, len(r.Values), r.Err, r.Running)
	}
	if !strings.Contains(m.View(), "StatusRequest") {
		t.Error("a decoded value isn't in the table")
	}
}
