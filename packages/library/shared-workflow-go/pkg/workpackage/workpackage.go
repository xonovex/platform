// Package workpackage answers what a work package holds and what can start: it
// groups the work items of a model into packages, splits them into ready and
// waiting work with the decisions each waits on, and orders them by
// depends_on. It reads the typed model only.
package workpackage

import (
	"sort"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Package is one work package. File is the work package file, or nil for the
// implicit package: the work items with no parent that are not deprecated.
// Items are the work items of the package in concept ID order.
type Package struct {
	File  *workflow.WorkItem
	Items []workflow.WorkItem
}

// ID returns the concept ID of the package file, or "" for the implicit
// package.
func (p Package) ID() workflow.ConceptID {
	if p.File == nil {
		return ""
	}
	return p.File.ID
}

// Packages returns the packages of a model: one for each work package file,
// holding every work item whose parent names it, then the implicit package
// when a work item without a parent is not deprecated.
func Packages(m workflow.Model) []Package {
	var out []Package
	children := map[workflow.ConceptID][]workflow.WorkItem{}
	var implicit []workflow.WorkItem
	for _, item := range m.WorkItems {
		switch {
		case item.Kind == workflow.WorkPackage:
		case item.Parent != "":
			children[item.Parent] = append(children[item.Parent], item)
		case item.Header.Status != workflow.Deprecated:
			implicit = append(implicit, item)
		}
	}
	for _, item := range m.WorkItems {
		if item.Kind == workflow.WorkPackage {
			file := item
			out = append(out, Package{File: &file, Items: children[item.ID]})
		}
	}
	if len(implicit) > 0 {
		out = append(out, Package{Items: implicit})
	}
	return out
}

// Current returns the items of a package that are not deprecated.
func (p Package) Current() []workflow.WorkItem {
	var out []workflow.WorkItem
	for _, item := range p.Items {
		if item.Header.Status != workflow.Deprecated {
			out = append(out, item)
		}
	}
	return out
}

// Ready returns the current items whose readiness is ready.
func (p Package) Ready() []workflow.WorkItem {
	var out []workflow.WorkItem
	for _, item := range p.Current() {
		if item.Readiness == workflow.Ready {
			out = append(out, item)
		}
	}
	return out
}

// Wait is a waiting work item with the decisions it waits on.
type Wait struct {
	Item      workflow.WorkItem
	Decisions []workflow.Decision
}

// Waiting returns the current items whose readiness is waiting, each with the
// decisions its waits_on names.
func (p Package) Waiting(m workflow.Model) []Wait {
	var out []Wait
	for _, item := range p.Current() {
		if item.Readiness != workflow.Waiting {
			continue
		}
		wait := Wait{Item: item}
		for _, id := range item.WaitsOn {
			if decision, ok := m.Decision(id); ok {
				wait.Decisions = append(wait.Decisions, decision)
			}
		}
		out = append(out, wait)
	}
	return out
}

// Order returns the current items of a package so that each follows every item
// of the package it depends on. Items with no order between them keep concept
// ID order. A dependency outside the package does not constrain the order;
// the relation checks guarantee there is no cycle.
func (p Package) Order() []workflow.WorkItem {
	items := p.Current()
	index := map[workflow.ConceptID]int{}
	for i, item := range items {
		index[item.ID] = i
	}
	pending := make([]int, len(items))
	dependents := make([][]int, len(items))
	for i, item := range items {
		for _, dependency := range item.DependsOn {
			if j, inside := index[dependency]; inside {
				pending[i]++
				dependents[j] = append(dependents[j], i)
			}
		}
	}
	var ready []int
	for i := range items {
		if pending[i] == 0 {
			ready = append(ready, i)
		}
	}
	out := make([]workflow.WorkItem, 0, len(items))
	for len(ready) > 0 {
		sort.Slice(ready, func(a, b int) bool { return ecma.Less(string(items[ready[a]].ID), string(items[ready[b]].ID)) })
		next := ready[0]
		ready = ready[1:]
		out = append(out, items[next])
		for _, dependent := range dependents[next] {
			if pending[dependent]--; pending[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
	}
	return out
}

// CloseOut returns the close-out record of the package, or nil. The record of
// the implicit package names no package.
func (p Package) CloseOut(m workflow.Model) *workflow.CloseOut {
	if m.CloseOut == nil || m.CloseOut.Package != p.ID() {
		return nil
	}
	closeOut := *m.CloseOut
	return &closeOut
}
