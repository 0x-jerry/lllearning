// Package documents holds the document seam: which viewer opens a file, how the
// shell drives it without knowing its type, and the viewers themselves.
//
// A viewer is chosen by scoring every registered provider against what was
// sniffed from the disk. Adding one is a Provider plus a Register call.
package documents

import (
	"os"

	"github.com/egoist/mygo/ui"
	"llearning/internal/docutil"
	"llearning/internal/workspace"
)

// Panel is what the shell drives: a document opened from a file, type-erased
// through its Controller.
type Panel struct {
	Path       string
	ProviderID string
	ctrl       Controller
	view       func(*ui.Context) ui.Element
	// shell exposes the controller to the shell's callbacks.
	PanelKit
}

// PanelKit is kept separate so the shell can reach the controller without the
// panel knowing the shell package (which imports documents).
type PanelKit struct {
	Controller Controller
}

// Controller drives a viewer from the shell.
type Controller interface {
	IsDirty() bool
	Save() error
	Focus()
	ReloadFromDisk()
	MarkStale()
	IsStale() bool
	ViewState() ([]byte, bool)
	RestoreViewState(state []byte)
	Outline() ([]docutil.OutlineEntry, bool)
	GotoLine(line uint32)
	Language() string
	Cursor() (line, col int, ok bool)
}

// Provider is a kind of viewer.
type Provider interface {
	// ID is stable and written to the session; never rename one.
	ID() string
	// Title names the viewer where something names it rather than the file.
	Title() string
	// Score says how well this viewer shows a file; lower than none.
	Score(path string, s docutil.Sniff) (uint8, bool)
	// Open builds the viewer.
	Open(ctx OpenContext) Content
}

// OpenContext is what a viewer is handed when it opens a file.
type OpenContext struct {
	Path  string
	Sniff docutil.Sniff
	// Shell is a save request: the viewer asks the shell to persist the session.
	SaveRequested func()
}

// Content is what a provider returns: the view and how to drive it.
type Content struct {
	View func(*ui.Context) ui.Element
	Ctrl Controller
}

// registry is every registered viewer, in registration order.
var registry []Provider

// Register adds a viewer.
func Register(p Provider) { registry = append(registry, p) }

// Providers returns every registered viewer, in registration order.
func Providers() []Provider { return registry }

// ProviderByID finds a viewer by its stable id.
func ProviderByID(id string) (Provider, bool) {
	for _, p := range registry {
		if p.ID() == id {
			return p, true
		}
	}
	return nil, false
}

// BestFor picks the viewer for a path: the highest score wins; ties go to the
// provider registered first, so image beats markdown beats text, and refused
// stays last.
func BestFor(path string, s docutil.Sniff) (Provider, bool) {
	var best Provider
	var bestScore uint8
	found := false
	for _, p := range registry {
		score, ok := p.Score(path, s)
		if !ok {
			continue
		}
		if !found || score > bestScore {
			best, bestScore, found = p, score, true
		}
	}
	return best, found
}

// Sniff reads a file's type facts from disk.
func Sniff(path string) (docutil.Sniff, error) {
	info, err := os.Stat(path)
	if err != nil {
		return docutil.Sniff{}, err
	}
	ext, has := workspace.ExtensionOf(path)
	binary, _ := workspace.IsBinaryFile(path)
	return docutil.Sniff{Ext: ext, HasExt: has, Len: info.Size(), IsBinary: binary}, nil
}

// Open opens path with the best provider, or reports that none can show it.
func Open(ctx OpenContext) (Panel, bool) {
	p, ok := BestFor(ctx.Path, ctx.Sniff)
	if !ok {
		return Panel{}, false
	}
	c := p.Open(ctx)
	return Panel{Path: ctx.Path, ProviderID: p.ID(), ctrl: c.Ctrl, view: c.View, PanelKit: PanelKit{Controller: c.Ctrl}}, true
}

// View renders the document.
func (p Panel) View(c *ui.Context) ui.Element { return p.view(c) }

// TabTitle is the file name, with a dot when dirty.
func (p Panel) TabTitle() string {
	return tabTitle(p.Path, p.PanelKit.Controller != nil && p.PanelKit.Controller.IsDirty())
}

// tabTitle is the file name, with a dot when dirty.
func tabTitle(path string, dirty bool) string {
	name := workspace.FileNameOf(path)
	if dirty {
		return name + " •"
	}
	return name
}
