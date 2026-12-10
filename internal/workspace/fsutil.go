// Package workspace holds the explorer's synchronous filesystem helpers and the
// lazy directory cache they back.
package workspace

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// MaxDirEntries caps one directory's listing. An uncapped listing is how the UI
// freezes on a network share.
const MaxDirEntries = 5000

// MaxTextBytes is the largest file the text viewer will open.
const MaxTextBytes int64 = 8 * 1024 * 1024

// BinarySniffBytes is how much of a file is read to decide whether it is binary.
const BinarySniffBytes = 8 * 1024

var ignoredDirs = map[string]bool{"target": true, "node_modules": true, ".git": true}

// DirEntryInfo is one directory entry, as the tree needs it.
type DirEntryInfo struct {
	Path  string
	Name  string
	IsDir bool
}

// IsIgnoredName reports whether name is an entry the explorer leaves out:
// dot-directories and the vendored ones.
func IsIgnoredName(name string) bool {
	return strings.HasPrefix(name, ".") || ignoredDirs[name]
}

// IsIgnoredPath reports whether path, or any of its ancestors below root, is
// ignored.
func IsIgnoredPath(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "" || part == "." || part == ".." {
			continue
		}
		if IsIgnoredName(part) {
			return true
		}
	}
	return false
}

// ReadDirSorted reads one directory: directories first, then files, each group
// sorted case-insensitively then by exact name. The order is fixed here rather
// than left to the filesystem, so a refresh does not shuffle the tree.
func ReadDirSorted(dir string) ([]DirEntryInfo, bool, error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, false, err
	}
	entries := make([]DirEntryInfo, 0, len(list))
	for _, entry := range list {
		name := entry.Name()
		if IsIgnoredName(name) {
			continue
		}
		path := filepath.Join(dir, name)
		entries = append(entries, DirEntryInfo{
			Path:  path,
			Name:  name,
			IsDir: entryIsDir(entry, path),
		})
	}
	sortEntries(entries)
	truncated := len(entries) > MaxDirEntries
	if truncated {
		entries = entries[:MaxDirEntries]
	}
	return entries, truncated, nil
}

// entryIsDir follows symlinks, which DirEntry.IsDir does not.
func entryIsDir(entry os.DirEntry, path string) bool {
	if entry.Type()&os.ModeSymlink != 0 {
		info, err := os.Stat(path)
		return err == nil && info.IsDir()
	}
	if entry.IsDir() {
		return true
	}
	if entry.IsDir() {
		return true
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func sortEntries(entries []DirEntryInfo) {
	// Directories first, then case-insensitive name, then exact name.
	less := func(a, b DirEntryInfo) bool {
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		la, lb := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if la != lb {
			return la < lb
		}
		return a.Name < b.Name
	}
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0 && less(entries[j], entries[j-1]); j-- {
			entries[j], entries[j-1] = entries[j-1], entries[j]
		}
	}
}

// PathKey is a stable key for comparing two paths that name the same file:
// Windows strips the \\?\ prefix, maps / to \ and folds case. Never open a file
// with it.
func PathKey(path string) string {
	stripped := stripVerbatimPrefix(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(strings.ReplaceAll(stripped, "/", `\`))
	}
	return stripped
}

// SamePath reports whether two paths name the same file, by PathKey.
func SamePath(a, b string) bool {
	return PathKey(a) == PathKey(b)
}

// stripVerbatimPrefix drops the \\?\ (or //?/) prefix canonicalize adds on
// Windows.
func stripVerbatimPrefix(text string) string {
	var rest string
	switch {
	case strings.HasPrefix(text, `\\?\`):
		rest = text[len(`\\?\`):]
	case strings.HasPrefix(text, "//?/"):
		rest = text[len("//?/"):]
	default:
		return text
	}
	if strings.HasPrefix(rest, `UNC\`) {
		return `\\` + rest[len(`UNC\`):]
	}
	if strings.HasPrefix(rest, "UNC/") {
		return `\\` + rest[len("UNC/"):]
	}
	return rest
}

// IsBinarySample reports whether a byte sample looks binary: it contains a NUL.
func IsBinarySample(b []byte) bool {
	for _, c := range b {
		if c == 0 {
			return true
		}
	}
	return false
}

// IsBinaryFile reads the head of a file and reports whether it is binary.
func IsBinaryFile(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	head := make([]byte, BinarySniffBytes)
	n, err := io.ReadFull(f, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return false, err
	}
	return IsBinarySample(head[:n]), nil
}

// ExtensionOf returns the lowercased extension of path, without the dot.
func ExtensionOf(path string) (string, bool) {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	// A leading dot names a hidden file, not an extension.
	if ext == "" || ext == base {
		return "", false
	}
	return strings.ToLower(ext[1:]), true
}

// FileNameOf returns the last path component, for display.
func FileNameOf(path string) string {
	name := filepath.Base(path)
	if name == "" || name == "." || name == string(filepath.Separator) {
		return path
	}
	return name
}
