// The outline pane: whatever the active document's viewer reports as its
// structure. The pane knows no syntax; a viewer that cannot outline itself
// answers false.
package panes

import (
	"github.com/egoist/mygo/ui"
	"llearning/internal/icons"
)

// OutlinePane shows the active document's outline.
type OutlinePane struct{}

func (OutlinePane) ID() string    { return "outline" }
func (OutlinePane) Title() string { return "Outline" }
func (OutlinePane) Icon() *ui.SVG { return icons.ListTree }
func (OutlinePane) Slot() Slot    { return Left }
func (OutlinePane) Order() int    { return 10 }

func (OutlinePane) Build(deps Deps) Content {
	o := &outlineView{deps: deps}
	return Content{View: o.view}
}

type outlineView struct{ deps Deps }

func (o *outlineView) view(c *ui.Context) ui.Element {
	t := c.Theme()
	return ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(HeaderHeight).Padding(t.Space(1.5), t.Space(2)).Gap(t.Space(1)).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Icon(c, icons.ListTree).FontSize(14).TextColor(t.TextMuted)
			ui.Text(c, "Outline").FontSize(12).Grow(1)
		})
		o.body(c)
	})
}

func (o *outlineView) body(c *ui.Context) {
	t := c.Theme()
	doc, hasDoc := o.deps.Shell.ActiveDocument()
	var entries []OutlineEntry
	hasOutline := false
	if hasDoc && doc.Outline != nil {
		entries, hasOutline = doc.Outline()
	}
	scroll := ui.Scroll(c).Grow(1)
	scroll.Children(func() {
		switch {
		case !hasOutline:
			ui.Text(c, "This file has no outline.").FontSize(12).TextColor(t.TextMuted).Padding(t.Space(2))
		case len(entries) == 0:
			ui.Text(c, "Nothing to outline in this file.").FontSize(12).TextColor(t.TextMuted).Padding(t.Space(2))
		default:
			for _, entry := range entries {
				entry := entry
				row := ui.Row(c).WidthPercent(100).Padding(t.Space(1), t.Space(2)).
					Cursor(ui.CursorPointer).MinHeight(24)
				row.PaddingStart(float32(8 + 12*entry.Depth))
				if row.Hovered() {
					row.Background(t.SurfaceHover)
				}
				row.Children(func() {
					ui.Text(c, entry.Label).FontSize(12).SingleLine()
				})
				if row.Clicked() && doc.GotoLine != nil {
					doc.GotoLine(entry.Line)
				}
			}
		}
	})
}
