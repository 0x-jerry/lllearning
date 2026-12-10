package workspace

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func names(entries []DirEntryInfo) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestReadDirOrdersDirsFirstAndSkipsIgnored(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "zeta"))
	mustMkdir(t, filepath.Join(dir, "Alpha"))
	mustMkdir(t, filepath.Join(dir, "target"))
	mustMkdir(t, filepath.Join(dir, ".git"))
	mustMkdir(t, filepath.Join(dir, "node_modules"))
	touch(t, filepath.Join(dir, "b.txt"))
	touch(t, filepath.Join(dir, "A.txt"))
	touch(t, filepath.Join(dir, ".hidden"))

	entries, truncated, err := ReadDirSorted(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Alpha", "zeta", "A.txt", "b.txt"}
	if got := names(entries); !equalStrings(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if truncated {
		t.Fatal("a short listing must not be truncated")
	}
}

func TestASymlinkedDirectoryIsListedAsADirectory(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "real"))
	link := filepath.Join(dir, "link")
	if err := os.Symlink(filepath.Join(dir, "real"), link); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}

	entries, _, err := ReadDirSorted(dir)
	if err != nil {
		t.Fatal(err)
	}
	var found *DirEntryInfo
	for i := range entries {
		if entries[i].Name == "link" {
			found = &entries[i]
		}
	}
	if found == nil {
		t.Fatal("the link is listed")
	}
	if !found.IsDir {
		t.Fatal("a symlink to a directory must expand")
	}
}

func TestPathKeysFoldCaseOnWindowsOnly(t *testing.T) {
	upper := `C:\Codes\Foo\a.txt`
	lower := `c:\codes\foo\A.TXT`
	if runtime.GOOS == "windows" {
		if PathKey(upper) != PathKey(lower) {
			t.Fatal("windows keys must fold case")
		}
		if !SamePath(upper, lower) {
			t.Fatal("windows paths must compare equal")
		}
	} else if PathKey(upper) == PathKey(lower) {
		t.Fatal("non-windows keys must not fold case")
	}
}

func TestPathKeysStripTheVerbatimPrefix(t *testing.T) {
	if PathKey(`\\?\C:\a\b`) != PathKey(`C:\a\b`) {
		t.Fatal("verbatim drive prefix not stripped")
	}
	if PathKey(`\\?\UNC\server\share\f`) != PathKey(`\\server\share\f`) {
		t.Fatal("verbatim UNC prefix not stripped")
	}
}

func TestSeparatorsCompareEqualOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("separator folding is windows-only")
	}
	if PathKey("C:/a/b") != PathKey(`C:\a\b`) {
		t.Fatal("separators must fold on windows")
	}
}

func TestBinarySniffLooksForNul(t *testing.T) {
	if IsBinarySample([]byte("hello, world\n")) {
		t.Fatal("text must not be binary")
	}
	if IsBinarySample(nil) {
		t.Fatal("empty must not be binary")
	}
	if !IsBinarySample([]byte("ab\x00cd")) {
		t.Fatal("a NUL marks binary")
	}
	if IsBinarySample([]byte("héllo — ünïcode")) {
		t.Fatal("high bytes are text")
	}
}

func TestExtensionsAreLowercasedAndEmptyIsNone(t *testing.T) {
	if ext, ok := ExtensionOf("a/b/README.MD"); !ok || ext != "md" {
		t.Fatalf("got %q %v", ext, ok)
	}
	if _, ok := ExtensionOf("a/b/Makefile"); ok {
		t.Fatal("no extension expected")
	}
	if _, ok := ExtensionOf("a/b/.bashrc"); ok {
		t.Fatal("a dotfile has no extension")
	}
}

func TestIgnoredPathsAreFoundBelowTheRoot(t *testing.T) {
	root := filepath.FromSlash("/work")
	cases := []struct {
		path string
		want bool
	}{
		{filepath.FromSlash("/work/target/debug/x"), true},
		{filepath.FromSlash("/work/.git/config"), true},
		{filepath.FromSlash("/work/src/main.rs"), false},
		{root, false},
	}
	for _, c := range cases {
		if got := IsIgnoredPath(c.path, root); got != c.want {
			t.Fatalf("IsIgnoredPath(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestIsBinaryFileSniffsTheHead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bin")
	if err := os.WriteFile(path, []byte("ab\x00cd"), 0o644); err != nil {
		t.Fatal(err)
	}
	if binary, err := IsBinaryFile(path); err != nil || !binary {
		t.Fatalf("got %v %v", binary, err)
	}
}
