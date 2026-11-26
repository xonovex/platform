//go:build integration

// Package parity runs the library and the reference validator,
// plan-bundle.py of the recording-handoff skill, on the bundles in the evals of
// the workflow skills. Every finding the library reports must be one the
// validator reports, and every bundle the validator accepts must yield a
// model. The library leaves only one check to the validator, whether the
// generated index and log files are current, so a bundle with any other error
// must yield no model. A finding of the frontmatter code carries the message of the YAML
// adapter, so only its file is compared. A finding of the model code is the
// library's own: a valid document that the typed model does not read.
package parity_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/wiring"
)

type reference struct {
	Findings []struct {
		Path     string `json:"path"`
		Line     int    `json:"line"`
		Severity string `json:"severity"`
		Message  string `json:"message"`
	} `json:"findings"`
	Bundles []string `json:"bundles"`
}

func skillsDirectory(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	skills, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(here), "..", "..", "..", "..", "runtime", "plugin", "plugin-workflow", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	return skills
}

func validate(t *testing.T, skills, dir string) reference {
	t.Helper()
	command := exec.Command("uv", "run", "--quiet", filepath.Join(skills, "recording-handoff", "scripts", "plan-bundle.py"), "validate", dir, "--format", "json")
	// Outside the skills tree the validator prints the absolute path of a
	// schema file, as the library does.
	command.Dir = t.TempDir()
	output, err := command.Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		t.Fatalf("plan-bundle.py validate %s: %v", dir, err)
	}
	var parsed reference
	if err := json.Unmarshal(output, &parsed); err != nil {
		t.Fatalf("parse the report of %s: %v\n%s", dir, err, output)
	}
	return parsed
}

func key(path string, line int, level findings.Level, message string) string {
	return strings.Join([]string{path, strconv.Itoa(line), string(level), message}, "\x00")
}

func level(severity string) findings.Level {
	if severity == "error" {
		return findings.Fail
	}
	return findings.Warn
}

// scope maps the path of a finding of the validator to the path the library
// reports, and tells whether the finding belongs to the result under test.
type scope func(path string) (string, bool)

// within is the scope of one member of a family, whose paths carry prefix, or
// of a bundle when the prefix is empty. A finding on an absolute path, such as
// a schema file, belongs to every scope.
func within(prefix string) scope {
	return func(path string) (string, bool) {
		if !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, prefix) {
			return "", false
		}
		return strings.TrimPrefix(path, prefix), true
	}
}

// roadmapScope is the scope of the roadmap of a family, whose findings carry
// the bare path roadmap.md; the member findings carry a directory.
func roadmapScope(path string) (string, bool) {
	return path, strings.HasPrefix(path, "/") || !strings.Contains(path, "/")
}

// expectation holds the findings of the validator in one scope: each as a key,
// the files that have an error, and the errors that are not about a generated
// file.
type expectation struct {
	exact    map[string]bool
	files    map[string]bool
	blocking []string
}

func expect(ref reference, in scope) expectation {
	e := expectation{exact: map[string]bool{}, files: map[string]bool{}}
	for _, f := range ref.Findings {
		path, ok := in(f.Path)
		if !ok {
			continue
		}
		e.exact[key(path, f.Line, level(f.Severity), f.Message)] = true
		if f.Severity == "error" {
			e.files[path] = true
			if !strings.HasPrefix(f.Message, "generated file ") {
				e.blocking = append(e.blocking, path+": "+f.Message)
			}
		}
	}
	return e
}

// agree reports each finding of the library that the validator does not report
// and returns whether a finding of the model code was among them.
func (e expectation) agree(t *testing.T, name string, found []findings.Finding) (own bool) {
	t.Helper()
	for _, f := range found {
		if f.Code == report.Model {
			own = true
			continue
		}
		if f.Code == report.Frontmatter {
			if !e.files[f.Path] {
				t.Errorf("%s: %s has a frontmatter finding the validator does not report: %s", name, f.Path, f)
			}
			continue
		}
		if !e.exact[key(f.Path, f.Line, f.Level, f.Message)] {
			t.Errorf("%s: the validator does not report %s", name, f)
		}
	}
	return own
}

// compare checks one bundle result against the reference findings in its scope.
func compare(t *testing.T, name string, in scope, result bundle.Result, ref reference) {
	t.Helper()
	e := expect(ref, in)
	own := e.agree(t, name, result.Findings)
	if len(e.blocking) == 0 && result.Model == nil && !own {
		t.Errorf("%s: the validator reports no error outside the generated files, but the library returns no model: %v", name, result.Findings)
	}
	if len(e.blocking) > 0 && result.Model != nil {
		t.Errorf("%s: the library returns a model for a bundle the validator rejects: %v", name, e.blocking)
	}
}

// compareRoadmap checks the roadmap findings of a family against the
// reference findings on the roadmap. The roadmap has no model, so the library
// must report a failure exactly when the validator reports an error.
func compareRoadmap(t *testing.T, name string, found []findings.Finding, ref reference) {
	t.Helper()
	e := expect(ref, roadmapScope)
	e.agree(t, name, found)
	if len(e.blocking) > 0 && !report.Fails(found) {
		t.Errorf("%s: the library reports no failure for a roadmap the validator rejects: %v", name, e.blocking)
	}
}

func TestTheLibraryAgreesWithTheValidator(t *testing.T) {
	if _, err := exec.LookPath("uv"); err != nil {
		t.Fatal("uv runs the reference validator and must be on PATH")
	}
	skills := skillsDirectory(t)
	defaults, err := wiring.DefaultSchemas(skills)
	if err != nil {
		t.Fatal(err)
	}
	schemas := wiring.Schemas{Defaults: defaults}
	dirs, err := filepath.Glob(filepath.Join(skills, "*", "evals", "files", "*", "plans", "*"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(dirs)
	checked := 0
	for _, dir := range dirs {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		name, _ := filepath.Rel(skills, dir)
		ref := validate(t, skills, dir)
		family, isFamily, err := wiring.OpenFamily(dir, schemas)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if isFamily {
			compareRoadmap(t, name+"/roadmap.md", family.RoadmapFindings, ref)
			checked++
			for _, member := range family.Members {
				compare(t, name+"/"+member.Name, within(member.Name+"/"), member.Result, ref)
				checked++
			}
			continue
		}
		result, err := wiring.Open(dir, schemas)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		compare(t, name, within(""), result, ref)
		checked++
	}
	if checked == 0 {
		t.Fatal("no eval bundle was found")
	}
	t.Logf("compared %d bundles", checked)
}
