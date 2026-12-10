// The explorer: the workspace folder's tree, with a toolbar that changes it.
package panes

import (
	"path/filepath"
	"slices"

	"llearning/internal/icons"
	appui "llearning/internal/ui"
	"llearning/internal/utils"
	"llearning/internal/workspace"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// ExplorerPane shows the workspace folder.
type ExplorerPane struct{}

func (ExplorerPane) ID() string    { return "explorer" }
func (ExplorerPane) Title() string { return "Explorer" }
func (ExplorerPane) Icon() *ui.SVG { return icons.Files }
func (ExplorerPane) Slot() Slot    { return Left }
func (ExplorerPane) Order() int    { return 0 }

func (ExplorerPane) Build(deps Deps) Content {
	e := &explorerView{deps: deps, chosen: -1}
	deps.Shell.OnActiveDocument(e.setActive)
	return Content{View: e.view}
}

// explorerView is the explorer's state: the outline's open folders, which the
// workspace's tree follows every frame, and the row chosen for the centre's
// active document.
type explorerView struct {
	deps    Deps
	root    string
	outline ui.OutlineState[string]
	chosen  int
	active  string
	pending bool
}

func (e *explorerView) view(c *ui.Context) ui.Element {
	return ui.Column(c).Fill().Children(func() {
		e.toolbar(c)
		root, hasRoot := e.deps.Workspace.Root()
		if !hasRoot {
			ui.Text(c, "Choose a folder to browse its files.").FontSize(12).
				TextColor(c.Theme().TextMuted).Padding(c.Theme().Space(2))
			return
		}
		e.pull(root)
		e.outline.List.Selected = &e.chosen
		e.outline.List.Label = func(row int) string { return workspace.FileNameOf(e.outline.Item(row)) }
		e.outline.Prefix = func(r ui.OutlineRow) { e.prefix(c, r) }
		outline := ui.Outline(c, &e.outline, e.children(root), e.children, func(path string) { e.row(c, path) }).Grow(1)
		e.push()
		if outline.Changed() {
			e.openChosen()
			e.invalidate()
		}
		e.chooseActive()
	})
}

func (e *explorerView) toolbar(c *ui.Context) {
	t := c.Theme()
	ws := e.deps.Workspace
	root, hasRoot := ws.Root()
	ui.Row(c).Height(HeaderHeight).Padding(0, t.Space(2)).Gap(t.Space(1)).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		ui.Icon(c, icons.Book).FontSize(t.Space(4)).TextColor(t.TextMuted)
		label := "No folder open"
		if hasRoot {
			label = filepath.Base(root)
		}
		ui.Text(c, label).FontSize(12).SingleLine().Grow(1)
		appui.IconButton(c, icons.FolderOpen, "Change folder").Tooltip("Change folder…").
			OnClick(func() { chooseFolder(e.deps) })
	})
}

// pull shows the folders the tree opened between frames, as revealing a file
// does, and forgets the ones of a folder that is no longer open.
func (e *explorerView) pull(root string) {
	if root != e.root {
		e.root, e.chosen = root, -1
		e.outline.Open.Clear()
	}
	for _, dir := range e.deps.Workspace.Tree().OpenDirs() {
		e.outline.Open.Add(dir)
	}
}

// push hands the outline's open folders to the tree, which reads the listings
// it lacks, so the next frame's rows show them.
func (e *explorerView) push() {
	e.deps.Workspace.SetOpenDirs(slices.Collect(e.outline.Open.All()))
}

// children lists a folder's entries, nil for a file. A folder the cache has not
// read is listed as an empty one, which the outline still shows an arrow for.
func (e *explorerView) children(dir string) []string {
	tree := e.deps.Workspace.Tree()
	if !tree.IsDir(dir) {
		return nil
	}
	entries := tree.ChildrenOf(dir)
	paths := make([]string, len(entries))
	for i, entry := range entries {
		paths[i] = entry.Path
	}
	return paths
}

// prefix draws a row's indentation and its arrow, in place of the outline's own.
func (e *explorerView) prefix(c *ui.Context, r ui.OutlineRow) {
	t := c.Theme()
	ui.Box(c).Width(float32(r.Depth)*12).Shrink(0).Padding(0, 0, 0, t.Space(2))
}

// row draws one entry, and acts on a click: a folder opens or closes, a file
// opens in the centre.
func (e *explorerView) row(c *ui.Context, path string) {
	t := c.Theme()
	dir := e.deps.Workspace.Tree().IsDir(path)
	if e.chosen >= 0 && e.chosen < e.outline.Rows() && e.outline.Item(e.chosen) == path {
		// The outline fills a chosen row with the accent; over a tree's own
		// rows a tint of it reads better, and covers the accent under the
		// arrow too.
		ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).ZIndex(-1).
			Background(utils.Lighter(t.Accent, 0.6))
	}
	line := ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Grow(1).
		PaddingY(t.Space(1)).PaddingX(t.Space(1)).TextColor(t.Text)

	line.Children(func() {
		if dir {
			icon := icons.Folder
			if e.deps.Workspace.Tree().IsExpanded(path) {
				icon = icons.FolderOpen
			}

			ui.Image(c, icon).Size(t.Space(4), t.Space(4))
		} else {
			ui.Image(c, icons.FileGlyph(path)).Size(t.Space(3.5), t.Space(3.5)).Opacity(0.8)
		}
		ui.Text(c, workspace.FileNameOf(path)).FontSize(t.FontSize).SingleLine()
	})
	if !line.RowClicked() {
		return
	}
	if dir {
		e.toggle(path)
	}
	// RowClicked leaves the click to the row, which does not ask for the frame
	// that shows what it changed.
	e.invalidate()
}

// openChosen opens the file the list chose, from a click or a key press.
func (e *explorerView) openChosen() {
	if e.chosen < 0 || e.chosen >= e.outline.Rows() {
		return
	}
	path := e.outline.Item(e.chosen)
	if !e.deps.Workspace.Tree().IsDir(path) {
		e.deps.Shell.OpenPath(path)
	}
}

// setActive takes the document the centre announces. The tree may not have a
// row for it yet on restore, so chooseActive retries after the first outline.
func (e *explorerView) setActive(doc Document, has bool) {
	path := ""
	if has {
		path = doc.Path
	}
	if workspace.SamePath(path, e.active) {
		return
	}
	e.active, e.pending = path, true
	e.chooseActive()
}

// chooseActive puts the choice on the announced file, once its row shows.
func (e *explorerView) chooseActive() {
	if !e.pending {
		return
	}
	row := -1
	for i := 0; i < e.outline.Rows(); i++ {
		if workspace.SamePath(e.outline.Item(i), e.active) {
			row = i
			break
		}
	}
	if row < 0 && e.active != "" {
		return
	}
	e.pending = false
	if row == e.chosen {
		return
	}
	e.outline.List.Choose(row)
	e.invalidate()
}

func (e *explorerView) invalidate() {
	if e.deps.Window != nil {
		e.deps.Window.Invalidate()
	}
}

// toggle opens or closes a folder the user clicked, as its arrow does.
func (e *explorerView) toggle(dir string) {
	if e.outline.Open.Has(dir) {
		e.outline.Open.Remove(dir)
		return
	}
	e.outline.Open.Add(dir)
}

// chooseFolder asks for a folder and opens it. The picker blocks, so it runs
// off the view's goroutine and hops back to redraw.
func chooseFolder(deps Deps) {
	win := deps.Window
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    win,
			Title:     "Choose a workspace folder",
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		win.Update(func() {
			deps.Workspace.SetRoot(paths[0])
			deps.Shell.SaveSession()
		})
	}()
}
