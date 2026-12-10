// The workspace entity: which folder is open, its tree cache, and the watcher.
// It publishes changes the shell reacts to as a single event channel drained on
// the main goroutine.
package workspace

import (
	"context"
	"os"
	"path/filepath"
	"sync"
)

// Event is something the workspace changed that the rest of the app cares about.
type Event struct {
	// Kind is one of the kinds below.
	Kind EventKind
	// Paths is what changed on disk (DiskChanged) or the folder's listing
	// (TreeChanged).
	Paths []string
	// Msg is a message for the user (Error).
	Msg string
}

// EventKind names a workspace change.
type EventKind int

const (
	// RootChanged: a different folder is open, or none is.
	RootChanged EventKind = iota
	// TreeChanged: a directory's listing changed, so the tree needs rebuilding.
	TreeChanged
	// DiskChanged: files changed on disk outside the app.
	DiskChanged
	// ErrorEvent: the workspace could not do what was asked.
	ErrorEvent
)

// Workspace owns the open folder, its lazy tree cache and its watcher. Its
// methods must be called on the main goroutine; the watcher's batches come in
// on Events, which the shell reads on the main goroutine.
type Workspace struct {
	mu    sync.Mutex
	root  string
	has   bool
	tree  *DirTree
	watch *FileWatcher
	// events buffers what the shell reads each frame.
	events []Event

	// onEvents wakes the window when a batch lands; set by the shell.
	onEvents func()

	save func()
}

// New creates a workspace with no folder open.
func New(save func()) *Workspace {
	return &Workspace{tree: NewDirTree(), save: save}
}

// NewFor opens a workspace on root, for tests and callers that know the folder.
func NewFor(root string, save func()) *Workspace {
	w := New(save)
	w.SetRoot(root)
	return w
}

// Root is the open folder, if one is.
func (w *Workspace) Root() (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.root, w.has
}

// Tree is the directory cache.
func (w *Workspace) Tree() *DirTree { return w.tree }

// Draining returns and clears the events since the last frame.
func (w *Workspace) Draining() []Event {
	w.mu.Lock()
	defer w.mu.Unlock()
	events := w.events
	w.events = nil
	return events
}

func (w *Workspace) emit(e Event) {
	w.mu.Lock()
	w.events = append(w.events, e)
	w.mu.Unlock()
	if w.onEvents != nil {
		w.onEvents()
	}
}

// OnEvents sets the callback that wakes the window when events arrive.
func (w *Workspace) OnEvents(fn func()) { w.onEvents = fn }

// SetRoot opens path as the workspace folder. The listing is read here; on a
// slow share the caller may prefer to accept the small block, since it is one
// directory.
func (w *Workspace) SetRoot(path string) {
	canonical, err := filepath.Abs(path)
	if err != nil {
		w.emit(Event{Kind: ErrorEvent, Msg: path + " could not be opened: " + err.Error()})
		return
	}
	if resolved, err := filepath.EvalSymlinks(canonical); err == nil {
		canonical = resolved
	}
	// A root that cannot be read at all is refused up front, or publishing it
	// would leave a folder in the tree that can never be expanded.
	if _, err := os.ReadDir(canonical); err != nil {
		w.emit(Event{Kind: ErrorEvent, Msg: canonical + " could not be read: " + err.Error()})
		return
	}

	w.tree.SetRootUnread(canonical)
	w.mu.Lock()
	w.root, w.has = canonical, true
	w.mu.Unlock()

	w.restartWatcher(canonical)
	w.emit(Event{Kind: RootChanged})
	w.readRootListing(canonical)
}

// readRootListing reads the new root's children and installs them.
func (w *Workspace) readRootListing(root string) {
	dir, children, truncated := ReadListing(root)
	if len(children) == 0 && !isDir(dir) {
		w.emit(Event{Kind: ErrorEvent, Msg: dir + " could not be read"})
		return
	}
	w.tree.InsertChildren(dir, children, truncated)
	w.emit(Event{Kind: TreeChanged, Paths: []string{dir}})
}

// ClearRoot forgets the open folder, its tree and its watcher.
func (w *Workspace) ClearRoot() {
	if w.watch != nil {
		_ = w.watch.Close()
		w.watch = nil
	}
	w.tree.Reset()
	w.mu.Lock()
	w.root, w.has = "", false
	w.mu.Unlock()
	w.emit(Event{Kind: RootChanged})
}

// SetOpenDirs makes exactly dirs open, reading the listings the cache lacks.
// The explorer's outline is what is open, and it hands them over every frame.
func (w *Workspace) SetOpenDirs(dirs []string) {
	w.tree.SetOpenDirs(dirs)
	w.readOpenDirs()
}

// Refresh re-reads every directory the tree has open's listing.
func (w *Workspace) Refresh() {
	dirs := w.tree.OpenDirs()
	if root, ok := w.Root(); ok && !contains(dirs, root) {
		dirs = append(dirs, root)
	}
	if len(dirs) == 0 {
		return
	}
	w.tree.InvalidateAll()
	listings := make([]Listing, 0, len(dirs))
	for _, dir := range dirs {
		d, children, truncated := ReadListing(dir)
		listings = append(listings, Listing{Dir: d, Children: children, Truncated: truncated})
	}
	w.tree.InsertListings(listings)
	if len(listings) > 0 {
		w.emit(Event{Kind: TreeChanged, Paths: []string{listings[0].Dir}})
	}
}

// Reveal opens the folders leading to path.
func (w *Workspace) Reveal(path string) {
	w.tree.Reveal(path)
	w.readOpenDirs()
}

// readOpenDirs reads the listings of the folders open without one.
func (w *Workspace) readOpenDirs() {
	for _, dir := range w.tree.ExpandedWithoutChildren() {
		d, children, truncated := ReadListing(dir)
		w.tree.InsertChildren(d, children, truncated)
	}
}

// restartWatcher watches root recursively, replacing any previous watcher.
func (w *Workspace) restartWatcher(root string) {
	if w.watch != nil {
		_ = w.watch.Close()
		w.watch = nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	watcher, err := WatchFiles(ctx, root, FileWatchOptions{Recursive: true, Ignore: ignoreFn(root)})
	if err != nil {
		cancel()
		w.emit(Event{Kind: ErrorEvent, Msg: "watching " + root + " failed: " + err.Error()})
		return
	}
	w.watch = watcher
	go func() {
		defer cancel()
		for {
			batch, err := watcher.Next(ctx)
			if err != nil {
				return
			}
			if len(batch) > 0 {
				w.onDiskChanges(batch)
			}
		}
	}()
}

// onDiskChanges folds a watcher batch into cache updates and a DiskChanged event.
func (w *Workspace) onDiskChanges(paths []string) {
	root, ok := w.Root()
	if !ok {
		return
	}
	var changed []string
	for _, rel := range paths {
		abs := rel
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(root, rel)
		}
		if IsIgnoredPath(abs, root) {
			continue
		}
		dir := abs
		if info, err := os.Stat(abs); err == nil && !info.IsDir() {
			dir = filepath.Dir(abs)
		}
		// A closed directory's cache must still be dropped, or reopening it
		// would show a stale listing.
		w.tree.Invalidate(dir)
		if w.tree.IsExpanded(dir) {
			changed = append(changed, dir)
		}
	}
	for _, dir := range dedupe(changed) {
		d, children, truncated := ReadListing(dir)
		w.tree.InsertChildren(d, children, truncated)
	}
	if len(changed) > 0 {
		w.emit(Event{Kind: TreeChanged, Paths: dedupe(changed)})
	}
	abs := make([]string, len(paths))
	for i, rel := range paths {
		abs[i] = rel
		if !filepath.IsAbs(abs[i]) {
			abs[i] = filepath.Join(root, rel)
		}
	}
	w.emit(Event{Kind: DiskChanged, Paths: abs})
}

// Close stops the watcher; the shell calls it when the app quits.
func (w *Workspace) Close() {
	if w.watch != nil {
		_ = w.watch.Close()
		w.watch = nil
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if samePathFold(x, v) {
			return true
		}
	}
	return false
}

func samePathFold(a, b string) bool { return PathKey(a) == PathKey(b) }

func dedupe(list []string) []string {
	seen := map[string]bool{}
	out := list[:0]
	for _, v := range list {
		k := PathKey(v)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, v)
	}
	return out
}
