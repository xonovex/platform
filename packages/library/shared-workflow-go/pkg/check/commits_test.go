package check_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

const (
	commits = "deliveries/w-aaaa/commit-messages"
	rename  = commits + "/rename-aaaa"
	move    = commits + "/move-aaaa"
	ship    = commits + "/ship-aaaa"
)

// commitMessage returns a commit message of work/w-aaaa whose work key is on
// line 3 and whose other lines start on line 4.
func commitMessage(lines string) string {
	return "---\ntype: Workflow Commit Message\nwork: work/w-aaaa\n" + lines + "---\n"
}

func TestCommitOrder(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"one message without follows and paths", map[string]string{
			ship + ".md": commitMessage(""),
		}, nil},
		{"two ordered messages", map[string]string{
			rename + ".md": commitMessage("paths: [src/old.ts, src/new.ts]\n"),
			ship + ".md":   commitMessage("follows: " + rename + "\n"),
		}, nil},
		{"two first messages", map[string]string{
			rename + ".md": commitMessage("paths: [src/new.ts]\n"),
			ship + ".md":   commitMessage(""),
		}, []findings.Finding{relation(ship+".md", 2, "follows is missing, but "+rename+" already applies first")}},
		{"two messages that follow one", map[string]string{
			rename + ".md": commitMessage("paths: [src/new.ts]\n"),
			move + ".md":   commitMessage("follows: " + rename + "\n"),
			ship + ".md":   commitMessage("follows: " + rename + "\n"),
		}, []findings.Finding{relation(ship+".md", 4, "follows "+rename+", which "+move+" already follows")}},
		{"a cycle", map[string]string{
			rename + ".md": commitMessage("follows: " + ship + "\n"),
			ship + ".md":   commitMessage("follows: " + rename + "\n"),
		}, []findings.Finding{
			relation(rename+".md", 4, "every commit message in "+commits+" names follows, so none applies first"),
			relation(rename+".md", 4, "follows forms a cycle: "+rename+", "+ship),
		}},
		{"a follows of another delivery and of another type", map[string]string{
			"deliveries/v-aaaa/commit-messages/ship-aaaa.md": "---\ntype: Workflow Commit Message\nwork: work/v-aaaa\n---\n",
			ship + ".md":                        commitMessage("follows: deliveries/v-aaaa/commit-messages/ship-aaaa\n"),
			rename + ".md":                      commitMessage("follows: deliveries/w-aaaa/pull-request\n"),
			"deliveries/w-aaaa/pull-request.md": "---\ntype: Workflow Pull Request Description\n---\n",
		}, []findings.Finding{
			relation(rename+".md", 4, "follows does not resolve to a Workflow Commit Message: deliveries/w-aaaa/pull-request"),
			relation(ship+".md", 4, "follows names a commit message of another delivery: deliveries/v-aaaa/commit-messages/ship-aaaa"),
			relation(rename+".md", 4, "every commit message in "+commits+" names follows, so none applies first"),
		}},
		{"a follows that names no file or this file", map[string]string{
			rename + ".md": commitMessage("paths: [src/new.ts]\n"),
			move + ".md":   commitMessage("follows: " + commits + "/gone-aaaa\n"),
			ship + ".md":   commitMessage("follows: " + ship + "\n"),
		}, []findings.Finding{relation(ship+".md", 4, "follows refers to this file itself")}},
		{"paths missing before the last and set on the last", map[string]string{
			rename + ".md": commitMessage(""),
			move + ".md":   commitMessage("follows: " + rename + "\npaths: [src/a.ts, 7]\n"),
			ship + ".md":   commitMessage("follows: " + move + "\npaths: [src/a.ts]\n"),
		}, []findings.Finding{
			relation(rename+".md", 2, "paths is missing; each commit message except the last names the paths of its commit"),
			relation(ship+".md", 5, "paths is set on the last commit message, which commits the rest of the worktree"),
		}},
		{"a path in two commits", map[string]string{
			rename + ".md": commitMessage("paths: [src/a.ts]\n"),
			move + ".md":   commitMessage("follows: " + rename + "\npaths:\n  - src/b.ts\n  - src/a.ts\n"),
			ship + ".md":   commitMessage("follows: " + move + "\n"),
		}, []findings.Finding{relation(move+".md", 7, "path src/a.ts is already in the commit of "+rename)}},
		{"work of another directory", map[string]string{
			ship + ".md": "---\ntype: Workflow Commit Message\nwork: work/v-aaaa\n---\n",
		}, []findings.Finding{relation(ship+".md", 3, "work must name work/w-aaaa, the work item of its delivery directory: work/v-aaaa")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, report.Sort(check.Relations(load(tt.files))), report.Sort(tt.want))
		})
	}
}
