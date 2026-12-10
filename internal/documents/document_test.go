package documents

import (
	"testing"

	"llearning/internal/docutil"
)

func sniff(ext string, has bool, length int64, binary bool) docutil.Sniff {
	return docutil.Sniff{Ext: ext, HasExt: has, Len: length, IsBinary: binary}
}

// registry is the built-in set, mirroring RegisterBuiltins.
func builtinSet() []Provider {
	return []Provider{ImageProvider{}, MarkdownProvider{}, TextProvider{}, RefusedProvider{}}
}

func bestFor(path string, s docutil.Sniff) (Provider, bool) {
	var best Provider
	var bestScore uint8
	found := false
	for _, p := range builtinSet() {
		score, ok := p.Score(path, s)
		if !ok {
			continue
		}
		if !found || score > bestScore {
			best, bestScore, found = p, score, true
		}
	}
	return best, found
}

// The score table decides what opens a file, so it is asserted directly.
func TestEachFileTypeLandsOnTheViewerItShould(t *testing.T) {
	cases := []struct {
		ext    string
		has    bool
		binary bool
		want   string
	}{
		{"png", true, false, "image"},
		{"jpg", true, false, "image"},
		// No video viewer: video files are binary, so the panel explains.
		{"mp4", true, true, "refused"},
		{"webm", true, true, "refused"},
		{"md", true, false, "markdown"},
		{"rs", true, false, "text"},
		{"txt", true, false, "text"},
		// No extension at all is still text.
		{"", false, false, "text"},
	}
	for _, tc := range cases {
		p, ok := bestFor("a", sniff(tc.ext, tc.has, 128, tc.binary))
		if !ok {
			t.Fatalf("%q should open something", tc.ext)
		}
		if p.ID() != tc.want {
			t.Errorf("extension %q should open %q, got %q", tc.ext, tc.want, p.ID())
		}
	}
}

func TestABinaryFileOpensTheExplanationPanel(t *testing.T) {
	p, ok := bestFor("a.bin", sniff("bin", true, 128, true))
	if !ok || p.ID() != "refused" {
		t.Fatalf("a binary file should open the refused panel, got %v", p)
	}
}

func TestAnOversizedFileOpensTheExplanationPanel(t *testing.T) {
	p, ok := bestFor("big.txt", sniff("txt", true, docutil.MaxTextBytes+1, false))
	if !ok || p.ID() != "refused" {
		t.Fatalf("an oversized file should open the refused panel, got %v", p)
	}
}

// The image viewer does not read the file as text, so a NUL in the head must
// not push a PNG to the refusal panel.
func TestABinaryImageExtensionStillOpensTheImageViewer(t *testing.T) {
	p, ok := bestFor("a.png", sniff("png", true, 128, true))
	if !ok || p.ID() != "image" {
		t.Fatalf("an image should open the image viewer, got %v", p)
	}
}

func TestADirtyTabTitleCarriesAMarker(t *testing.T) {
	clean := tabTitle("/work/a.rs", false)
	dirty := tabTitle("/work/a.rs", true)
	if clean != "a.rs" {
		t.Fatalf("clean title = %q, want a.rs", clean)
	}
	if dirty == clean {
		t.Fatal("a dirty title should differ from a clean one")
	}
}
