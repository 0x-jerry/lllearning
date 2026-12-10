// Package icons draws the glyphs the UI uses: SVG icons in the colour of the
// text, and a file-type glyph per extension. MyGo draws icons from SVG shapes,
// so there is no icon font to install.
package icons

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"llearning/icons/devicons"
	"llearning/icons/lucide"
)

func parseSVG(svg string) *ui.SVG {
	return ui.MustParseSVG([]byte(svg))
}

// The UI glyphs, named for the lucide icon each replaces.
var (
	ArrowLeft     = parseSVG(lucide.ArrowLeft)
	ArrowRight    = parseSVG(lucide.ArrowRight)
	ChevronRight  = parseSVG(lucide.ChevronRight)
	RotateCw      = parseSVG(lucide.RotateCw)
	X             = parseSVG(lucide.X)
	Globe         = parseSVG(lucide.Globe)
	Book          = parseSVG(lucide.Book)
	FolderOpen    = parseSVG(lucide.FolderOpen)
	Folder        = parseSVG(lucide.Folder)
	RefreshCw     = parseSVG(lucide.RefreshCw)
	ListTree      = parseSVG(lucide.ListTree)
	Columns2      = parseSVG(lucide.Columns2)
	SquarePen     = parseSVG(lucide.SquarePen)
	Eye           = parseSVG(lucide.Eye)
	WrapText      = parseSVG(lucide.TextWrap)
	TriangleAlert = parseSVG(lucide.TriangleExclamationPoint)
	File          = parseSVG(lucide.File)
	Files         = parseSVG(lucide.Files)
	Minus         = parseSVG(lucide.Minus)
	Plus          = parseSVG(lucide.Plus)
	Square        = parseSVG(lucide.Square)
	Copy          = parseSVG(lucide.Copy)
)

// FileGlyph returns the glyph for `path`, by its extension. Code and config
// files use Devicons; the other glyphs follow the explorer's text colour.
func FileGlyph(path string) *ui.SVG {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "go":
		return parseSVG(devicons.GoOriginal)
	case "rs":
		return parseSVG(devicons.RustOriginal)
	case "js", "mjs", "cjs", "jsx":
		return parseSVG(devicons.JavascriptOriginal)
	case "ts", "tsx", "mts", "cts":
		return parseSVG(devicons.TypescriptPlain)
	case "json", "jsonc":
		return parseSVG(devicons.JsonOriginal)
	case "toml":
		return parseSVG(devicons.TomlOriginal)
	case "yaml", "yml":
		return parseSVG(devicons.YamlOriginal)
	case "ini", "cfg", "conf", "properties":
		return parseSVG(devicons.JsonOriginal)
	case "xml":
		return parseSVG(devicons.XmlOriginal)
	case "md", "markdown", "mdx":
		return parseSVG(devicons.MarkdownOriginal)
	case "py", "pyi":
		return parseSVG(devicons.PythonOriginal)
	case "html", "htm":
		return parseSVG(devicons.Html5Original)
	case "css":
		return parseSVG(devicons.Css3Original)
	case "sh", "bash":
		return parseSVG(devicons.BashOriginal)
	case "zsh":
		return parseSVG(devicons.ZshOriginal)
	case "png", "jpg", "jpeg", "gif", "webp", "bmp", "ico", "tif", "tiff", "avif", "svg", "qoi":
		return parseSVG(lucide.FileImage)
	case "txt", "":
		return File
	}
	return File
}
