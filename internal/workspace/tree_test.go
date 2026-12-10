package workspace

import (
	"path/filepath"
	"testing"
)

func loadExpanded(tree *DirTree) bool {
	changed := false
	for _, dir := range tree.ExpandedWithoutChildren() {
		dir, children, truncated := ReadListing(dir)
		tree.InsertChildren(dir, children, truncated)
		changed = true
	}
	return changed
}

func childNames(entries []DirEntryInfo) []string {
	return names(entries)
}

func TestAnUnreadDirectoryIsStillAFolder(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "sub"))
	touch(t, filepath.Join(dir, "file.txt"))

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}

	sub := filepath.Join(dir, "sub")
	if tree.ChildrenOf(sub) != nil {
		t.Fatal("an unread directory has no cached children")
	}
	if !tree.IsDir(sub) {
		t.Fatal("an unread directory must still be a folder")
	}
	if got := childNames(tree.ChildrenOf(dir)); !equalStrings(got, []string{"sub", "file.txt"}) {
		t.Fatalf("root listing = %v", got)
	}
}

func TestAnEmptyDirectoryIsStillAFolder(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "empty"))

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty")
	tree.LoadChildren(empty)
	tree.Expand(empty)

	if !tree.IsDir(empty) {
		t.Fatal("an expanded empty directory stays a folder")
	}
	if len(tree.ChildrenOf(empty)) != 0 {
		t.Fatal("an empty directory has no children")
	}
}

func TestChildrenLoadOnlyWhenADirectoryIsOpened(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "a", "b"))
	touch(t, filepath.Join(dir, "a", "b", "deep.txt"))

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}
	if tree.IsLoaded(filepath.Join(dir, "a")) {
		t.Fatal("nothing is read up front")
	}
	if !tree.IsLoaded(dir) {
		t.Fatal("the root is read immediately")
	}

	tree.Expand(filepath.Join(dir, "a"))
	if !loadExpanded(tree) {
		t.Fatal("loadExpanded reports a change")
	}
	if !tree.IsLoaded(filepath.Join(dir, "a")) {
		t.Fatal("a is now read")
	}
	if tree.IsLoaded(filepath.Join(dir, "a", "b")) {
		t.Fatal("b is still closed")
	}
}

func TestExpansionStateSurvivesARebuild(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "open"))
	touch(t, filepath.Join(dir, "open", "inner.txt"))
	mustMkdir(t, filepath.Join(dir, "shut"))

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}
	tree.Expand(filepath.Join(dir, "open"))
	loadExpanded(tree)

	first := tree.OpenDirs()
	second := tree.OpenDirs()
	if !tree.IsExpanded(filepath.Join(dir, "open")) {
		t.Fatal("open stays expanded across rebuilds")
	}
	if !equalStrings(first, second) {
		t.Fatalf("open dirs changed: %v then %v", first, second)
	}
	if got := childNames(tree.ChildrenOf(filepath.Join(dir, "open"))); !equalStrings(got, []string{"inner.txt"}) {
		t.Fatalf("children = %v", got)
	}
}

func TestRevealOpensEveryAncestorBelowTheRoot(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "a", "b", "c"))
	target := filepath.Join(dir, "a", "b", "c", "file.txt")
	touch(t, target)

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}
	tree.Reveal(target)

	if !tree.IsExpanded(filepath.Join(dir, "a")) {
		t.Fatal("a not expanded")
	}
	if !tree.IsExpanded(filepath.Join(dir, "a", "b")) {
		t.Fatal("a/b not expanded")
	}
	if !tree.IsExpanded(filepath.Join(dir, "a", "b", "c")) {
		t.Fatal("a/b/c not expanded")
	}
}

func TestTheOutlineSaysWhichFoldersAreOpen(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "sub"))
	sub := filepath.Join(dir, "sub")

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}

	tree.SetOpenDirs([]string{sub})
	if !tree.IsExpanded(sub) {
		t.Fatal("a folder the outline opened is open")
	}
	if !tree.IsExpanded(dir) {
		t.Fatal("the root stays open")
	}

	tree.SetOpenDirs(nil)
	if tree.IsExpanded(sub) {
		t.Fatal("a folder the outline closed is closed")
	}
	if !tree.IsExpanded(dir) {
		t.Fatal("the root stays open with every folder closed")
	}

	tree.SetOpenDirs([]string{sub})
	if !tree.IsExpanded(sub) {
		t.Fatal("and it opens again")
	}
}

func TestInvalidateForcesARereadOnTheNextExpand(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "d"))
	touch(t, filepath.Join(dir, "d", "one.txt"))

	tree := NewDirTree()
	if err := tree.SetRoot(dir); err != nil {
		t.Fatal(err)
	}
	tree.Expand(filepath.Join(dir, "d"))
	loadExpanded(tree)

	touch(t, filepath.Join(dir, "d", "two.txt"))
	tree.Invalidate(filepath.Join(dir, "d"))
	if tree.IsLoaded(filepath.Join(dir, "d")) {
		t.Fatal("invalidate drops the cache")
	}

	tree.LoadChildren(filepath.Join(dir, "d"))
	if got := childNames(tree.ChildrenOf(filepath.Join(dir, "d"))); !equalStrings(got, []string{"one.txt", "two.txt"}) {
		t.Fatalf("children = %v", got)
	}
}

func TestAMissingRootLeavesAnEmptyTree(t *testing.T) {
	tree := NewDirTree()
	if tree.ChildrenOf("") != nil {
		t.Fatal("no children without root")
	}
	if _, ok := tree.Root(); ok {
		t.Fatal("no root expected")
	}
}

func TestSetRootOnAMissingDirectoryReportsTheError(t *testing.T) {
	tree := NewDirTree()
	missing := filepath.Join(t.TempDir(), "does-not-exist-xyz")
	if err := tree.SetRoot(missing); err == nil {
		t.Fatal("a missing root must error")
	}
	if _, ok := tree.Root(); ok {
		t.Fatal("a failed root leaves the old state clean")
	}
}
