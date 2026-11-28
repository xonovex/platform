package screen

import (
	"strconv"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// spoken turns a kebab-case state of the workflow into words.
func spoken[T ~string](s T) string { return strings.ReplaceAll(string(s), "-", " ") }

// instant shows a time with its age at now, or says that it is not recorded.
func instant(at, now time.Time) Value {
	if at.IsZero() {
		return text("not recorded")
	}
	return Value{At: at, Age: age(now.Sub(at))}
}

// age says how long ago something happened, in the largest whole unit.
func age(d time.Duration) string {
	n, unit := elapsed(d)
	if n == 0 {
		return unit
	}
	return strconv.Itoa(n) + " " + unit
}

// elapsed is the age of something as a number and its unit in words, as 15
// and "hours ago". Less than a minute has no number.
func elapsed(d time.Duration) (int, string) {
	unit := func(n int, name string) (int, string) {
		if n == 1 {
			return 1, name + " ago"
		}
		return n, name + "s ago"
	}
	switch {
	case d < time.Minute:
		return 0, "less than a minute ago"
	case d < time.Hour:
		return unit(int(d/time.Minute), "minute")
	case d < 48*time.Hour:
		return unit(int(d/time.Hour), "hour")
	}
	return unit(int(d/(24*time.Hour)), "day")
}

// count joins a number with a noun in the singular or the plural.
func count(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

func itoa(n int) string { return strconv.Itoa(n) }

// plural picks the word for a count of one or of any other number.
func plural(n int, one, other string) string {
	if n == 1 {
		return one
	}
	return other
}

// joinAnd joins words into a list: "a", "a and b", "a, b and c".
func joinAnd(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// joined joins values into a list in the way joinAnd joins words.
func joined(values []Value) []Value {
	var out []Value
	for i, v := range values {
		switch {
		case i == 0:
		case i == len(values)-1:
			out = append(out, text(" and "))
		default:
			out = append(out, text(", "))
		}
		out = append(out, v)
	}
	return out
}

// itemStates are the words of the item states in the order the summaries
// list them: the furthest state first.
var itemStates = []struct {
	state   snapshot.ItemState
	word    Value
	meaning string
}{
	{snapshot.ItemDelivered, word("delivered", Positive), "The delivery is applied, or the work has no version control to apply it to. Nothing is left to do."},
	{snapshot.ItemToApply, word("to apply", Attention), "The delivery is prepared. Commit the change and open the pull request."},
	{snapshot.ItemToDeliver, word("to deliver", Attention), "The verdict passes, or a decision accepts its failures. Prepare the delivery."},
	{snapshot.ItemToValidate, word("to validate", Attention), "The item has no independent verdict that holds for the work now. Validate it."},
	{snapshot.ItemToImplement, word("to implement", Attention), "The item is ready and has no implementation yet. Implement it."},
	{snapshot.ItemFailing, word("failing", Risk), "The verdict fails a criterion that no decision accepts. Fix the item."},
	{snapshot.ItemToDefine, word("to define", Attention), "A criterion does not say how it is verified, or the item names no repository. Define the item."},
	{snapshot.ItemWaiting, word("waiting", Neutral), "The item waits on work items that are not done, or on decisions that are not settled."},
	{snapshot.ItemDeprecated, word("deprecated", Neutral), "The item is deprecated. Nothing is left to do."},
}

func itemState(s snapshot.ItemState) Value {
	for _, each := range itemStates {
		if each.state == s {
			return each.word
		}
	}
	return word(spoken(s), Neutral)
}

func packageState(s snapshot.PackageState) Value {
	switch s {
	case snapshot.PackageClosedOut:
		return word("closed out", Positive)
	case snapshot.PackageToDefine, snapshot.PackageToValidate:
		return word(spoken(s), Attention)
	}
	return word(spoken(s), Neutral)
}

// proofWords are the words of the Validate step in the order of the legend,
// with what each means.
var proofWords = []struct {
	class   snapshot.ProofClass
	word    Value
	meaning string
}{
	{snapshot.Unvalidated, word("not validated", Neutral), "The item has no verdict."},
	{snapshot.Failing, word("failing", Risk), "The verdict fails a criterion that no decision accepts."},
	{snapshot.Incomplete, word("incomplete", Attention), "The verdict has no result for a criterion."},
	{snapshot.SelfChecked, word("self-checked", Attention), "The implementer wrote the verdict, so the item needs an independent verdict."},
	{snapshot.Changed, word("changed", Attention), "The work changed after the verdict, so the item needs a new verdict."},
	{snapshot.Passed, word("passed", Positive), "An independent verdict passes. No tree check proves that it matches the work now."},
	{snapshot.Proven, word("proven", Positive), "An independent verdict passes, and the tree check proves that it matches the work now."},
	{snapshot.Accepted, word("accepted", Positive), "The verdict fails a criterion, and a decision that a person verified accepts the failure. The command workflow status keeps the stage failing."},
}

func proofClass(c snapshot.ProofClass) Value {
	for _, each := range proofWords {
		if each.class == c {
			return each.word
		}
	}
	return word(spoken(c), Neutral)
}

func phaseStatus(s snapshot.PhaseStatus) Value {
	switch s {
	case snapshot.Done:
		return word("done", Positive)
	case snapshot.NeedsYou:
		return word("needs you", Attention)
	}
	return word(spoken(s), Neutral)
}

func readState(s snapshot.State) Value {
	switch s {
	case snapshot.Valid:
		return word("valid", Positive)
	case snapshot.OutOfDate:
		return word("out of date", Attention)
	}
	return word("invalid", Risk)
}

func decisionState(d workflow.Decision) Value {
	switch {
	case d.Header.Status == workflow.Deprecated || d.SupersededBy != "":
		return word("deprecated", Neutral)
	case d.State == workflow.Settled:
		return word("settled", Positive)
	case d.State == workflow.Paused:
		return word("paused", Neutral)
	}
	return word(spoken(d.State), Attention)
}

func freshness(f progress.Freshness) Value {
	switch f {
	case progress.Matches:
		return word("matches", Positive)
	case progress.Differs:
		return word("differs", Attention)
	}
	return word(spoken(f), Neutral)
}

func outcome(o workflow.Outcome) Value {
	switch o {
	case workflow.Pass:
		return word("pass", Positive)
	case "":
		return word("no result", Neutral)
	}
	return word(string(o), Risk)
}

func severity(s workflow.Severity) Value {
	if s == workflow.SeverityHigh {
		return word("high", Risk)
	}
	return word(string(s), Neutral)
}

func criterionStatus(s workflow.CriterionStatus) Value {
	switch s {
	case workflow.CriterionMet:
		return word("met", Positive)
	case workflow.CriterionOpen:
		return word("open", Attention)
	}
	return word(string(s), Neutral)
}

func closeOutResult(r workflow.CloseOutResult) Value {
	switch r {
	case workflow.Met:
		return word("met", Positive)
	case workflow.NotMet:
		return word("not met", Risk)
	}
	return word(spoken(r), Attention)
}

func readiness(r workflow.Readiness) Value {
	if r == workflow.Ready {
		return word("ready", Positive)
	}
	return word(spoken(r), Neutral)
}

func level(l findings.Level) Value {
	if l == findings.Fail {
		return word(string(l), Risk)
	}
	return word(string(l), Attention)
}

// standings say why an acceptance of a decision does not hold.
var standings = map[progress.Standing]string{
	progress.InForce:     "in force",
	progress.Deprecated:  "withdrawn: the decision is deprecated",
	progress.NotSettled:  "no effect: the decision is not settled",
	progress.NotVerified: "no effect: no person verified the decision",
}

// origins name an actor as a person, an agent or a process.
var origins = map[provenance.Kind]string{
	provenance.Person:   "person",
	provenance.Producer: "agent",
	provenance.Process:  "process",
}

func actor(a provenance.Actor) string {
	name := origins[a.Kind] + " " + a.Name
	if a.Version != "" {
		name += " " + a.Version
	}
	return name
}

// linkKinds name each kind of link in the words of the reader.
var linkKinds = map[trace.LinkKind]string{
	trace.Cites:        "cites",
	trace.Corrects:     "corrects",
	trace.Answers:      "answers",
	trace.Reviews:      "reviews",
	trace.ClosesOut:    "closes out",
	trace.Seeds:        "seeds",
	trace.Applies:      "applies",
	trace.WaitsOn:      "waits on",
	trace.Accepts:      "accepts",
	trace.UsedInCode:   "used in code",
	trace.Explains:     "explains",
	trace.Implements:   "implements",
	trace.Validates:    "validates",
	trace.Delivers:     "delivers",
	trace.CitesVerdict: "cites the verdict",
	trace.DependsOn:    "depends on",
	trace.Supersedes:   "supersedes",
	trace.Revises:      "revises",
	trace.PartOf:       "part of",
}

// linkWords name the kind of a link with the IDs that its entries name, such
// as "answers q1, q2".
func linkWords(l trace.Link) string {
	if len(l.Detail) == 0 {
		return linkKinds[l.Kind]
	}
	return linkKinds[l.Kind] + " " + strings.Join(l.Detail, ", ")
}

// runActions say what a run did to the documents it touched.
var runActions = map[workflow.Action]string{
	workflow.Creation:       "created",
	workflow.Update:         "updated",
	workflow.Deprecation:    "deprecated",
	workflow.Initialization: "initialized",
}

// origin is the short origin of a document in a meta line: a person by name,
// or an agent or a process.
func origin(a provenance.Actor) string {
	if a.Kind == provenance.Person {
		return a.Name
	}
	return origins[a.Kind]
}

// verification is the verified mark of a plan, a decision or a work item.
func verification(p provenance.Provenance) Value {
	switch p.Standing() {
	case provenance.WrittenByPerson, provenance.ConfirmedByPerson:
		return word("verified by "+strings.Join(p.People(), ", "), Positive)
	case provenance.ConfirmedBeforeChange:
		return word("verified before its last change", Attention)
	}
	return word("not verified", Neutral)
}

func yesNo(v bool) Value {
	if v {
		return text("yes")
	}
	return text("no")
}
