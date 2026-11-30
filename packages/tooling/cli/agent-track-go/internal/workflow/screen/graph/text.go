package graph

import (
	"strings"
	"unicode"
)

// advance is the width of a character in hundredths of the font size. The
// browser picks the font, so the widths sit at or above those of the common
// sans-serif faces at a semibold weight; a line then fits its box in any of
// them. A character outside ASCII counts as a full square.
func advance(r rune) int {
	switch {
	case strings.ContainsRune(" ijl|!.,:;'`", r):
		return 30
	case strings.ContainsRune("frt()[]{}-/\"", r):
		return 40
	case r == 'm' || r == 'w':
		return 88
	case r == 'M' || r == 'W':
		return 96
	case r == 'I':
		return 32
	case r >= 'a' && r <= 'z':
		return 60
	case r >= 'A' && r <= 'Z':
		return 74
	case r < unicode.MaxASCII:
		return 64
	}
	return 100
}

// width is the width of a text in pixels at a font size, rounded up.
func width(s string, size int) int {
	sum := 0
	for _, r := range s {
		sum += advance(r)
	}
	return (sum*size + 99) / 100
}

// wrap breaks a text set in a font size into lines no wider than room: at
// spaces, and in a word that is wider than a line on its own after a hyphen,
// or inside a part that is still wider than a line.
func wrap(s string, room, size int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		joined := word
		if line != "" {
			joined = line + " " + word
		}
		if width(joined, size) <= room {
			line = joined
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
		line = ""
		for _, part := range strings.SplitAfter(word, "-") {
			if width(line+part, size) <= room {
				line += part
				continue
			}
			if line != "" {
				lines = append(lines, line)
			}
			line = ""
			for _, r := range part {
				if line != "" && width(line+string(r), size) > room {
					lines = append(lines, line)
					line = ""
				}
				line += string(r)
			}
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// ellipsis ends a title that clip cuts.
const ellipsis = "..."

// clip keeps the first max lines and ends the last one kept with an
// ellipsis when it cuts lines, shortening that line until the ellipsis fits
// the room.
func clip(lines []string, max, room, size int) []string {
	if len(lines) <= max {
		return lines
	}
	out := append([]string{}, lines[:max]...)
	last := []rune(out[max-1])
	for len(last) > 0 && width(string(last)+ellipsis, size) > room {
		last = last[:len(last)-1]
	}
	out[max-1] = strings.TrimRight(string(last), " ") + ellipsis
	return out
}

// Wrap breaks a text set in a font size into at most max lines no wider than
// room, for a text that the caller places beside the drawing of the layout.
func Wrap(s string, room, max, size int) []string {
	return clip(wrap(s, room, size), max, room, size)
}
