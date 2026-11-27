package snapshot

import "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"

// ItemState is the one state the view gives a current work item. It derives
// from the next step of the item only, so the state and the next step never
// disagree.
type ItemState string

const (
	// ItemToDefine is an item that defining-work-items must complete: a
	// criterion without verification, or no repository.
	ItemToDefine ItemState = "to-define"
	// ItemWaiting is an item that waits on its dependencies or on decisions.
	ItemWaiting ItemState = "waiting"
	// ItemToImplement is an item that implementing-work-item takes for another
	// reason than a failing verdict.
	ItemToImplement ItemState = "to-implement"
	// ItemFailing is an item whose verdict has a criterion that fails or is
	// blocked and that no acceptance in force covers.
	ItemFailing ItemState = "failing"
	// ItemToValidate is an item that validating-work-item takes.
	ItemToValidate ItemState = "to-validate"
	// ItemToDeliver is an item whose verdict passes, or whose failures a
	// decision accepts, and that preparing-delivery takes.
	ItemToDeliver ItemState = "to-deliver"
	// ItemToApply is an item whose delivery is prepared and waits to be
	// applied.
	ItemToApply ItemState = "to-apply"
	// ItemDelivered is an item with no step left.
	ItemDelivered ItemState = "delivered"
	// ItemDeprecated is a deprecated item.
	ItemDeprecated ItemState = "deprecated"
)

// itemStateOf maps the next step of a work item to its state. The step nothing
// of a current item is always its deprecation: a work package file is never a
// current item, and next.Item gives no step of a work package.
func itemStateOf(n next.Next) ItemState {
	switch n.Step {
	case next.DefineWork:
		return ItemToDefine
	case next.Wait, next.SettleQuestions:
		return ItemWaiting
	case next.ImplementWork:
		if n.Reason == next.VerdictFails {
			return ItemFailing
		}
		return ItemToImplement
	case next.ValidateWork:
		return ItemToValidate
	case next.PrepareDelivery:
		return ItemToDeliver
	case next.ApplyDelivery:
		return ItemToApply
	case next.Done:
		return ItemDelivered
	}
	return ItemDeprecated
}

// PackageState is the one state the view gives a work package, derived from
// its next step only.
type PackageState string

const (
	// PackageToDefine is a package without a current item, or of a bundle
	// whose plan or success criteria are missing.
	PackageToDefine PackageState = "to-define"
	// PackageWaiting is a package with an item in progress.
	PackageWaiting PackageState = "waiting"
	// PackageToValidate is a package whose every item is delivered or has its
	// delivery prepared, which validating-work-package takes.
	PackageToValidate PackageState = "to-validate"
	// PackageClosedOut is a package with a close-out record.
	PackageClosedOut PackageState = "closed-out"
	// PackageDeprecated is a deprecated package.
	PackageDeprecated PackageState = "deprecated"
)

// packageStateOf maps the next step of a work package to its state. A missing
// plan or missing success criteria leave the package to define, as a package
// without items is, because no item of it can be validated against the plan.
func packageStateOf(n next.Next) PackageState {
	switch n.Step {
	case next.WritePlan, next.RevisePlan, next.DefineWork:
		return PackageToDefine
	case next.Wait:
		return PackageWaiting
	case next.ValidatePackage:
		return PackageToValidate
	case next.Done:
		return PackageClosedOut
	}
	return PackageDeprecated
}
