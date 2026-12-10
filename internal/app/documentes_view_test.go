package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"llearning/internal/documents"
	"llearning/internal/panes"
)

type dirtyController struct {
	documents.Controller
	dirty bool
	saved int
}

func (c *dirtyController) IsDirty() bool { return c.dirty }

func (c *dirtyController) Save() error {
	c.saved++
	c.dirty = false
	return nil
}

func dirtyPanel(path string, dirty bool) (documents.Panel, *dirtyController) {
	panel := documents.OpenMissing(path)
	ctrl := &dirtyController{dirty: dirty}
	panel.Controller = ctrl
	return panel, ctrl
}

func TestTheActiveTabFillsTheStripHeight(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.left.open, s.right.open = false, false
	s.documents.docs = []documents.Panel{
		documents.OpenMissing(filepath.Join("work", "a.go")),
	}
	s.documents.active = 0

	var theme *ui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		theme = c.Theme()
		s.View(c)
	}, 800, 600)
	tt.Frame()
	title, ok := tt.Find("a.go")
	if !ok {
		t.Fatal("the tab title should be visible")
	}

	r, g, b, a := tt.Image().At(int(title.X+1), int(panes.HeaderHeight)+1).RGBA()
	want := theme.Selection.Over(theme.Background)
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(b>>8) != want.B || uint8(a>>8) != want.A {
		t.Errorf("the tab should reach the top of the strip, got rgba(%d, %d, %d, %d), want %v", r>>8, g>>8, b>>8, a>>8, want)
	}
}

func TestTheTabCloseIconShowsOnlyWhileTheTabIsHovered(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.left.open, s.right.open = false, false
	s.documents.docs = []documents.Panel{
		documents.OpenMissing(filepath.Join("work", "a.go")),
	}
	s.documents.active = 0

	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 800, 600)
	tt.Frame()
	title, ok := tt.Find(s.documents.docs[0].TabTitle())
	if !ok {
		t.Fatal("the tab title should be visible")
	}
	if _, ok := tt.Find("Close tab"); ok {
		t.Fatal("the close icon should stay out of sight while the tab is not hovered")
	}

	tt.Move(title.X+title.W/2, title.Y+title.H/2)
	tt.Frame()
	closeBox, ok := tt.Find("Close tab")
	if !ok {
		t.Fatal("hovering the tab should reveal its close icon")
	}
	if closeBox.W == 0 || closeBox.H == 0 {
		t.Fatalf("the close icon should have room, got %v", closeBox)
	}

	tt.Move(10, 500)
	tt.Frame()
	if _, ok := tt.Find("Close tab"); ok {
		t.Fatal("leaving the tab should hide the close icon again")
	}
}

func TestClosingADirtyTabOffersToSaveOrDiscard(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	panel, ctrl := dirtyPanel(filepath.Join("work", "a.go"), true)
	s.documents.docs = []documents.Panel{panel}
	s.documents.active = 0

	s.documents.Close(0)
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 800, 600)
	tt.Frame()
	for _, button := range []string{"Cancel", "Discard", "Save"} {
		if _, ok := tt.Find(button); !ok {
			t.Errorf("the close question should offer %q", button)
		}
	}

	if err := tt.Click("Discard"); err != nil {
		t.Fatalf("Discard: %v", err)
	}
	tt.Frame()
	if len(s.documents.docs) != 0 || s.documents.active != -1 {
		t.Fatalf("discarding should close the tab, left %d tabs, active %d", len(s.documents.docs), s.documents.active)
	}
	if ctrl.saved != 0 {
		t.Errorf("discarding saved the document %d times", ctrl.saved)
	}
}

func TestCloseAllAsksOnceAndSavesEveryDirtyTab(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	a, savedA := dirtyPanel(filepath.Join("work", "a.go"), true)
	b, savedB := dirtyPanel(filepath.Join("work", "b.go"), true)
	s.documents.docs = []documents.Panel{a, b}
	s.documents.active = 1

	s.documents.CloseAll()
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("2 documents have unsaved changes. Save before closing?"); !ok {
		t.Fatal("both dirty documents should be named in one question")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	tt.Frame()
	if len(s.documents.docs) != 0 || s.documents.active != -1 {
		t.Fatalf("saving should close every tab, left %d tabs, active %d", len(s.documents.docs), s.documents.active)
	}
	if savedA.saved != 1 || savedB.saved != 1 {
		t.Errorf("saved a=%d b=%d, want 1 each", savedA.saved, savedB.saved)
	}
}

func TestCloseOthersLeavesEveryTabOpenWhenCanceled(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	a, _ := dirtyPanel(filepath.Join("work", "a.go"), true)
	b, _ := dirtyPanel(filepath.Join("work", "b.go"), false)
	c, _ := dirtyPanel(filepath.Join("work", "c.go"), true)
	s.documents.docs = []documents.Panel{a, b, c}
	s.documents.active = 1

	s.documents.CloseOthers(1)
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Discard"); !ok {
		t.Fatal("closing the other tabs should ask about their changes")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	tt.Frame()
	if len(s.documents.docs) != 3 || s.documents.active != 1 {
		t.Fatalf("canceling should leave the tabs alone, left %d tabs, active %d", len(s.documents.docs), s.documents.active)
	}
}

func TestQuitAsksBeforeLosingEdits(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	panel, _ := dirtyPanel(filepath.Join("work", "a.go"), true)
	s.documents.docs = []documents.Panel{panel}
	s.documents.active = 0

	e := &mygo.QuitEvent{}
	s.BeforeQuit(e)
	if !e.DefaultPrevented() {
		t.Fatal("a quit with unsaved changes should be held back")
	}
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Discard"); !ok {
		t.Fatal("the quit question should offer to discard the changes")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	tt.Frame()
	if s.confirm != nil || s.quitReady {
		t.Fatal("canceling should leave the app running without a pending question")
	}
}

func TestQuitCountsOnlyTheDirtyDocuments(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	a, _ := dirtyPanel(filepath.Join("work", "a.go"), true)
	b, _ := dirtyPanel(filepath.Join("work", "b.go"), false)
	c, _ := dirtyPanel(filepath.Join("work", "c.go"), false)
	s.documents.docs = []documents.Panel{a, b, c}
	s.documents.active = 0

	s.BeforeQuit(&mygo.QuitEvent{})
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("a.go has unsaved changes. Save before quitting?"); !ok {
		t.Fatal("the question should name the one dirty document")
	}
	if _, ok := tt.Find("3 documents have unsaved changes. Save before quitting?"); ok {
		t.Fatal("clean documents should not be counted as unsaved")
	}
}
