// Package panes holds the side-pane seam: who may occupy a side slot, how it is
// built, and the panes this build ships in this package.
package panes

import (
	"sort"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"llearning/internal/workspace"
)

// HeaderHeight is the height shared by the tab strip and pane headers.
const HeaderHeight float32 = 34

// Slot is which side of the shell a pane belongs to.
type Slot int

const (
	Left Slot = iota
	Right
)

// AllSlots are both slots, in the order the shell lays them out.
var AllSlots = [...]Slot{Left, Right}

// Deps is what a pane's build is handed.
type Deps struct {
	Workspace *workspace.Workspace
	Shell     Shell
	Window    *mygo.Window
}

// OutlineEntry is one line of an outline; Line is 1-based, Depth is indentation.
type OutlineEntry struct {
	Label string
	Depth int
	Line  uint32
}

// Shell is what a pane may ask of the app without naming the app package.
type Shell interface {
	OpenPath(path string)
	ShowPane(slot Slot, id string)
	SaveSession()
	ActiveDocument() (Document, bool)
	// OnActiveDocument registers a listener and hands it the current document
	// at once, for a pane built after the session restored it.
	OnActiveDocument(fn func(Document, bool))
}

// Document is a document's identity as a pane sees it.
type Document struct {
	Path     string
	Language string
	Outline  func() ([]OutlineEntry, bool)
	GotoLine func(line uint32)
}

// Content is what a provider returns: how to draw the pane.
type Content struct {
	View func(*ui.Context) ui.Element
	// ViewState is what the pane wants restored next run, if anything.
	ViewState func() ([]byte, bool)
	// RestoreViewState applies what ViewState returned on the previous run.
	RestoreViewState func(state []byte)
	// Activate is told when the pane enters or leaves the screen.
	Activate func(active bool)
}

// Provider is a kind of side pane.
type Provider interface {
	// ID is stable and written to the session; never rename one.
	ID() string
	// Title is shown in the strip's tooltip.
	Title() string
	// Icon is the strip button's glyph.
	Icon() *ui.SVG
	// Slot is the side the pane belongs to.
	Slot() Slot
	// Order places it in the strip; lower first.
	Order() int
	// Build makes the pane. The shell calls it once per pane per run, and only
	// while the dock is open.
	Build(deps Deps) Content
}

// registry is every registered pane.
var registry []Provider

// Register adds a pane type.
func Register(p Provider) { registry = append(registry, p) }

// ForSlot returns the panes for a slot, in strip order.
func ForSlot(slot Slot) []Provider {
	var found []Provider
	for _, p := range registry {
		if p.Slot() == slot {
			found = append(found, p)
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Order() < found[j].Order() })
	return found
}

// ByID finds a pane by its id.
func ByID(id string) (Provider, bool) {
	for _, p := range registry {
		if p.ID() == id {
			return p, true
		}
	}
	return nil, false
}

// RegisterBuiltins registers the panes this build ships.
func RegisterBuiltins() {
	Register(ExplorerPane{})
	Register(OutlinePane{})
}
