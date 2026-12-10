// The markdown viewer: an editor, a rendered preview, and a switch between the
// three layouts. The preview reuses the editor's text, so there is one buffer
// and one save path.
package documents

import (
	"fmt"
	"os"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"llearning/internal/docutil"
	"llearning/internal/icons"
)

// markdownScore beats text and loses to image.
const markdownScore uint8 = 70

// markdownLayout is how much of the pane the preview takes.
type markdownLayout int

const (
	layoutSplit markdownLayout = iota
	layoutEditor
	layoutPreview
)

func (l markdownLayout) label() string {
	switch l {
	case layoutSplit:
		return "Split"
	case layoutEditor:
		return "Editor"
	default:
		return "Preview"
	}
}

func (l markdownLayout) icon() *ui.SVG {
	switch l {
	case layoutSplit:
		return icons.Columns2
	case layoutEditor:
		return icons.SquarePen
	default:
		return icons.Eye
	}
}

func (l markdownLayout) next() markdownLayout {
	switch l {
	case layoutSplit:
		return layoutEditor
	case layoutEditor:
		return layoutPreview
	default:
		return layoutSplit
	}
}

// MarkdownProvider opens markdown files.
type MarkdownProvider struct{}

func (MarkdownProvider) ID() string    { return "markdown" }
func (MarkdownProvider) Title() string { return "Markdown" }

func (MarkdownProvider) Score(_ string, s docutil.Sniff) (uint8, bool) {
	if _, refused := docutil.TextRefusal(s); refused {
		return 0, false
	}
	if kind, ok := docutil.KindOf(s.Ext, s.HasExt); ok && kind == docutil.KMarkdown {
		return markdownScore, true
	}
	return 0, false
}

func (MarkdownProvider) Open(ctx OpenContext) Content {
	text := ""
	if data, err := os.ReadFile(ctx.Path); err == nil {
		text = string(data)
	}
	c := &markdownController{
		path: ctx.Path,
		st:   newEditorState(text, "markdown", true),
		md:   &markdown.Options{},
		save: ctx.SaveRequested,
	}
	return Content{View: c.view, Ctrl: c}
}

// markdownController drives the markdown viewer.
type markdownController struct {
	path      string
	st        *editor.State
	md        *markdown.Options
	save      func()
	dirty     bool
	stale     bool
	wrap      bool
	layout    markdownLayout
	autoFocus bool
}

func (c *markdownController) IsDirty() bool { return c.dirty }
func (c *markdownController) IsStale() bool { return c.stale }
func (c *markdownController) MarkStale()    { c.stale = true }
func (c *markdownController) Save() error {
	if err := os.WriteFile(c.path, []byte(c.st.Buffer.String()), 0o644); err != nil {
		return fmt.Errorf("could not save %s: %w", c.path, err)
	}
	c.st.Buffer.MarkSaved()
	c.dirty, c.stale = false, false
	return nil
}

func (c *markdownController) Focus() { c.autoFocus = true }

func (c *markdownController) ReloadFromDisk() {
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	c.dirty, c.stale = false, false
	text := string(data)
	if c.st.Buffer.String() == text {
		return
	}
	c.st.Buffer.Set(text)
}

func (c *markdownController) ViewState() ([]byte, bool) {
	pos := c.st.CursorPos()
	state := fmt.Sprintf(`{"layout":%d,"wrap":%t,"cursor":{"line":%d,"col":%d}}`, c.layout, c.wrap, pos.Line, pos.Col)
	return []byte(state), true
}

func (c *markdownController) RestoreViewState(state []byte) {
	var s struct {
		Layout *markdownLayout          `json:"layout"`
		Wrap   *bool                    `json:"wrap"`
		Cursor *struct{ Line, Col int } `json:"cursor"`
	}
	if !decodeState(state, &s) {
		return
	}
	if s.Layout != nil {
		c.layout = *s.Layout
	}
	if s.Wrap != nil {
		c.wrap = *s.Wrap
		c.st.SoftWrap = c.wrap
	}
	if s.Cursor != nil {
		c.st.GoTo(editor.Pos{Line: s.Cursor.Line, Col: s.Cursor.Col})
	}
}

// Outline is read from the editor, not the file, so unsaved headings show up.
func (c *markdownController) Outline() ([]docutil.OutlineEntry, bool) {
	return docutil.Headings(c.st.Buffer.String()), true
}

func (c *markdownController) GotoLine(line uint32) {
	c.st.GoTo(editor.Pos{Line: int(line) - 1})
}

func (c *markdownController) Language() string { return "Markdown" }

func (c *markdownController) Cursor() (int, int, bool) {
	pos := c.st.CursorPos()
	return pos.Line + 1, pos.Col + 1, true
}

func (c *markdownController) cycleLayout() {
	c.layout = c.layout.next()
	if c.save != nil {
		c.save()
	}
}

func (c *markdownController) toggleWrap() {
	c.wrap = !c.wrap
	c.st.SoftWrap = c.wrap
	if c.save != nil {
		c.save()
	}
}

func (c *markdownController) view(ctx *ui.Context) ui.Element {
	if c.st.Buffer.Modified() {
		c.dirty = true
	}
	t := ctx.Theme()
	text := c.st.Buffer.String()
	showEditor := c.layout != layoutPreview
	showPreview := c.layout != layoutEditor
	return ui.Column(ctx).Fill().Children(func() {
		if c.stale {
			ui.Row(ctx).Padding(t.Space(2)).Background(t.Warning).TextColor(t.InverseText).
				Children(func() { ui.Text(ctx, "This file changed on disk.").FontSize(12) })
		}
		ui.Row(ctx).Grow(1).Children(func() {
			if showEditor {
				view := editor.View(ctx, c.st).Grow(1).FillHeight()
				if c.autoFocus {
					view.AutoFocus()
					c.autoFocus = false
				}
			}
			if showEditor && showPreview {
				ui.Box(ctx).Width(1).FillHeight().Background(t.Border)
			}
			if showPreview {
				ui.Scroll(ctx).Grow(1).FillHeight().PaddingX(6).Children(func() {
					markdown.View(ctx, text, c.md)
				})
			}
		})
		// The status bar carries the layout switch as the rightmost control.
		statusBarWithLayout(ctx, c)
	})
}

// statusBarWithLayout draws the status bar and the layout switch beside it.
func statusBarWithLayout(ctx *ui.Context, c *markdownController) {
	t := ctx.Theme()
	ui.Row(ctx).Padding(t.Space(1.5), t.Space(3)).Gap(t.Space(3)).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).AlignItems(ui.Center).
		Children(func() {
			ui.Text(ctx, "Markdown").FontSize(12).TextColor(t.Text)
			ui.Box(ctx).Grow(1)
			if line, col, ok := c.Cursor(); ok {
				ui.Text(ctx, fmt.Sprintf("Ln %d, Col %d", line, col)).FontSize(12).TextColor(t.TextMuted)
			}
			text := c.st.Buffer.String()
			ui.Text(ctx, docutil.CountLabel(docutil.LineCount(text), "line")).FontSize(12).TextColor(t.TextMuted)
			wrap := ui.Box(ctx).Size(22, 22).Center().Tooltip("Line wrap")
			if c.wrap {
				wrap.TextColor(t.Text)
			} else {
				wrap.Opacity(0.5)
			}
			wrap.OnClick(c.toggleWrap)
			wrap.Children(func() { ui.Icon(ctx, icons.WrapText).FontSize(14) })
			layout := ui.Box(ctx).Size(22, 22).Center().Tooltip(c.layout.label())
			layout.OnClick(c.cycleLayout)
			layout.Children(func() { ui.Icon(ctx, c.layout.icon()).FontSize(14) })
		})
}
