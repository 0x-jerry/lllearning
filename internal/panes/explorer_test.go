package panes

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"llearning/internal/workspace"
)

// recordingShell notes the paths a pane opens and the document on show.
type recordingShell struct {
	opened    []string
	active    Document
	listeners []func(Document, bool)
}

func (s *recordingShell) OpenPath(path string)  { s.opened = append(s.opened, path) }
func (s *recordingShell) ShowPane(Slot, string) {}
func (s *recordingShell) SaveSession()          {}
func (s *recordingShell) ActiveDocument() (Document, bool) {
	return s.active, s.active.Path != ""
}
func (s *recordingShell) OnActiveDocument(fn func(Document, bool)) {
	s.listeners = append(s.listeners, fn)
	fn(s.ActiveDocument())
}
func (s *recordingShell) activate(doc Document) {
	s.active = doc
	for _, fn := range s.listeners {
		fn(doc, doc.Path != "")
	}
}

// explorerFor renders the explorer on a folder holding a sub folder with a
// file in it, and a file beside it.
func explorerFor(t *testing.T) (root string, ws *workspace.Workspace, sh *recordingShell, tt *ui.Tester) {
	t.Helper()
	root = t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sub/note.txt", "root.txt"} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ws, sh = workspace.NewFor(root, func() {}), &recordingShell{}
	pane := ExplorerPane{}.Build(Deps{Workspace: ws, Shell: sh})
	tt = ui.NewTester(func(c *ui.Context) {
		theme := *c.Theme()
		theme.Radius = 0
		c.SetTheme(&theme)
		pane.View(c)
	}, 300, 400)
	return root, ws, sh, tt
}

func TestClickingAFolderRowOpensAndClosesIt(t *testing.T) {
	root, ws, _, tt := explorerFor(t)
	sub := filepath.Join(root, "sub")

	if err := tt.Click("sub"); err != nil {
		t.Fatal(err)
	}
	if !ws.Tree().IsExpanded(sub) {
		t.Fatal("a click on a folder should open it")
	}
	if !tt.HasText("note.txt") {
		t.Errorf("an open folder should show its files, the pane reads %v", tt.Texts())
	}

	tt.Advance(time.Second) // not the second click of a double click
	if err := tt.Click("sub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if ws.Tree().IsExpanded(sub) {
		t.Fatal("a second click should close it")
	}
	if tt.HasText("note.txt") {
		t.Error("a closed folder should hide its files")
	}
}

func TestClickingAFileRowOpensItInTheCentre(t *testing.T) {
	root, _, sh, tt := explorerFor(t)

	if err := tt.Click("root.txt"); err != nil {
		t.Fatal(err)
	}
	if len(sh.opened) != 1 || sh.opened[0] != filepath.Join(root, "root.txt") {
		t.Fatalf("a click on a file should open it, the shell was asked for %v", sh.opened)
	}
}

func TestTheChosenRowIsTintedWithALightAccent(t *testing.T) {
	_, _, _, tt := explorerFor(t)
	tt.Frame()
	row, ok := tt.Find("root.txt")
	if !ok {
		t.Fatal("the pane should show the file")
	}
	sample := func() (uint32, uint32) {
		t.Helper()
		r, _, b, _ := tt.Image().At(220, int(row.Y+row.H/2)).RGBA()
		return r >> 8, b >> 8
	}
	plainR, plainB := sample()
	if plainR != plainB {
		t.Fatalf("an unchosen row should be gray, got R=%d B=%d", plainR, plainB)
	}
	if err := tt.Click("root.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	chosenR, chosenB := sample()
	if chosenB <= chosenR || chosenR < 128 || chosenR == plainR {
		t.Errorf("the chosen row should be a light blue, got R=%d B=%d (unchosen R=%d)", chosenR, chosenB, plainR)
	}
}

func TestTheExplorerFollowsTheActiveDocument(t *testing.T) {
	root, _, sh, tt := explorerFor(t)
	sh.activate(Document{Path: filepath.Join(root, "root.txt")})
	tt.Frame()

	row, ok := tt.Find("root.txt")
	if !ok {
		t.Fatal("the pane should show the file")
	}
	r, _, b, _ := tt.Image().At(220, int(row.Y+row.H/2)).RGBA()
	if uint8(b>>8) <= uint8(r>>8) {
		t.Errorf("a document opened in the centre should tint its row, got R=%d B=%d", r>>8, b>>8)
	}
}

func TestTheHoveredRowHasSquareCorners(t *testing.T) {
	_, _, _, tt := explorerFor(t)
	row, ok := tt.Find("root.txt")
	if !ok {
		t.Fatal("the pane should show the file")
	}
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Frame()

	hover := ui.LightTheme().SurfaceHover
	for _, at := range [][2]float32{
		{row.X + 1, row.Y + 1},
		{row.X + row.W - 2, row.Y + 1},
		{row.X + 1, row.Y + row.H - 2},
	} {
		r, g, b, _ := tt.Image().At(int(at[0]), int(at[1])).RGBA()
		if uint8(r>>8) != hover.R || uint8(g>>8) != hover.G || uint8(b>>8) != hover.B {
			t.Errorf("the corner at %v is rgba(%d, %d, %d), want the hover fill", at, r>>8, g>>8, b>>8)
		}
	}
}

// A document opened elsewhere reveals its file in the tree, which the explorer
// shows as folders open.
func TestARevealedFileShowsItsFolderOpen(t *testing.T) {
	root, ws, _, tt := explorerFor(t)
	tt.Frame()

	ws.Reveal(filepath.Join(root, "sub", "note.txt"))
	tt.Frame()
	if !tt.HasText("note.txt") {
		t.Errorf("a revealed file should show under its open folder, the pane reads %v", tt.Texts())
	}
}
