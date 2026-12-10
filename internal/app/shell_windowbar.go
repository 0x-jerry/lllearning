package app

import (
	mygoui "github.com/egoist/mygo/ui"
	"llearning/internal/icons"
	"llearning/internal/panes"
	appui "llearning/internal/ui"
	"llearning/internal/workspace"
)

// titleBar draws the frameless window's chrome. DragWindow moves the window on
// a drag and zooms it on a double click; buttons inside it stay clickable.
func (s *Shell) titleBar(c *mygoui.Context) {
	t := c.Theme()
	bar := mygoui.Row(c).Height(panes.HeaderHeight).FillWidth().Shrink(0).Padding(0, t.Space(2)).
		Gap(t.Space(1)).AlignItems(mygoui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow()
	bar.Children(func() {
		if s.logo != nil {
			mygoui.Image(c, s.logo).Size(16, 16).Fit(mygoui.Contain).Label("lllearning logo")
		}
		title := "lllearning"
		if doc, ok := s.documents.Active(); ok {
			title += " — " + workspace.FileNameOf(doc.Path)
		}
		mygoui.Text(c, title).Bold().FontSize(12).SingleLine().TextColor(t.Text)
		mygoui.Box(c).Grow(1).MinWidth(0)

		appui.IconButton(c, icons.Minus, "Minimize").OnClick(func() {
			if s.win != nil {
				s.win.Minimize()
			}
		})
		glyph, label := icons.Square, "Maximize"
		if s.win != nil && s.win.IsMaximized() {
			glyph, label = icons.Copy, "Restore"
		}
		appui.IconButton(c, glyph, label).OnClick(func() {
			if s.win != nil {
				s.win.ToggleMaximize()
			}
		})
		appui.IconButton(c, icons.X, "Close").OnClick(func() {
			if s.win != nil {
				s.win.Close()
			}
		})
	})
}
