package session

import (
	"encoding/json"
	"testing"
)

func f32(v float32) *float32 { return &v }
func str(v string) *string   { return &v }

func TestADefaultSessionRoundTrips(t *testing.T) {
	session := SessionState{
		Version:       SessionVersion,
		WorkspaceRoot: str("/work"),
		Left: SideState{
			Active: str("explorer"),
			Open:   true,
			Width:  f32(260),
		},
		Right: SideState{
			Active: str("browser"),
			Open:   false,
			Width:  f32(420),
			State:  json.RawMessage(`{"url":"https://a.b"}`),
		},
		Documents: []SavedDocument{
			{Path: "/work/notes.md", View: json.RawMessage(`{"layout":"split"}`)},
		},
		ActiveDocument: new(int),
		Window: &SavedBounds{
			X: 10, Y: 20, Width: 1200, Height: 760, Maximized: false,
		},
	}

	text, err := json.Marshal(&session)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var back SessionState
	if err := json.Unmarshal(text, &back); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !equalSession(back, session) {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", back, session)
	}
}

func equalSession(a, b SessionState) bool {
	ta, _ := json.Marshal(a)
	tb, _ := json.Marshal(b)
	return string(ta) == string(tb)
}

func TestAnEmptyObjectIsAFreshSession(t *testing.T) {
	var session SessionState
	if err := json.Unmarshal([]byte("{}"), &session); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if session.Version != 0 {
		t.Fatalf("version = %d, want 0", session.Version)
	}
	if session.WorkspaceRoot != nil {
		t.Fatalf("workspace_root = %v, want nil", session.WorkspaceRoot)
	}
	if len(session.Documents) != 0 {
		t.Fatalf("documents = %v, want empty", session.Documents)
	}
	if session.IsCurrent() {
		t.Fatal("an unversioned file is not current")
	}
}

func TestAMalformedFileIsRejectedRatherThanPanicking(t *testing.T) {
	var session SessionState
	if err := json.Unmarshal([]byte("{ not json"), &session); err == nil {
		t.Fatal("expected a decode error")
	}
}

func TestAVersionMismatchIsNotCurrent(t *testing.T) {
	session := SessionState{Version: SessionVersion + 1}
	if session.IsCurrent() {
		t.Fatal("a mismatched version is not current")
	}
}

func TestALayoutWrittenByTheDockIsNotCurrent(t *testing.T) {
	// Version 1 carried the dock's own layout, which this build cannot rebuild;
	// the shell falls back to the default layout instead.
	var v1 SessionState
	if err := json.Unmarshal([]byte(`{"version":1,"workspace_root":"/work","active_left":"explorer"}`), &v1); err != nil {
		t.Fatalf("the old shape still parses: %v", err)
	}
	if v1.IsCurrent() {
		t.Fatal("a v1 file is not current")
	}
}

func TestASideWithoutTheOpenFlagIsOpen(t *testing.T) {
	var side SideState
	if err := json.Unmarshal([]byte(`{"active":"explorer"}`), &side); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !side.Open {
		t.Fatal("a side without the open flag is open")
	}
	if side.Width != nil {
		t.Fatalf("width = %v, want nil", side.Width)
	}
	if side.State != nil {
		t.Fatalf("state = %v, want nil", side.State)
	}
}

func TestAClosedSideRoundTripsAsClosed(t *testing.T) {
	session := SessionState{
		Version: SessionVersion,
		Right:   SideState{Open: false},
	}
	text, err := json.Marshal(&session)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var back SessionState
	if err := json.Unmarshal(text, &back); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if back.Right.Open {
		t.Fatal("a closed side came back open")
	}
}

func TestASessionWithoutWindowBoundsHasNone(t *testing.T) {
	// Written before the bounds were saved, or hand-edited without them.
	var session SessionState
	if err := json.Unmarshal([]byte(`{"version":2}`), &session); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if session.Window != nil {
		t.Fatalf("window = %v, want nil", session.Window)
	}
}

func TestADocumentWithoutViewStateKeepsNone(t *testing.T) {
	// Every tab written before viewers saved anything of their own.
	var session SessionState
	if err := json.Unmarshal([]byte(`{"version":2,"documents":[{"path":"/work/a.rs"}]}`), &session); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(session.Documents) != 1 {
		t.Fatalf("documents = %v, want 1", session.Documents)
	}
	if session.Documents[0].View != nil {
		t.Fatalf("view = %v, want nil", session.Documents[0].View)
	}
}

func TestAZeroSizedWindowIsNotUsable(t *testing.T) {
	empty := SavedBounds{X: 10, Y: 20, Width: 0, Height: 0}
	if empty.IsUsable() {
		t.Fatal("a zero-sized window is not usable")
	}
	real := empty
	real.Width = 1200
	real.Height = 760
	if !real.IsUsable() {
		t.Fatal("a real-sized window is usable")
	}
}
