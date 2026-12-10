// Package docutil holds the small pure helpers documents share: the file-kind
// and language tables, the binary/size checks that decide whether a file can be
// opened as text, the markdown outline, and the status bar's counts.
package docutil

import (
	"fmt"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// MaxTextBytes is the largest file the text viewer opens.
const MaxTextBytes int64 = 8 * 1024 * 1024

// BinarySniffBytes is how much of a file is read to decide whether it is binary.
const BinarySniffBytes = 8 * 1024

// FileKind is which provider an extension belongs to.
type FileKind int

const (
	KImage FileKind = iota
	KMarkdown
	// KText is the fallback the text viewer would claim; nothing constructs it
	// today.
	KText
)

var imageExts = map[string]bool{
	"png": true, "jpg": true, "jpeg": true, "gif": true, "webp": true,
	"bmp": true, "ico": true, "tif": true, "tiff": true, "avif": true,
	"svg": true, "qoi": true,
}

var markdownExts = map[string]bool{
	"md": true, "markdown": true, "mdx": true,
}

// KindOf names the kind of file an extension belongs to, if it names one. The
// extension is expected already lowercased and without a dot.
func KindOf(ext string, has bool) (FileKind, bool) {
	if !has {
		return 0, false
	}
	if imageExts[ext] {
		return KImage, true
	}
	if markdownExts[ext] {
		return KMarkdown, true
	}
	return 0, false
}

// Sniff is the file-type facts gathered before a file is opened.
type Sniff struct {
	Ext      string
	HasExt   bool
	Len      int64
	IsBinary bool
}

// IsOversized reports whether the file is past the text viewer's limit.
func (s Sniff) IsOversized() bool { return s.Len > MaxTextBytes }

var languageByExt = map[string]string{
	"rs": "rust",
	"md": "markdown", "markdown": "markdown", "mdx": "markdown",
	"json": "json", "jsonc": "json",
	"js": "javascript", "mjs": "javascript", "cjs": "javascript", "jsx": "javascript",
	"ts": "typescript", "mts": "typescript", "cts": "typescript",
	"tsx":  "tsx",
	"toml": "toml",
	"yaml": "yaml", "yml": "yaml",
	"sh": "bash", "bash": "bash", "zsh": "bash",
	"py": "python", "pyi": "python",
	"html": "html", "htm": "html",
	"css": "css",
	"go":  "go",
	"c":   "c", "h": "c",
	"cpp": "cpp", "cc": "cpp", "cxx": "cpp", "hpp": "cpp", "hh": "cpp",
	"cs":    "csharp",
	"java":  "java",
	"rb":    "ruby",
	"php":   "php",
	"sql":   "sql",
	"lua":   "lua",
	"swift": "swift",
	"kt":    "kotlin", "kts": "kotlin",
	"zig":  "zig",
	"diff": "diff", "patch": "diff",
	"xml": "xml",
	"ini": "ini", "cfg": "ini", "conf": "ini", "properties": "ini",
	"dockerfile": "dockerfile", "docker": "dockerfile",
}

// LanguageFor is the highlight language name for an extension, or "text".
func LanguageFor(ext string) string {
	if language, ok := languageByExt[ext]; ok {
		return language
	}
	return "text"
}

// LanguageLabel is the display name of a language, for a viewer that reports one.
func LanguageLabel(language string) string {
	switch language {
	case "text":
		return "Plain Text"
	case "rust":
		return "Rust"
	case "json":
		return "JSON"
	case "yaml":
		return "YAML"
	case "toml":
		return "TOML"
	case "html":
		return "HTML"
	case "css":
		return "CSS"
	case "sql":
		return "SQL"
	case "csharp":
		return "C#"
	case "cpp":
		return "C++"
	case "javascript":
		return "JavaScript"
	case "typescript":
		return "TypeScript"
	case "tsx":
		return "TSX"
	case "python":
		return "Python"
	case "bash":
		return "Shell"
	case "markdown":
		return "Markdown"
	}
	if language == "" {
		return "Plain Text"
	}
	r, size := utf8.DecodeRuneInString(language)
	return string(unicode.ToUpper(r)) + language[size:]
}

// Refusal is why a file cannot be opened as text.
type Refusal struct {
	IsBinary bool
	TooLarge bool
	Len      int64
	Limit    int64
}

// Message is the sentence shown in the panel that replaces the buffer.
func (r Refusal) Message() string {
	if r.TooLarge {
		return fmt.Sprintf(
			"This file is %s and too large to open; the limit is %s.",
			HumanSize(r.Len), HumanSize(r.Limit),
		)
	}
	return "This file is binary and cannot be shown as text."
}

// TextRefusal decides whether s blocks the text viewer: oversized first, then
// binary.
func TextRefusal(s Sniff) (Refusal, bool) {
	if s.IsOversized() {
		return Refusal{TooLarge: true, Len: s.Len, Limit: MaxTextBytes}, true
	}
	if s.IsBinary {
		return Refusal{IsBinary: true}, true
	}
	return Refusal{}, false
}

// HumanSize renders a byte count in the largest unit that keeps it readable.
func HumanSize(bytes int64) string {
	const (
		kb int64 = 1024
		mb       = kb * 1024
		gb       = mb * 1024
	)
	switch {
	case bytes >= gb:
		return strconv.FormatFloat(float64(bytes)/float64(gb), 'f', 1, 64) + " GB"
	case bytes >= mb:
		return strconv.FormatFloat(float64(bytes)/float64(mb), 'f', 1, 64) + " MB"
	case bytes >= kb:
		return strconv.FormatFloat(float64(bytes)/float64(kb), 'f', 1, 64) + " kB"
	default:
		return strconv.FormatInt(bytes, 10) + " B"
	}
}
