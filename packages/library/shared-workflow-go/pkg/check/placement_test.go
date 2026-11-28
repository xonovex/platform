package check_test

import (
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

const (
	slugSuffixRule = "<slug>-<suffix>: a lowercase kebab-case slug of at most 48 characters, a hyphen and 4 characters from a-z and 2-7"
	suffixRule     = "<suffix>: 4 characters from a-z and 2-7"
)

func TestPlacement(t *testing.T) {
	longest := strings.Repeat("a", 48)
	tests := []struct {
		kind string
		path string
		want string
	}{
		{"Workflow Plan", "plan.md", ""},
		{"Workflow Plan", "work/plan.md", "a Workflow Plan belongs at plan.md"},
		{"Workflow Plan", "other.md", "a Workflow Plan belongs at plan.md"},
		{"Workflow Close-out Record", "close-out.md", ""},
		{"Workflow Close-out Record", "closeout.md", "a Workflow Close-out Record belongs at close-out.md"},
		{"Workflow Research", "research/topic-2bz7.md", ""},
		{"Workflow Research", "research/" + longest + "-abcd.md", ""},
		{"Workflow Research", "research/" + longest + "a-abcd.md", "file name " + longest + "a-abcd.md does not match " + slugSuffixRule},
		{"Workflow Research", "research/Topic-abcd.md", "file name Topic-abcd.md does not match " + slugSuffixRule},
		{"Workflow Research", "research/topic--x-abcd.md", "file name topic--x-abcd.md does not match " + slugSuffixRule},
		{"Workflow Research", "research/topic-ab1d.md", "file name topic-ab1d.md does not match " + slugSuffixRule},
		{"Workflow Research", "research/x/topic-abcd.md", "a Workflow Research belongs at research/"},
		{"Workflow Decision", "decisions/choice-abcd.md", ""},
		{"Workflow Decision", "decision/choice-abcd.md", "a Workflow Decision belongs at decisions/"},
		{"Workflow Critique", "critiques/review-abcd.md", ""},
		{"Workflow Work Item", "work/item-abcd.md", ""},
		{"Workflow Work Item", "work/item.md", "file name item.md does not match " + slugSuffixRule},
		{"Workflow Verdict", "verdicts/item-abcd.md", ""},
		{"Workflow Log Entry", "log/2026-01-31-recording-handoff-abcd.md", ""},
		{"Workflow Log Entry", "log/2026-02-30-recording-handoff-abcd.md", "file name 2026-02-30-recording-handoff-abcd.md does not match <YYYY-MM-DD>-<skill>-<suffix>"},
		{"Workflow Log Entry", "log/2026-01-31-Skill-abcd.md", "file name 2026-01-31-Skill-abcd.md does not match <YYYY-MM-DD>-<skill>-<suffix>"},
		{"Workflow Log Entry", "log/entry-abcd.md", "file name entry-abcd.md does not match <YYYY-MM-DD>-<skill>-<suffix>"},
		{"Workflow Implementation Notes", "implementation/item-abcd/notes.md", ""},
		{"Workflow Implementation Notes", "implementation/item-abcd/other.md", "a Workflow Implementation Notes belongs at implementation/<work-id>/notes.md"},
		{"Workflow Implementation Notes", "implementation/item/notes.md", "work item directory item does not match " + slugSuffixRule},
		{"Workflow Implementation Notes", "implementation/notes.md", "a Workflow Implementation Notes belongs at implementation/<work-id>/notes.md"},
		{"Workflow Commit Message", "deliveries/item-abcd/commit-messages/ship-abcd.md", ""},
		{"Workflow Commit Message", "deliveries/item-abcd/commit-message.md", "a Workflow Commit Message belongs at deliveries/<work-id>/commit-messages/"},
		{"Workflow Commit Message", "deliveries/item-abcd/commit-messages/abcd.md", "file name abcd.md does not match " + slugSuffixRule},
		{"Workflow Pull Request Description", "deliveries/item-abcd/pull-request.md", ""},
		{"Workflow Inline Comment", "deliveries/item-abcd/comments/abcd.md", ""},
		{"Workflow Inline Comment", "deliveries/item-abcd/comments/abcde.md", "file name abcde.md does not match " + suffixRule},
		{"Workflow Inline Comment", "deliveries/Item-abcd/comments/abcd.md", "work item directory Item-abcd does not match " + slugSuffixRule},
		{"Workflow Inline Comment", "deliveries/item-abcd/abcd.md", "a Workflow Inline Comment belongs at deliveries/<work-id>/comments/"},
		{"Workflow Thing", "anywhere/at-all.md", ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			files := map[string]string{tt.path: "---\ntitle: t\ntype: " + tt.kind + "\n---\n"}
			var want []findings.Finding
			if tt.want != "" {
				want = []findings.Finding{report.Error(report.Placement, tt.path, 3, tt.want)}
			}
			compare(t, check.Relations(load(files)), want)
		})
	}
}
