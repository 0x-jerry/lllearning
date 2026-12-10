// Command llearning is a three-column desktop workspace: a file tree on the
// left, document tabs in the middle and a web browser on the right, drawn with
// MyGo's native UI. The file decides the viewer; the folder, tabs and dock
// widths survive a restart; closing the window leaves the app in the tray.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"llearning/internal/app"
	"llearning/internal/documents"
	"llearning/internal/panes"
	"llearning/internal/panes/browser"
	"llearning/resources"
)

func main() {
	documents.RegisterBuiltins()
	panes.RegisterBuiltins()
	panes.Register(browser.BrowserPane{})
	mygo.Bind(browser.PageMethods{})

	mygo.App.WhenReady(func() {
		shell := app.New(nil)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "lllearning",
			Width:     1200,
			Height:    760,
			MinWidth:  900,
			MinHeight: 600,
			Frameless: true,
			StateKey:  "main",
			Content:   ui.View(shell.View),
		})
		shell.Attach(win)
		installTray(win, shell)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// installTray puts the app in the tray: a left click shows the window, a
// right click opens its menu, and closing the window hides it.
func installTray(win *mygo.Window, shell *app.Shell) {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:    resources.LogoPng(),
		ToolTip: "lllearning",
	})
	if err != nil {
		log.Printf("failed to create the tray icon: %v", err)
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Show", Click: func(*mygo.MenuItem, *mygo.Window) { win.Show() }},
		{Label: "Hide", Click: func(*mygo.MenuItem, *mygo.Window) { win.Hide() }},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	if tray != nil {
		// A menu on the icon would consume the primary click on macOS.
		tray.OnClick(func() { win.Show() })
		tray.OnRightClick(func() {
			tray.SetMenu(menu)
			defer tray.SetMenu(nil)
			tray.PopUpMenu()
		})
	}

	// The quit closes the windows before the loop stops, and a window that
	// keeps itself open cancels it. Quit only goes on once this flag says so.
	// A quit that would lose edits is held back for the shell's dialog.
	quitting := false
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		quitting = true
		shell.BeforeQuit(e)
	})
	mygo.App.OnQuitCanceled(func() {
		quitting = false
		shell.QuitCanceled()
	})

	win.OnClose(func(e *mygo.CloseEvent) {
		if quitting {
			shell.Quit()
			return
		}
		// Hide rather than close: the app lives in the tray, so it keeps no
		// taskbar entry while it has no window.
		e.PreventDefault()
		win.Hide()
	})
}
