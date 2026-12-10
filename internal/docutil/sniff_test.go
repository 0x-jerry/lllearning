package docutil

import "testing"

func sniffFile(ext string, isBinary bool) Sniff {
	return Sniff{Ext: ext, HasExt: true, Len: 10, IsBinary: isBinary}
}

func TestTheExtensionTableNamesTheRightKind(t *testing.T) {
	if k, ok := KindOf("png", true); !ok || k != KImage {
		t.Fatalf("png: got %v %v", k, ok)
	}
	if _, ok := KindOf("PNG", true); ok {
		t.Fatal("the table must be lowercased before KindOf")
	}
	if k, ok := KindOf("md", true); !ok || k != KMarkdown {
		t.Fatalf("md: got %v %v", k, ok)
	}
	if _, ok := KindOf("mp4", true); ok {
		t.Fatal("no viewer claims video")
	}
	if _, ok := KindOf("rs", true); ok {
		t.Fatal("code is the text viewer's job")
	}
	if _, ok := KindOf("", false); ok {
		t.Fatal("no extension names no kind")
	}
}

func TestLanguagesAreMappedByExtension(t *testing.T) {
	cases := map[string]string{
		"rs":   "rust",
		"md":   "markdown",
		"py":   "python",
		"toml": "toml",
		"txt":  "text",
		"":     "text",
	}
	for ext, want := range cases {
		if got := LanguageFor(ext); got != want {
			t.Errorf("LanguageFor(%q) = %q, want %q", ext, got, want)
		}
	}
}

func TestABinaryFileIsRefused(t *testing.T) {
	r, ok := TextRefusal(sniffFile("txt", true))
	if !ok || !r.IsBinary {
		t.Fatalf("got %+v %v", r, ok)
	}
}

func TestAnOversizedFileIsRefusedWithBothSizes(t *testing.T) {
	r, ok := TextRefusal(Sniff{Ext: "txt", HasExt: true, Len: MaxTextBytes + 1})
	if !ok || !r.TooLarge {
		t.Fatalf("expected a size refusal, got %+v %v", r, ok)
	}
	if r.Len != MaxTextBytes+1 {
		t.Errorf("len = %d", r.Len)
	}
	if r.Limit != MaxTextBytes {
		t.Errorf("limit = %d", r.Limit)
	}
}

func TestAPlainSmallTextFileIsAccepted(t *testing.T) {
	if _, ok := TextRefusal(sniffFile("txt", false)); ok {
		t.Fatal("small text must be accepted")
	}
}

func TestSizesReadAsUnits(t *testing.T) {
	cases := map[int64]string{
		512:                "512 B",
		2048:               "2.0 kB",
		5 * 1024 * 1024:    "5.0 MB",
		1536 * 1024 * 1024: "1.5 GB",
	}
	for bytes, want := range cases {
		if got := HumanSize(bytes); got != want {
			t.Errorf("HumanSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestLanguageLabelsAreReadable(t *testing.T) {
	cases := map[string]string{
		"text":          "Plain Text",
		"csharp":        "C#",
		"python":        "Python",
		"unknown-thing": "Unknown-thing",
	}
	for language, want := range cases {
		if got := LanguageLabel(language); got != want {
			t.Errorf("LanguageLabel(%q) = %q, want %q", language, got, want)
		}
	}
}
