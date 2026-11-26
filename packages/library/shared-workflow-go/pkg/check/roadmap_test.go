package check_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// roadmap renders a roadmap whose changes start on line 5.
func roadmap(changes string) string {
	return "---\ntype: Workflow Roadmap\nschema: workflow/roadmap/1\nchanges:\n" + changes + "---\n"
}

func TestRoadmap(t *testing.T) {
	problem := func(line int, message string) findings.Finding {
		return report.Error(report.Relation, "roadmap.md", line, message)
	}
	tests := []struct {
		name    string
		text    string
		members []string
		want    []findings.Finding
	}{
		{
			name:    "every member is listed, every name resolves and nothing cycles",
			text:    roadmap("  - bundle: a\n    depends_on: []\n  - bundle: b\n    depends_on:\n      - a\n  - bundle: c\n    depends_on: [a, b]\n"),
			members: []string{"a", "b", "c"},
		},
		{
			name:    "a family without members and without changes",
			text:    "---\ntype: Workflow Roadmap\nschema: workflow/roadmap/1\nchanges: []\n---\n",
			members: nil,
		},
		{
			name:    "a member that is not listed, once for each member, on the changes",
			text:    roadmap("  - bundle: a\n    depends_on: []\n"),
			members: []string{"a", "b", "c"},
			want: []findings.Finding{
				problem(4, "member bundle is not listed in changes: b"),
				problem(4, "member bundle is not listed in changes: c"),
			},
		},
		{
			name:    "a bundle that is no member",
			text:    roadmap("  - bundle: a\n    depends_on: []\n  - bundle: ghost\n    depends_on: []\n"),
			members: []string{"a"},
			want:    []findings.Finding{problem(7, "bundle names no member bundle: ghost")},
		},
		{
			name:    "a depends_on name that is no member",
			text:    roadmap("  - bundle: a\n    depends_on:\n      - ghost\n"),
			members: []string{"a"},
			want:    []findings.Finding{problem(7, "depends_on names no member bundle: ghost")},
		},
		{
			name:    "a bundle that is listed twice, once for each extra entry",
			text:    roadmap("  - bundle: a\n    depends_on: []\n  - bundle: a\n    depends_on: []\n  - bundle: a\n    depends_on: []\n"),
			members: []string{"a"},
			want: []findings.Finding{
				problem(7, "bundle is listed twice: a"),
				problem(9, "bundle is listed twice: a"),
			},
		},
		{
			name:    "a change that depends on itself is no cycle",
			text:    roadmap("  - bundle: a\n    depends_on:\n      - a\n"),
			members: []string{"a"},
			want:    []findings.Finding{problem(7, "depends_on refers to the change itself: a")},
		},
		{
			name:    "a cycle is named once, in byte order, on the first entry of its first member",
			text:    roadmap("  - bundle: c\n    depends_on: [b]\n  - bundle: b\n    depends_on: [a]\n  - bundle: a\n    depends_on: [c]\n  - bundle: d\n    depends_on: [a]\n"),
			members: []string{"a", "b", "c", "d"},
			want:    []findings.Finding{problem(10, "depends_on forms a cycle: a, b, c")},
		},
		{
			name:    "two cycles are two findings",
			text:    roadmap("  - bundle: a\n    depends_on: [b]\n  - bundle: b\n    depends_on: [a]\n  - bundle: c\n    depends_on: [d]\n  - bundle: d\n    depends_on: [c]\n"),
			members: []string{"a", "b", "c", "d"},
			want: []findings.Finding{
				problem(6, "depends_on forms a cycle: a, b"),
				problem(10, "depends_on forms a cycle: c, d"),
			},
		},
		{
			name:    "duplicate entries merge their dependencies, and the duplicate is reported",
			text:    roadmap("  - bundle: a\n    depends_on: [b]\n  - bundle: b\n    depends_on: []\n  - bundle: b\n    depends_on: [a]\n"),
			members: []string{"a", "b"},
			want: []findings.Finding{
				problem(6, "depends_on forms a cycle: a, b"),
				problem(9, "bundle is listed twice: b"),
			},
		},
		{
			name:    "an entry that names a non-member takes no part in a cycle",
			text:    roadmap("  - bundle: a\n    depends_on: [b]\n  - bundle: b\n    depends_on: [ghost]\n  - bundle: ghost\n    depends_on: [a]\n"),
			members: []string{"a", "b"},
			want: []findings.Finding{
				problem(8, "depends_on names no member bundle: ghost"),
				problem(9, "bundle names no member bundle: ghost"),
			},
		},
		{
			name:    "a dependency on a member without an entry takes no part in a cycle",
			text:    roadmap("  - bundle: a\n    depends_on: [b]\n"),
			members: []string{"a", "b"},
			want:    []findings.Finding{problem(4, "member bundle is not listed in changes: b")},
		},
		{
			name:    "an entry without a usable bundle still checks its dependencies",
			text:    roadmap("  - bundle: 5\n    depends_on: [ghost, a]\n  - depends_on: [ghost]\n"),
			members: []string{"a"},
			want: []findings.Finding{
				problem(4, "member bundle is not listed in changes: a"),
				problem(6, "depends_on names no member bundle: ghost"),
				problem(7, "depends_on names no member bundle: ghost"),
			},
		},
		{
			name:    "entries and lists that are malformed are left to the schema",
			text:    roadmap("  - bundle: a\n    depends_on: a\n  - just text\n  - bundle: b\n    depends_on: [5, a]\n"),
			members: []string{"a", "b"},
		},
		{
			name:    "changes that is no list has no family finding",
			text:    "---\ntype: Workflow Roadmap\nschema: workflow/roadmap/1\nchanges: a\n---\n",
			members: []string{"a"},
		},
		{
			name:    "changes that is missing has no family finding",
			text:    "---\ntype: Workflow Roadmap\nschema: workflow/roadmap/1\n---\n",
			members: []string{"a"},
		},
		{
			name:    "a roadmap without frontmatter has no family finding",
			text:    "no frontmatter\n",
			members: []string{"a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := report.Sort(check.Roadmap(load(map[string]string{"roadmap.md": tt.text}).Concepts["roadmap"], tt.members))
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			compare(t, got, tt.want)
		})
	}
}
