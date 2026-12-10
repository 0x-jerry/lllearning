// Package session reads and writes the session file: what to restore on the
// next launch — the folder, each dock's pane and width, the open documents and
// the window bounds.
package session

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"path/filepath"
)

// SessionVersion is the schema version. A file written by a different version
// is ignored rather than migrated.
const SessionVersion uint32 = 2

// SessionState is what survives a restart.
type SessionState struct {
	Version        uint32          `json:"version"`
	WorkspaceRoot  *string         `json:"workspace_root,omitempty"`
	Left           SideState       `json:"left"`
	Right          SideState       `json:"right"`
	Documents      []SavedDocument `json:"documents,omitempty"`
	ActiveDocument *int            `json:"active_document,omitempty"`
	Window         *SavedBounds    `json:"window,omitempty"`
}

// IsCurrent reports whether this file was written by a version this build
// understands.
func (s SessionState) IsCurrent() bool {
	return s.Version == SessionVersion
}

// SideState is one side dock's state.
type SideState struct {
	Active *string         `json:"active,omitempty"`
	Open   bool            `json:"open"`
	Width  *float32        `json:"width,omitempty"`
	State  json.RawMessage `json:"state,omitempty"`
}

// NewSideState builds an open side; a zero SideState{} would serialize as closed.
func NewSideState() SideState {
	return SideState{Open: true}
}

// UnmarshalJSON keeps a side open when the open flag is missing, so a session
// that predates the flag still shows its panes.
func (s *SideState) UnmarshalJSON(data []byte) error {
	var shadow struct {
		Active *string         `json:"active"`
		Open   *bool           `json:"open"`
		Width  *float32        `json:"width"`
		State  json.RawMessage `json:"state"`
	}
	if err := json.Unmarshal(data, &shadow); err != nil {
		return err
	}
	open := true
	if shadow.Open != nil {
		open = *shadow.Open
	}
	*s = SideState{
		Active: shadow.Active,
		Open:   open,
		Width:  shadow.Width,
		State:  shadow.State,
	}
	return nil
}

// SavedDocument is a document that was open. Only the path decides how it
// reopens, so a build with a better viewer for that type uses the better one.
type SavedDocument struct {
	Path string          `json:"path"`
	View json.RawMessage `json:"view,omitempty"`
}

// SavedBounds is a window position and size, in logical pixels, so the window
// keeps its apparent size across displays of different DPI.
type SavedBounds struct {
	X         float32 `json:"x"`
	Y         float32 `json:"y"`
	Width     float32 `json:"width"`
	Height    float32 `json:"height"`
	Maximized bool    `json:"maximized"`
}

// IsUsable reports whether these numbers can be used at all: the file is
// hand-editable, and a window restored at a nonsense value would be invisible.
func (b SavedBounds) IsUsable() bool {
	return !math.IsNaN(float64(b.X)) && !math.IsInf(float64(b.X), 0) &&
		!math.IsNaN(float64(b.Y)) && !math.IsInf(float64(b.Y), 0) &&
		!math.IsNaN(float64(b.Width)) && !math.IsInf(float64(b.Width), 0) &&
		!math.IsNaN(float64(b.Height)) && !math.IsInf(float64(b.Height), 0) &&
		b.Width > 0 && b.Height > 0
}

// sessionPath is the session file's path: userConfigDir/lllearning/session.json.
func sessionPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lllearning", "session.json"), nil
}

// Path returns the session file's path.
func Path() (string, error) {
	return sessionPath()
}

// Load reads the session, or nil when there is nothing usable. Every failure is
// logged and swallowed, because a corrupt session must not stop the app.
func Load() (*SessionState, error) {
	path, err := sessionPath()
	if err != nil {
		log.Printf("could not locate a config directory for the session file: %v", err)
		return nil, nil
	}
	text, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		log.Printf("could not read %s: %v", path, err)
		return nil, nil
	}

	var session SessionState
	if err := json.Unmarshal(text, &session); err != nil {
		log.Printf("ignoring %s: it is not valid JSON (%v)", path, err)
		return nil, nil
	}
	if !session.IsCurrent() {
		log.Printf("ignoring %s: it was written by session version %d, not %d", path, session.Version, SessionVersion)
		return nil, nil
	}
	return &session, nil
}

// Save writes the session, creating its directory if needed. Errors are logged
// and returned so callers may ignore them: failing to save a convenience file
// is not worth interrupting the user.
func Save(session *SessionState) error {
	path, err := sessionPath()
	if err != nil {
		log.Printf("could not locate a config directory for the session file: %v", err)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Printf("could not create %s: %v", filepath.Dir(path), err)
		return err
	}

	text, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		log.Printf("could not encode the session: %v", err)
		return err
	}
	if err := os.WriteFile(path, text, 0o644); err != nil {
		log.Printf("could not write %s: %v", path, err)
		return err
	}
	return nil
}
