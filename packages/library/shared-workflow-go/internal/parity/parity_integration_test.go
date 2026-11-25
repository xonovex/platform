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

// compare checks one bundle result against the reference findings of that
// bundle, whose paths carry prefix.
func compare(t *testing.T, name, prefix string, result bundle.Result, ref reference) {
	t.Helper()
	exact := map[string]bool{}
	files := map[string]bool{}
	var blocking []string
	for _, f := range ref.Findings {
		if !strings.HasPrefix(f.Path, "/") && !strings.HasPrefix(f.Path, prefix) {
			continue
		}
		path := strings.TrimPrefix(f.Path, prefix)
		exact[key(path, f.Line, level(f.Severity), f.Message)] = true
		if f.Severity == "error" {
			files[path] = true
			if !strings.HasPrefix(f.Message, "generated file ") {
				blocking = append(blocking, path+": "+f.Message)
			}
		}
	}
	own := false
	for _, f := range result.Findings {
		if f.Code == report.Model {
			own = true
			continue
		}
		if f.Code == report.Frontmatter {
			if !files[f.Path] {
				t.Errorf("%s: %s has a frontmatter finding the validator does not report: %s", name, f.Path, f)
			}
			continue
		}
		if !exact[key(f.Path, f.Line, f.Level, f.Message)] {
			t.Errorf("%s: the validator does not report %s", name, f)
		}
	}
	if len(blocking) == 0 && result.Model == nil && !own {
		t.Errorf("%s: the validator reports no error outside the generated files, but the library returns no model: %v", name, result.Findings)
	}
	if len(blocking) > 0 && result.Model != nil {
		t.Errorf("%s: the library returns a model for a bundle the validator rejects: %v", name, blocking)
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
		members, isFamily, err := wiring.OpenFamily(dir, schemas)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if isFamily {
			for _, member := range members {
				compare(t, name+"/"+member.Name, member.Name+"/", member.Result, ref)
				checked++
			}
			continue
		}
		result, err := wiring.Open(dir, schemas)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		compare(t, name, "", result, ref)
		checked++
	}
	if checked == 0 {
		t.Fatal("no eval bundle was found")
	}
	t.Logf("compared %d bundles", checked)
}
