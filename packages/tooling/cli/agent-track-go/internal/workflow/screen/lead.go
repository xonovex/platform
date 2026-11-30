package screen

import (
	"cmp"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// action is the next action of a change: its words, which start in lower
// case and end without a full stop, the skill that takes it, the person or
// team that owns it and the phase in which it waits. The skill and the owner
// are empty when the bundle names none, and the phase is empty for the
// findings of the read, which belong to no phase. failing marks the fix of
// what fails.
type action struct {
	words   []Value
	skill   string
	owner   string
	phase   snapshot.PhaseName
	failing bool
}

// dueStates are the states of a work item that ask for an action, in the
// order in which the overview looks for them: a failing item, then the state
// that is furthest in the workflow. Each has the verb of its action, the step
// whose skill takes it and the phase in which the action waits.
var dueStates = []struct {
	state snapshot.ItemState
	verb  string
	step  next.Step
	phase snapshot.PhaseName
}{
	{snapshot.ItemFailing, "fix", next.ImplementWork, snapshot.Validation},
	{snapshot.ItemToApply, "apply the delivery of", next.ApplyDelivery, snapshot.Delivery},
	{snapshot.ItemToDeliver, "prepare the delivery of", next.PrepareDelivery, snapshot.Delivery},
	{snapshot.ItemToValidate, "validate", next.ValidateWork, snapshot.Validation},
	{snapshot.ItemToImplement, "implement", next.ImplementWork, snapshot.Work},
	{snapshot.ItemToDefine, "define", next.DefineWork, snapshot.Work},
}

// packageVerbs are the steps of a work package that ask for an action, each
// with its verb and the phase in which the action waits.
var packageVerbs = map[next.Step]struct {
	verb  string
	phase snapshot.PhaseName
}{
	next.DefineWork:      {"define the work items of", snapshot.Work},
	next.ValidatePackage: {"validate", snapshot.CloseOut},
}

// standing is the two lines that open the overview. The headline is the next
// action of the change, or the progress of the phases when no action is due.
// The lead names the skill that takes the action and who owns it, or says
// that nothing needs the reader, which it says only when no action is due.
func (b *bundle) standing(a action, due bool) (headline, lead []Value) {
	if !due {
		return one(text(progressSentence(b.View.Phases))), one(text(needSentence(0)))
	}
	headline = append(append(one(text("Next: ")), a.words...), text("."))
	if a.skill != "" {
		lead = append(lead, text("Skill: "), code(a.skill), text("."))
	}
	if a.owner != "" {
		if len(lead) > 0 {
			lead = append(lead, text(" "))
		}
		lead = append(lead, text("Owner: "+a.owner+"."))
	}
	return headline, lead
}

// due is the next action of a change, and false when no action is due. The
// first group of the "needs you" panel comes first with the owner of its
// entries, so the headline and the panel name the same action. Then come the
// first step of a change, the plan, the work items by state, the work
// packages and the gates of the close-out.
func (b *bundle) due(groups []NeedGroup, owner string) (action, bool) {
	v := b.View
	m := v.Model
	switch {
	case len(groups) > 0:
		first := groups[0]
		return action{words: one(text(strings.ToLower(first.Heading[:1]) + first.Heading[1:])), skill: first.Skill, owner: owner, phase: first.need.Phase(), failing: first.need == snapshot.CriterionFailing}, true
	case !slices.ContainsFunc(v.Phases, func(p snapshot.Phase) bool { return p.Status != snapshot.NotStarted }):
		return action{words: one(text("research the change")), skill: "researching-change", phase: snapshot.Research}, true
	case m.Plan == nil:
		return action{words: one(text("write the plan")), skill: next.WritePlan.Skill(), phase: snapshot.Plan}, true
	case len(m.Plan.SuccessCriteria) == 0:
		return action{words: []Value{text("add success criteria to the "), link("plan", b.documentURL(m.Plan.ID))}, skill: next.RevisePlan.Skill(), owner: joinAnd(m.Plan.Owners), phase: snapshot.Plan}, true
	case len(v.Packages) == 0:
		return action{words: one(text("define the work items")), skill: next.DefineWork.Skill(), phase: snapshot.Work}, true
	}
	for _, each := range dueStates {
		var items []Value
		var teams []string
		for _, item := range v.Items {
			if item.State == each.state {
				items, teams = append(items, b.link(item.Work)), append(teams, b.owner(item.Work))
			}
		}
		if len(items) > 1 {
			items = one(link(count(len(items), "work item", "work items"), b.sectionURL(workSection)))
		}
		if len(items) > 0 {
			return action{words: append(one(text(each.verb+" ")), items...), skill: each.step.Skill(), owner: same(teams), phase: each.phase, failing: each.state == snapshot.ItemFailing}, true
		}
	}
	for _, p := range v.Packages {
		if each, found := packageVerbs[p.Next.Step]; found {
			name := one(text(each.verb + " the work package"))
			if p.ID != "" {
				name = append(name, text(" "), b.link(p.ID))
			}
			return action{words: name, skill: p.Next.Step.Skill(), phase: each.phase}, true
		}
	}
	if c := m.CloseOut; c != nil {
		gate := func(name, kind, part, owner string) (action, bool) {
			return action{words: []Value{text(name + ", a " + kind + " of the "), link("close-out", b.documentURL(c.ID)+"#"+part)}, owner: owner, phase: snapshot.CloseOut}, true
		}
		for _, x := range c.Blockers {
			if x.Kind != workflow.BlockerResidue {
				return gate(x.Name, spoken(x.Kind), "blockers", x.Owner)
			}
		}
		for _, x := range c.Criteria {
			if x.Status == workflow.CriterionGated && x.Owner != "" {
				return gate(cmp.Or(x.Gate, "criterion "+x.SuccessCriterion), "gate", anchor("criterion", x.Criterion), x.Owner)
			}
		}
	}
	return action{}, false
}

// owner is who owns a document by its own fields: the owner of a decision
// and the team of a work item, and empty for every other document.
func (b *bundle) owner(id workflow.ConceptID) string {
	switch x := b.documents[id].typed.(type) {
	case workflow.Decision:
		return x.Owner
	case workflow.WorkItem:
		return x.Team
	}
	return ""
}

// same is the one value that every entry of a list has, and empty when the
// entries differ.
func same(values []string) string {
	if slices.ContainsFunc(values, func(v string) bool { return v != values[0] }) {
		return ""
	}
	return values[0]
}
