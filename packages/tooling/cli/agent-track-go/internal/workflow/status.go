package workflow

import (
	"errors"
	"path"
	"path/filepath"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"
)

// ErrInvalid reports a status in which a bundle has a finding that fails, so
// the bundle yields no model.
var ErrInvalid = errors.New("a bundle has findings that fail, so its work is not reported")

// Status is the state of one bundle, or of the roadmap and every bundle of a
// family.
type Status struct {
	Roadmap *Roadmap `json:"roadmap,omitempty"`
	Bundles []Bundle `json:"bundles"`
}

// Roadmap is the check of the roadmap of a family against its member bundles.
type Roadmap struct {
	Path     string             `json:"path"`
	Valid    bool               `json:"valid"`
	Findings []findings.Finding `json:"findings"`
}

// Valid reports whether the roadmap has no finding that fails and every bundle
// yields a model.
func (s Status) Valid() bool {
	if s.Roadmap != nil && !s.Roadmap.Valid {
		return false
	}
	for _, b := range s.Bundles {
		if !b.Valid {
			return false
		}
	}
	return true
}

// Bundle is the state of one bundle. Packages is empty when the bundle is not
// valid.
type Bundle struct {
	Path     string             `json:"path"`
	Valid    bool               `json:"valid"`
	Title    string             `json:"title,omitempty"`
	Findings []findings.Finding `json:"findings"`
	Packages []Package          `json:"packages"`
}

// Package is one work package. ID is empty for the work items that have no
// package.
type Package struct {
	ID       string `json:"id,omitempty"`
	Title    string `json:"title,omitempty"`
	CloseOut string `json:"closeOut,omitempty"`
	Items    []Item `json:"items"`
}

// Item is one current work item, in depends_on order within its package.
// Accepted lists the criteria that the latest verdict fails or blocks and a
// decision accepts; it is left out when there is none, so the output of a
// bundle without an acceptance stays as it was.
type Item struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Readiness string     `json:"readiness"`
	Stage     string     `json:"stage"`
	Criteria  Criteria   `json:"criteria"`
	Accepted  []string   `json:"accepted,omitempty"`
	DependsOn []string   `json:"dependsOn,omitempty"`
	WaitsOn   []Decision `json:"waitsOn,omitempty"`
}

// Criteria counts the acceptance criteria of an item that the latest verdict
// passes.
type Criteria struct {
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

// Decision is a decision a waiting item waits on.
type Decision struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
}

// Status reads the bundle of the request, or every bundle when it names a
// family, with its roadmap. A finding is a result; an error is a schema or
// bundle that cannot be read, or schemas that lack a key the library reads.
func (r Reader) Status(request Request) (Status, error) {
	s, err := r.scope(request)
	if err != nil {
		return Status{}, err
	}
	root := s.resolve(request.Bundle)
	family, isFamily, err := open.Family(s.disk, r.Decoder, root, s.registry)
	if err != nil {
		return Status{}, err
	}
	if !isFamily {
		_, result, err := open.Bundle(s.disk, r.Decoder, root, s.registry)
		if err != nil {
			return Status{}, err
		}
		return Status{Bundles: []Bundle{report(request.Bundle, result)}}, nil
	}
	status := Status{
		Roadmap: &Roadmap{Path: path.Join(filepath.ToSlash(request.Bundle), loader.RoadmapFile), Valid: findings.Worst(family.RoadmapFindings) != findings.Fail, Findings: append([]findings.Finding{}, family.RoadmapFindings...)},
		Bundles: make([]Bundle, 0, len(family.Members)),
	}
	for _, member := range family.Members {
		status.Bundles = append(status.Bundles, report(path.Join(filepath.ToSlash(request.Bundle), member.Name), member.Result))
	}
	return status, nil
}

func report(at string, result bundle.Result) Bundle {
	b := Bundle{Path: at, Valid: result.Model != nil, Findings: append([]findings.Finding{}, result.Findings...), Packages: []Package{}}
	if result.Model == nil {
		return b
	}
	m := *result.Model
	if m.Plan != nil {
		b.Title = m.Plan.Header.Title
	}
	for _, p := range workpackage.Packages(m) {
		b.Packages = append(b.Packages, pack(m, p))
	}
	return b
}

func pack(m workflow.Model, p workpackage.Package) Package {
	out := Package{ID: string(p.ID()), Items: []Item{}}
	if p.File != nil {
		out.Title = p.File.Header.Title
	}
	if closeOut := p.CloseOut(m); closeOut != nil {
		out.CloseOut = string(closeOut.Result)
	}
	waits := map[workflow.ConceptID][]workflow.Decision{}
	for _, wait := range p.Waiting(m) {
		waits[wait.Item.ID] = wait.Decisions
	}
	for _, work := range p.Order() {
		item := Item{ID: string(work.ID), Title: work.Header.Title, Readiness: string(work.Readiness)}
		state := progress.Of(m, work)
		item.Stage = string(state.Stage())
		item.Criteria.Total = len(state.Criteria)
		for _, criterion := range state.Criteria {
			if criterion.Outcome == workflow.Pass {
				item.Criteria.Passed++
			}
			if criterion.Accepted() {
				item.Accepted = append(item.Accepted, criterion.Criterion.ID)
			}
		}
		for _, id := range work.DependsOn {
			item.DependsOn = append(item.DependsOn, string(id))
		}
		for _, decision := range waits[work.ID] {
			item.WaitsOn = append(item.WaitsOn, Decision{ID: string(decision.ID), Title: decision.Header.Title, State: string(decision.State)})
		}
		out.Items = append(out.Items, item)
	}
	return out
}
