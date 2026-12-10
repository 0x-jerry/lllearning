package workspace

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadedDir is a directory whose children have been read.
type LoadedDir struct {
	Children []DirEntryInfo
}

// DirTree is the explorer's lazy view of the workspace folder. Nothing is read
// until a directory is opened.
type DirTree struct {
	root    string
	hasRoot bool
	// loaded maps a directory path to its listing, for every directory read so far.
	loaded map[string]LoadedDir
	// expanded holds the directories the explorer's outline shows open.
	expanded map[string]struct{}
	// dirs holds whether each listed path is a directory, so that asking is
	// no scan of its parent's listing.
	dirs map[string]bool
	// truncated holds directories whose listing was capped.
	truncated map[string]struct{}
}

// NewDirTree returns a tree with no root: the "no folder open" state.
func NewDirTree() *DirTree {
	return &DirTree{
		loaded:    map[string]LoadedDir{},
		expanded:  map[string]struct{}{},
		dirs:      map[string]bool{},
		truncated: map[string]struct{}{},
	}
}

// Root returns the workspace folder, if one is open.
func (t *DirTree) Root() (string, bool) {
	return t.root, t.hasRoot
}

// IsTruncated reports whether a directory's listing was capped.
func (t *DirTree) IsTruncated(dir string) bool {
	_, ok := t.truncated[dir]
	return ok
}

// IsLoaded reports whether a directory has been read.
func (t *DirTree) IsLoaded(dir string) bool {
	_, ok := t.loaded[dir]
	return ok
}

// IsExpanded reports whether a directory is open in the tree.
func (t *DirTree) IsExpanded(dir string) bool {
	_, ok := t.expanded[dir]
	return ok
}

// SetRoot starts a new workspace at root and reads its children synchronously.
// On error the tree is reset and the error returned: a root that cannot be read
// is not a root.
func (t *DirTree) SetRoot(root string) error {
	t.SetRootUnread(root)
	children, truncated, err := ReadDirSorted(root)
	if err != nil {
		t.Reset()
		return err
	}
	t.InsertChildren(root, children, truncated)
	return nil
}

// SetRootUnread starts a new workspace at root without reading it. The caller
// installs the listing with InsertChildren.
func (t *DirTree) SetRootUnread(root string) {
	t.Reset()
	t.root = root
	t.hasRoot = true
	t.loaded[root] = LoadedDir{}
	t.expanded[root] = struct{}{}
	t.dirs[root] = true
}

// Reset drops the root and every cached listing.
func (t *DirTree) Reset() {
	t.root = ""
	t.hasRoot = false
	t.loaded = map[string]LoadedDir{}
	t.expanded = map[string]struct{}{}
	t.dirs = map[string]bool{}
	t.truncated = map[string]struct{}{}
}

// LoadChildren reads a directory's children into the cache, unless already
// there. An unreadable directory is cached as empty so a second expand does not
// retry. It reports whether it read.
func (t *DirTree) LoadChildren(dir string) bool {
	if _, ok := t.loaded[dir]; ok {
		return false
	}
	children, truncated, err := ReadDirSorted(dir)
	if err != nil {
		t.loaded[dir] = LoadedDir{}
		return true
	}
	t.InsertChildren(dir, children, truncated)
	return true
}

// Invalidate forgets a directory's listing so the next expand re-reads it.
func (t *DirTree) Invalidate(dir string) {
	delete(t.loaded, dir)
	delete(t.truncated, dir)
}

// Refresh re-reads a cached directory, keeping the expansion state so the tree
// does not flicker closed.
func (t *DirTree) Refresh(dir string) bool {
	if _, ok := t.loaded[dir]; !ok {
		return false
	}
	t.Invalidate(dir)
	return t.LoadChildren(dir)
}

// InvalidateAll forgets every cached listing, keeping the root and what is open.
func (t *DirTree) InvalidateAll() {
	t.loaded = map[string]LoadedDir{}
	t.truncated = map[string]struct{}{}
	if t.hasRoot {
		t.expanded[t.root] = struct{}{}
	}
}

// ReadListing reads a directory on the current thread for the caller to install.
// The directory's trailing separator is stripped.
func ReadListing(dir string) (string, []DirEntryInfo, bool) {
	if len(dir) > 1 {
		dir = strings.TrimRight(dir, `/\`)
		if dir == "" || (len(dir) == 2 && dir[1] == ':') {
			// A drive root like "C:" must keep its separator.
			dir += string(os.PathSeparator)
		}
	}
	children, truncated, err := ReadDirSorted(dir)
	if err != nil {
		return dir, nil, false
	}
	return dir, children, truncated
}

// Expand marks a directory open without toggling, for reveal and for restore.
func (t *DirTree) Expand(dir string) {
	t.expanded[dir] = struct{}{}
}

// Reveal opens every ancestor of path below the root. The caller still has to
// load the children it wants visible.
func (t *DirTree) Reveal(path string) {
	if !t.hasRoot {
		return
	}
	root := t.root
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return
	}
	walked := root
	parts := splitPath(rel)
	for _, part := range parts[:max(0, len(parts)-1)] {
		walked = joinPath(walked, part)
		t.expanded[walked] = struct{}{}
	}
}

// OpenDirs returns every directory that is open, root included, sorted.
func (t *DirTree) OpenDirs() []string {
	dirs := make([]string, 0, len(t.expanded))
	for dir := range t.expanded {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	return dirs
}

// InsertChildren installs a listing that was read elsewhere.
func (t *DirTree) InsertChildren(dir string, children []DirEntryInfo, truncated bool) {
	if truncated {
		t.truncated[dir] = struct{}{}
	}
	t.loaded[dir] = LoadedDir{Children: children}
	t.dirs[dir] = true
	for _, entry := range children {
		t.dirs[entry.Path] = entry.IsDir
	}
}

// Listing is one installable directory listing.
type Listing struct {
	Dir       string
	Children  []DirEntryInfo
	Truncated bool
}

// InsertListings installs a batch of listings read elsewhere.
func (t *DirTree) InsertListings(listings []Listing) {
	for _, l := range listings {
		t.InsertChildren(l.Dir, l.Children, l.Truncated)
	}
}

// ExpandedWithoutChildren returns every directory that is open and whose
// children are not cached.
func (t *DirTree) ExpandedWithoutChildren() []string {
	dirs := make([]string, 0)
	for dir := range t.expanded {
		if _, ok := t.loaded[dir]; !ok {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// ChildrenOf returns a directory's listing, empty if it was never read.
func (t *DirTree) ChildrenOf(dir string) []DirEntryInfo {
	loaded, ok := t.loaded[dir]
	if !ok {
		return nil
	}
	return loaded.Children
}

// IsDir reports whether path is a directory according to the cache.
func (t *DirTree) IsDir(path string) bool {
	if _, ok := t.loaded[path]; ok {
		return true
	}
	return t.dirs[path]
}

// SetOpenDirs makes exactly dirs open, and the root, and leaves the cache as
// it is when that is what it holds.
func (t *DirTree) SetOpenDirs(dirs []string) {
	open := make(map[string]struct{}, len(dirs)+1)
	if t.hasRoot {
		open[t.root] = struct{}{}
	}
	for _, dir := range dirs {
		open[dir] = struct{}{}
	}
	same := len(open) == len(t.expanded)
	for dir := range open {
		if _, ok := t.expanded[dir]; !ok {
			same = false
			break
		}
	}
	if same {
		return
	}
	t.expanded = open
}
