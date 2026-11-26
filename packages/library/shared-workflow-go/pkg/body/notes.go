package body

import (
	"regexp"
	"sort"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
)

var (
	htmlComment = regexp.MustCompile(`(?s)<!--(.*?)-->`)
	commentNote = regexp.MustCompile(`^[` + ecma.WhitespaceClass + `]*(FIXME)`)
	lineNote    = regexp.MustCompile(`^[ \t]*(?:(?:[-*+]|[0-9]+\.)[ \t]+)?(FIXME:.*)`)
	lineGap     = regexp.MustCompile(`[ \t]*\n[ \t]*`)
	lineBreak   = regexp.MustCompile(`\r\n?`)
)

// Note is one FIXME note: the bundle-relative path of its file, the file line
// where the note starts and its text from FIXME to the end of the comment or
// the line, without trailing white space. The text of a comment note keeps
// its line breaks.
type Note struct {
	Path string
	Line int
	Text string
}

// Quote returns the text of the note on one line, as the text output of
// plan-bundle.py fixme prints it and as a disposition of revising-plan quotes
// it in its item.
func (n Note) Quote() string { return lineGap.ReplaceAllString(n.Text, " ") }

// Notes lists the FIXME notes of the Markdown files of a bundle in path and
// line order. A file under log/ and a generated index.md or log.md file hold
// no notes, because the log is append-only and a run of the generator would
// erase a note written in a generated file.
func Notes(files []okf.File) []Note {
	var out []Note
	for _, file := range files {
		name := file.Path[strings.LastIndexByte(file.Path, '/')+1:]
		if strings.HasPrefix(file.Path, "log/") || name == "index.md" || name == "log.md" {
			continue
		}
		out = append(out, FileNotes(file.Path, file.Text)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if c := ecma.Compare(out[i].Path, out[j].Path); c != 0 {
			return c < 0
		}
		return out[i].Line < out[j].Line
	})
	return out
}

// found is a note with its byte offset in the body, which orders the notes of
// one file.
type found struct {
	start int
	note  Note
}

// FileNotes finds the FIXME notes in the body of one file, in the order they
// start; the frontmatter is data, not prose. A note is an HTML comment whose
// text starts with FIXME after optional white space, or a line that starts
// with FIXME: after optional indentation and an optional list marker. A
// comment is one note however many lines it spans, and no line inside it is a
// second note; text inside a code span or a fenced code block is never one.
func FileNotes(path, text string) []Note {
	block := okf.Split(text)
	markdown, first := lineBreak.ReplaceAllString(text, "\n"), 1
	if block.Kind == okf.Present {
		markdown, first = block.Body, block.BodyLine
	}
	lineOf := func(offset int) int { return first + strings.Count(markdown[:offset], "\n") }
	plain := aligned(markdown)
	masked := []byte(plain)
	var notes []found
	for _, comment := range htmlComment.FindAllStringSubmatchIndex(plain, -1) {
		for i := comment[0]; i < comment[1]; i++ {
			if masked[i] != '\n' {
				masked[i] = 0
			}
		}
		if lead := commentNote.FindStringSubmatchIndex(plain[comment[2]:comment[3]]); lead != nil {
			start := comment[2] + lead[2]
			notes = append(notes, found{start, Note{path, lineOf(start), ecma.TrimEnd(markdown[start:comment[3]])}})
		}
	}
	offset := 0
	for index, line := range strings.Split(string(masked), "\n") {
		if note := lineNote.FindStringSubmatchIndex(line); note != nil {
			start := offset + note[2]
			notes = append(notes, found{start, Note{path, first + index, ecma.TrimEnd(markdown[start : offset+len(line)])}})
		}
		offset += len(line) + 1
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].start < notes[j].start })
	var out []Note
	for _, n := range notes {
		out = append(out, n.note)
	}
	return out
}
