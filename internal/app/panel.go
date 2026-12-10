// A fixed-width side panel: it keeps the width the user gave it while the
// window resizes, and the seam beside it is a handle that drags to change that
// width.
package app

import (
	"github.com/egoist/mygo/ui"
)

// The bounds of a panel's width: it never takes room the centre needs, and
// never shrinks past the least it can still show its content in.
const (
	minPanelWidth float32 = 160
	maxPanelShare float32 = 0.4
)

// handleBand is how wide the band the pointer grabs on the seam is. It sits
// inside the panel it belongs to: a band straddling the seam has the half over
// the neighbour swallowed by the neighbour, which leaves a press there to hit
// nothing.
const handleBand float32 = 9

// lineWidth is the width of the line drawn on the seam.
const lineWidth float32 = 1

// seam is which side of a panel its resize handle sits on.
type seam int

const (
	// seamTrailing is a panel on the left: its handle hugs its right edge, and
	// dragging that seam right widens the panel.
	seamTrailing seam = iota
	// seamLeading is a panel on the right: its handle hugs its left edge, and
	// dragging that seam right narrows the panel.
	seamLeading
)

// panel is a dock's width and the width a double click puts back.
type panel struct {
	// width is the width in DIPs the panel keeps while the window resizes.
	width float32
	// fallback is what a double click on the seam puts the width back to.
	fallback float32
}

func newPanel(width float32) panel {
	return panel{width: width, fallback: width}
}

// sidePanel draws body as a panel of p.width in DIPs, fixed against the
// window's own resizing: a window made wider or narrower gives the room to the
// centre between the panels, not to the panels. Dragging the handle on the
// panel's seam changes the width, and a double click there puts it back to
// p.fallback.
//
// Shrink(0) and never Grow: Grow sets the element's basis to 0%, even Grow(0),
// which would leave the Width nothing to say and collapse the panel. A child of
// a row does not grow unless it is told to, so its width holds, and the centre
// takes what is left.
func sidePanel(c *ui.Context, p *panel, side seam, body func()) {
	t := c.Theme()
	box := ui.Box(c).Width(clamped(c, p.width)).Shrink(0).FillHeight().MinWidth(0).
		Background(t.Background)
	box.Children(func() {
		// The body is clipped and the panel is not, so the seam's line, half of
		// which lies outside the panel, keeps its whole pixel.
		inner := ui.Box(c).Fill().MinWidth(0).MinHeight(0).Clip()
		inner.Children(body)
		resizeHandle(c, p, side)
	})
}

// clamped is a panel width the window can show: at least the least the panel
// needs, and never so much that the centre beside it has no room.
func clamped(c *ui.Context, want float32) float32 {
	want = max(want, minPanelWidth)
	if room, _ := c.Size(); room > 0 {
		want = min(want, room*maxPanelShare)
	}
	return want
}

// resizeHandle draws the line on a panel's seam that the pointer drags. It is
// absolute, so it takes no room in the panel and its cursor covers the seam
// without pushing the panel's content aside.
//
// Dragged reports how far the pointer moved since the last frame, so the width
// steps by that each frame rather than being measured from where the drag
// began: a press that stays put moves nothing.
func resizeHandle(c *ui.Context, p *panel, side seam) {
	t := c.Theme()
	band := ui.Box(c).Absolute().Top(0).Bottom(0).Width(handleBand).
		Cursor(ui.CursorResizeEW).Role(ui.RoleSplitter).Label("Resize panel")
	switch side {
	case seamTrailing:
		band.End(0)
	case seamLeading:
		band.Start(0)
	}
	if band.DoubleClicked() {
		p.width = clamped(c, p.fallback)
	}
	dx, _, held := band.Dragged()
	if held && dx != 0 {
		// The pointer moves the seam itself: pulling the left panel's seam to
		// the right widens that panel, and pulling the right panel's seam to
		// the right narrows it, its body being beyond the seam.
		if side == seamTrailing {
			p.width += dx
		} else {
			p.width -= dx
		}
		p.width = clamped(c, p.width)
	}
	band.Draw(func(painter *ui.Painter, r ui.Rect) {
		// The line is the accent while the pointer owns the seam and the theme's
		// border at rest, one DIP wide either way: a line that thickened on
		// hover would shift the seam under the pointer.
		line := t.Border
		if held || band.Hovered() {
			line = t.Accent
		}
		// The seam's own pixel, centred on it: the band hugs the seam from
		// inside, so that is its outer edge. Half a pixel further out would land
		// between pixels and paint nothing.
		x := r.X + r.W - lineWidth
		if side == seamLeading {
			x = r.X
		}
		painter.Fill(ui.Rect{X: x, Y: r.Y, W: lineWidth, H: r.H}, line, 0)
	})
}
