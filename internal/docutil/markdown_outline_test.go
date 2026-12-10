package docutil

import "testing"

func labels(text string) [][3]any {
	var out [][3]any
	for _, entry := range Headings(text) {
		out = append(out, [3]any{entry.Depth, entry.Label, entry.Line})
	}
	return out
}

func TestHeadingsBecomeNestedEntriesWithTheirLines(t *testing.T) {
	text := "# Title\n\nSome prose.\n\n## Section\n\n### Deeper\n"
	got := labels(text)
	want := [][3]any{
		{0, "Title", uint32(1)},
		{1, "Section", uint32(5)},
		{2, "Deeper", uint32(7)},
	}
	assertEqual(t, got, want)
}

func TestAHeadingInsideAFenceIsNotAHeading(t *testing.T) {
	text := "# Real\n\n```bash\n# a shell comment\n```\n\n## Also real\n"
	want := [][3]any{{0, "Real", uint32(1)}, {1, "Also real", uint32(7)}}
	assertEqual(t, labels(text), want)
}

func TestAnUnclosedFenceSwallowsTheRest(t *testing.T) {
	text := "# Real\n```\n# swallowed\n"
	want := [][3]any{{0, "Real", uint32(1)}}
	assertEqual(t, labels(text), want)
}

func TestAHeadingWithoutTextIsIgnored(t *testing.T) {
	if got := Headings("#\n##   \n"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestMoreThanSixHashesIsNotAHeading(t *testing.T) {
	if got := Headings("####### Too deep\n"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestProseHasNoOutline(t *testing.T) {
	if got := Headings("just some words\nand more words\n"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func assertEqual(t *testing.T, got, want [][3]any) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry %d: got %v, want %v", i, got[i], want[i])
		}
	}
}
