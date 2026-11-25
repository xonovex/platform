// Package open reads bundles, families and schema registries through the
// file-system and frontmatter ports. A consumer binds the ports to its own
// adapters; pkg/wiring binds them to the host disk and the YAML adapter.
package open

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// Directories names schema directories on one file system.
type Directories struct {
	Files fs.Reader
	Paths []string
}

// Member is one bundle of a family and the result of reading it.
type Member struct {
	Name   string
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

// Bundle reads the bundle at root. A finding is a result; an error is a
// directory or file that cannot be read.
func Bundle(files fs.Reader, decoder frontmatter.Decoder, root string, registry schema.Registry) (bundle.Result, error) {
	source, err := loader.Bundle(files, root)
	if err != nil {
		return bundle.Result{}, err
	}
	return bundle.Read(source, registry, decoder), nil
}

// Family reads every bundle of the family at root, and returns false when root
// is no family.
func Family(files fs.Reader, decoder frontmatter.Decoder, root string, registry schema.Registry) ([]Member, bool, error) {
	names, isFamily, err := loader.Family(files, root)
	if err != nil || !isFamily {
		return nil, isFamily, err
	}
	members := make([]Member, 0, len(names))
	for _, name := range names {
		result, err := Bundle(files, decoder, root+"/"+name, registry)
		if err != nil {
			return nil, true, err
		}
		members = append(members, Member{Name: name, Result: result})
	}
	return members, true, nil
}
