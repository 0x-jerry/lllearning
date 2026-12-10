package app

import "github.com/egoist/mygo/ui"

// applyTheme keeps the frame's system theme so light and dark still follow the
// desktop, but squares the corners used everywhere in the window.
func applyTheme(c *ui.Context) {
	theme := *c.Theme()
	theme.Radius = 0
	c.SetTheme(&theme)
}
