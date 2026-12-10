# AGENTS.md

A three-column desktop workspace in Go on MyGo's native UI: a file tree on the
left, document tabs in the middle, a web view on the right. Native UI is drawn
by MyGo itself, so there is no HTML, JavaScript or frontend build.

## Commands

```bash
go build ./...
go vet ./...
go test ./...
cd icons && bun run generate        # regenerate Lucide and Devicon shapes
go tool mygo dev      # start the app, rebuilding when a .go file changes
go tool mygo build    # a packaged app in build/<os>-<arch>/
```

`go vet` and `go test` are the definition of done. On Windows a running
`lllearning.exe` holds the binary, so `go build -o llearning.exe .` fails with
`Access is denied`; kill the process first, or build to another name.

## Layout

```
main.go                 the only entry point: bootstrap, window, tray, close-to-tray
icons/                  Bun/TS generators for Lucide and Devicon shapes
icons/lucide/           mod.go: generated Lucide shape strings
icons/devicons/         mod.go: generated Devicon shape strings
internal/app/           shell.go (view, tabs, session), dock.go (side docks), panel.go (the
                        fixed-width, draggable side columns), menu.go (keys, quit),
                        theme.go (the window's theme)
internal/panes/         the side-pane seam: pane.go, explorer.go, outline.go;
                        browser/ holds browser.go, its tests, page methods and
                        statics/ with the start page and preload script
internal/documents/     the viewer seam: document.go, register.go, text, markdown, image,
                        refused, statusbar
internal/workspace/     the open folder, its lazy DirTree, the mygo file watcher
internal/session/       the session file and its schema
internal/docutil/       sniff, languages, the markdown outline, status bar counts
internal/icons/         generated UI glyphs and a file-type glyph per extension
internal/utils/         json.go (saved-state quoting and decoding)
resources/mod.go        embeds resources/icon.png, the window, taskbar and tray icon
```

The app's packages live under `internal/`; `main.go` is the only entry point.
`icons/` holds the generators; `icons/lucide/` and `icons/devicons/` hold their
generated Go output, kept in root packages so the generated files stay easy
to find.

## The seams

The shell knows two: `panes.Provider` and `documents.Provider`. If a change
needs an edit in `internal/app/shell.go` to add a pane or a viewer, the seam is
being bypassed.

- **Side pane:** a type implementing `panes.Provider` (id, title, icon, slot,
  order, `Build(Deps) Content`) plus one `Register` call, in
  `panes.RegisterBuiltins` or from `main` for a pane in its own package. `Build`
  runs once per run and only while the dock is open; a pane that keeps state
  supplies `Content.ViewState` and `Content.RestoreViewState`.
- **Viewer:** a type implementing `documents.Provider` plus one `Register` call
  in `documents.RegisterBuiltins`. `Score` picks it — image 90, markdown 70,
  text 10, refused 1 — and `refused` must stay last so a binary file opens an
  explanation instead of nothing. The shell drives any viewer through
  `documents.Controller`, so it never names a viewer's type.

## Traps

- The view is a Go function run for every frame. Keep the app's state in
  `Shell` and the panes' state in their views; keep element values out of both
  (`mygo vet` catches a build value kept past its frame).
- A pane or viewer is built once and cached by the dock; changing a document's
  state must invalidate the window (`win.Invalidate()`), not rebuild the pane.
- `ui.WebView` shows a web view made once with `Window.NewWebView`. Make it
  outside the view function, or every frame makes another one. The web view is
  under the native UI: dialogs and popovers painted after it show over it, which
  is why the unsaved-close question is `ui.AlertDialog` and not a system dialog.
- `Window.NewWebView` needs the window, which only exists after
  `mygo.NewWindow` returns; that is why `Shell.Attach` exists.
- A pane's `Build` runs on the first frame the dock is open, which is after the
  session restore; a pane's saved state is handed to it then, once.
- Persisting the session happens on the main goroutine through
  `Window.Update`; `SaveSession` coalesces a burst into one write.
- A folder switch (`workspace.RootChanged`) closes every tab. The restore's own
  `SetRoot` is not a switch: `restore` drains the event it raises.
- The watcher reports our own save as a disk change; `ReloadFromDisk` compares
  the buffer with the file first, or every save would drop the caret.
- `editor.State` needs `AutoFocus()` on the frame a document opens; there is no
  imperative focus call.
- File icons are SVG, not a nerd font: `internal/icons.FileGlyph` keys them by
  extension.
- Lucide and Devicon full SVG strings are generated into `icons/lucide/mod.go`
  and `icons/devicons/mod.go`, then parsed by `internal/icons/svg.go`. Edit
  `icons/src/lucide.ts` or `icons/src/devicons.ts` and regenerate, not the
  generated files.
- The three columns are one `ui.Row`: each dock is a `sidePanel` of a fixed
  width and the centre takes the rest, so a window resize changes the centre
  alone. Use `Shrink(0)` and never `Grow`, which zeroes the basis and collapses
  the width.
- `Dragged()` reports the pointer's movement since the last frame, not since the
  press; step the width by it each frame instead of measuring from the drag's
  start.
- A dock's grab band lies inside the dock, hugging the seam. Half of a band
  straddling the seam falls on the neighbour, where a press hits the neighbour
  instead.

## Style

- Comments explain why, not what, and are rare. Doc comments say what a public
  item is for.
- Build elements as one fluent chain and use `Children(func(){…})` for a body
  that needs statements; `ui.Row(c); ui.Text(...)` at statement position does
  nothing.
- Tests are named as sentences about behaviour, and the ones that need no window
  run in `go test`; `ui.NewTester` builds a frame without a window.
