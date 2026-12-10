package docutil

import "testing"

func TestABlankBufferIsOneLine(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"", 1},
		{"a", 1},
		{"a\n", 2},
		{"a\r\nb", 2},
	}
	for _, c := range cases {
		if got := LineCount(c.text); got != c.want {
			t.Errorf("LineCount(%q) = %d, want %d", c.text, got, c.want)
		}
	}
}

func TestCharactersExcludeTheLineBreaks(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"", 0},
		{"a\r\nb", 2},
		{"héllo", 5},
	}
	for _, c := range cases {
		if got := CharacterCount(c.text); got != c.want {
			t.Errorf("CharacterCount(%q) = %d, want %d", c.text, got, c.want)
		}
	}
}

func TestCountsReadAsEnglish(t *testing.T) {
	if got := CountLabel(0, "line"); got != "0 lines" {
		t.Errorf("got %q", got)
	}
	if got := CountLabel(1, "line"); got != "1 line" {
		t.Errorf("got %q", got)
	}
	if got := CountLabel(2048, "character"); got != "2,048 characters" {
		t.Errorf("got %q", got)
	}
}

func TestLargeNumbersGetASeparatorEveryThreeDigits(t *testing.T) {
	cases := map[int]string{
		0:       "0",
		999:     "999",
		1000:    "1,000",
		1234567: "1,234,567",
	}
	for v, want := range cases {
		if got := GroupDigits(v); got != want {
			t.Errorf("GroupDigits(%d) = %q, want %q", v, got, want)
		}
	}
}
