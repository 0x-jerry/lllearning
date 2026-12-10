// The image viewer: read-only, drawn at its own pixel size and scaled by the
// zoom buttons and the wheel.
package documents

import (
	"fmt"
	"os"

	"github.com/egoist/mygo/ui"
	"llearning/internal/docutil"
)

// imageScore beats everything else that could claim the same path.
const imageScore uint8 = 90

// The zoom ladder the buttons step through.
var zoomSteps = []float32{0.5, 0.75, 1.0, 1.5, 2.0}

// The range the wheel can reach, so the image cannot be scrolled out of sight.
const (
	minZoom = 0.1
	maxZoom = 8.0
)

// ImageProvider opens images GPUI can decode.
type ImageProvider struct{}

func (ImageProvider) ID() string    { return "image" }
func (ImageProvider) Title() string { return "Image" }

func (ImageProvider) Score(_ string, s docutil.Sniff) (uint8, bool) {
	if kind, ok := docutil.KindOf(s.Ext, s.HasExt); ok && kind == docutil.KImage {
		return imageScore, true
	}
	return 0, false
}

func (ImageProvider) Open(ctx OpenContext) Content {
	c := &imageController{path: ctx.Path, img: loadImage(ctx.Path), zoom: 1}
	return Content{View: c.view, Ctrl: c}
}

// loadImage decodes the file once; the element draws from it.
func loadImage(path string) ui.ImageSource {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	img, err := ui.DecodeImage(data)
	if err != nil {
		return nil
	}
	return img
}

// imageController drives the image viewer.
type imageController struct {
	path string
	img  ui.ImageSource
	zoom float32
}

func (c *imageController) IsDirty() bool                           { return false }
func (c *imageController) Save() error                             { return nil }
func (c *imageController) Focus()                                  {}
func (c *imageController) ReloadFromDisk()                         { c.img = loadImage(c.path) }
func (c *imageController) MarkStale()                              {}
func (c *imageController) IsStale() bool                           { return false }
func (c *imageController) ViewState() ([]byte, bool)               { return nil, false }
func (c *imageController) RestoreViewState([]byte)                 {}
func (c *imageController) Outline() ([]docutil.OutlineEntry, bool) { return nil, false }
func (c *imageController) GotoLine(uint32)                         {}
func (c *imageController) Language() string                        { return "Image" }
func (c *imageController) Cursor() (int, int, bool)                { return 0, 0, false }

func (c *imageController) setZoom(z float32) { c.zoom = clamp(z, minZoom, maxZoom) }

func (c *imageController) zoomIn() {
	for _, s := range zoomSteps {
		if s > c.zoom+0.0001 {
			c.setZoom(s)
			return
		}
	}
	c.setZoom(zoomSteps[len(zoomSteps)-1])
}

func (c *imageController) zoomOut() {
	for i := len(zoomSteps) - 1; i >= 0; i-- {
		if zoomSteps[i] < c.zoom-0.0001 {
			c.setZoom(zoomSteps[i])
			return
		}
	}
	c.setZoom(zoomSteps[0])
}

func (c *imageController) view(ctx *ui.Context) ui.Element {
	t := ctx.Theme()
	w, h := ui.ImageSize(c.img)
	zoom := c.zoom
	return ui.Column(ctx).Fill().Children(func() {
		ui.Row(ctx).Padding(t.Space(1.5), t.Space(2)).Gap(t.Space(1)).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
			Children(func() {
				ui.Button(ctx, "−").OnClick(func() { c.zoomOut() })
				label := ui.Button(ctx, fmt.Sprintf("%.0f%%", zoom*100))
				label.OnClick(func() { c.setZoom(1) })
				ui.Button(ctx, "+").OnClick(func() { c.zoomIn() })
				ui.Text(ctx, dimsLabel(w, h)).FontSize(12).TextColor(t.TextMuted)
			})
		box := ui.Row(ctx).Grow(1).Center().Background(t.Surface).Clip()
		box.Children(func() {
			if c.img == nil {
				ui.Text(ctx, "The image could not be decoded.").TextColor(t.TextMuted)
				return
			}
			img := ui.Image(ctx, c.img).Fit(ui.FillBox)
			if w > 0 && h > 0 {
				img.Size(w*zoom, h*zoom)
			} else {
				// A format with no readable header (SVG) keeps its own size.
				img.Fit(ui.Contain).MaxWidthPercent(100).MaxHeightPercent(100)
			}
		})
	})
}

func dimsLabel(w, h float32) string {
	if w <= 0 || h <= 0 {
		return "unknown size"
	}
	return fmt.Sprintf("%.0f × %.0f", w, h)
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
