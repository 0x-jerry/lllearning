# llearning

A desktop workspace for a folder of mixed files: file tree on the left, document
tabs in the middle, a real web view on the right. The file decides the viewer;
the folder, tabs and dock widths survive a restart; closing the window leaves the
app in the tray.

Written in Go on [MyGo](https://mygo.run)'s native UI (`ui`): the window is
drawn on the GPU from Go, with no HTML, JavaScript or web frontend.

## What opens

| File | Opens as |
| --- | --- |
| `.md .markdown .mdx` | Markdown editor with live preview (split / editor / preview) |
| `.png .jpg .jpeg .gif .webp .bmp .ico .tif .tiff .avif .svg .qoi` | Image viewer with zoom steps |
| code and plain text | Syntax-highlighted editor, language by extension |
| binary, or over 8 MiB | An explanation instead of a frozen window |

## Run

```bash
go tool mygo dev      # development app, rebuilt as you edit
go tool mygo build    # packaged app in build/<os>-<arch>/
```

Needs Go 1.27 or later. The web view on the right is the system's own:
WebView2 on Windows (Windows 11 includes it), WebKitGTK 4.1 and GTK 3 on Linux,
WKWebView on macOS.

## Develop

```bash
go test ./...
go vet ./...
go build ./...
```

Those are the definition of done. On Windows, kill a running `lllearning.exe`
before rebuilding — it holds the binary.

`main.go` is the only file outside `internal/`: it reads the embedded icon and
start page, registers the built-in panes and viewers, and opens the window.
Everything else — the shell, the side panes, the viewers and the folder, session
and icon helpers — is under `internal/`, so nothing outside this module can
import it.

`AGENTS.md` carries the layout, the seams and the traps. Read it before changing
code.
