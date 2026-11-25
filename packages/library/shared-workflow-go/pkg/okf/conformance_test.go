package okf_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// rootIndex is a root index.md that conforms, so a test of another file sees
// only the findings of that file.
const rootIndex = "---\nokf_version: \"0.2\"\n---\n# Index\n\n* [Plan](plan.md) - the plan\n- [A \\] b](work/a.md)\n"

func fail(path string, line int, message string) findings.Finding {
	return report.Error(report.OKF, path, line, message)
}

func conformance(files ...okf.File) []findings.Finding {
	return okf.Conformance(okf.Load(okf.Source{Files: files}, goyaml.New()))
}

func TestConformanceOfConcepts(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []findings.Finding
	}{
		{"conforming", "---\ntype: Note\n---\nbody", nil},
		{"no frontmatter", "# Title\n", []findings.Finding{fail("a.md", 1, "no frontmatter: a concept document starts with a --- line")}},
		{"unclosed", "---\ntype: Note\n", []findings.Finding{fail("a.md", 1, "frontmatter is not closed by a --- line")}},
		{"syntax error", "---\ntype: Note\ntype: Other\n---\n", []findings.Finding{report.Error(report.Frontmatter, "a.md", 3, `duplicate key "type"`)}},
		{"sequence", "---\n- Note\n---\n", []findings.Finding{fail("a.md", 1, "frontmatter must be a YAML mapping")}},
		{"empty frontmatter", "---\n---\n", []findings.Finding{fail("a.md", 1, "frontmatter must be a YAML mapping")}},
		{"no type", "---\ntitle: x\n---\n", []findings.Finding{fail("a.md", 1, "frontmatter has no type")}},
		{"null type", "---\ntitle: x\ntype: null\n---\n", []findings.Finding{fail("a.md", 1, "frontmatter has no type")}},
		{"type that is not a string", "---\ntitle: x\ntype: 5\n---\n", []findings.Finding{fail("a.md", 3, "type must be a string")}},
		{"blank type", "---\ntitle: x\ntype: \"\u00a0 \"\n---\n", []findings.Finding{fail("a.md", 3, "type must not be empty")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conformance(okf.File{Path: "index.md", Text: rootIndex}, okf.File{Path: "a.md", Text: tt.text})
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Conformance =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestConformanceOfReservedFrontmatter(t *testing.T) {
	const index = "\n# Index\n"
	tests := []struct {
		name string
		path string
		text string
		want []findings.Finding
	}{
		{"root index with okf_version", "index.md", rootIndex, nil},
		{"index without frontmatter", "d/index.md", "# Index\n", nil},
		{"unclosed", "index.md", "---\nokf_version: \"0.2\"\n", []findings.Finding{fail("index.md", 1, "frontmatter is not closed by a --- line")}},
		{"syntax error", "log.md", "---\na: [\n---\n", []findings.Finding{report.Error(report.Frontmatter, "log.md", 2, "did not find expected node content")}},
		{"typed index", "d/index.md", "---\ntitle: x\ntype: Note\n---" + index, []findings.Finding{fail("d/index.md", 3, "index.md is a reserved file name and cannot be a concept document")}},
		{"typed log", "log.md", "---\ntype: Note\n---\n# Log\n", []findings.Finding{fail("log.md", 2, "log.md is a reserved file name and cannot be a concept document")}},
		{"index below the root", "d/index.md", "---\nokf_version: \"0.2\"\n---" + index, []findings.Finding{fail("d/index.md", 1, "only the bundle root index.md has frontmatter, d/index.md has none")}},
		{"log with frontmatter", "log.md", "---\nokf_version: \"0.2\"\n---\n# Log\n", []findings.Finding{fail("log.md", 1, "only the bundle root index.md has frontmatter, log.md has none")}},
		{"root index with a sequence", "index.md", "---\n- a\n---" + index, []findings.Finding{fail("index.md", 1, `the root index.md frontmatter holds only okf_version: "0.2"`)}},
		{"root index with empty frontmatter", "index.md", "---\n---" + index, []findings.Finding{fail("index.md", 1, `the root index.md frontmatter holds only okf_version: "0.2"`)}},
		{
			"root index with other keys and a number", "index.md", "---\nokf_version: 0.2\ntitle: x\n\"a/b\": y\n---" + index,
			[]findings.Finding{
				fail("index.md", 4, "the root index.md frontmatter holds only okf_version, not a/b"),
				fail("index.md", 2, `okf_version is a quoted string such as "0.2"`),
				fail("index.md", 3, "the root index.md frontmatter holds only okf_version, not title"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conformance(okf.File{Path: tt.path, Text: tt.text})
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Conformance =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestConformanceOfIndexStructure(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []findings.Finding
	}{
		{"headings and entries", "# A\n\n## B\n* [x](x.md)\n- [y](https://e.org/y) - why\n", nil},
		{"no heading", "", []findings.Finding{fail("index.md", 1, "an index needs a # heading")}},
		{
			"entry before a heading", "* [x](x.md)\n# A\n",
			[]findings.Finding{fail("index.md", 1, "an index entry must follow a # heading")},
		},
		{
			"lines that are neither", "#A\n# A\n* [x](a b)\n* [x](x.md) -\n* [x](x.md) - \n  * [x](x.md)\ntext\n",
			[]findings.Finding{
				fail("index.md", 1, "an index line is a # heading or an entry * [Title](url) - description"),
				fail("index.md", 3, "an index line is a # heading or an entry * [Title](url) - description"),
				fail("index.md", 4, "an index line is a # heading or an entry * [Title](url) - description"),
				fail("index.md", 5, "an index line is a # heading or an entry * [Title](url) - description"),
				fail("index.md", 6, "an index line is a # heading or an entry * [Title](url) - description"),
				fail("index.md", 7, "an index line is a # heading or an entry * [Title](url) - description"),
			},
		},
		{
			"body lines after frontmatter", "---\nokf_version: \"0.2\"\n---\nloose\n",
			[]findings.Finding{
				fail("index.md", 4, "an index line is a # heading or an entry * [Title](url) - description"),
				fail("index.md", 4, "an index needs a # heading"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conformance(okf.File{Path: "index.md", Text: tt.text})
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Conformance =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestConformanceOfLogStructure(t *testing.T) {
	const title = "a log starts with a # heading: # Directory Update Log"
	tests := []struct {
		name string
		text string
		want []findings.Finding
	}{
		{"conforming", "\n# Directory Update Log\n\n## 2026-02-01\n* b\n## 2026-01-31\n- a\n", nil},
		{"empty", "", []findings.Finding{fail("log.md", 1, title)}},
		{"empty after frontmatter", "---\n---\n\n", []findings.Finding{
			fail("log.md", 1, "only the bundle root index.md has frontmatter, log.md has none"),
			fail("log.md", 3, title),
		}},
		{
			"entry instead of a title", "* a\n",
			[]findings.Finding{fail("log.md", 1, title), fail("log.md", 1, "a log entry must follow a ## YYYY-MM-DD heading")},
		},
		{
			"date instead of a title", "## 2026-01-01\n* a\n",
			[]findings.Finding{fail("log.md", 1, title)},
		},
		{
			"bad dates and order", "# Log\n## 2026-02-30\n## 2026-01-01\n## 2026-01-01\n## 2026-03-01\n## today \n",
			[]findings.Finding{
				fail("log.md", 2, "date heading 2026-02-30 is not a YYYY-MM-DD date"),
				fail("log.md", 4, "date headings run newest first, but 2026-01-01 follows 2026-01-01"),
				fail("log.md", 5, "date headings run newest first, but 2026-03-01 follows 2026-01-01"),
				fail("log.md", 6, "a log line is a ## YYYY-MM-DD heading or an entry starting with *"),
			},
		},
		{
			"lines that are neither", "# Log\ntext\n*a\n",
			[]findings.Finding{
				fail("log.md", 2, "a log line is a ## YYYY-MM-DD heading or an entry starting with *"),
				fail("log.md", 3, "a log line is a ## YYYY-MM-DD heading or an entry starting with *"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conformance(okf.File{Path: "log.md", Text: tt.text})
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Conformance =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestConformanceKeepsTheFindingsOfLoading(t *testing.T) {
	source := okf.Source{Files: []okf.File{{Path: "a.md", Text: "---\ntype: Note\n---\n"}}, Links: []string{"b.md"}}
	got := okf.Conformance(okf.Load(source, goyaml.New()))
	want := []findings.Finding{report.Warning(report.OKF, "b.md", 1, "symbolic link is not followed")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Conformance = %v, want %v", got, want)
	}
}

func TestConformanceReportsAnErrorOfTheDecoderAsSyntax(t *testing.T) {
	b := okf.Load(okf.Source{Files: []okf.File{{Path: "a.md", Text: "---\ntype: Note\n---\n"}}}, failing{errors.New("broken")})
	want := []findings.Finding{report.Error(report.Frontmatter, "a.md", 2, "broken")}
	if got := okf.Conformance(b); !reflect.DeepEqual(got, want) {
		t.Errorf("Conformance = %v, want %v", got, want)
	}
}
