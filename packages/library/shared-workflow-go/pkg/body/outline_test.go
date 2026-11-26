package body_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
)

func TestOutline(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		want     []body.Heading
	}{
		{"every level", "# One\n## Two\n### Three\n#### Four\n##### Five\n###### Six\n", []body.Heading{
			{1, "One", 1}, {2, "Two", 2}, {3, "Three", 3}, {4, "Four", 4}, {5, "Five", 5}, {6, "Six", 6},
		}},
		{"closing hashes and white space", "#   Spaced   ##  \n## Kept# \n# C# language\n", []body.Heading{
			{1, "Spaced", 1}, {2, "Kept#", 2}, {1, "C# language", 3},
		}},
		{"an empty heading", "#\n## ##\n", []body.Heading{{1, "", 1}, {2, "", 2}}},
		{"indentation up to three spaces", "   # Indented\n    # Code\n", []body.Heading{{1, "Indented", 1}}},
		{"no heading", "#hashtag\n####### Seven\nText # not\n", nil},
		{"a code span is kept", "## The `kind` key\n", []body.Heading{{2, "The `kind` key", 1}}},
		{"fenced code", "```\n# Not\n```\n~~~~\n# Not\n~~~\n# Not\n~~~~\n# After\n", []body.Heading{{1, "After", 9}}},
		{"a comment block", "<!-- generated:begin -->\n## Decisions\n<!--\n# Hidden\n-->\n# Shown\n", []body.Heading{
			{2, "Decisions", 2}, {1, "Shown", 6},
		}},
		{"a fence inside a comment block", "<!--\n```\n-->\n# Shown\n", []body.Heading{{1, "Shown", 4}}},
		{"a comment inside a fence", "```\n<!--\n```\n# Shown\n", []body.Heading{{1, "Shown", 4}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := body.Outline(tt.markdown); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("outline\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestProseLines(t *testing.T) {
	got := body.ProseLines("A `é` b\n```\ncode\n```\n~~~\n```\n~~~\nC")
	want := []string{"A     b", "", "", "", "", "", "", "C"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("prose %q, want %q", got, want)
	}
}
