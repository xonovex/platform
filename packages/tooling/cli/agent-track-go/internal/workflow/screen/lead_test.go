package screen

import (
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// sentenceOf is the values of a sentence as one text, with the URL of each
// link after its words.
func sentenceOf(values []Value) string {
	var out strings.Builder
	for _, v := range values {
		out.WriteString(v.Text)
		if v.URL != "" {
			out.WriteString("<" + v.URL + ">")
		}
	}
	return out.String()
}

// standingOf is the headline and the lead of the overview of the first
// bundle, with a bar between the two.
func standingOf(t *testing.T, s snapshot.Snapshot) string {
	t.Helper()
	head := build(t, s, "/").Head
	return sentenceOf(head.Headline) + " | " + sentenceOf(head.Lead)
}

// quiet is the order-refunds bundle with nothing left to do: nothing waits
// on the reader, every item is delivered, every package is closed out, and
// the close-out has no blocker and no criterion that is gated.
func quiet(t *testing.T) snapshot.Snapshot {
	t.Helper()
	s := refunds(t)
	v := s.Bundles[0].View
	v.Attention = nil
	for i := range v.Items {
		v.Items[i].State = snapshot.ItemDelivered
	}
	for i := range v.Packages {
		v.Packages[i].Next = next.Next{Step: next.Done}
	}
	closeOut := *v.Model.CloseOut
	closeOut.Blockers, closeOut.Criteria = nil, closeOut.Criteria[:1]
	v.Model.CloseOut = &closeOut
	return s
}

// with is the quiet bundle after a change to its view.
func with(t *testing.T, change func(v *snapshot.View)) snapshot.Snapshot {
	t.Helper()
	s := quiet(t)
	change(s.Bundles[0].View)
	return s
}

func TestTheOpeningSaysThatNothingNeedsTheReaderOnlyWhenNothingIsDueOrGated(t *testing.T) {
	s := quiet(t)
	if got, want := standingOf(t, s), progressSentence(s.Bundles[0].View.Phases)+" | Nothing needs you now."; got != want {
		t.Errorf("the opening is %q, want %q", got, want)
	}
	if page := build(t, s, "/"); page.Body.(Overview).Needs != nil {
		t.Errorf("the quiet overview lists %+v", page.Body.(Overview).Needs)
	}
	// A blocker that is work for a later change gates nothing, and neither
	// does a gated criterion that names no person.
	residue := with(t, func(v *snapshot.View) {
		closeOut := *v.Model.CloseOut
		closeOut.Blockers = []workflow.Blocker{{Name: "The report", Kind: workflow.BlockerResidue, Owner: "dana"}}
		closeOut.Criteria = []workflow.CloseOutCriterion{{Criterion: "s2", SuccessCriterion: "s2", Status: workflow.CriterionGated, Gate: "the release"}}
		v.Model.CloseOut = &closeOut
	})
	if got := standingOf(t, residue); !strings.HasSuffix(got, " | Nothing needs you now.") {
		t.Errorf("the opening of a close-out with residue is %q", got)
	}
	without := with(t, func(v *snapshot.View) { v.Model.CloseOut = nil })
	if got := standingOf(t, without); !strings.HasSuffix(got, " | Nothing needs you now.") {
		t.Errorf("the opening of a bundle without a close-out is %q", got)
	}
}

func TestTheHeadlineNamesTheActionThatIsDueInAnEarlyPhase(t *testing.T) {
	for want, change := range map[string]func(v *snapshot.View){
		"Next: research the change. | Skill: researching-change.": func(v *snapshot.View) {
			for i := range v.Phases {
				v.Phases[i].Status = snapshot.NotStarted
			}
		},
		"Next: write the plan. | Skill: writing-plan.": func(v *snapshot.View) { v.Model.Plan = nil },
		"Next: add success criteria to the plan</plan>. | Skill: revising-plan. Owner: dana and lee.": func(v *snapshot.View) {
			plan := *v.Model.Plan
			plan.SuccessCriteria, plan.Owners = nil, []string{"dana", "lee"}
			v.Model.Plan = &plan
		},
		"Next: add success criteria to the plan</plan>. | Skill: revising-plan.": func(v *snapshot.View) {
			plan := *v.Model.Plan
			plan.SuccessCriteria, plan.Owners = nil, nil
			v.Model.Plan = &plan
		},
		"Next: define the work items. | Skill: defining-work-items.": func(v *snapshot.View) { v.Packages = nil },
	} {
		if got := standingOf(t, with(t, change)); got != want {
			t.Errorf("the opening is %q, want %q", got, want)
		}
	}
}

func TestTheHeadlineNamesTheWorkItemsOfTheStateThatIsDue(t *testing.T) {
	if got, want := standingOf(t, labels(t)), "Next: prepare the delivery of 3 work items</work/>. | Skill: preparing-delivery. Owner: fulfilment."; got != want {
		t.Errorf("the opening of three items to deliver is %q, want %q", got, want)
	}
	// One item is named, and the state that is furthest in the workflow
	// comes before the others.
	if got, want := standingOf(t, loyalty(t)), "Next: prepare the delivery of Points API</work/points-api-r2xk>. | Skill: preparing-delivery. Owner: payments."; got != want {
		t.Errorf("the opening of one item to deliver is %q, want %q", got, want)
	}
	states := func(states ...snapshot.ItemState) func(v *snapshot.View) {
		return func(v *snapshot.View) {
			for i, state := range states {
				v.Items[i].State = state
			}
		}
	}
	for want, change := range map[string]func(v *snapshot.View){
		// No skill applies a delivery, and items of two teams have no one owner.
		"Next: apply the delivery of 2 work items</work/>. | ": func(v *snapshot.View) {
			states(snapshot.ItemToApply, snapshot.ItemToValidate, snapshot.ItemToApply)(v)
			for i := range v.Model.WorkItems {
				if v.Model.WorkItems[i].ID == v.Items[0].Work {
					v.Model.WorkItems[i].Team = "notifications"
				}
			}
		},
		"Next: validate Refund API</work/refund-api-k3ne>. | Skill: validating-work-item. Owner: payments.":                       states(snapshot.ItemToValidate, snapshot.ItemToImplement, snapshot.ItemToDefine),
		"Next: implement Refund email</work/refund-email-c5rt>. | Skill: implementing-work-item. Owner: payments.":                states(snapshot.ItemWaiting, snapshot.ItemToImplement, snapshot.ItemToDefine),
		"Next: define Refund ledger entry</work/refund-ledger-q7wd>. | Skill: defining-work-items. Owner: payments.":              states(snapshot.ItemWaiting, snapshot.ItemWaiting, snapshot.ItemToDefine),
		"Next: fix Refund ledger entry</work/refund-ledger-q7wd>. | Skill: implementing-work-item. Owner: payments.":              states(snapshot.ItemToApply, snapshot.ItemToDeliver, snapshot.ItemFailing),
		"Next: validate the work package Refund package</work/refund-bundle-p4kg>. | Skill: validating-work-package.":             func(v *snapshot.View) { v.Packages[0].Next = next.Next{Step: next.ValidatePackage} },
		"Next: define the work items of the work package Refund package</work/refund-bundle-p4kg>. | Skill: defining-work-items.": func(v *snapshot.View) { v.Packages[0].Next = next.Next{Step: next.DefineWork} },
		"Next: validate the work package. | Skill: validating-work-package.":                                                      func(v *snapshot.View) { v.Packages[1].Next = next.Next{Step: next.ValidatePackage} },
	} {
		if got := standingOf(t, with(t, change)); got != want {
			t.Errorf("the opening is %q, want %q", got, want)
		}
	}
}

func TestTheHeadlineNamesTheGateOfTheCloseOutAndTheLeadThePersonItWaitsOn(t *testing.T) {
	gated := []workflow.CloseOutCriterion{{Criterion: "s1", SuccessCriterion: "s1", Status: workflow.CriterionMet}, {Criterion: "s2", SuccessCriterion: "s2", Status: workflow.CriterionGated, Gate: "review", Owner: "dana"}}
	closeOut := func(blockers []workflow.Blocker, criteria []workflow.CloseOutCriterion) func(v *snapshot.View) {
		return func(v *snapshot.View) {
			c := *v.Model.CloseOut
			c.Blockers, c.Criteria = blockers, criteria
			v.Model.CloseOut = &c
		}
	}
	for want, change := range map[string]func(v *snapshot.View){
		"Next: review, a gate of the close-out</close-out#criterion-s2>. | Owner: dana.":         closeOut(nil, gated),
		"Next: criterion s2, a gate of the close-out</close-out#criterion-s2>. | Owner: dana.":   closeOut(nil, []workflow.CloseOutCriterion{{Criterion: "s2", SuccessCriterion: "s2", Status: workflow.CriterionGated, Owner: "dana"}}),
		"Next: The review, a human gate of the close-out</close-out#blockers>. | Owner: dana.":   closeOut([]workflow.Blocker{{Name: "The report", Kind: workflow.BlockerResidue}, {Name: "The review", Kind: workflow.BlockerHumanGate, Owner: "dana"}}, gated),
		"Next: The shape of the ledger, a design gate of the close-out</close-out#blockers>. | ": closeOut([]workflow.Blocker{{Name: "The shape of the ledger", Kind: workflow.BlockerDesignGate}}, nil),
	} {
		if got := standingOf(t, with(t, change)); got != want {
			t.Errorf("the opening is %q, want %q", got, want)
		}
	}
}

func TestTheHeadlineNamesTheFirstGroupOfThePanelSoTheTwoNeverDisagree(t *testing.T) {
	// A failing item is a failing criterion of the panel.
	if got, want := standingOf(t, credit(t)), "Next: fix 1 failing criterion. | Skill: implementing-work-item. Owner: payments."; got != want {
		t.Errorf("the opening of a failing item is %q, want %q", got, want)
	}
	for _, s := range []snapshot.Snapshot{refunds(t), credit(t), labels(t), loyalty(t), quiet(t), decisions(t, 9)} {
		page := build(t, s, "/")
		opening, groups := standingOf(t, s), page.Body.(Overview).Needs
		if len(groups) == 0 {
			continue
		}
		first := "Next: " + strings.ToLower(groups[0].Heading[:1]) + groups[0].Heading[1:]
		if !strings.HasPrefix(opening, first+". | ") || strings.Contains(opening, "Nothing needs you") {
			t.Errorf("the opening is %q beside a panel that starts with %q", opening, groups[0].Heading)
		}
	}
	// The findings of the read have no skill and no owner.
	found := quiet(t)
	found.Bundles[0].Findings = []findings.Finding{{Level: findings.Warn, Code: "index", Path: "index.md", Message: "the index is stale"}}
	if got, want := standingOf(t, found), "Next: fix 1 finding of the bundle. | "; got != want {
		t.Errorf("the opening of a bundle with findings is %q", got)
	}
	// The decisions of two owners have no one owner.
	two := refunds(t)
	b := siteOf(two).bundles[0]
	var owners []string
	for _, a := range b.View.Attention {
		owners = append(owners, b.owner(a.Document))
	}
	if same(owners) != "" || same([]string{"dana", "dana"}) != "dana" {
		t.Errorf("the owners %v are one owner", owners)
	}
}

// The length counts characters, so a letter with an accent counts once.
func TestALongHeadlineSaysItsLengthSoThePageSetsItSmaller(t *testing.T) {
	if got := build(t, refunds(t), "/").Head.Length; got != Short {
		t.Errorf("the headline of order-refunds is %q", got)
	}
	sentence := func(n int) []Value {
		return []Value{text("Next: "), link(strings.Repeat("é", n-len("Next: .")), "/work/"), text(".")}
	}
	for n, want := range map[int]Length{longHeadline: Short, longHeadline + 1: Long, longestHeadline: Long, longestHeadline + 1: Longest} {
		if got := lengthOf(sentence(n)); got != want {
			t.Errorf("a headline of %d characters is %q, want %q", n, got, want)
		}
	}
}
