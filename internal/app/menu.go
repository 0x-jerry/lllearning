// The shell's keys, its quit hook and the seams the main program uses.
package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// tick handles the keys that act on the document on show. The editors take
// Ctrl/Cmd+S themselves where they have the focus; this covers the rest.
func (s *Shell) tick(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyS) {
		if doc, ok := s.documents.Active(); ok && doc.Controller != nil {
			if err := doc.Controller.Save(); err != nil {
				s.alert("Could not save", err.Error())
			}
			s.SaveSession()
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyW) {
		s.documents.Close(s.documents.ActiveIndex())
	}
}

// BeforeQuit holds a quit that would lose edits, so the question can be drawn
// in the window. A session ending cannot wait and goes straight through.
func (s *Shell) BeforeQuit(e *mygo.QuitEvent) {
	if e.SessionEnding || s.quitReady || s.documents == nil || s.DirtyCount() == 0 {
		return
	}
	e.PreventDefault()
	if s.win != nil {
		s.win.Show()
	}
	s.askUnsaved(s.documents.dirtyIndices(s.documents.allIndices()), "quitting", func() {
		s.quitReady = true
		mygo.App.Quit()
	})
}

// QuitCanceled clears a confirmed quit that was called off, so a later quit
// asks about the documents again.
func (s *Shell) QuitCanceled() { s.quitReady = false }

// Quit writes the session and stops the watcher; the tray's Quit ends the app.
func (s *Shell) Quit() {
	if s.workspace == nil {
		return
	}
	s.writeSession()
	s.workspace.Close()
}
