// The browser pane: address resolution, the navigation controls, and the web
// view the window made for it.
package browser

import (
	_ "embed"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"llearning/internal/icons"
	"llearning/internal/panes"
	appui "llearning/internal/ui"
	"llearning/internal/utils"
)

//go:embed statics/start.html
var startPage []byte

//go:embed statics/preload.js
var preloadScript []byte

// startPageURL is the document URL the engines report for the start page.
const startPageURL = "about:blank"

// BrowserPane shows a web page.
type BrowserPane struct{}

func (BrowserPane) ID() string       { return "browser" }
func (BrowserPane) Title() string    { return "Browser" }
func (BrowserPane) Icon() *ui.SVG    { return icons.Globe }
func (BrowserPane) Slot() panes.Slot { return panes.Right }
func (BrowserPane) Order() int       { return 0 }

func (BrowserPane) Build(deps panes.Deps) panes.Content {
	b := &browserView{deps: deps, startHTML: string(startPage)}
	return panes.Content{
		View:             b.view,
		ViewState:        b.viewState,
		RestoreViewState: b.restoreViewState,
	}
}

// browserView is the browser's state: the web view, the address it shows and
// the error of the last failed navigation.
type browserView struct {
	deps      panes.Deps
	webView   *mygo.WebView
	startHTML string
	address   string
	loading   bool
	startPage bool
	errMsg    string
	errAddr   string
	// pending is a navigation asked for before the web view existed.
	pending string
}

// viewState is what the pane keeps between runs: the page it was on.
func (b *browserView) viewState() ([]byte, bool) {
	if b.address == "" {
		return nil, false
	}
	return []byte(`{"url":` + utils.Quote(b.address) + `}`), true
}

// restoreViewState navigates to the saved page; a value this build cannot read
// leaves the start page in place.
func (b *browserView) restoreViewState(state []byte) {
	var s struct {
		URL string `json:"url"`
	}
	if utils.DecodeJSON(state, &s) && s.URL != "" {
		b.pending = s.URL
	}
}

func (b *browserView) view(c *ui.Context) ui.Element {
	b.ensureWebView()
	return ui.Column(c).Fill().Children(func() {
		b.toolbar(c)
		b.body(c)
	})
}

func (b *browserView) toolbar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Height(panes.HeaderHeight).Padding(0, t.Space(2)).Gap(t.Space(1)).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		appui.IconButton(c, icons.ArrowLeft, "Back").Tooltip("Back").OnClick(b.goBack)
		appui.IconButton(c, icons.ArrowRight, "Forward").Tooltip("Forward").OnClick(b.goForward)
		if b.loading {
			appui.IconButton(c, icons.X, "Stop").Tooltip("Stop").OnClick(b.stop)
		} else {
			appui.IconButton(c, icons.RotateCw, "Reload").Tooltip("Reload").OnClick(b.reload)
		}
		addr := ui.TextInput(c, &b.address).Placeholder("Enter an address").
			Height(24).Padding(0, t.Space(1.5)).Grow(1)
		if addr.Submitted() {
			url := b.address
			b.navigate(url)
		}
	})
}

func (b *browserView) body(c *ui.Context) {
	t := c.Theme()
	box := ui.Box(c).Grow(1).MinHeight(0)
	box.Children(func() {
		switch {
		case b.errMsg != "":
			ui.Column(c).Fill().Center().Gap(t.Space(2)).Padding(t.Space(4)).Children(func() {
				ui.Icon(c, icons.TriangleAlert).FontSize(24).TextColor(t.Danger)
				ui.Text(c, "This page could not be loaded").FontSize(13)
				ui.Text(c, b.errAddr).FontSize(12).TextColor(t.TextMuted)
				ui.Text(c, b.errMsg).FontSize(12).TextColor(t.TextMuted)
			})
		case b.webView != nil:
			ui.WebView(c, b.webView).Fill()
		default:
			ui.Column(c).Fill().Center().Gap(t.Space(2)).Children(func() {
				ui.Icon(c, icons.Globe).FontSize(24).TextColor(t.TextMuted)
				ui.Text(c, "Starting the web view…").FontSize(13)
			})
		}
	})
}

// ensureWebView makes the web view once, when the window exists.
func (b *browserView) ensureWebView() {
	if b.webView != nil || b.deps.Window == nil {
		return
	}
	view, err := b.deps.Window.NewWebView(mygo.WebViewOptions{
		Page: mygo.PageOptions{
			PreloadScript:  string(preloadScript),
			TrustedOrigins: []string{"*"},
		},
	})
	if err != nil {
		b.errMsg = err.Error()
		return
	}
	b.webView = view
	page := view.Page()
	page.OnWillNavigate(func(e *mygo.NavigateEvent) {
		b.setURL(e.URL)
		b.deps.Window.Invalidate()
	})
	page.OnDidNavigate(func(url string) {
		b.setURL(url)
		b.deps.Window.Invalidate()
	})
	// A failed load never finishes, so both events have to end the loading
	// state or the stop button stays in place for good.
	endLoad := func() {
		b.loading = false
		b.deps.Window.Invalidate()
	}
	page.OnDidFinishLoad(endLoad)
	page.OnDidFailLoad(func(*mygo.LoadError) { endLoad() })
	RegisterURLView(page, b.pageURLChanged)
	if b.pending != "" {
		url := b.pending
		b.pending = ""
		b.navigate(url)
		return
	}
	b.showStartPage()
}

// setURL keeps the address in step with the page, leaving the start page's
// blank document as an empty address.
func (b *browserView) setURL(url string) {
	if isStartPage(url) {
		b.address, b.startPage = "", true
		return
	}
	b.address, b.startPage = url, false
}

func (b *browserView) pageURLChanged(url string) {
	b.deps.Window.Update(func() { b.setURL(url) })
}

func (b *browserView) showStartPage() {
	if b.webView == nil {
		return
	}
	b.webView.Page().LoadHTML(b.startHTML, "")
	b.setURL("")
	b.loading = false
}

// navigate goes to what the user typed.
func (b *browserView) navigate(input string) {
	if strings.TrimSpace(input) == "" {
		b.errMsg = ""
		b.showStartPage()
		return
	}
	if b.webView == nil {
		b.pending = input
		return
	}
	b.errMsg = ""
	b.loading = true
	url := resolveAddress(input)
	if err := b.webView.Page().LoadURL(url); err != nil {
		b.errMsg = err.Error()
		b.errAddr = strings.TrimSpace(input)
		b.loading = false
		return
	}
	b.setURL(url)
}

func (b *browserView) goBack() {
	if b.webView == nil {
		return
	}
	b.errMsg = ""
	b.webView.Page().GoBack()
}

func (b *browserView) goForward() {
	if b.webView == nil {
		return
	}
	b.errMsg = ""
	b.webView.Page().GoForward()
}

func (b *browserView) reload() {
	if b.webView == nil {
		return
	}
	b.errMsg = ""
	// The start page is an in-memory document, so it is shown again rather
	// than reloaded through a URL it does not have.
	if b.startPage {
		b.showStartPage()
		return
	}
	b.loading = true
	b.webView.Page().Reload()
}

func (b *browserView) stop() {
	if b.webView == nil {
		return
	}
	b.webView.Page().Stop()
	b.loading = false
}

// resolveAddress turns what the user typed into a URL: a bare host gets
// `https://`, anything else is passed through. Only `://` marks a URL, so
// `about:blank` is treated as a host, as the GPUI build did.
func resolveAddress(input string) string {
	input = strings.TrimSpace(input)
	authority, _, _ := strings.Cut(input, "/")
	authority, _, _ = strings.Cut(authority, "?")
	authority, _, _ = strings.Cut(authority, "#")
	host, _, _ := strings.Cut(authority, ":")
	bareHost := !strings.Contains(input, "://")
	if bareHost {
		labels := strings.Split(host, ".")
		for _, label := range labels {
			if label == "" {
				bareHost = false
			}
		}
	}
	if bareHost && input != "" {
		return "https://" + input
	}
	return input
}

// isStartPage reports whether a URL is the start page rather than a real page.
func isStartPage(url string) bool { return url == "" || url == startPageURL }
