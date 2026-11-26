package body

import (
	"regexp"
	"strings"
)

var (
	atxHeading    = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+|$)`)
	closingHashes = regexp.MustCompile(`(?:^|[ \t]+)#+[ \t]*$`)
	commentOpen   = regexp.MustCompile(`^ {0,3}<!--`)
)

// Heading is one heading of a body: its level from 1 to 6, its text as
// written, without the opening and closing hashes, and its line, counted
// from 1 at the first line of the body.
type Heading struct {
	Level int
	Text  string
	Line  int
}

// Outline lists the ATX headings of a body in their order, for navigation
// inside that one document. A line of a fenced code block or of an HTML
// comment block, one that starts with <!-- and runs to the line that holds
// -->, is no heading.
func Outline(markdown string) []Heading {
	var out []Heading
	open, inComment := "", false
	for i, line := range strings.Split(markdown, "\n") {
		marker := ""
		if match := fence.FindStringSubmatch(line); match != nil {
			marker = match[1]
		}
		switch {
		case inComment:
			inComment = !strings.Contains(line, "-->")
		case open != "":
			if marker != "" && marker[0] == open[0] && len(marker) >= len(open) {
				open = ""
			}
		case marker != "":
			open = marker
		case commentOpen.MatchString(line):
			inComment = !strings.Contains(line, "-->")
		default:
			if match := atxHeading.FindStringSubmatchIndex(line); match != nil {
				text := strings.Trim(closingHashes.ReplaceAllString(line[match[1]:], ""), " \t")
				out = append(out, Heading{Level: match[3] - match[2], Text: text, Line: i + 1})
			}
		}
	}
	return out
}
