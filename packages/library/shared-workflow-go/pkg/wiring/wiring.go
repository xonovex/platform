// Package wiring is the composition root of the library: the one place that
// binds the host file system and the YAML adapter to the loader and the bundle
// reader. A consumer calls it; every other package takes its ports as values.
package wiring

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/osfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// Schemas names the schema directories of a read. Added directories win over
// the defaults on a shared schema name.
type Schemas struct {
	Added    []string
	Defaults []string
}

// Member is one bundle of a family and the result of reading it.
type Member struct {
	Name   string
	Result bundle.Result
}

// DefaultSchemas returns the schema directories of the skills in a skills
// directory, such as the skills/ directory of the workflow plugin.
func DefaultSchemas(skills string) ([]string, error) {
	return loader.SkillSchemaDirectories(osfs.New(), skills)
}

// Open reads the bundle at root from the host disk. A finding is a result; an
// error is a directory or file that cannot be read.
func Open(root string, schemas Schemas) (bundle.Result, error) {
	return open(osfs.New(), goyaml.New(), root, schemas)
}

// OpenFamily reads every bundle of the family at root, and returns false when
// root is no family.
func OpenFamily(root string, schemas Schemas) ([]Member, bool, error) {
	return openFamily(osfs.New(), goyaml.New(), root, schemas)
}

func registry(fsys fs.FileSystem, schemas Schemas) (schema.Registry, error) {
	added, err := loader.Schemas(fsys, schemas.Added, loader.Added)
	if err != nil {
		return schema.Registry{}, err
	}
	defaults, err := loader.Schemas(fsys, schemas.Defaults, loader.Default)
	if err != nil {
		return schema.Registry{}, err
	}
	return schema.Build(append(added, defaults...)), nil
}

func open(fsys fs.FileSystem, decoder frontmatter.Decoder, root string, schemas Schemas) (bundle.Result, error) {
	r, err := registry(fsys, schemas)
	if err != nil {
		return bundle.Result{}, err
	}
	source, err := loader.Bundle(fsys, root)
	if err != nil {
		return bundle.Result{}, err
	}
	return bundle.Read(source, r, decoder), nil
}

func openFamily(fsys fs.FileSystem, decoder frontmatter.Decoder, root string, schemas Schemas) ([]Member, bool, error) {
	names, isFamily, err := loader.Family(fsys, root)
	if err != nil || !isFamily {
		return nil, isFamily, err
	}
	r, err := registry(fsys, schemas)
	if err != nil {
		return nil, true, err
	}
	members := make([]Member, 0, len(names))
	for _, name := range names {
		source, err := loader.Bundle(fsys, root+"/"+name)
		if err != nil {
			return nil, true, err
		}
		members = append(members, Member{Name: name, Result: bundle.Read(source, r, decoder)})
	}
	return members, true, nil
}
