// Registration of the viewers this build ships, and the pieces the shell keeps
// out of a viewer's own business.
package documents

import (
	"encoding/json"
)

// RegisterBuiltins registers the viewers. Order matters only for ties, and the
// scores are chosen so there are none.
func RegisterBuiltins() {
	Register(ImageProvider{})
	Register(MarkdownProvider{})
	Register(TextProvider{})
	// Scores below text and claims only what text refused, so a binary file
	// opens an explanation rather than nothing.
	Register(RefusedProvider{})
}

// OpenMissing builds a panel for a document whose file could not be reopened.
func OpenMissing(path string) Panel {
	c := newMissing(path)
	return Panel{Path: path, ProviderID: "missing", ctrl: c.Ctrl, view: c.View, PanelKit: PanelKit{Controller: c.Ctrl}}
}

// decodeState decodes a viewer's saved state; a value this build cannot read
// leaves the viewer at its defaults, never fails the open.
func decodeState(data []byte, into any) bool {
	if len(data) == 0 {
		return false
	}
	return json.Unmarshal(data, into) == nil
}
