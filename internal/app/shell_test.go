package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"llearning/internal/documents"
	"llearning/internal/panes"
	"llearning/internal/panes/browser"
	"llearning/internal/workspace"
)

// shellForTest is a shell that reads no session and registers the panes, so a
// test never restores whatever the user last had open.
func shellForTest(t *testing.T) *Shell {
	t.Helper()
	panes.RegisterBuiltins()
	panes.Register(browser.BrowserPane{})
	s := New(nil)
	s.workspace = workspace.New(s.SaveSession)
	return s
}

// renderShell builds one frame of the shell without a window, which catches a
// view that panics on a fresh state.
func renderShell(t *testing.T, s *Shell) []string {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1200, 760)
	return tt.Texts()
}

func TestAFreshShellDrawsItsColumns(t *testing.T) {
	s := shellForTest(t)
	renderShell(t, s)
	tree := s.workspace.Tree()
	if _, ok := tree.Root(); ok {
		t.Fatal("a fresh shell should have no folder open")
	}
	if len(tree.ChildrenOf("")) != 0 {
		t.Fatal("a fresh shell's tree should be empty")
	}
	// The centre says what to do next, which is the one part of the fresh
	// shell the tester can read as text.
	if texts := renderShell(t, s); !containsText(join(texts), "No file open") {
		t.Errorf("the centre should invite a file, got %v", texts)
	}
}

func TestADockOpensOnItsFirstPane(t *testing.T) {
	s := shellForTest(t)
	renderShell(t, s)
	if s.left.active != "explorer" {
		t.Errorf("the left dock should open on the explorer, got %q", s.left.active)
	}
	first := panes.ForSlot(panes.Right)[0].ID()
	if s.right.active != first {
		t.Errorf("the right dock should open on %q, got %q", first, s.right.active)
	}
}

func TestPressingTheShownPaneCollapsesTheDock(t *testing.T) {
	s := New(nil)
	s.left.active = "explorer"
	s.left.open = true
	s.left.show("explorer")
	if s.left.open {
		t.Fatal("pressing the shown pane should collapse the dock")
	}
	s.left.show("outline")
	if !s.left.open || s.left.active != "outline" {
		t.Fatalf("pressing another pane should show it, got open=%t active=%q", s.left.open, s.left.active)
	}
}

func TestCloseAllEmptiesTheTabs(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.documents.docs = []documents.Panel{
		documents.OpenMissing(filepath.Join("work", "a.go")),
		documents.OpenMissing(filepath.Join("work", "b.go")),
	}
	s.documents.active = 1
	s.documents.CloseAll()
	if len(s.documents.docs) != 0 || s.documents.active != -1 {
		t.Fatalf("closeAll left %d tabs, active %d", len(s.documents.docs), s.documents.active)
	}
}

func TestCloseOthersKeepsOnlyTheChosenTab(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.documents.docs = []documents.Panel{
		documents.OpenMissing(filepath.Join("work", "a.go")),
		documents.OpenMissing(filepath.Join("work", "b.go")),
		documents.OpenMissing(filepath.Join("work", "c.go")),
	}
	s.documents.active = 1
	keep := s.documents.docs[1].Path
	s.documents.CloseOthers(1)
	if len(s.documents.docs) != 1 || s.documents.docs[0].Path != keep {
		t.Fatalf("closeOthers kept %d tabs", len(s.documents.docs))
	}
}

func TestTheTabStripScrollsWhenTabsOverflow(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.left.open, s.right.open = false, false
	for _, name := range []string{"a.go", "b.go", "c.go", "d.go", "e.go", "f.go", "g.go", "h.go"} {
		s.documents.docs = append(s.documents.docs, documents.OpenMissing(filepath.Join("work", name)))
	}
	s.documents.active = 0

	// A narrow window whose centre cannot hold every tab, so the strip has
	// to scroll rather than spill over the document.
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 320, 600)
	tt.Frame()
	if s.documents.tabScroll.MaxX <= 0 {
		t.Fatalf("the tabs should overflow the strip, MaxX = %v", s.documents.tabScroll.MaxX)
	}
	if s.documents.tabScroll.X != 0 {
		t.Fatalf("the strip should start at the first tab, X = %v", s.documents.tabScroll.X)
	}

	y := panes.HeaderHeight + 16
	tt.Move(160, y)
	tt.Wheel(160, y, 0, 100)
	tt.Frame()
	if s.documents.tabScroll.X <= 0 {
		t.Errorf("the mouse wheel should scroll the strip sideways, X = %v", s.documents.tabScroll.X)
	}
	before := s.documents.tabScroll.X
	tt.Wheel(160, y, 0, -40)
	tt.Frame()
	if s.documents.tabScroll.X >= before {
		t.Errorf("the wheel should scroll back toward the first tab, X = %v, was %v", s.documents.tabScroll.X, before)
	}

	tt.Scroll(160, y, 100, 0)
	tt.Frame()
	if s.documents.tabScroll.X <= 0 {
		t.Errorf("scrolling right should move the strip, X = %v", s.documents.tabScroll.X)
	}
}

func TestActiveDocumentChangesReachPaneListeners(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.documents.docs = []documents.Panel{
		documents.OpenMissing(filepath.Join("work", "a.go")),
		documents.OpenMissing(filepath.Join("work", "b.go")),
	}
	s.documents.active = 1

	var got panes.Document
	var has bool
	s.OnActiveDocument(func(doc panes.Document, ok bool) { got, has = doc, ok })
	if !has || got.Path != s.documents.docs[1].Path {
		t.Fatalf("the pane should learn the current document at once, got %q, %t", got.Path, has)
	}

	s.documents.setActive(0)
	if !has || got.Path != s.documents.docs[0].Path {
		t.Fatalf("the pane should learn a changed document, got %q, %t", got.Path, has)
	}
}

func TestASessionRoundTripsThroughTheShell(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.documents.docs = []documents.Panel{documents.OpenMissing(filepath.Join("work", "a.go"))}
	s.documents.active = 0
	s.leftPanel.width, s.rightPanel.width = 300, 380
	s.left.active, s.left.open = "outline", true
	s.right.active, s.right.open = "browser", false

	saved := s.dumpSession()
	if saved.Version == 0 {
		t.Fatal("the session should be versioned")
	}
	if len(saved.Documents) != 1 || saved.Documents[0].Path != s.documents.docs[0].Path {
		t.Fatalf("the document was not saved: %+v", saved.Documents)
	}
	if saved.Left.Width == nil || *saved.Left.Width != 300 {
		t.Fatalf("the left width was not saved: %+v", saved.Left.Width)
	}
	if saved.Right.Open {
		t.Fatal("a closed dock should be saved closed")
	}
	if saved.Left.Active == nil || *saved.Left.Active != "outline" {
		t.Fatalf("the left pane was not saved: %+v", saved.Left.Active)
	}
}

func join(parts []string) string {
	out := ""
	for _, part := range parts {
		out += part + "\n"
	}
	return out
}

func containsText(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
