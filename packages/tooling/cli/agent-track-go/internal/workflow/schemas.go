package workflow

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/contract"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// DefaultPlugin is the plugin whose skills carry the Workflow schemas.
const DefaultPlugin = "xonovex-workflow"

// skillsDirectory is where a plugin keeps its skills, relative to its root.
const skillsDirectory = "skills"

// Plugins returns the stored files of an installed plugin, checked against
// their digest.
type Plugins interface {
	Tree(store, name string) (artifact.Tree, error)
}

// OutdatedSchemasError reports loaded schemas that lack a key the workflow
// library reads. The CLI and the workflow plugin release on separate lines,
// so the plugin can be older than the CLI; a model read under such schemas
// would leave the fields of the missing keys empty.
type OutdatedSchemasError struct {
	// Plugin is the plugin to update.
	Plugin string
	// Skills is the skills directory the schemas came from, empty when they
	// came from the installed plugin.
	Skills string
	// Added are the added schema directories, which win on a shared name.
	Added []string
	Gaps  []contract.Gap
}

func (e OutdatedSchemasError) Error() string {
	from := "of the installed " + e.Plugin + " plugin"
	if e.Skills != "" {
		from = "of the skills directory " + e.Skills
	}
	if len(e.Added) > 0 {
		from += " with the added directories " + strings.Join(e.Added, ", ")
	}
	return fmt.Sprintf("the Workflow schemas %s are older than this agent-track, which reads keys they do not define: %s; update the %s plugin or name a skills directory that defines them", from, strings.Join(describe(e.Gaps), "; "), e.Plugin)
}

// describe names each schema with a gap once, with all its undefined keys,
// in the order of the gaps.
func describe(gaps []contract.Gap) []string {
	var out []string
	keys := map[string][]string{}
	for _, gap := range gaps {
		subject := gap.Type + " (" + gap.Schema + ")"
		switch _, seen := keys[subject]; {
		case gap.Problem != contract.KeyUndefined:
			out = append(out, gap.String())
			continue
		case !seen:
			out = append(out, subject)
		}
		keys[subject] = append(keys[subject], gap.Key)
	}
	for i, subject := range out {
		if undefined := keys[subject]; len(undefined) > 0 {
			out[i] = subject + " lacks " + strings.Join(undefined, ", ")
		}
	}
	return out
}

// scope is what every read of a request shares: the host files, the resolver
// of its paths and the schema registry, checked against the keys the library
// reads.
type scope struct {
	disk     files
	resolve  func(string) string
	registry schema.Registry
}

// scope loads the schemas of the request and checks them before any bundle
// is read, so outdated schemas stop the command instead of yielding a model
// with gaps.
func (r Reader) scope(request Request) (scope, error) {
	cwd, err := r.Host.Getwd()
	if err != nil {
		return scope{}, fmt.Errorf("resolve current working directory: %w", err)
	}
	s := scope{disk: files{r.Host}, resolve: func(p string) string {
		if filepath.IsAbs(p) {
			return filepath.ToSlash(filepath.Clean(p))
		}
		return path.Join(filepath.ToSlash(cwd), filepath.ToSlash(p))
	}}
	defaults, err := r.defaults(request, s.disk, s.resolve)
	if err != nil {
		return scope{}, err
	}
	added := make([]string, 0, len(request.Schemas))
	for _, directory := range request.Schemas {
		added = append(added, s.resolve(directory))
	}
	if s.registry, err = open.Registry(open.Directories{Files: s.disk, Paths: added}, defaults); err != nil {
		return scope{}, err
	}
	if gaps := contract.Check(s.registry, workflow.ReadKeys()); len(gaps) > 0 {
		outdated := OutdatedSchemasError{Plugin: request.Plugin, Added: added, Gaps: gaps}
		if outdated.Plugin == "" {
			outdated.Plugin = DefaultPlugin
		}
		if request.Skills != "" {
			outdated.Skills = s.resolve(request.Skills)
		}
		return scope{}, outdated
	}
	return s, nil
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
