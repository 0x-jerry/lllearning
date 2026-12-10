package app

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"llearning/internal/panes"
)

func TestTheWindowBarShowsTheLogoBeforeTheTitle(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	s.logo = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 16, 16)))
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1200, 760)
	tt.Frame()

	logo, ok := tt.Find("lllearning logo")
	if !ok {
		t.Fatal("the window bar should show the app logo")
	}
	name, ok := tt.Find("lllearning")
	if !ok {
		t.Fatal("the window bar should name the app")
	}
	if logo.X+logo.W > name.X {
		t.Errorf("the logo should sit before the title, logo ends at %v and title starts at %v", logo.X+logo.W, name.X)
	}
}

func TestTheTitleBarOffersClickableWindowControls(t *testing.T) {
	s := New(nil)
	s.ensureWorkspace()
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1200, 760)
	tt.Frame()

	name, ok := tt.Find("lllearning")
	if !ok {
		t.Fatal("the title bar should name the app")
	}
	if name.Y < 0 || name.Y+name.H > panes.HeaderHeight {
		t.Errorf("the app name should sit in the title bar, got %v", name)
	}
	for _, label := range []string{"Minimize", "Maximize", "Close"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
			t.Errorf("the title bar should have a %s button", label)
		}
		button, ok := tt.Find(label)
		if !ok {
			t.Fatalf("the %s button should be clickable", label)
		}
		tt.ClickAt(button.X+button.W/2, button.Y+button.H/2)
		tt.Frame()
	}
}
