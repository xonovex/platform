// Package wiring is the composition root of the library: the one place that
// binds the host file system and the YAML adapter to pkg/open. A consumer that
// has its own adapters calls pkg/open instead.
package wiring

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/osfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// Schemas names the schema directories of a read on the host disk. Added
// directories win over the defaults on a shared schema name.
type Schemas struct {
	Added    []string
	Defaults []string
}

// DefaultSchemas returns the schema directories of the skills in a skills
// directory, such as the skills/ directory of the workflow plugin.
func DefaultSchemas(skills string) ([]string, error) {
	return loader.SkillSchemaDirectories(osfs.New(), skills)
}

// Open reads the bundle at root from the host disk. A finding is a result; an
// error is a directory or file that cannot be read.
func Open(root string, schemas Schemas) (bundle.Result, error) {
	r, err := registry(schemas)
	if err != nil {
		return bundle.Result{}, err
	}
	_, result, err := open.Bundle(osfs.New(), goyaml.New(), root, r)
	return result, err
}

// OpenFamily reads the roadmap and every bundle of the family at root, and
// returns false when root is no family.
func OpenFamily(root string, schemas Schemas) (open.FamilyResult, bool, error) {
	r, err := registry(schemas)
	if err != nil {
		return open.FamilyResult{}, false, err
	}
	return open.Family(osfs.New(), goyaml.New(), root, r)
}

func registry(schemas Schemas) (schema.Registry, error) {
	disk := osfs.New()
	return open.Registry(open.Directories{Files: disk, Paths: schemas.Added}, open.Directories{Files: disk, Paths: schemas.Defaults})
}
