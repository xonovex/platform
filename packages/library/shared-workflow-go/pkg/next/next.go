// Package next answers what the next workflow step of a work item or a work
// package is, and why. It follows the preconditions of the workflow skills: a
// candidate step comes from how far the item has come and from its proof, and
// an unmet precondition of that step turns it into the step that meets the
// precondition, as the skill that stops would report. It reads the typed model
// and the hashes it is given only, and starts nothing.
package next

import (
	"slices"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"
)

// Step is the next step. A step that a workflow skill takes is named by the
// skill.
type Step string

const (
	// Nothing is no step: the item is deprecated or is a work package file.
	Nothing Step = "nothing"
	// WritePlan is a run of writing-plan.
	WritePlan Step = "writing-plan"
	// RevisePlan is a run of revising-plan.
	RevisePlan Step = "revising-plan"
	// SettleQuestions is a run of settling-questions.
	SettleQuestions Step = "settling-questions"
	// DefineWork is a run of defining-work-items.
	DefineWork Step = "defining-work-items"
	// Wait is a wait on other work items.
	Wait Step = "wait"
	// ImplementWork is a run of implementing-work-item.
	ImplementWork Step = "implementing-work-item"
	// ValidateWork is a run of validating-work-item.
	ValidateWork Step = "validating-work-item"
	// PrepareDelivery is a run of preparing-delivery.
	PrepareDelivery Step = "preparing-delivery"
	// ApplyDelivery is applying the prepared delivery through the version
	// control of the work repository, which no workflow skill does.
	ApplyDelivery Step = "apply-delivery"
	// ValidatePackage is a run of validating-work-package.
	ValidatePackage Step = "validating-work-package"
	// Done is no step left.
	Done Step = "done"
)

// Skill returns the workflow skill that takes the step, or "" for a step that
// no workflow skill takes.
func (s Step) Skill() string {
	switch s {
	case Nothing, Wait, ApplyDelivery, Done:
		return ""
	}
	return string(s)
}

// Reason tells why a step is next.
type Reason string

const (
	// Deprecated is a deprecated work item or work package.
	Deprecated Reason = "deprecated"
	// PackageFile is a work package file, which groups items and is not
	// implemented.
	PackageFile Reason = "package-file"
	// Unverifiable is a work item with a criterion that does not say how it is
	// verified; Next.Criteria names them.
	Unverifiable Reason = "unverifiable"
	// WaitsOnDecisions is a work item that is not ready; Next.Decisions names
	// the decisions of its waits_on.
	WaitsOnDecisions Reason = "waits-on-decisions"
	// DependenciesNotDone is a work item with a dependency that has no
	// independent verdict that passes once its acceptances count;
	// Next.Blockers names them.
	DependenciesNotDone Reason = "dependencies-not-done"
	// NoRepository is a work item that names no repository to work in.
	NoRepository Reason = "no-repository"
	// NotImplemented is a work item without implementation notes or a verdict.
	NotImplemented Reason = "not-implemented"
	// NotValidated is an implemented work item without a verdict.
	NotValidated Reason = "not-validated"
	// VerdictFails is a verdict with a criterion that fails or is blocked and
	// that no acceptance in force covers; Next.Criteria names every criterion
	// that does not pass and is not accepted.
	VerdictFails Reason = "verdict-fails"
	// VerdictIncomplete is a verdict without a result for a criterion of the
	// work item; Next.Criteria names them, and leaves out the accepted ones.
	VerdictIncomplete Reason = "verdict-incomplete"
	// SelfChecked is a passing verdict that the implementer wrote.
	SelfChecked Reason = "self-checked"
	// WorkChanged is a passing verdict whose hash differs from the given hash
	// of the same method.
	WorkChanged Reason = "work-changed"
	// NotesMissing is a passing work item without the implementation notes
	// that preparing-delivery reads.
	NotesMissing Reason = "notes-missing"
	// VerdictPasses is an independent passing verdict without a delivery.
	VerdictPasses Reason = "verdict-passes"
	// VerdictAccepted is an independent verdict without a delivery whose
	// failed and blocked criteria an acceptance in force covers;
	// Next.Criteria names the accepted criteria.
	VerdictAccepted Reason = "verdict-accepted"
	// VerdictAfterDelivery is a verdict newer than the delivery prepared
	// before it.
	VerdictAfterDelivery Reason = "verdict-after-delivery"
	// DeliveryUnmatched is a pull request description that found no verdict
	// matching the worktree.
	DeliveryUnmatched Reason = "delivery-unmatched"
	// DeliveryPrepared is a delivery that is prepared and waits to be applied.
	DeliveryPrepared Reason = "delivery-prepared"
	// Delivered is a delivery whose change hash, given by the caller, equals
	// the verdict's.
	Delivered Reason = "delivered"
	// NoVersionControl is a delivery of work that no version control serves:
	// delivery writes its files and applies nothing.
	NoVersionControl Reason = "no-version-control"
	// NoPlan is a bundle without plan.md.
	NoPlan Reason = "no-plan"
	// NoSuccessCriteria is a plan without success criteria.
	NoSuccessCriteria Reason = "no-success-criteria"
	// NoItems is a work package without a current work item.
	NoItems Reason = "no-items"
	// ItemsInProgress is a work package with an item whose delivery is not
	// prepared; Next.Items names them.
	ItemsInProgress Reason = "items-in-progress"
	// ItemsDelivered is a work package whose every item has its delivery
	// prepared.
	ItemsDelivered Reason = "items-delivered"
	// ClosedOut is a work package with a close-out record.
	ClosedOut Reason = "closed-out"
)

// Blocker is a dependency that does not count as done, with its proof state,
// which tells whether it has no verdict, a self-checked one or one that does
// not pass once its acceptances count.
type Blocker struct {
	Work  workflow.ConceptID
	Proof progress.Proof
}

// Next is the next step with its reason. Decisions, Blockers, Criteria and
// Items are empty unless the reason names them.
type Next struct {
	Step      Step
	Reason    Reason
	Decisions []workflow.ConceptID
	Blockers  []Blocker
	Criteria  []string
	Items     []workflow.ConceptID
}

// Item derives the next step of a work item. current is the hash of its work
// that the caller computed now, or the zero Current when it did not check.
func Item(m workflow.Model, work workflow.WorkItem, current progress.Current) Next {
	switch {
	case work.Header.Status == workflow.Deprecated:
		return Next{Step: Nothing, Reason: Deprecated}
	case work.Kind == workflow.WorkPackage:
		return Next{Step: Nothing, Reason: PackageFile}
	}
	state := progress.Of(m, work)
	proof := state.Proof(current)
	switch {
	case state.Verdict == nil && state.Notes == nil:
		return implement(m, work, Next{Step: ImplementWork, Reason: NotImplemented})
	case state.Verdict == nil:
		return validate(work, Next{Step: ValidateWork, Reason: NotValidated})
	case proof.Effective == progress.Failed:
		return implement(m, work, Next{Step: ImplementWork, Reason: VerdictFails, Criteria: unmet(state)})
	case proof.Effective == progress.Incomplete:
		return validate(work, Next{Step: ValidateWork, Reason: VerdictIncomplete, Criteria: unmet(state)})
	case proof.Source != workflow.Independent:
		return validate(work, Next{Step: ValidateWork, Reason: SelfChecked})
	case proof.Freshness == progress.Differs:
		return validate(work, Next{Step: ValidateWork, Reason: WorkChanged})
	}
	verdict := state.Verdict
	prepared, at := delivery(state)
	switch {
	case !prepared && proof.Accepted():
		return prepare(m, work, state, Next{Step: PrepareDelivery, Reason: VerdictAccepted, Criteria: accepted(state)})
	case !prepared:
		return prepare(m, work, state, Next{Step: PrepareDelivery, Reason: VerdictPasses})
	case at.Before(verdict.Header.Generated.At):
		return prepare(m, work, state, Next{Step: PrepareDelivery, Reason: VerdictAfterDelivery})
	case state.PullRequest != nil && !state.PullRequest.VerdictMatches:
		return validate(work, Next{Step: ValidateWork, Reason: DeliveryUnmatched})
	case proof.Freshness == progress.Matches && proof.Target == progress.Change:
		return Next{Step: Done, Reason: Delivered}
	case verdict.WorktreeHashMethod == workflow.HashNone && verdict.ChangeHashMethod == workflow.HashNone:
		return Next{Step: Done, Reason: NoVersionControl}
	}
	return Next{Step: ApplyDelivery, Reason: DeliveryPrepared}
}

// Package derives the next step of a work package from the preconditions of
// validating-work-package and the next step of each current item. checks
// holds the hash the caller computed of the work of each item, by work item
// ID; an item without an entry was not checked.
func Package(m workflow.Model, p workpackage.Package, checks map[workflow.ConceptID]progress.Current) Next {
	switch {
	case p.File != nil && p.File.Header.Status == workflow.Deprecated:
		return Next{Step: Nothing, Reason: Deprecated}
	case m.Plan == nil:
		return Next{Step: WritePlan, Reason: NoPlan}
	case len(m.Plan.SuccessCriteria) == 0:
		return Next{Step: RevisePlan, Reason: NoSuccessCriteria}
	case len(p.Current()) == 0:
		return Next{Step: DefineWork, Reason: NoItems}
	case p.CloseOut(m) != nil:
		return Next{Step: Done, Reason: ClosedOut}
	}
	var pending []workflow.ConceptID
	for _, item := range p.Current() {
		if step := Item(m, item, checks[item.ID]).Step; step != ApplyDelivery && step != Done {
			pending = append(pending, item.ID)
		}
	}
	if len(pending) > 0 {
		return Next{Step: Wait, Reason: ItemsInProgress, Items: pending}
	}
	return Next{Step: ValidatePackage, Reason: ItemsDelivered}
}

// implement checks the preconditions of implementing-work-item in their order
// before the step: verifiable criteria, readiness, finished blockers and a
// repository.
func implement(m workflow.Model, work workflow.WorkItem, step Next) Next {
	if criteria := unverifiable(work); len(criteria) > 0 {
		return Next{Step: DefineWork, Reason: Unverifiable, Criteria: criteria}
	}
	if work.Readiness != workflow.Ready {
		return Next{Step: SettleQuestions, Reason: WaitsOnDecisions, Decisions: work.WaitsOn}
	}
	if blockers := blockers(m, work); len(blockers) > 0 {
		return Next{Step: Wait, Reason: DependenciesNotDone, Blockers: blockers}
	}
	if work.Repository == "" {
		return Next{Step: DefineWork, Reason: NoRepository}
	}
	return step
}

// validate checks the precondition of validating-work-item that the work
// file can tell: every criterion says how it is verified.
func validate(work workflow.WorkItem, step Next) Next {
	if criteria := unverifiable(work); len(criteria) > 0 {
		return Next{Step: DefineWork, Reason: Unverifiable, Criteria: criteria}
	}
	return step
}

// prepare checks the precondition of preparing-delivery that the bundle can
// tell: the implementation notes, which only implementing-work-item writes.
func prepare(m workflow.Model, work workflow.WorkItem, state progress.Item, step Next) Next {
	if state.Notes == nil {
		return implement(m, work, Next{Step: ImplementWork, Reason: NotesMissing})
	}
	return step
}

// blockers lists the dependencies that are not done, in the order of
// depends_on.
func blockers(m workflow.Model, work workflow.WorkItem) []Blocker {
	var out []Blocker
	for _, id := range work.DependsOn {
		dependency, found := m.WorkItem(id)
		if !found {
			dependency = workflow.WorkItem{Meta: workflow.Meta{ID: id}}
		}
		if proof := progress.Of(m, dependency).Proof(progress.Current{}); !proof.Done() {
			out = append(out, Blocker{Work: id, Proof: proof})
		}
	}
	return out
}

func unverifiable(work workflow.WorkItem) []string {
	var out []string
	for _, c := range work.Criteria {
		if c.Verification == "" {
			out = append(out, c.ID)
		}
	}
	return out
}

// unmet lists the criteria of the work item that do not pass and that no
// acceptance covers, then the results of the verdict for other ids that do
// not pass.
func unmet(state progress.Item) []string {
	var out []string
	known := map[string]bool{}
	for _, c := range state.Criteria {
		known[c.Criterion.ID] = true
		if c.Outcome != workflow.Pass && !c.Accepted() {
			out = append(out, c.Criterion.ID)
		}
	}
	for _, r := range state.Verdict.Results {
		if !known[r.Criterion] && r.Outcome != workflow.Pass && !slices.Contains(out, r.Criterion) {
			out = append(out, r.Criterion)
		}
	}
	return out
}

// accepted lists the criteria of the work item that an acceptance covers.
func accepted(state progress.Item) []string {
	var out []string
	for _, c := range state.Criteria {
		if c.Accepted() {
			out = append(out, c.Criterion.ID)
		}
	}
	return out
}

// delivery reports whether the delivery of the item is prepared, and the
// instant of its newest file: a commit message, which every delivery writes,
// or the pull request description of the pull-request mode.
func delivery(state progress.Item) (bool, time.Time) {
	var at time.Time
	for _, c := range state.CommitMessages {
		if c.Header.Generated.At.After(at) {
			at = c.Header.Generated.At
		}
	}
	if state.PullRequest != nil && state.PullRequest.Header.Generated.At.After(at) {
		at = state.PullRequest.Header.Generated.At
	}
	return len(state.CommitMessages) > 0 || state.PullRequest != nil, at
}
