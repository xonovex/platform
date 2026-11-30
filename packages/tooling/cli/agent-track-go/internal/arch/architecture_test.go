//go:build arch

// Package arch holds the architecture fitness tests of agent-track. They read
// the source tree, so they carry the arch build tag and run in the go-test-arch
// task, not in the unit run. Each test locks one structural invariant:
//
//   - TestConcreteLeavesHaveOneImporter: only the composition root imports a
//     concrete adapter of this module, of shared-workflow-go or of
//     shared-core-go.
//   - TestLibraryImportsFollowTheTable: the module uses only the shared
//     libraries of the table, and none that launches or confines a process.
//   - TestNoInternalPackageTouchesTheOperatingSystem: no internal package
//     imports os, os/exec, runtime or syscall; the composition root hands each
//     the OS adapter of shared-core-go.
//   - TestInternalPackagesDoNotPrint: output goes through a logger or writer.
//   - TestApplicationCoreNamesNoAdapter: the reader, its Snapshot core, its
//     change and tree-check ports, its server, its HTML adapter and its test
//     inputs name no disk, YAML, change detection or tree-check adapter; the
//     Snapshot core and the ports do not reach back into the reader, nothing
//     below the server reaches up into it, the server names no page renderer,
//     the HTML adapter and the Markdown renderer serve nothing, and the URL
//     scheme and the graph layout write no markup.
//   - TestCommandLayerUsesOnlyItsEntryPoints: the cobra adapter reaches the
//     application through the reader and the server only.
//   - TestCommandLayerReachesNoPort: the cobra adapter selects no port of the
//     values it hands to the core; it prints to their Out only.
package arch

import (
	"go/ast"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/archtest"
)

const modPath = "github.com/xonovex/platform/packages/tooling/cli/agent-track-go"

// libraryPrefix starts the import path of every shared library.
const libraryPrefix = "github.com/xonovex/platform/packages/library/"

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(here)))
}

// moduleFiles parses the non-test source of cmd and internal, the packages the
// module builds.
func moduleFiles(t *testing.T) []archtest.File {
	t.Helper()
	files, err := archtest.Load(os.DirFS(moduleRoot(t)), "cmd", "internal")
	if err != nil {
		t.Fatal(err)
	}
	return archtest.Production(files)
}

// filesIn returns the files of the package at dir, without its subpackages.
func filesIn(files []archtest.File, dir string) []archtest.File {
	var out []archtest.File
	for _, f := range files {
		if f.Dir == dir {
			out = append(out, f)
		}
	}
	return out
}

// filesUnder returns the files of the package at dir and of every package
// below it.
func filesUnder(files []archtest.File, dir string) []archtest.File {
	var out []archtest.File
	for _, f := range files {
		if f.Dir == dir || strings.HasPrefix(f.Dir, dir+"/") {
			out = append(out, f)
		}
	}
	return out
}

// dirImports returns the import paths of the package at dir.
func dirImports(files []archtest.File, dir string) []string {
	var imports []string
	for _, f := range filesIn(files, dir) {
		imports = append(imports, f.Imports...)
	}
	return imports
}

// concrete names, for each adapter of this module, of shared-workflow-go and of
// shared-core-go, the only packages that may import it from non-test code. An
// adapter of a library is keyed by its import path.
var concrete = map[string][]string{
	libraryPrefix + "shared-core-go/pkg/oshost":                 {"cmd/agent-track"},
	libraryPrefix + "shared-workflow-go/pkg/frontmatter/goyaml": {"cmd/agent-track"},
	"internal/workflow/change/polling":                          {"cmd/agent-track"},
	"internal/workflow/change/osnotify":                         {"cmd/agent-track"},
	"internal/workflow/html":                                    {"cmd/agent-track"},
	// osnotify implements the notifier port that the watching adapter declares.
	"internal/workflow/change/watching": {"cmd/agent-track", "internal/workflow/change/osnotify"},
	"internal/workflow/treecheck/git":   {"cmd/agent-track"},
}

// packageImports returns the non-test imports of every package of the module,
// keyed by the directory of the package relative to the module root.
func packageImports(t *testing.T) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, f := range moduleFiles(t) {
		out[f.Dir] = append(out[f.Dir], f.Imports...)
	}
	return out
}

// concreteKey returns the key of imp in the concrete table: the module-relative
// directory of a package of this module, or the import path of any other.
func concreteKey(imp string) string {
	if rel, inside := strings.CutPrefix(imp, modPath+"/"); inside {
		return rel
	}
	return imp
}

func TestConcreteLeavesHaveOneImporter(t *testing.T) {
	imports := packageImports(t)
	for leaf, importers := range concrete {
		for _, importer := range importers {
			if !slices.ContainsFunc(imports[importer], func(imp string) bool { return concreteKey(imp) == leaf }) {
				t.Errorf("the concrete table names %s, which %s does not import", leaf, importer)
			}
		}
	}
	for dir, paths := range imports {
		for _, imp := range paths {
			if importers, isLeaf := concrete[concreteKey(imp)]; isLeaf && !slices.Contains(importers, dir) {
				t.Errorf("%s imports the concrete leaf %s; only %v may", dir, imp, importers)
			}
		}
	}
}

// libraries are the shared libraries the module may import from non-test code.
// The tool reads bundles, so it needs nothing that launches a run.
var libraries = []string{"shared-agent-go", "shared-cli-go", "shared-contract-go", "shared-core-go", "shared-workflow-go"}

func TestLibraryImportsFollowTheTable(t *testing.T) {
	used := map[string]bool{}
	for dir, paths := range packageImports(t) {
		for _, imp := range paths {
			rest, shared := strings.CutPrefix(imp, libraryPrefix)
			if !shared {
				continue
			}
			library, _, _ := strings.Cut(rest, "/")
			used[library] = true
			if !slices.Contains(libraries, library) {
				t.Errorf("%s imports %s; the module may use only %v", dir, imp, libraries)
			}
		}
	}
	for _, library := range libraries {
		if !used[library] {
			t.Errorf("the table names %s, which no package imports", library)
		}
	}
}

func TestNoInternalPackageTouchesTheOperatingSystem(t *testing.T) {
	banned := map[string]bool{"os": true, "os/exec": true, "runtime": true, "syscall": true}
	for _, f := range filesUnder(moduleFiles(t), "internal") {
		for _, imp := range f.Imports {
			if banned[imp] {
				t.Errorf("%s imports %s; reach the machine through a port", f.Path, imp)
			}
		}
	}
}

func TestInternalPackagesDoNotPrint(t *testing.T) {
	for _, f := range filesUnder(moduleFiles(t), "internal") {
		for _, use := range archtest.Prints(f.Syntax) {
			t.Errorf("%s calls %s", f.Path, use)
		}
	}
}

func TestApplicationCoreNamesNoAdapter(t *testing.T) {
	files := moduleFiles(t)
	adapters := []string{
		"github.com/spf13/cobra",
		modPath + "/internal/cmd",
		libraryPrefix + "shared-core-go/pkg/oshost",
		libraryPrefix + "shared-contract-go/pkg/fs/osfs",
		libraryPrefix + "shared-workflow-go/pkg/frontmatter/goyaml",
		libraryPrefix + "shared-workflow-go/pkg/wiring",
		"github.com/fsnotify/fsnotify",
		modPath + "/internal/workflow/change/osnotify",
		modPath + "/internal/workflow/change/polling",
		modPath + "/internal/workflow/change/watching",
		modPath + "/internal/workflow/treecheck/git",
	}
	// The server and the HTML adapter sit above the reader, the Snapshot core and the
	// ports, which therefore name neither.
	viewer := []string{modPath + "/internal/workflow/serve", modPath + "/internal/workflow/html"}
	below := append(append([]string{}, adapters...), viewer...)
	for pkg, banned := range map[string][]string{
		"workflow":              below,
		"workflow/snapshot":     append([]string{modPath + "/internal/workflow"}, below...),
		"workflow/change":       append([]string{modPath + "/internal/workflow"}, below...),
		"workflow/treecheck":    append([]string{modPath + "/internal/workflow"}, below...),
		"workflow/workflowtest": below,
		"workflow/serve":        append([]string{modPath + "/internal/workflow/html"}, adapters...),
		"workflow/html":         append([]string{"net", "net/http", modPath + "/internal/workflow/serve"}, adapters...),
		"workflow/route":        append([]string{"net/http", "html", "html/template", modPath + "/internal/workflow/serve", modPath + "/internal/workflow/html", modPath + "/internal/workflow/snapshot"}, adapters...),
		"workflow/markdown":     append([]string{"net", "net/http", modPath + "/internal/workflow/serve", modPath + "/internal/workflow/html"}, adapters...),
		"workflow/screen/graph": append([]string{"net", "net/http", "html", "html/template", modPath + "/internal/workflow/serve", modPath + "/internal/workflow/html", modPath + "/internal/workflow/snapshot"}, adapters...),
	} {
		for _, imp := range dirImports(files, "internal/"+pkg) {
			for _, b := range banned {
				// The reader is banned alone: the ports and cores below it are
				// not part of it.
				if imp == b || (b != modPath+"/internal/workflow" && strings.HasPrefix(imp, b+"/")) {
					t.Errorf("internal/%s imports adapter %s", pkg, imp)
				}
			}
		}
	}
}

// commandImports lists, for each non-standard package internal/cmd may import,
// the identifiers it may name of it; nil allows every identifier. The cobra
// layer is a driving adapter: a rule that decides belongs to the application
// core, which the adapter reaches through the reader and the server.
var commandImports = map[string]map[string]bool{
	"github.com/spf13/cobra": nil,
	// What every tool prints in the same form.
	libraryPrefix + "shared-cli-go/pkg/completion": nil,
	libraryPrefix + "shared-cli-go/pkg/jsonout":    nil,
	modPath + "/internal/workflow":                 nil,
	// The serve command hands its request to the server.
	modPath + "/internal/workflow/serve": {"Server": true},
}

func TestCommandLayerUsesOnlyItsEntryPoints(t *testing.T) {
	for _, f := range filesUnder(moduleFiles(t), "internal/cmd") {
		names := map[string]string{}
		for _, spec := range f.Syntax.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			if archtest.IsStandard(imported) {
				continue
			}
			if _, ok := commandImports[imported]; !ok {
				t.Errorf("%s imports %s; reach the application through workflow and its server", f.Path, imported)
				continue
			}
			name := path.Base(imported)
			if spec.Name != nil {
				name = spec.Name.Name
			}
			names[name] = imported
		}
		ast.Inspect(f.Syntax, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			imported, named := names[pkg.Name]
			if allowed := commandImports[imported]; named && allowed != nil && !allowed[sel.Sel.Name] {
				t.Errorf("%s names %s.%s; that rule belongs to the application core", f.Path, pkg.Name, sel.Sel.Name)
			}
			return true
		})
	}
}

// dependency is a type that carries ports: the directory of its package and
// its name.
type dependency struct{ dir, name string }

// commandDependencies are the types that carry the ports the cobra adapter
// hands to the core, by package name.
var commandDependencies = map[string]dependency{
	"workflow": {"internal/workflow", "Reader"},
	"serve":    {"internal/workflow/serve", "Server"},
}

// dependencyNames returns the names that f declares, as a parameter, a result,
// a struct field or a variable, with a type of commandDependencies.
func dependencyNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	isDependencies := func(expr ast.Expr) bool {
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		pkg, ok := sel.X.(*ast.Ident)
		return ok && commandDependencies[pkg.Name].name == sel.Sel.Name
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.Field:
			if isDependencies(node.Type) {
				for _, name := range node.Names {
					names[name.Name] = true
				}
			}
		case *ast.ValueSpec:
			if isDependencies(node.Type) {
				for _, name := range node.Names {
					names[name.Name] = true
				}
			}
		}
		return true
	})
	return names
}

// portFields returns the fields of every type of commandDependencies except
// Out, read from the source of its package.
func portFields(t *testing.T, files []archtest.File) map[string]bool {
	t.Helper()
	fields := map[string]bool{}
	for pkg, typ := range commandDependencies {
		found := false
		for _, f := range filesIn(files, typ.dir) {
			ast.Inspect(f.Syntax, func(n ast.Node) bool {
				spec, ok := n.(*ast.TypeSpec)
				if !ok || spec.Name.Name != typ.name {
					return true
				}
				found = true
				for _, field := range spec.Type.(*ast.StructType).Fields.List {
					for _, name := range field.Names {
						fields[name.Name] = name.Name != "Out"
					}
				}
				return false
			})
		}
		if !found {
			t.Errorf("package %s declares no type %s", pkg, typ.name)
		}
	}
	return fields
}

// TestCommandLayerReachesNoPort lets a command call the methods of the values
// that carry the ports and print to their Out, and select no other field. A
// command that selects a port, such as the host, the decoder or the plugin store, reads
// the machine or a bundle itself and so decides what the core decides.
func TestCommandLayerReachesNoPort(t *testing.T) {
	files := moduleFiles(t)
	ports := portFields(t, files)
	for _, f := range filesUnder(files, "internal/cmd") {
		carriers := dependencyNames(f.Syntax)
		ast.Inspect(f.Syntax, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); ok && carriers[x.Name] && ports[sel.Sel.Name] {
				t.Errorf("%s selects %s.%s; pass the dependencies to the core", f.Path, x.Name, sel.Sel.Name)
			}
			return true
		})
	}
}
