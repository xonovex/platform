// Package open reads bundles, families and schema registries through the
// file-system and frontmatter ports. A consumer binds the ports to its own
// adapters; pkg/wiring binds them to the host disk and the YAML adapter.
package open

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Directories names schema directories on one file system.
type Directories struct {
	Files fs.Reader
	Paths []string
}

// Member is one bundle of a family: its name, its Markdown files as read and
// the result of checking them.
type Member struct {
	Name   string
	Source okf.Source
	Result bundle.Result
}

// Registry builds the schema registry of two tiers. The added directories win
// over the defaults on a shared schema name. A tier with no paths needs no
// file system.
func Registry(added, defaults Directories) (schema.Registry, error) {
	var sources []schema.Source
	for _, tier := range []struct {
		directories Directories
		rank        int
	}{{added, loader.Added}, {defaults, loader.Default}} {
		if len(tier.directories.Paths) == 0 {
			continue
		}
		read, err := loader.Schemas(tier.directories.Files, tier.directories.Paths, tier.rank)
		if err != nil {
			return schema.Registry{}, err
		}
		sources = append(sources, read...)
	}
	return schema.Build(sources), nil
}

// Bundle reads the bundle at root and returns its Markdown files as read,
// which a reader of bodies such as pkg/body takes, with the result of checking
// them; both come from one read, so the bodies match the model. A finding is a
// result; an error is a directory or file that cannot be read.
func Bundle(files fs.Reader, decoder frontmatter.Decoder, root string, registry schema.Registry) (okf.Source, bundle.Result, error) {
	source, err := loader.Bundle(files, root)
	if err != nil {
		return okf.Source{}, bundle.Result{}, err
	}
	return source, bundle.Read(source, registry, decoder), nil
}

// FamilyResult is the outcome of reading a family: its roadmap and the
// findings of it, and every member bundle in name order. Roadmap is nil when a
// finding of the roadmap fails.
type FamilyResult struct {
	Roadmap         *workflow.Roadmap
	RoadmapFindings []findings.Finding
	Members         []Member
}

// Family reads the roadmap and every bundle of the family at root, and returns
// false when root is no family. The roadmap findings carry the bare path
// roadmap.md and include the schema file findings.
func Family(files fs.Reader, decoder frontmatter.Decoder, root string, registry schema.Registry) (FamilyResult, bool, error) {
	names, isFamily, err := loader.Family(files, root)
	if err != nil || !isFamily {
		return FamilyResult{}, isFamily, err
	}
	roadmap, err := loader.Roadmap(files, root)
	if err != nil {
		return FamilyResult{}, true, err
	}
	result := FamilyResult{Members: make([]Member, 0, len(names))}
	result.Roadmap, result.RoadmapFindings = bundle.Roadmap(roadmap, names, registry, decoder)
	for _, name := range names {
		source, read, err := Bundle(files, decoder, root+"/"+name, registry)
		if err != nil {
			return FamilyResult{}, true, err
		}
		result.Members = append(result.Members, Member{Name: name, Source: source, Result: read})
	}
	return result, true, nil
}
