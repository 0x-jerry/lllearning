package ui

import mygoui "github.com/egoist/mygo/ui"

const iconButtonSize float32 = 28

// IconButton draws a circular icon button with an accessible label.
func IconButton(c *mygoui.Context, icon *mygoui.SVG, label string) mygoui.Element {
	t := c.Theme()
	button := mygoui.ButtonBase(c).Size(iconButtonSize, iconButtonSize).Radius(iconButtonSize / 2).
		Cursor(mygoui.CursorPointer).Label(label).TextColor(t.TextMuted)
	if button.Hovered() {
		button.Background(t.SurfaceHover).TextColor(t.Text)
	}
	if button.Pressed() {
		button.Background(t.SurfacePressed).TextColor(t.Text)
	}
	button.Children(func() { mygoui.Icon(c, icon).FontSize(16) })
	return button
}
