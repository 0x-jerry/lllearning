package docutil

import (
	"strconv"
	"strings"
)

// LineCount is how many lines the editor draws for text: the '\n's plus one, so
// a buffer ending in a newline has the empty line the editor shows.
func LineCount(text string) int {
	return len(strings.Split(text, "\n"))
}

// CharacterCount is the characters in text, excluding the line breaks, which
// LineCount already reports.
func CharacterCount(text string) int {
	count := 0
	for _, r := range text {
		if r != '\n' && r != '\r' {
			count++
		}
	}
	return count
}

// CountLabel renders "1 line" and "3 lines", with grouped digits.
func CountLabel(count int, unit string) string {
	plural := ""
	if count != 1 {
		plural = "s"
	}
	return GroupDigits(count) + " " + unit + plural
}

// GroupDigits renders 1234567 as "1,234,567", so a large count reads at a glance.
func GroupDigits(v int) string {
	digits := strconv.Itoa(v)
	var out strings.Builder
	out.Grow(len(digits) + len(digits)/3)
	for at, digit := range digits {
		if at > 0 && (len(digits)-at)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(digit)
	}
	return out.String()
}
