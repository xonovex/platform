package screen

import (
	"cmp"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// action is the next action of a change: its words, which start in lower
// case and end without a full stop, and the person or team that owns it,
// empty when the bundle names none.
type action struct {
	words []Value
	owner string
}

// dueStates are the states of a work item that ask for an action, in the
// order in which the lead of the overview looks for them: a failing item,
// then the state that is furthest in the workflow. Each has the verb of its
// action and the step whose skill takes it.
var dueStates = []struct {
	state snapshot.ItemState
	verb  string
	step  next.Step
}{
	{snapshot.ItemFailing, "fix", next.ImplementWork},
	{snapshot.ItemToApply, "apply the delivery of", next.ApplyDelivery},
	{snapshot.ItemToDeliver, "prepare the delivery of", next.PrepareDelivery},
	{snapshot.ItemToValidate, "validate", next.ValidateWork},
	{snapshot.ItemToImplement, "implement", next.ImplementWork},
	{snapshot.ItemToDefine, "define", next.DefineWork},
}

// packageVerbs are the steps of a work package that ask for an action, each
// with its verb.
var packageVerbs = map[next.Step]string{
	next.DefineWork:      "define the work items of",
	next.ValidatePackage: "validate",
}

// lead is the lead of the overview: the next action of the change and who
// owns it, or the progress of the phases with the sentence that nothing
// needs the reader, which it says only when no action is due.
func (b *bundle) lead(groups []NeedGroup, owner string) []Value {
	a, due := b.due(groups, owner)
	if !due {
		return one(text(progressSentence(b.View.Phases) + " " + needSentence(0)))
	}
	out := append(append(one(text("Next: ")), a.words...), text("."))
	if a.owner != "" {
		out = append(out, text(" Owner: "+a.owner+"."))
	}
	return out
}

// due is the next action of a change, and false when no action is due. The
// first group of the "needs you" panel comes first with the owner of its
// entries, so the lead and the panel name the same action. Then come the
// first step of a change, the plan, the work items by state, the work
// packages and the gates of the close-out.
func (b *bundle) due(groups []NeedGroup, owner string) (action, bool) {
	v := b.View
	m := v.Model
	plan := func(words string, step next.Step) []Value {
		return skilled([]Value{text(words + " the "), link("plan", b.documentURL(m.Plan.ID))}, step.Skill())
	}
	switch {
	case len(groups) > 0:
		return action{words: skilled(one(text(strings.ToLower(groups[0].Heading[:1])+groups[0].Heading[1:])), groups[0].Skill), owner: owner}, true
	case !slices.ContainsFunc(v.Phases, func(p snapshot.Phase) bool { return p.Status != snapshot.NotStarted }):
		return action{words: skilled(one(text("research the change")), "researching-change")}, true
	case m.Plan == nil:
		return action{words: skilled(one(text("write the plan")), next.WritePlan.Skill())}, true
	case len(m.Plan.SuccessCriteria) == 0:
		return action{words: plan("add success criteria to", next.RevisePlan), owner: joinAnd(m.Plan.Owners)}, true
	case len(v.Packages) == 0:
		return action{words: skilled(one(text("define the work items")), next.DefineWork.Skill())}, true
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
			return action{words: skilled(append(one(text(each.verb+" ")), items...), each.step.Skill()), owner: same(teams)}, true
		}
	}
	for _, p := range v.Packages {
		if verb, found := packageVerbs[p.Next.Step]; found {
			name := one(text(verb + " the work package"))
			if p.ID != "" {
				name = append(name, text(" "), b.link(p.ID))
			}
			return action{words: skilled(name, p.Next.Step.Skill())}, true
		}
	}
	if c := m.CloseOut; c != nil {
		gate := func(name, kind, part, owner string) (action, bool) {
			return action{words: []Value{text(name + ", a " + kind + " of the "), link("close-out", b.documentURL(c.ID)+"#"+part)}, owner: owner}, true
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

// skilled ends the words of an action with the skill that takes it, as code
// in brackets. An action that no skill takes keeps its words.
func skilled(words []Value, skill string) []Value {
	if skill == "" {
		return words
	}
	return append(words, text(" ("), code(skill), text(")"))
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
