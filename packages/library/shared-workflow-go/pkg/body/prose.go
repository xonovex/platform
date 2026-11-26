// Package body reads the Markdown body of a bundle file for the two uses the
// workflow allows beside the typed keys: the heading outline that navigates
// inside one document, and the FIXME notes that recording-handoff defines. It
// reads text values only and counts, sorts and links nothing else.
package body

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	fence    = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	codeSpan = regexp.MustCompile("`+[^`]*`+")
)

// ProseLines blanks fenced code blocks and inline code spans of a body but
// keeps every line, so a position in the prose still maps to its file line. A
// code span becomes one space for each code point, as the validator writes it.
func ProseLines(markdown string) []string {
	return prose(markdown, utf8.RuneCountInString)
}

// prose blanks a fence line and every line inside a fence to the empty line,
// and each code span to width spaces.
func prose(markdown string, width func(string) int) []string {
	var out []string
	open := ""
	for _, line := range strings.Split(markdown, "\n") {
		marker := ""
		if match := fence.FindStringSubmatch(line); match != nil {
			marker = match[1]
		}
		switch {
		case open == "" && marker != "":
			open = marker
			out = append(out, "")
		case open != "":
			if marker != "" && marker[0] == open[0] && len(marker) >= len(open) {
				open = ""
			}
			out = append(out, "")
		default:
			out = append(out, codeSpan.ReplaceAllStringFunc(line, func(code string) string {
				return strings.Repeat(" ", width(code))
			}))
		}
	}
	return out
}

// aligned is the prose of a body with every byte at its offset in the body:
// a code span or a line of a fence becomes one space for each byte, so an
// offset found in the prose cuts the body at the same place.
func aligned(markdown string) string {
	lines := prose(markdown, func(code string) int { return len(code) })
	for i, original := range strings.Split(markdown, "\n") {
		if len(lines[i]) != len(original) {
			lines[i] = strings.Repeat(" ", len(original))
		}
	}
	return strings.Join(lines, "\n")
}
