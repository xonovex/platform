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
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/archtest"
)

// allowed lists, for each package, the packages outside the standard library
// that its non-test files may import. A package that is missing from the table,
// or that imports more than its entry lists, fails the test, so a new dependency
// edge is always a decision in this file.
var allowed = map[string][]string{
	"pkg/completion": {"github.com/spf13/cobra"},
	"pkg/jsonout":    {},
}

func moduleFiles(t *testing.T) []archtest.File {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	files, err := archtest.Load(os.DirFS(filepath.Dir(filepath.Dir(filepath.Dir(here)))), "pkg")
	if err != nil {
		t.Fatal(err)
	}
	return files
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

// TestImportsFollowTheTable keeps the library free of any tool, port and adapter:
// it holds only what a command layer prints.
func TestImportsFollowTheTable(t *testing.T) {
	for _, f := range archtest.Production(moduleFiles(t)) {
		for _, imp := range f.Imports {
			if !archtest.IsStandard(imp) && !slices.Contains(allowed[f.Dir], imp) {
				t.Errorf("%s imports %s; %s may import only %v", f.Path, imp, f.Dir, allowed[f.Dir])
			}
		}
	}
}

// TestNoPackageTouchesTheHost keeps the disk, the environment, the process and
// the network out of the library and out of its unit tests.
func TestNoPackageTouchesTheHost(t *testing.T) {
	for _, f := range moduleFiles(t) {
		for _, imp := range f.Imports {
			if archtest.IsHost(imp) {
				t.Errorf("%s imports %s", f.Path, imp)
			}
		}
	}
}

// TestNoPackagePrintsOrKeepsState keeps the standard streams and the state of
// one caller out of the library.
func TestNoPackagePrintsOrKeepsState(t *testing.T) {
	for _, f := range archtest.Production(moduleFiles(t)) {
		for _, use := range archtest.Prints(f.Syntax) {
			t.Errorf("%s uses %s; write to the io.Writer the caller passes", f.Path, use)
		}
		for _, state := range archtest.PackageState(f.Syntax) {
			t.Errorf("%s declares %s; pass state as a value", f.Path, state)
		}
	}
}
