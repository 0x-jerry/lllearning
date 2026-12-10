package browser

import "testing"

func TestABareHostGetsHTTPS(t *testing.T) {
	cases := map[string]string{
		"example.com":         "https://example.com",
		"localhost:3000":      "https://localhost:3000",
		"example.com/a/b?q=1": "https://example.com/a/b?q=1",
		"  example.com  ":     "https://example.com",
	}
	for input, want := range cases {
		if got := resolveAddress(input); got != want {
			t.Errorf("resolveAddress(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAnExplicitSchemeIsLeftAlone(t *testing.T) {
	cases := map[string]string{
		"https://a.b":             "https://a.b",
		"file:///tmp/a.html":      "file:///tmp/a.html",
		"http://localhost:8080/x": "http://localhost:8080/x",
	}
	for input, want := range cases {
		if got := resolveAddress(input); got != want {
			t.Errorf("resolveAddress(%q) = %q, want %q", input, got, want)
		}
	}
}

// Preserved from the GPUI build: only `://` marks a URL, so a bare
// `scheme:rest` still gets the https prefix.
func TestASchemeWithoutSlashesIsTreatedAsABareHost(t *testing.T) {
	if got := resolveAddress("about:blank"); got != "https://about:blank" {
		t.Errorf("resolveAddress(\"about:blank\") = %q", got)
	}
}

func TestInputThatIsNotAURLIsPrefixedLikeAHost(t *testing.T) {
	if got := resolveAddress("hello world"); got != "https://hello world" {
		t.Errorf("resolveAddress(\"hello world\") = %q", got)
	}
	if got := resolveAddress(""); got != "" {
		t.Errorf("resolveAddress(\"\") = %q, want empty", got)
	}
}

func TestTheStartPageIsRecognised(t *testing.T) {
	if !isStartPage("") || !isStartPage(startPageURL) {
		t.Fatal("the start page should be recognised")
	}
	if isStartPage("https://example.com") {
		t.Fatal("a real page is not the start page")
	}
}

func TestTheAddressFollowsThePageTheWebViewShows(t *testing.T) {
	b := &browserView{address: "https://typed.example"}
	b.setURL("https://linked.example/a")
	if b.address != "https://linked.example/a" {
		t.Errorf("the address is %q after following a link", b.address)
	}
	if b.startPage {
		t.Error("a linked page is not the start page")
	}

	b.setURL(startPageURL)
	if b.address != "" {
		t.Errorf("the start page should clear the address, it is %q", b.address)
	}
	if !b.startPage {
		t.Error("the start page should be recognised after navigating back to it")
	}
}

func TestASavedPageIsReadBack(t *testing.T) {
	b := &browserView{address: "https://a.b/c"}
	state, ok := b.viewState()
	if !ok {
		t.Fatal("a page should be saved")
	}
	restored := &browserView{}
	restored.restoreViewState(state)
	if restored.pending != "https://a.b/c" {
		t.Fatalf("restored %q, want https://a.b/c", restored.pending)
	}
}

func TestASavedStateThisBuildCannotReadLeavesTheStartPage(t *testing.T) {
	b := &browserView{}
	b.restoreViewState([]byte(`{"layout":"split"}`))
	b.restoreViewState([]byte(`42`))
	if b.pending != "" {
		t.Fatalf("pending = %q, want empty", b.pending)
	}
}

func TestABrowserWithNoAddressSavesNothing(t *testing.T) {
	b := &browserView{}
	if _, ok := b.viewState(); ok {
		t.Fatal("the start page is nothing to come back to")
	}
}
