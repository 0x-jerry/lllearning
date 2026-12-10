package app

import "llearning/internal/panes"

// OpenPath opens a file in the centre through the shell seam panes use.
func (s *Shell) OpenPath(path string) { s.documents.OpenPath(path) }

// ActiveDocument exposes the centre's document to panes through the shell seam.
func (s *Shell) ActiveDocument() (panes.Document, bool) { return s.documents.ActiveDocument() }

// OnActiveDocument lets a pane follow changes to the document on show.
func (s *Shell) OnActiveDocument(fn func(panes.Document, bool)) {
	s.activeListeners = append(s.activeListeners, fn)
	if s.documents != nil {
		fn(s.documents.ActiveDocument())
	}
}

// publishActiveDocument tells the panes which document the centre now shows.
func (s *Shell) publishActiveDocument() {
	if s.documents == nil {
		return
	}
	doc, has := s.documents.ActiveDocument()
	for _, fn := range s.activeListeners {
		fn(doc, has)
	}
}

// DirtyCount is how many documents have unsaved changes.
func (s *Shell) DirtyCount() int { return s.documents.DirtyCount() }
