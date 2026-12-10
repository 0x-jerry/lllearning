package docutil

import "strings"

// OutlineEntry is one ATX heading in the outline.
type OutlineEntry struct {
	Label string
	Depth int
	Line  uint32
}

// Headings returns every ATX heading in text, in document order. A heading
// inside a fenced code block is a comment, not a heading.
func Headings(text string) []OutlineEntry {
	var entries []OutlineEntry
	fence := ""

	for ix, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if open := fenceMarker(trimmed); open != "" {
			fence = open
			continue
		}
		if depth, label, ok := heading(trimmed); ok {
			entries = append(entries, OutlineEntry{Label: label, Depth: depth, Line: uint32(ix + 1)})
		}
	}
	return entries
}

// fenceMarker is the fence a line opens, if it opens one.
func fenceMarker(line string) string {
	for _, marker := range []string{"```", "~~~"} {
		if strings.HasPrefix(line, marker) {
			return marker
		}
	}
	return ""
}

// heading is a heading's depth and label, without the hashes.
func heading(line string) (int, string, bool) {
	hashes := 0
	for hashes < len(line) && line[hashes] == '#' {
		hashes++
	}
	if hashes == 0 || hashes > 6 {
		return 0, "", false
	}
	rest, ok := strings.CutPrefix(line[hashes:], " ")
	if !ok {
		return 0, "", false
	}
	label := strings.TrimSpace(strings.TrimRight(rest, "#"))
	if label == "" {
		return 0, "", false
	}
	return hashes - 1, label, true
}
