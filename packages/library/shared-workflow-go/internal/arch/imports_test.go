//go:build arch

// Package arch holds the architecture fitness tests of the library. They read
// the source tree, so they carry the arch build tag and run in the go-test-arch
// task, not in the unit run.
package arch

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/archtest"
)

const (
	module    = "github.com/xonovex/platform/packages/library/shared-workflow-go"
	libraries = "github.com/xonovex/platform/packages/library/"
)

// allowed lists, for each package, the packages of this module and of the
// other libraries it may import from its non-test files. A package missing
// from the table, or one that imports more than its entry lists, fails the
// test, so a new dependency edge is always a decision in this file.
var allowed = map[string][]string{
	"pkg/ecma":               {},
	"pkg/pointer":            {},
	"pkg/timestamp":          {},
	"pkg/report":             {"shared-contract-go/pkg/findings", "pkg/ecma"},
	"pkg/frontmatter":        {},
	"pkg/frontmatter/goyaml": {"pkg/frontmatter", "pkg/pointer"},
	"pkg/okf":                {"shared-contract-go/pkg/findings", "pkg/ecma", "pkg/frontmatter", "pkg/pointer", "pkg/report", "pkg/timestamp"},
	"pkg/schema":             {"shared-contract-go/pkg/findings", "pkg/ecma", "pkg/pointer", "pkg/report", "pkg/timestamp"},
	"pkg/body":               {"pkg/ecma", "pkg/okf"},
	"pkg/check":              {"shared-contract-go/pkg/findings", "pkg/body", "pkg/ecma", "pkg/okf", "pkg/pointer", "pkg/report", "pkg/schema", "pkg/timestamp"},
	"pkg/workflow":           {"shared-contract-go/pkg/findings", "pkg/ecma", "pkg/okf", "pkg/report", "pkg/timestamp"},
	"pkg/bundle":             {"shared-contract-go/pkg/findings", "pkg/check", "pkg/frontmatter", "pkg/okf", "pkg/report", "pkg/schema", "pkg/workflow"},
	"pkg/workpackage":        {"pkg/ecma", "pkg/workflow"},
	"pkg/progress":           {"pkg/ecma", "pkg/provenance", "pkg/workflow"},
	"pkg/next":               {"pkg/progress", "pkg/workflow", "pkg/workpackage"},
	"pkg/trace":              {"pkg/body", "pkg/ecma", "pkg/workflow"},
	"pkg/provenance":         {"pkg/workflow"},
	"pkg/activity":           {"pkg/ecma", "pkg/provenance", "pkg/workflow"},
	"pkg/loader":             {"shared-contract-go/pkg/fs", "pkg/ecma", "pkg/okf", "pkg/schema"},
	"pkg/contract":           {"pkg/schema", "pkg/workflow"},
	"pkg/open":               {"shared-contract-go/pkg/findings", "shared-contract-go/pkg/fs", "pkg/bundle", "pkg/frontmatter", "pkg/loader", "pkg/okf", "pkg/schema", "pkg/workflow"},
	"pkg/wiring":             {"shared-contract-go/pkg/fs/osfs", "pkg/bundle", "pkg/frontmatter/goyaml", "pkg/loader", "pkg/open", "pkg/schema"},
}

// adapters bind a port to a concrete technology. Only the composition root
// imports them from non-test code.
var adapters = []string{"pkg/frontmatter/goyaml", "shared-contract-go/pkg/fs/osfs", "shared-contract-go/pkg/fs/memfs"}

// thirdParty lists the packages that may import a module outside the standard
// library and the libraries, with the module each may use.
var thirdParty = map[string]string{
	"pkg/frontmatter/goyaml": "go.yaml.in/yaml/v3",
}

// moduleFiles parses the module's source, without the fitness tests themselves.
func moduleFiles(t *testing.T) []archtest.File {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	files, err := archtest.Load(os.DirFS(filepath.Dir(filepath.Dir(filepath.Dir(here)))), "pkg", "internal")
	if err != nil {
		t.Fatal(err)
	}
	var out []archtest.File
	for _, f := range files {
		if f.Dir != "internal/arch" {
			out = append(out, f)
		}
	}
	return out
}

// relative names an import of this module or of another library the way the
// tables do, and reports whether it is one.
func relative(imp string) (string, bool) {
	if rel, inside := strings.CutPrefix(imp, module+"/"); inside {
		return rel, true
	}
	return strings.CutPrefix(imp, libraries)
}

// TestEveryPackageIsDeclared fails for a package missing from the table and for
// a table entry with no package.
func TestEveryPackageIsDeclared(t *testing.T) {
	present := map[string]bool{}
	for _, f := range archtest.Production(moduleFiles(t)) {
		present[f.Dir] = true
	}
	for dir := range present {
		if _, ok := allowed[dir]; !ok {
			t.Errorf("package %s is not declared in the allowed table", dir)
		}
	}
	for dir := range allowed {
		if !present[dir] {
			t.Errorf("the allowed table names %s, which has no Go files", dir)
		}
	}
}

// TestImportsFollowTheTable keeps the dependency direction of the hexagon: the
// pure core knows only values and ports, the loader knows the file-system
// port, and only the composition root knows the adapters.
func TestImportsFollowTheTable(t *testing.T) {
	for _, f := range archtest.Production(moduleFiles(t)) {
		permitted := allowed[f.Dir]
		for _, imp := range f.Imports {
			rel, ours := relative(imp)
			if ours && !slices.Contains(permitted, rel) {
				t.Errorf("%s imports %s; %s may import only %v", f.Path, rel, f.Dir, permitted)
			}
		}
	}
}

// TestOnlyTheCompositionRootImportsAdapters keeps the concrete technology
// behind the ports. A unit test may bind memfs, the in-memory double, and
// goyaml, which decodes values in memory; the parity test binds the real disk.
func TestOnlyTheCompositionRootImportsAdapters(t *testing.T) {
	for _, f := range moduleFiles(t) {
		if f.Dir == "pkg/wiring" || f.Dir == "internal/parity" {
			continue
		}
		for _, imp := range f.Imports {
			rel, ours := relative(imp)
			if !ours || !slices.Contains(adapters, rel) {
				continue
			}
			if f.Test && rel != "shared-contract-go/pkg/fs/osfs" {
				continue
			}
			t.Errorf("%s imports the adapter %s; only pkg/wiring may", f.Path, rel)
		}
	}
}

// TestOnlyDeclaredAdaptersImportThirdParty keeps the core on the standard
// library and the libraries.
func TestOnlyDeclaredAdaptersImportThirdParty(t *testing.T) {
	for _, f := range moduleFiles(t) {
		for _, imp := range f.Imports {
			if _, ours := relative(imp); ours || archtest.IsStandard(imp) {
				continue
			}
			want, ok := thirdParty[f.Dir]
			if !ok || !strings.HasPrefix(imp, want) {
				t.Errorf("%s imports %s; %s may import no module outside the standard library and the libraries except %q", f.Path, imp, f.Dir, want)
			}
		}
	}
}

// TestNothingTouchesTheHost keeps the real disk, environment, process and
// network out of the library: osfs, which only the composition root binds, is
// the one way to the disk. Only an integration test, which builds under its own
// tag, reaches the host itself.
func TestNothingTouchesTheHost(t *testing.T) {
	for _, f := range moduleFiles(t) {
		if f.BuildsOnlyWith("integration") {
			continue
		}
		for _, imp := range f.Imports {
			if archtest.IsHost(imp) {
				t.Errorf("%s imports %s; reach the disk through the fs port", f.Path, imp)
			}
		}
	}
}

// TestNoPackageReadsTheClock keeps time an input: a function takes the instant
// it needs as an argument.
func TestNoPackageReadsTheClock(t *testing.T) {
	for _, f := range moduleFiles(t) {
		if archtest.ReadsClock(f.Syntax) {
			t.Errorf("%s reads the clock with time.Now, time.Since or time.Until; pass the instant in", f.Path)
		}
	}
}

// TestNoPackagePrints keeps the standard streams out of the library: a result
// is a return value.
func TestNoPackagePrints(t *testing.T) {
	for _, f := range archtest.Production(moduleFiles(t)) {
		for _, use := range archtest.Prints(f.Syntax) {
			t.Errorf("%s uses %s; return the value instead", f.Path, use)
		}
	}
}

// TestNoPackageKeepsState keeps every package free of state that one caller
// could change under another.
func TestNoPackageKeepsState(t *testing.T) {
	for _, f := range archtest.Production(moduleFiles(t)) {
		for _, state := range archtest.PackageState(f.Syntax) {
			t.Errorf("%s declares %s; pass state as a value", f.Path, state)
		}
	}
}
