package body_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
)

const frontmatter = "---\ntype: Workflow Plan\ntitle: T\n---\n"

func note(line int, text string) body.Note { return body.Note{Path: "plan.md", Line: line, Text: text} }

// TestFileNotesFindEachNoteForm covers the two forms of the rule: an HTML
// comment that starts with FIXME, and a line that starts with FIXME: after
// optional indentation and a list marker.
func TestFileNotesFindEachNoteForm(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []body.Note
	}{
		{"a comment", frontmatter + "Intro.\n<!-- FIXME: cap the fare -->\n", []body.Note{note(6, "FIXME: cap the fare")}},
		{"a comment without a colon", "<!-- FIXME check the cap -->\n", []body.Note{note(1, "FIXME check the cap")}},
		{"a comment that spans lines", "A.\n<!--\n  FIXME: one\n  two\n-->\n", []body.Note{note(3, "FIXME: one\n  two")}},
		{"a comment after text on its line", "The cap applies. <!-- FIXME: which cap? --> Then more.\n", []body.Note{note(1, "FIXME: which cap?")}},
		{"a comment whose code span blanks to white space", "<!-- `x` FIXME -->\n", []body.Note{note(1, "FIXME")}},
		{"a comment with text of several bytes", "<!-- `é` FIXME: über -->\n", []body.Note{note(1, "FIXME: über")}},
		{"a line", "FIXME: a line note\n", []body.Note{note(1, "FIXME: a line note")}},
		{"an indented line", "  FIXME: indented\n\tFIXME: tab\n", []body.Note{note(1, "FIXME: indented"), note(2, "FIXME: tab")}},
		{"list markers", "- FIXME: dash\n* FIXME: star\n+ FIXME: plus\n12. FIXME: numbered\n  - FIXME: nested\n", []body.Note{
			note(1, "FIXME: dash"), note(2, "FIXME: star"), note(3, "FIXME: plus"), note(4, "FIXME: numbered"), note(5, "FIXME: nested"),
		}},
		{"trailing white space", "FIXME: trimmed \t \n", []body.Note{note(1, "FIXME: trimmed")}},
		{"a line note that holds a comment note", "FIXME: a <!-- FIXME: b -->\n", []body.Note{note(1, "FIXME: a <!-- FIXME: b -->"), note(1, "FIXME: b")}},
		{"notes in the order they start", "<!-- FIXME: first -->\nFIXME: second\n<!-- FIXME:\nthird -->\n", []body.Note{
			note(1, "FIXME: first"), note(2, "FIXME: second"), note(3, "FIXME:\nthird"),
		}},
		{"line breaks of each kind", "FIXME: a\r\nFIXME: b\rFIXME: c\n", []body.Note{note(1, "FIXME: a"), note(2, "FIXME: b"), note(3, "FIXME: c")}},
		{"an unclosed frontmatter is body", "---\ntitle: x\nFIXME: counts\n", []body.Note{note(3, "FIXME: counts")}},
		{"a byte order mark before the frontmatter", "\ufeff" + frontmatter + "FIXME: after\n", []body.Note{note(5, "FIXME: after")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := body.FileNotes("plan.md", tt.text); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("notes\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

// TestFileNotesIgnoreEveryOtherMention covers each kind of mention that the
// rule excludes: code, frontmatter, mid-sentence, lowercase and struck text.
func TestFileNotesIgnoreEveryOtherMention(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"the frontmatter", "---\ntitle: \"FIXME: in a value\"\nnote: <!-- FIXME -->\n---\nBody.\n"},
		{"a code span", "Run `FIXME: x` and `<!-- FIXME: y -->` here.\n`FIXME: z`\n"},
		{"a backtick fence", "```\nFIXME: in a fence\n<!-- FIXME: in a fence -->\n```\n"},
		{"a tilde fence", "~~~md\nFIXME: in a fence\n~~~\n"},
		{"a fence closed only by its own kind", "````\n```\n~~~\nFIXME: still inside\n````\n"},
		{"a comment across a fence that starts elsewhere", "<!-- see\n```\nFIXME: hidden\n```\n-->\n"},
		{"mid-sentence", "This line says FIXME: not a note.\n"},
		{"lowercase", "fixme: lower\nFixme: mixed\n<!-- fixme -->\n"},
		{"struck text", "~~FIXME: struck~~\n"},
		{"without a colon", "FIXME later\n- FIXME soon\n"},
		{"a quote", "> FIXME: quoted\n"},
		{"a marker without a space", "-FIXME: tight\n1)FIXME: paren\n1) FIXME: paren\n"},
		{"a comment that starts with other text", "<!-- note: FIXME: inner -->\n"},
		{"a line inside a comment", "<!-- a\nFIXME: inside\n-->\n"},
		{"a byte order mark without frontmatter", "\ufeffFIXME: after the mark\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := body.FileNotes("plan.md", tt.text); got != nil {
				t.Errorf("notes %+v, want none", got)
			}
		})
	}
}

func TestNotesOfABundle(t *testing.T) {
	files := []okf.File{
		{Path: "work/b-aaaa.md", Text: "FIXME: b\n"},
		{Path: "plan.md", Text: frontmatter + "FIXME: two\n<!-- FIXME: one -->\n"},
		{Path: "log/2026-10-20-x-aaaa.md", Text: "FIXME: a log entry is append-only\n"},
		{Path: "index.md", Text: "FIXME: generated\n"},
		{Path: "log.md", Text: "FIXME: generated\n"},
		{Path: "decisions/index.md", Text: "FIXME: generated\n"},
		{Path: "decisions/log/x.md", Text: "FIXME: only the top log directory is skipped\n"},
		{Path: "Zeta.md", Text: "FIXME: upper case sorts first\n"},
		{Path: "work/a-aaaa.md", Text: "FIXME: a\n"},
	}
	want := []body.Note{
		{Path: "Zeta.md", Line: 1, Text: "FIXME: upper case sorts first"},
		{Path: "decisions/log/x.md", Line: 1, Text: "FIXME: only the top log directory is skipped"},
		{Path: "plan.md", Line: 5, Text: "FIXME: two"},
		{Path: "plan.md", Line: 6, Text: "FIXME: one"},
		{Path: "work/a-aaaa.md", Line: 1, Text: "FIXME: a"},
		{Path: "work/b-aaaa.md", Line: 1, Text: "FIXME: b"},
	}
	if got := body.Notes(files); !reflect.DeepEqual(got, want) {
		t.Errorf("notes\n got %+v\nwant %+v", got, want)
	}
	if got := body.Notes(nil); got != nil {
		t.Errorf("notes of no files %+v, want none", got)
	}
}

func TestQuoteIsTheTextOnOneLine(t *testing.T) {
	n := body.Note{Text: "FIXME: one \n\t two\nthree"}
	if got, want := n.Quote(), "FIXME: one two three"; got != want {
		t.Errorf("quote %q, want %q", got, want)
	}
}
