// The stand-in for a file no real viewer opens: a binary or oversized file, or
// a document that could not be reopened. It explains instead of freezing.
package documents

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"llearning/internal/docutil"
	"llearning/internal/icons"
	"llearning/internal/workspace"
)

// refusedScore sits just below text, so it only wins where text declined.
const refusedScore uint8 = 1

// RefusedProvider claims binary and oversized files so they open an explanation.
type RefusedProvider struct{}

func (RefusedProvider) ID() string    { return "refused" }
func (RefusedProvider) Title() string { return "Unsupported" }

func (RefusedProvider) Score(_ string, s docutil.Sniff) (uint8, bool) {
	if _, refused := docutil.TextRefusal(s); refused {
		return refusedScore, true
	}
	return 0, false
}

func (RefusedProvider) Open(ctx OpenContext) Content {
	message := "This file cannot be shown."
	if r, refused := docutil.TextRefusal(ctx.Sniff); refused {
		message = r.Message()
	}
	c := &refusedController{path: ctx.Path, message: message}
	return Content{View: c.view, Ctrl: c}
}

// refusedController drives the explanation panel.
type refusedController struct {
	path    string
	message string
}

func (c *refusedController) IsDirty() bool                           { return false }
func (c *refusedController) Save() error                             { return nil }
func (c *refusedController) Focus()                                  {}
func (c *refusedController) ReloadFromDisk()                         {}
func (c *refusedController) MarkStale()                              {}
func (c *refusedController) IsStale() bool                           { return false }
func (c *refusedController) ViewState() ([]byte, bool)               { return nil, false }
func (c *refusedController) RestoreViewState([]byte)                 {}
func (c *refusedController) Outline() ([]docutil.OutlineEntry, bool) { return nil, false }
func (c *refusedController) GotoLine(uint32)                         {}
func (c *refusedController) Language() string                        { return "Binary" }
func (c *refusedController) Cursor() (int, int, bool)                { return 0, 0, false }

func (c *refusedController) view(ctx *ui.Context) ui.Element {
	t := ctx.Theme()
	return ui.Column(ctx).Fill().Center().Gap(t.Space(3)).Padding(t.Space(6)).Children(func() {
		ui.Icon(ctx, icons.File).FontSize(32).TextColor(t.TextMuted)
		ui.Text(ctx, workspace.FileNameOf(c.path)).FontSize(15).Bold()
		ui.Text(ctx, c.message).FontSize(12).TextColor(t.TextMuted)
	})
}

// Missing is the stand-in for a document that could not be reopened: its file
// or viewer is gone. The tab is kept rather than dropped.
type Missing struct {
	Path string
}

func newMissing(path string) Content {
	c := &missingController{path: path}
	return Content{View: c.view, Ctrl: c}
}

type missingController struct{ path string }

func (c *missingController) IsDirty() bool                           { return false }
func (c *missingController) Save() error                             { return nil }
func (c *missingController) Focus()                                  {}
func (c *missingController) ReloadFromDisk()                         {}
func (c *missingController) MarkStale()                              {}
func (c *missingController) IsStale() bool                           { return false }
func (c *missingController) ViewState() ([]byte, bool)               { return nil, false }
func (c *missingController) RestoreViewState([]byte)                 {}
func (c *missingController) Outline() ([]docutil.OutlineEntry, bool) { return nil, false }
func (c *missingController) GotoLine(uint32)                         {}
func (c *missingController) Language() string                        { return "Unavailable" }
func (c *missingController) Cursor() (int, int, bool)                { return 0, 0, false }

func (c *missingController) view(ctx *ui.Context) ui.Element {
	t := ctx.Theme()
	name := workspace.FileNameOf(c.path)
	return ui.Column(ctx).Fill().Center().Padding(t.Space(6)).Children(func() {
		ui.Text(ctx, fmt.Sprintf("%s could not be reopened; its viewer is not available.", name)).
			TextColor(t.TextMuted)
	})
}
