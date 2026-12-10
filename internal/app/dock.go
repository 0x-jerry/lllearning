// One side dock: the activity strip beside it and the pane it shows. A pane is
// built once and kept, so switching does not restart the browser or lose the
// explorer's expansion state.
package app

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"
	"llearning/internal/panes"
	"llearning/internal/session"
)

// stripWidth is the width of the activity strip.
const stripWidth float32 = 36

// dock is one side of the shell: which pane it shows, whether it is open, and
// the panes it has built.
type dock struct {
	slot  panes.Slot
	shell *Shell
	// active is the pane id the dock is showing.
	active string
	open   bool
	panes  map[string]*panes.Content
	// restored holds a pane's saved state until the pane is built.
	restored map[string]json.RawMessage
}

func newDock(slot panes.Slot, shell *Shell) *dock {
	return &dock{slot: slot, shell: shell, panes: map[string]*panes.Content{}, restored: map[string]json.RawMessage{}}
}

// activePtr is the pane on show, as the session stores it.
func (d *dock) activePtr() *string {
	if d.active == "" {
		return nil
	}
	id := d.active
	return &id
}

// restore adopts one dock's saved state, falling back to the slot's first pane
// when the saved id names a pane this build does not have.
func (d *dock) restore(saved session.SideState) {
	id := ""
	if saved.Active != nil {
		if _, ok := panes.ByID(*saved.Active); ok {
			id = *saved.Active
		}
	}
	if id == "" {
		if first, ok := firstPane(d.slot); ok {
			id = first
		}
	}
	d.active = id
	d.open = saved.Open && id != ""
	// Only the pane that wrote a state gets it back: another pane would restore
	// the wrong thing.
	if id != "" && saved.Active != nil && *saved.Active == id && len(saved.State) > 0 {
		d.restored[id] = saved.State
	}
}

// show switches the dock to a pane, or collapses it when it already shows it.
func (d *dock) show(id string) {
	if _, ok := panes.ByID(id); !ok {
		return
	}
	if d.open && d.active == id {
		d.open = false
	} else {
		d.active = id
		d.open = true
	}
	d.shell.SaveSession()
}

// stateJSON is the state of the pane on show, for the session file. A pane the
// dock never built has no view to ask, so the state it came in with is the
// answer.
func (d *dock) stateJSON() json.RawMessage {
	if d.active == "" {
		return nil
	}
	if content, ok := d.panes[d.active]; ok && content.ViewState != nil {
		if data, has := content.ViewState(); has {
			return data
		}
		return nil
	}
	return d.restored[d.active]
}

// build makes the pane on show, once per run and only while the dock is open.
func (d *dock) build() *panes.Content {
	if d.active == "" || !d.open {
		return nil
	}
	if content, ok := d.panes[d.active]; ok {
		return content
	}
	provider, ok := panes.ByID(d.active)
	if !ok {
		return nil
	}
	content := provider.Build(panes.Deps{Workspace: d.shell.workspace, Shell: d.shell, Window: d.shell.win})
	if saved, ok := d.restored[d.active]; ok && content.RestoreViewState != nil {
		content.RestoreViewState(saved)
		delete(d.restored, d.active)
	}
	d.panes[d.active] = &content
	return &content
}

// render draws the strip and, when the dock is open, its pane.
func (d *dock) render(c *ui.Context) {
	d.ensure()
	content := d.build()
	if d.slot == panes.Left {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			d.strip(c)
			paneBox(c, content)
		})
		return
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		paneBox(c, content)
		d.strip(c)
	})
}

// side draws the dock as a column of the shell: an open dock is a panel of the
// width *width, which keeps that width while the window resizes and which the
// pointer drags at its seam; a closed one is its strip alone, which takes no
// width from the centre.
func (d *dock) side(c *ui.Context, at seam, p *panel) {
	d.ensure()
	if d.open {
		sidePanel(c, p, at, func() { d.render(c) })
		return
	}
	ui.Row(c).Width(stripWidth).Shrink(0).FillHeight().Children(func() { d.strip(c) })
}

// paneBox draws the pane's body, clipped.
func paneBox(c *ui.Context, content *panes.Content) {
	box := ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Background(c.Theme().Background)
	box.Children(func() {
		if content != nil {
			content.View(c)
		}
	})
}

// ensure opens the dock on its first pane when no session named one.
func (d *dock) ensure() {
	if d.active != "" {
		return
	}
	if first, ok := firstPane(d.slot); ok {
		d.active = first
	}
}

// strip is the column of buttons that toggles the dock and switches its pane.
func (d *dock) strip(c *ui.Context) {
	t := c.Theme()
	strip := ui.Column(c).Width(stripWidth).FillHeight().Shrink(0).PaddingY(t.Space(1)).
		Gap(t.Space(1)).AlignItems(ui.Center).Background(t.Surface)
	if d.slot == panes.Left {
		strip.BorderWidth(0, 1, 0, 0)
	} else {
		strip.BorderWidth(0, 0, 0, 1)
	}
	strip.BorderColor(t.Border)
	strip.Children(func() {
		for _, provider := range panes.ForSlot(d.slot) {
			provider := provider
			shown := d.open && d.active == provider.ID()
			button := ui.Box(c).Size(26, 26).Center().Radius(5).Cursor(ui.CursorPointer).
				Tooltip(provider.Title())
			if shown {
				button.Background(t.SurfacePressed).TextColor(t.Accent)
			} else {
				button.TextColor(t.TextMuted)
			}
			if button.Hovered() && !shown {
				button.Background(t.SurfaceHover)
			}
			button.OnClick(func() { d.show(provider.ID()) })
			button.Children(func() { ui.Icon(c, provider.Icon()).FontSize(16) })
		}
	})
}

// firstPane is the first pane registered for a slot.
func firstPane(slot panes.Slot) (string, bool) {
	list := panes.ForSlot(slot)
	if len(list) == 0 {
		return "", false
	}
	return list[0].ID(), true
}
