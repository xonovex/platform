package pages

import (
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
)

// checkView is the last tree check of a work item: what it found, when, the
// facts behind it, and the link that checks the item again.
type checkView struct {
	State  value
	At     value
	Facts  []fact
	Action string
	Label  string
}

// item is the current work item with the concept ID.
func (b *bundle) item(id workflow.ConceptID) (snapshot.Item, bool) {
	for _, item := range b.View.Items {
		if item.Work == id {
			return item, true
		}
	}
	return snapshot.Item{}, false
}

// check shows the last tree check of the item. A hashed worktree shows
// whether its hash matches the verdict, since that is what the check
// decides; every other state names what the check found instead of a hash.
func (s site) check(b *bundle, item snapshot.Item, back string) checkView {
	c := item.Check
	view := checkView{At: text("never"), Action: b.checkURL(item.Work, back), Label: "Check the work of this item now"}
	if !c.At.IsZero() {
		view.At = instant(c.At, s.snapshot.At)
	}
	switch c.State {
	case treecheck.Hashed:
		view.State = freshness(item.Proof.Freshness)
	case treecheck.Delivered:
		view.State = word("delivered in a commit", positive)
	case treecheck.Elsewhere:
		view.State = word("worktree elsewhere", attention)
	case treecheck.NotProvable:
		view.State = word("not provable", attention)
	case treecheck.NotCheckable:
		view.State = freshness(progress.NotCheckable)
	default:
		view.State = freshness(progress.NotChecked)
	}
	add := func(label, v string) {
		if v != "" {
			view.Facts = append(view.Facts, fact{Label: label, Values: []value{code(v)}})
		}
	}
	add("Hash", c.Current.Hash)
	add("Revision", c.Revision)
	add("Worktree", c.Path)
	if c.Reason != "" {
		view.Facts = append(view.Facts, fact{Label: "Reason", Values: []value{text(c.Reason)}})
	}
	return view
}
