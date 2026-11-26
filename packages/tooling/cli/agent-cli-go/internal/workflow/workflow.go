// Package workflow is the application core of the workflow commands: it reads
// a Workflow bundle, or every bundle of a family, through the workflow library
// and reports what each work package holds, what can start, what waits on
// which decision and how far each work item has come. It only reads; the
// workflow skills stay the only writers of a bundle.
package workflow

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"
)

// DefaultPlugin is the plugin whose skills carry the Workflow schemas.
const DefaultPlugin = "xonovex-workflow"

// skillsDirectory is where a plugin keeps its skills, relative to its root.
const skillsDirectory = "skills"

// ErrInvalid reports a status in which a bundle has a finding that fails, so
// the bundle yields no model.
var ErrInvalid = errors.New("a bundle has findings that fail, so its work is not reported")

// Plugins returns the stored files of an installed plugin, checked against
// their digest.
type Plugins interface {
	Tree(store, name string) (artifact.Tree, error)
}

// Reader reads bundles from the host. Every field is a port.
type Reader struct {
	Host    Host
	Decoder frontmatter.Decoder
	Plugins Plugins
}

// Request names a bundle and the schemas to check it against.
type Request struct {
	// Bundle is the bundle or family directory.
	Bundle string
	// Skills is the skills directory of a workflow plugin checkout. When it is
	// empty, the schemas come from Plugin in the plugin store Store.
	Skills string
	// Plugin is the installed plugin whose skills carry the schemas.
	Plugin string
	// Store is the plugin store, empty for the default one.
	Store string
	// Schemas are added schema directories, which win over the schemas of the
	// skills on a shared schema name.
	Schemas []string
}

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
type Item struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Readiness string     `json:"readiness"`
	Stage     string     `json:"stage"`
	Criteria  Criteria   `json:"criteria"`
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
// family, with its roadmap. A finding is a result; an error is a schema or bundle that cannot be
// read.
func (r Reader) Status(request Request) (Status, error) {
	cwd, err := r.Host.Getwd()
	if err != nil {
		return Status{}, fmt.Errorf("resolve current working directory: %w", err)
	}
	disk := files{r.Host}
	resolve := func(p string) string {
		if filepath.IsAbs(p) {
			return filepath.ToSlash(filepath.Clean(p))
		}
		return path.Join(filepath.ToSlash(cwd), filepath.ToSlash(p))
	}
	defaults, err := r.defaults(request, disk, resolve)
	if err != nil {
		return Status{}, err
	}
	added := make([]string, 0, len(request.Schemas))
	for _, directory := range request.Schemas {
		added = append(added, resolve(directory))
	}
	registry, err := open.Registry(open.Directories{Files: disk, Paths: added}, defaults)
	if err != nil {
		return Status{}, err
	}
	root := resolve(request.Bundle)
	family, isFamily, err := open.Family(disk, r.Decoder, root, registry)
	if err != nil {
		return Status{}, err
	}
	if !isFamily {
		result, err := open.Bundle(disk, r.Decoder, root, registry)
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

// defaults returns the schema directories of the skills: of the checkout the
// request names, or else of the installed plugin, read from its verified files
// in memory.
func (r Reader) defaults(request Request, disk fs.Reader, resolve func(string) string) (open.Directories, error) {
	source := disk
	skills := request.Skills
	if skills == "" {
		tree, err := r.Plugins.Tree(request.Store, request.Plugin)
		if err != nil {
			return open.Directories{}, fmt.Errorf("read the Workflow schemas of the %s plugin: %w; install the plugin or name a skills directory", request.Plugin, err)
		}
		stored := make(map[string]string, len(tree))
		for _, file := range tree {
			stored[file.Path] = string(file.Content)
		}
		source, skills = memfs.New(stored), skillsDirectory
	} else {
		skills = resolve(skills)
	}
	directories, err := loader.SkillSchemaDirectories(source, skills)
	if err != nil {
		return open.Directories{}, err
	}
	return open.Directories{Files: source, Paths: directories}, nil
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
