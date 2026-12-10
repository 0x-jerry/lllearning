// Package browser holds the browser pane's assets and the page-side methods
// its preload script calls through MyGo's bridge.
package browser

import (
	"context"
	"sync"

	"github.com/egoist/mygo"
)

// PageMethods are the methods a browser page calls on the Go side.
type PageMethods struct{}

func (PageMethods) URLChanged(ctx context.Context, href string) {
	page := mygo.CallerPage(ctx)
	if page == nil {
		return
	}
	if setURL, ok := urlViews.Load(page); ok {
		setURL.(func(string))(href)
	}
}

var urlViews sync.Map

// RegisterURLView hands a page's URL changes to setURL.
func RegisterURLView(page *mygo.Page, setURL func(string)) { urlViews.Store(page, setURL) }
