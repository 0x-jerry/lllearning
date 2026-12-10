// Package app is the shell: two side docks around the document tabs, and what
// follows from a document opening, closing or being replaced. Panes and viewers
// are reached only through their packages' registries.
package app

import (
	"log"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"llearning/internal/panes"
	"llearning/internal/session"
	"llearning/internal/workspace"
	"llearning/resources"
)

// The width each dock gets when nothing else says otherwise.
const (
	defaultLeftWidth  float32 = 260
	defaultRightWidth float32 = 420
)

var (
	logoOnce sync.Once
	logoImg  ui.ImageSource
)

// appLogo decodes the embedded icon once, since a bitmap kept for the view
// should be made once rather than on every frame.
func appLogo() ui.ImageSource {
	logoOnce.Do(func() {
		img, err := ui.DecodeBitmap(resources.LogoPng())
		if err != nil {
			log.Printf("could not decode the app icon: %v", err)
		}
		logoImg = img
	})
	return logoImg
}

// Shell is the application's state: what the view reads and what the menus and
// panes change.
type Shell struct {
	win       *mygo.Window
	logo      ui.ImageSource
	workspace *workspace.Workspace
	documents *DocumentsView

	left  *dock
	right *dock

	leftPanel  panel
	rightPanel panel

	// pendingSave coalesces a burst of changes into one session write.
	pendingSave bool
	savedAt     time.Time

	activeListeners []func(panes.Document, bool)

	// prompt is the unsaved-close question, and what it will close.
	confirm *confirm

	// quitReady lets the quit the user just answered past the question on
	// its second run, after the held-back quit was canceled.
	quitReady bool
}

// ensureWorkspace makes the shell usable without a window, for tests.
func (s *Shell) ensureWorkspace() {
	if s.workspace == nil {
		s.workspace = workspace.New(s.SaveSession)
	}
}

// confirm is a question asked before a destructive action.
type confirm struct {
	open    bool
	title   string
	message string
	// buttons are the choices in order; the last is the default.
	buttons []string
	choose  func(int)
}

// Attach gives the shell its window, which the panes need for the web view and
// the folder picker.
func (s *Shell) Attach(win *mygo.Window) { s.win = win }

// New builds the shell around a window and restores its session.
func New(win *mygo.Window) *Shell {
	s := &Shell{win: win, logo: appLogo(), leftPanel: newPanel(defaultLeftWidth), rightPanel: newPanel(defaultRightWidth)}
	s.documents = newDocumentsView(s)
	s.left = newDock(panes.Left, s)
	s.right = newDock(panes.Right, s)
	return s
}

// View draws the window's content.
func (s *Shell) View(c *ui.Context) {
	applyTheme(c)
	s.workspace = s.workspaceOrNew()
	s.drainWorkspace()
	s.tick(c)
	// Three columns: the docks keep the widths the user gave them, and the
	// centre takes whatever is left, so resizing the window changes the centre
	// alone. Each dock's seam is its resize handle. A ui.Split between them
	// shares the room out in proportion instead, giving every pane a slice of
	// each resize.
	ui.Column(c).Fill().Children(func() {
		s.titleBar(c)
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			s.left.side(c, seamTrailing, &s.leftPanel)
			s.documents.View(c)
			s.right.side(c, seamLeading, &s.rightPanel)
		})
	})
	s.overlays(c)
}

// workspaceOrNew makes the workspace on the first frame, which is after the
// app is ready and its data directory known.
func (s *Shell) workspaceOrNew() *workspace.Workspace {
	if s.workspace != nil {
		s.workspace.OnEvents(func() {
			if s.win != nil {
				s.win.Invalidate()
			}
		})
		return s.workspace
	}
	s.workspace = workspace.New(s.SaveSession)
	s.workspace.OnEvents(func() {
		if s.win != nil {
			s.win.Invalidate()
		}
	})
	if saved, err := session.Load(); err == nil && saved != nil {
		s.restore(saved)
	}
	return s.workspace
}

// overlays draws the dialogs that float over the window, after everything
// else, so the web view does not cover them.
func (s *Shell) overlays(c *ui.Context) {
	if s.confirm == nil {
		return
	}
	question := s.confirm
	answer := ui.AlertDialog(c, &question.open, question.title, question.message, question.buttons...)
	switch {
	case answer >= 0 && question.choose != nil:
		s.confirm = nil
		question.choose(answer)
	case !question.open:
		s.confirm = nil
	}
}

// SaveSession writes the session after a short delay, coalescing a burst of
// changes into one write.
func (s *Shell) SaveSession() {
	if s.pendingSave {
		return
	}
	s.pendingSave = true
	win := s.win
	if win == nil {
		s.pendingSave = false
		return
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		win.Update(func() {
			s.pendingSave = false
			s.writeSession()
		})
	}()
}

// writeSession writes the session now.
func (s *Shell) writeSession() {
	if s.workspace == nil {
		return
	}
	if err := session.Save(s.dumpSession()); err != nil {
		log.Printf("could not save the session: %v", err)
	}
	s.savedAt = time.Now()
}

// dumpSession is the state to write on quit.
func (s *Shell) dumpSession() *session.SessionState {
	state := &session.SessionState{Version: session.SessionVersion}
	if root, ok := s.workspace.Root(); ok {
		state.WorkspaceRoot = &root
	}
	state.Left = session.SideState{Active: s.left.activePtr(), Open: s.left.open, Width: &s.leftPanel.width}
	state.Left.State = s.left.stateJSON()
	state.Right = session.SideState{Active: s.right.activePtr(), Open: s.right.open, Width: &s.rightPanel.width}
	state.Right.State = s.right.stateJSON()
	state.Documents = s.documents.savedDocuments()
	state.ActiveDocument = s.documents.activePtr()
	return state
}

// restore applies a saved session: the folder, the tabs and the docks.
func (s *Shell) restore(saved *session.SessionState) {
	if saved.WorkspaceRoot != nil {
		if _, err := os.Stat(*saved.WorkspaceRoot); err == nil {
			s.workspace.SetRoot(*saved.WorkspaceRoot)
			// The restore's own root is not a folder switch.
			s.workspace.Draining()
		} else {
			log.Printf("the saved folder %s is gone", *saved.WorkspaceRoot)
		}
	}
	s.left.restore(saved.Left)
	s.right.restore(saved.Right)
	if saved.Left.Width != nil && *saved.Left.Width > 1 {
		s.leftPanel.width = *saved.Left.Width
	}
	if saved.Right.Width != nil && *saved.Right.Width > 1 {
		s.rightPanel.width = *saved.Right.Width
	}
	s.documents.restore(saved.Documents, saved.ActiveDocument)
}

// ShowPane shows a side pane by id, or collapses the dock if it already shows
// it.
func (s *Shell) ShowPane(slot panes.Slot, id string) {
	// The dock builds its pane on the next frame; a closed dock builds nothing.
	if slot == panes.Left {
		s.left.show(id)
		return
	}
	s.right.show(id)
}

// drainWorkspace folds the workspace's events into the shell: a folder switch
// closes every tab, and a disk change reaches the documents.
func (s *Shell) drainWorkspace() {
	if s.workspace == nil {
		return
	}
	for _, event := range s.workspace.Draining() {
		switch event.Kind {
		case workspace.RootChanged:
			s.documents.clear()
			s.left.open = true
			s.right.open = true
		case workspace.TreeChanged:
			if s.win != nil {
				s.win.Invalidate()
			}
		case workspace.DiskChanged:
			s.documents.syncDiskChanges(event.Paths)
		case workspace.ErrorEvent:
			log.Printf("workspace: %s", event.Msg)
		}
	}
}

// alert shows a one-button message.
func (s *Shell) alert(title, message string) {
	s.ask(title, message, []string{"OK"}, nil)
}

// ask shows a question whose buttons pass their index to choose. Cancel and
// Escape close it without calling choose.
func (s *Shell) ask(title, message string, buttons []string, choose func(int)) {
	s.confirm = &confirm{open: true, title: title, message: message, buttons: buttons, choose: choose}
	if s.win != nil {
		s.win.Invalidate()
	}
}

// askUnsaved asks once about the dirty tabs, running proceed when the user
// chooses Discard or a successful Save. Cancel and Escape leave them alone.
func (s *Shell) askUnsaved(dirty []int, action string, proceed func()) {
	s.ask("Unsaved changes", s.documents.unsavedMessage(dirty, action), []string{"Cancel", "Discard", "Save"}, func(choice int) {
		if choice == 0 {
			return
		}
		if choice == 2 {
			if err := s.documents.saveDirty(dirty); err != nil {
				s.alert("Could not save", err.Error())
				return
			}
		}
		proceed()
	})
}
