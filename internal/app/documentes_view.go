package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"llearning/internal/documents"
	"llearning/internal/icons"
	"llearning/internal/panes"
	"llearning/internal/session"
	"llearning/internal/utils"
	"llearning/internal/workspace"

	"github.com/egoist/mygo/ui"
)

// DocumentsView owns the centre column: the open panels, the active tab and
// what the strip needs to keep its place across frames. It asks the shell for
// the services outside that column, such as saving the session and dialogs.
type DocumentsView struct {
	shell  *Shell
	docs   []documents.Panel
	active int

	// reveal is the file last revealed in the tree, so a redraw does not
	// re-reveal it.
	reveal string

	// tabScroll keeps the strip's place across frames. tabReveal is the tab
	// last brought into view, so the active one is revealed only on the
	// frame it changes, not every frame.
	tabScroll ui.ScrollState
	tabReveal string
}

func newDocumentsView(shell *Shell) *DocumentsView {
	return &DocumentsView{shell: shell, active: -1}
}

// View draws the document tabs and the document on show. It is the column
// that takes the room the docks leave.
func (v *DocumentsView) View(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).Basis(0).Shrink(1).MinWidth(0).Background(t.Background).Children(func() {
		if len(v.docs) > 0 {
			v.tabStrip(c)
		}
		body := ui.Box(c).Grow(1).MinHeight(0)
		body.Children(func() {
			if doc, ok := v.Active(); ok {
				doc.View(c)
				return
			}
			v.emptyState(c, "No file open", "Pick a file in the explorer to start.")
		})
	})
}

// tabStrip draws one tab per document, each with its close button.
func (v *DocumentsView) tabStrip(c *ui.Context) {
	t := c.Theme()
	ui.ScrollHorizontal(c).Height(panes.HeaderHeight).MinWidth(0).TrackScroll(&v.tabScroll).
		ScrollbarStyle(ui.ScrollbarStyle{ThumbWidth: 2}).
		Padding(0).Gap(t.Space(0.5)).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
		HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputScroll || ev.DX != 0 || ev.DY == 0 {
				return false
			}
			// A horizontal strip has no vertical content to take the wheel;
			// use its vertical delta sideways, unless it has reached that edge.
			next := v.tabScroll.X + ev.DY

			v.tabScroll.X = max(0, min(next, v.tabScroll.MaxX))
			return true
		}).Children(func() {
		for ix, doc := range v.docs {
			ix := ix
			tab := ui.Row(c).FillHeight().Padding(0, t.Space(2)).Gap(t.Space(1)).
				AlignItems(ui.Center).Cursor(ui.CursorPointer)

			if tab.Hovered() {
				tab.Background(t.SurfaceHover)
			}

			if ix == v.active {
				tab.Background(t.Selection)
				if v.tabReveal != doc.Path {
					tab.ScrollIntoView()
					v.tabReveal = doc.Path
				}
			}
			tab.Children(func() {
				ui.Text(c, doc.TabTitle()).FontSize(12).SingleLine()
				close := ui.Box(c).Size(16, 16).Center().Radius(3).Tooltip("Close").Label("Close tab")
				// Invisible keeps the slot so the tab does not resize on hover.
				if !tab.Hovered() {
					close.Invisible()
				}
				if close.Hovered() {
					if ix == v.active {
						close.Background(utils.Lighter(t.Accent, 0.6))
					} else {
						close.Background(t.SurfacePressed)
					}
				}
				close.OnClick(func() { v.Close(ix) })
				close.Children(func() { ui.Icon(c, icons.X).FontSize(11) })
			})
			tab.ContextMenu(func(m *ui.Menu) {
				if m.Item("Close").Chosen() {
					v.Close(ix)
				}
				// "Others" is the one command that needs a second tab to exist.
				if m.Item("Close Others").Disabled(len(v.docs) < 2).Chosen() {
					v.CloseOthers(ix)
				}
				if m.Item("Close All").Chosen() {
					v.CloseAll()
				}
			})
			if tab.Clicked() {
				v.selectDocument(ix)
			}
		}
	})
}

// emptyState is what a pane shows when it has nothing to show.
func (v *DocumentsView) emptyState(c *ui.Context, title, hint string) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(t.Space(2)).Padding(t.Space(6)).Children(func() {
		ui.Icon(c, icons.FolderOpen).FontSize(32).TextColor(t.TextMuted)
		ui.Text(c, title).FontSize(13).TextColor(t.Text)
		ui.Text(c, hint).FontSize(12).TextColor(t.TextMuted)
	})
}

// OpenPath opens a file in the centre.
func (v *DocumentsView) OpenPath(path string) {
	path = v.canonical(path)
	// A tab for this file already exists: select it rather than duplicate.
	for ix, doc := range v.docs {
		if workspace.SamePath(doc.Path, path) {
			v.selectDocument(ix)
			return
		}
	}
	sniff, err := documents.Sniff(path)
	if err != nil {
		log.Printf("could not read %s: %v", path, err)
		return
	}
	panel, ok := documents.Open(documents.OpenContext{
		Path:          path,
		Sniff:         sniff,
		SaveRequested: v.shell.SaveSession,
	})
	if !ok {
		log.Printf("no viewer can show %s", path)
		return
	}
	v.docs = append(v.docs, panel)
	v.setActive(len(v.docs) - 1)
	v.revealInTree(path)
	v.shell.SaveSession()
}

// selectDocument shows the document at ix.
func (v *DocumentsView) selectDocument(ix int) {
	if ix < 0 || ix >= len(v.docs) || ix == v.active {
		return
	}
	v.setActive(ix)
	v.revealInTree(v.docs[ix].Path)
	v.shell.SaveSession()
}

// Close closes one document, asking first when it has unsaved changes.
func (v *DocumentsView) Close(ix int) {
	if ix < 0 || ix >= len(v.docs) {
		return
	}
	v.closeTabs([]int{ix})
}

// CloseAll closes every document, asking once when any has unsaved changes.
func (v *DocumentsView) CloseAll() { v.closeTabs(v.allIndices()) }

// CloseOthers closes every document but ix, asking once for the ones it closes.
func (v *DocumentsView) CloseOthers(ix int) {
	if ix < 0 || ix >= len(v.docs) {
		return
	}
	rest := make([]int, 0, len(v.docs)-1)
	for i := range v.docs {
		if i != ix {
			rest = append(rest, i)
		}
	}
	v.closeTabs(rest)
}

// closeTabs asks one question about all the tabs at indices, so a batch close
// cannot lose edits behind a series of dialogs. Save writes every dirty tab,
// Discard drops their edits and Cancel leaves every tab open.
func (v *DocumentsView) closeTabs(indices []int) {
	dirty := v.dirtyIndices(indices)
	if len(dirty) == 0 {
		v.removeTabs(indices)
		return
	}
	v.shell.askUnsaved(dirty, "closing", func() { v.removeTabs(indices) })
}

// dirtyIndices picks the tabs at indices whose buffers have unsaved edits.
func (v *DocumentsView) dirtyIndices(indices []int) []int {
	var dirty []int
	for _, ix := range indices {
		if ix < 0 || ix >= len(v.docs) {
			continue
		}
		if ctrl := v.docs[ix].Controller; ctrl != nil && ctrl.IsDirty() {
			dirty = append(dirty, ix)
		}
	}
	return dirty
}

// unsavedMessage names the dirty documents and what would lose their edits.
func (v *DocumentsView) unsavedMessage(dirty []int, action string) string {
	if len(dirty) == 1 {
		return workspace.FileNameOf(v.docs[dirty[0]].Path) + " has unsaved changes. Save before " + action + "?"
	}
	return fmt.Sprintf("%d documents have unsaved changes. Save before %s?", len(dirty), action)
}

// saveDirty writes every dirty tab at indices, stopping at a failure so no
// tab with edits the app could not save is dropped.
func (v *DocumentsView) saveDirty(indices []int) error {
	for _, ix := range indices {
		if ix < 0 || ix >= len(v.docs) {
			continue
		}
		if ctrl := v.docs[ix].Controller; ctrl != nil && ctrl.IsDirty() {
			if err := ctrl.Save(); err != nil {
				return err
			}
		}
	}
	return nil
}

// allIndices numbers every open tab, in order.
func (v *DocumentsView) allIndices() []int {
	indices := make([]int, len(v.docs))
	for i := range indices {
		indices[i] = i
	}
	return indices
}

// setActive changes the tab on show and tells the panes which document it is.
func (v *DocumentsView) setActive(ix int) {
	v.active = ix
	v.shell.publishActiveDocument()
}

// revealInTree shows path in the tree, without reopening a dock the user put away.
func (v *DocumentsView) revealInTree(path string) {
	if workspace.SamePath(v.reveal, path) {
		return
	}
	v.reveal = path
	v.shell.workspace.Reveal(path)
}

// ActiveDocument is the document the pane sees through the shell seam.
func (v *DocumentsView) ActiveDocument() (panes.Document, bool) {
	doc, ok := v.Active()
	if !ok {
		return panes.Document{}, false
	}
	outline := func() ([]panes.OutlineEntry, bool) {
		if doc.Controller == nil {
			return nil, false
		}
		entries, has := doc.Controller.Outline()
		if !has {
			return nil, false
		}
		out := make([]panes.OutlineEntry, len(entries))
		for i, entry := range entries {
			out[i] = panes.OutlineEntry{Label: entry.Label, Depth: entry.Depth, Line: entry.Line}
		}
		return out, true
	}
	var language string
	var gotoLine func(uint32)
	if doc.Controller != nil {
		language = doc.Controller.Language()
		gotoLine = doc.Controller.GotoLine
	}
	return panes.Document{
		Path:     doc.Path,
		Language: language,
		Outline:  outline,
		GotoLine: gotoLine,
	}, true
}

// Active is the document on show, if any.
func (v *DocumentsView) Active() (documents.Panel, bool) {
	if v.active < 0 || v.active >= len(v.docs) {
		return documents.Panel{}, false
	}
	return v.docs[v.active], true
}

// ActiveIndex is the index of the document on show, or -1 when none is open.
func (v *DocumentsView) ActiveIndex() int {
	return v.active
}

// DirtyCount is how many open documents have unsaved changes.
func (v *DocumentsView) DirtyCount() int {
	count := 0
	for _, doc := range v.docs {
		if doc.Controller != nil && doc.Controller.IsDirty() {
			count++
		}
	}
	return count
}

// syncDiskChanges brings each open document in line with what changed on disk:
// a clean buffer reloads, a dirty one is only marked, so unsaved edits are not
// lost.
func (v *DocumentsView) syncDiskChanges(paths []string) {
	for _, path := range paths {
		for _, doc := range v.docs {
			if !workspace.SamePath(doc.Path, path) || doc.Controller == nil {
				continue
			}
			if doc.Controller.IsDirty() {
				doc.Controller.MarkStale()
			} else {
				doc.Controller.ReloadFromDisk()
			}
		}
	}
}

// savedDocuments is the document state to write to the session.
func (v *DocumentsView) savedDocuments() []session.SavedDocument {
	var saved []session.SavedDocument
	for _, doc := range v.docs {
		item := session.SavedDocument{Path: doc.Path}
		if doc.Controller != nil {
			if view, ok := doc.Controller.ViewState(); ok {
				item.View = view
			}
		}
		saved = append(saved, item)
	}
	return saved
}

// activePtr is the active document as the session stores it.
func (v *DocumentsView) activePtr() *int {
	if v.active < 0 || v.active >= len(v.docs) {
		return nil
	}
	active := v.active
	return &active
}

// restore opens the saved documents and selects the one that was active.
func (v *DocumentsView) restore(items []session.SavedDocument, active *int) {
	for _, item := range items {
		if _, err := os.Stat(item.Path); err != nil {
			v.docs = append(v.docs, documents.OpenMissing(item.Path))
			continue
		}
		sniff, err := documents.Sniff(item.Path)
		if err != nil {
			continue
		}
		panel, ok := documents.Open(documents.OpenContext{
			Path:          item.Path,
			Sniff:         sniff,
			SaveRequested: v.shell.SaveSession,
		})
		if !ok {
			v.docs = append(v.docs, documents.OpenMissing(item.Path))
			continue
		}
		if len(item.View) > 0 && panel.Controller != nil {
			panel.Controller.RestoreViewState(item.View)
		}
		v.docs = append(v.docs, panel)
	}
	v.setActive(-1)
	if active != nil && *active < len(v.docs) {
		v.setActive(*active)
	} else if len(v.docs) > 0 {
		v.setActive(0)
	}
	if doc, ok := v.Active(); ok {
		v.revealInTree(doc.Path)
	}
}

// clear drops every document after a folder switch.
func (v *DocumentsView) clear() { v.closeTabs(v.allIndices()) }

// removeTabs drops the tabs at indices and follows whatever the centre now shows.
func (v *DocumentsView) removeTabs(indices []int) {
	closing := make(map[int]bool, len(indices))
	removedBefore, activeClosed := 0, false
	for _, ix := range indices {
		closing[ix] = true
		if ix < v.active {
			removedBefore++
		}
		if ix == v.active {
			activeClosed = true
		}
	}
	kept := v.docs[:0]
	for ix, doc := range v.docs {
		if !closing[ix] {
			kept = append(kept, doc)
		}
	}
	v.docs = kept
	switch {
	case len(v.docs) == 0:
		v.active = -1
	case activeClosed:
		v.active = min(v.active, len(v.docs)-1)
	default:
		v.active -= removedBefore
	}
	if v.active < 0 && len(v.docs) > 0 {
		v.active = 0
	}
	if doc, ok := v.Active(); ok {
		v.revealInTree(doc.Path)
	} else {
		v.reveal = ""
	}
	v.setActive(v.active)
	v.shell.SaveSession()
}

// canonical resolves a path the way the tab identity compares it.
func (v *DocumentsView) canonical(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}
