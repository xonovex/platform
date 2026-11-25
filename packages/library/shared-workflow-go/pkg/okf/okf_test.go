package okf_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// failing is a decoder that returns one fixed error.
type failing struct{ err error }

func (f failing) Decode(string, int) (frontmatter.Document, error) {
	return frontmatter.Document{}, f.err
}

func TestSplit(t *testing.T) {
	tests := []struct {
		name string
		text string
		want okf.Block
	}{
		{"no fence", "# Title\n", okf.Block{Kind: okf.Absent}},
		{"empty text", "", okf.Block{Kind: okf.Absent}},
		{"unclosed", "---\ntype: x\n", okf.Block{Kind: okf.Unclosed}},
		{"present", "---\ntype: x\nid: y\n---\nbody\nmore", okf.Block{Kind: okf.Present, YAML: "type: x\nid: y\n", FirstLine: 2, Body: "body\nmore", BodyLine: 5}},
		{"empty block", "---\n---\n", okf.Block{Kind: okf.Present, FirstLine: 2, Body: "", BodyLine: 3}},
		{"byte order mark, carriage returns and trailing space", "\ufeff--- \r\ntype: x\r---\t\r\nbody", okf.Block{Kind: okf.Present, YAML: "type: x\n", FirstLine: 2, Body: "body", BodyLine: 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := okf.Split(tt.text); got != tt.want {
				t.Errorf("Split(%q) = %+v, want %+v", tt.text, got, tt.want)
			}
		})
	}
}

func TestRead(t *testing.T) {
	tests := []struct {
		name      string
		file      okf.File
		decoder   frontmatter.Decoder
		directory string
		fileName  string
		id        string
		reserved  bool
		data      map[string]any
		value     any
		problem   *frontmatter.SyntaxError
		body      string
		bodyLine  int
	}{
		{
			name: "concept in a directory", file: okf.File{Path: "work/a.md", Text: "---\ntype: T\n---\nbody"},
			decoder: goyaml.New(), directory: "work", fileName: "a.md", id: "work/a",
			data: map[string]any{"type": "T"}, value: map[string]any{"type": "T"}, body: "body", bodyLine: 4,
		},
		{
			name: "reserved file at the root without frontmatter", file: okf.File{Path: "index.md", Text: "# A\r\n* b"},
			decoder: goyaml.New(), fileName: "index.md", id: "index", reserved: true, body: "# A\n* b", bodyLine: 1,
		},
		{
			name: "log is reserved", file: okf.File{Path: "d/log.md", Text: "---\n"},
			decoder: goyaml.New(), directory: "d", fileName: "log.md", id: "d/log", reserved: true, body: "---\n", bodyLine: 1,
		},
		{
			name: "frontmatter that is not a mapping", file: okf.File{Path: "a.md", Text: "---\n- x\n---\n"},
			decoder: goyaml.New(), fileName: "a.md", id: "a", value: []any{"x"}, body: "", bodyLine: 4,
		},
		{
			name: "syntax error of the decoder", file: okf.File{Path: "a.md", Text: "---\na: 1\na: 2\n---\nb"},
			decoder: goyaml.New(), fileName: "a.md", id: "a", problem: &frontmatter.SyntaxError{Line: 3, Message: `duplicate key "a"`}, body: "b", bodyLine: 5,
		},
		{
			name: "other error of the decoder", file: okf.File{Path: "a.md", Text: "---\na: 1\n---\nb"},
			decoder: failing{errors.New("broken")}, fileName: "a.md", id: "a", problem: &frontmatter.SyntaxError{Line: 2, Message: "broken"}, body: "b", bodyLine: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := okf.Read(tt.file, tt.decoder)
			if d.Path != tt.file.Path || d.ID != tt.id || d.Directory != tt.directory || d.Name != tt.fileName || d.Reserved != tt.reserved {
				t.Errorf("identity = %q %q %q %q %v", d.Path, d.ID, d.Directory, d.Name, d.Reserved)
			}
			if !reflect.DeepEqual(d.Data, tt.data) || !reflect.DeepEqual(d.Value, tt.value) {
				t.Errorf("data = %#v, value = %#v", d.Data, d.Value)
			}
			if !reflect.DeepEqual(d.Problem, tt.problem) {
				t.Errorf("problem = %#v, want %#v", d.Problem, tt.problem)
			}
			if d.Body != tt.body || d.BodyLine != tt.bodyLine {
				t.Errorf("body = %q at %d, want %q at %d", d.Body, d.BodyLine, tt.body, tt.bodyLine)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	source := okf.Source{
		Files: []okf.File{
			{Path: "work/b.md", Text: "---\ntype: B\n---\n"},
			{Path: "plan.md", Text: "---\ntype: P\n---\n"},
			{Path: "index.md", Text: "# I\n"},
			{Path: "work/a/x.md", Text: "---\ntype: X\n---\n"},
			{Path: "Z.md", Text: "---\ntype: Z\n---\n"},
		},
		Directories: []string{"empty"},
		Links:       []string{"links/deep/l.md"},
	}
	b := okf.Load(source, goyaml.New())
	wantDirectories := []string{"", "empty", "links", "links/deep", "work", "work/a"}
	if !reflect.DeepEqual(b.Directories, wantDirectories) {
		t.Errorf("Directories = %q, want %q", b.Directories, wantDirectories)
	}
	var paths []string
	for _, d := range b.Documents {
		paths = append(paths, d.Path)
	}
	wantPaths := []string{"Z.md", "index.md", "plan.md", "work/a/x.md", "work/b.md"}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Errorf("Documents = %q, want %q", paths, wantPaths)
	}
	if !reflect.DeepEqual(b.SortedIDs(), []string{"Z", "plan", "work/a/x", "work/b"}) {
		t.Errorf("SortedIDs = %q", b.SortedIDs())
	}
	if _, ok := b.Concepts["index"]; ok {
		t.Error("a reserved file is a concept")
	}
	want := []findings.Finding{report.Warning(report.OKF, "links/deep/l.md", 1, "symbolic link is not followed")}
	if !reflect.DeepEqual(b.Findings, want) {
		t.Errorf("Findings = %v, want %v", b.Findings, want)
	}
	if source.Files[0].Path != "work/b.md" {
		t.Error("Load reordered the files of its source")
	}
}

func TestSortedIDsUseUTF16Order(t *testing.T) {
	b := okf.Bundle{Concepts: map[string]okf.Document{"\U0001F600": {}, "\uff21": {}, "a": {}}}
	want := []string{"a", "\U0001F600", "\uff21"}
	if got := b.SortedIDs(); !reflect.DeepEqual(got, want) {
		t.Errorf("SortedIDs = %q, want %q", got, want)
	}
}

func TestLineOf(t *testing.T) {
	d := okf.Document{Lines: map[string]int{"": 2, "/a": 3, "/a/0": 4}}
	tests := []struct {
		pointer string
		want    int
	}{
		{"/a/0", 4},
		{"/a/1/id", 3},
		{"/b", 2},
		{"", 2},
	}
	for _, tt := range tests {
		if got := d.LineOf(tt.pointer); got != tt.want {
			t.Errorf("LineOf(%q) = %d, want %d", tt.pointer, got, tt.want)
		}
	}
	if got := (okf.Document{}).LineOf("/a/b"); got != 1 {
		t.Errorf("LineOf without lines = %d, want 1", got)
	}
}

func TestType(t *testing.T) {
	tests := []struct {
		data map[string]any
		want string
	}{
		{map[string]any{"type": " Workflow Plan\u3000"}, "Workflow Plan"},
		{map[string]any{"type": 5.0}, ""},
		{map[string]any{}, ""},
		{nil, ""},
	}
	for _, tt := range tests {
		if got := (okf.Document{Data: tt.data}).Type(); got != tt.want {
			t.Errorf("Type(%v) = %q, want %q", tt.data, got, tt.want)
		}
	}
}
