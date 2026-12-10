package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// seamLines renders a frame and returns the x of each pixel on row y that a
// seam line is drawn in: darker than the panes' white, and clear of the
// activity strips at either edge.
func seamLines(t *testing.T, s *Shell, width, y int) []int {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, width, 700)
	img := tt.Image()
	var out []int
	for x := int(stripWidth) + 1; x < width-int(stripWidth)-1; x++ {
		r, g, b, a := img.At(x, y).RGBA()
		if a == 0 {
			continue
		}
		if r>>8 >= 0xf0 && g>>8 >= 0xf0 && b>>8 >= 0xf0 {
			continue
		}
		out = append(out, x)
	}
	return out
}

// shellWithDocks is a shell whose two docks are open, so a frame lays out all
// three columns.
func shellWithDocks(t *testing.T, left, right float32) *Shell {
	t.Helper()
	s := shellForTest(t)
	s.leftPanel.width, s.rightPanel.width = left, right
	s.left.active, s.left.open = "explorer", true
	s.right.active, s.right.open = "browser", true
	return s
}

// seams renders a frame of the given width and returns where each dock's seam
// falls, the left dock's first. The handle sits inside the dock it resizes, so
// the left seam is the band's trailing edge and the right dock's its leading
// one.
func seams(t *testing.T, s *Shell, width int) []float32 {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, width, 760)
	var out []float32
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleSplitter {
			continue
		}
		if len(out) == 0 {
			out = append(out, a.Bounds.X+a.Bounds.W)
		} else {
			out = append(out, a.Bounds.X)
		}
	}
	return out
}

func TestTheDocksKeepTheirWidthWhenTheWindowResizes(t *testing.T) {
	// Windows wide enough for both docks at the widths they were given: the
	// share a dock may take is a guard against a window too small to hold it,
	// not a target.
	s := shellWithDocks(t, 260, 420)

	wide, narrow := seams(t, s, 1600), seams(t, s, 1200)
	if len(wide) != 2 || len(narrow) != 2 {
		t.Fatalf("a frame should show a handle per dock, it shows %d and %d", len(wide), len(narrow))
	}

	// The left dock's seam sits at its own width, wherever the window ends.
	if wide[0] != narrow[0] {
		t.Errorf("the left seam moved from %v to %v when the window shrank", wide[0], narrow[0])
	}
	if wide[0] < 259 || wide[0] > 261 {
		t.Errorf("the left seam should sit at the left dock's 260 DIPs, it is at %v", wide[0])
	}

	// The right dock keeps its width from the window's right edge, so that is
	// the distance that does not change.
	farFromEdge := func(at float32, window float32) float32 { return window - at }
	if got, want := farFromEdge(wide[1], 1600), farFromEdge(narrow[1], 1200); got != want {
		t.Errorf("the right seam is %v from the right edge wide and %v narrow", got, want)
	}
	if got := farFromEdge(narrow[1], 1200); got < 419 || got > 421 {
		t.Errorf("the right seam should leave the right dock 420 DIPs, it leaves %v", got)
	}
}

func TestTheWindowResizeGoesToTheCentre(t *testing.T) {
	s := shellWithDocks(t, 260, 420)

	centre := func(width int) float32 {
		at := seams(t, s, width)
		if len(at) != 2 {
			t.Fatalf("a frame should show two handles, it shows %d", len(at))
		}
		return at[1] - at[0]
	}

	if got, want := centre(1600)-centre(1200), float32(400); got != want {
		t.Errorf("the centre should take the whole 400 DIPs the window gave up, it took %v", got)
	}
}

func TestAClosedRightDockLeavesOnlyItsStrip(t *testing.T) {
	s := shellWithDocks(t, 260, 420)
	s.right.open = false

	if at := seams(t, s, 1200); len(at) != 1 {
		t.Fatalf("a closed dock should have no handle, the frame shows %d", len(at))
	}
	// The centre runs to the strip, which is all a closed dock takes.
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1200, 760)
	text, ok := tt.Find("No file open")
	if !ok {
		t.Fatal("the centre should still invite a file")
	}
	if right := text.X + text.W/2; right > 1200-stripWidth {
		t.Errorf("the centre should end before the strip at %v, its middle is at %v", 1200-stripWidth, right)
	}
}

func TestDraggingAHandleResizesItsDock(t *testing.T) {
	s := shellWithDocks(t, 260, 420)
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1600, 760)

	drag := func(from float32, to float32) {
		tt.Press(from, 380)
		tt.Frame()
		// The pointer's move is laid out on the frame after it, which is where
		// the view sees it.
		tt.Move(to, 380)
		tt.Frame()
		tt.Frame()
		tt.Release(to, 380)
		tt.Frame()
	}

	at := seams(t, s, 1600)
	if len(at) != 2 {
		t.Fatalf("a frame should show two handles, it shows %d", len(at))
	}
	// The grab band sits within half its width of the seam on each dock, so
	// the pointer takes hold just inside it.
	const grip = handleBand / 2
	// Pull the left dock's seam 60 DIPs to the right: the dock grows by 60.
	drag(at[0]-grip, at[0]-grip+60)
	if s.leftPanel.width < 319 || s.leftPanel.width > 321 {
		t.Errorf("dragging the left seam right 60 should widen the dock to 320, it is %v", s.leftPanel.width)
	}

	// Pull the right dock's seam 40 DIPs to the right: its body is beyond the
	// seam, so the dock narrows by 40.
	at = seams(t, s, 1600)
	drag(at[1]+grip, at[1]+grip+40)
	if s.rightPanel.width < 379 || s.rightPanel.width > 381 {
		t.Errorf("dragging the right seam right 40 should narrow the dock to 380, it is %v", s.rightPanel.width)
	}
}

func TestAPanelWidthStaysWithinItsBounds(t *testing.T) {
	s := shellWithDocks(t, 20, 5000)

	at := seams(t, s, 1200)
	if len(at) != 2 {
		t.Fatalf("a frame should show two handles, it shows %d", len(at))
	}
	if at[0] < minPanelWidth-1 {
		t.Errorf("a dock narrower than the minimum should widen to %v, it is at %v", minPanelWidth, at[0])
	}
	if got := float32(1200) - at[1]; got > 1200*maxPanelShare+1 {
		t.Errorf("a dock wider than the window allows should clamp, it took %v", got)
	}
}

func TestEachSeamDrawsAOnePixelLine(t *testing.T) {
	s := shellWithDocks(t, 260, 420)
	at := seams(t, s, 1200)
	if len(at) != 2 {
		t.Fatalf("a frame should show two handles, it shows %d", len(at))
	}

	// A row the docks' own content does not reach: the tree is empty and the
	// browser's toolbar is at the top.
	lines := seamLines(t, s, 1200, 500)
	if len(lines) != 2 {
		t.Fatalf("each dock should draw one seam line, the frame draws %d: %v", len(lines), lines)
	}
	// The left line is the last pixel inside the 260 DIP dock; the right one is
	// the first pixel of the dock that begins at its seam.
	if want := int(at[0]) - 1; lines[0] != want {
		t.Errorf("the left line is at %d, want the dock's last pixel %d", lines[0], want)
	}
	if want := int(at[1]); lines[1] != want {
		t.Errorf("the right line is at %d, want the seam itself %d", lines[1], want)
	}
}

func TestASeamLineKeepsItsWidthWhileThePointerOwnsIt(t *testing.T) {
	s := shellWithDocks(t, 260, 420)
	at := seams(t, s, 1200)
	if len(at) != 2 {
		t.Fatalf("a frame should show two handles, it shows %d", len(at))
	}

	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1200, 700)
	// Hover the left dock's band: the line takes the accent but keeps its width,
	// or the seam would shift under the pointer.
	tt.Move(at[0]-handleBand/2, 500)
	tt.Frame()

	lines := seamLines(t, s, 1200, 500)
	if len(lines) != 2 {
		t.Fatalf("hovering should leave one line per seam, the frame draws %d: %v", len(lines), lines)
	}
	if want := int(at[0]) - 1; lines[0] != want {
		t.Errorf("the hovered line is at %d, want %d", lines[0], want)
	}
}
