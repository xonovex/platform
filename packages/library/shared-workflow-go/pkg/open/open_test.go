package wiring_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/wiring"
)

const (
	planSchema = `{"type":"object","required":["REQUIRED"],"properties":{"schema":{"const":"workflow/plan/1"}}}`
	planText   = "---\ntype: Workflow Plan\nschema: workflow/plan/1\ntitle: P\ngenerated: {by: s/1, at: 2026-10-20T10:00:00Z}\nadded: yes\n---\n"
	logText    = "---\ntype: Workflow Log Entry\nschema: workflow/log-entry/1\ntitle: L\ngenerated: {by: s/1, at: 2026-10-20T10:00:00Z}\n---\n"
)

func schemaWith(required string) string { return strings.Replace(planSchema, "REQUIRED", required, 1) }

func codes(t *testing.T, fsys fs.FileSystem, schemas wiring.Schemas) []string {
	t.Helper()
	result, err := wiring.OpenWith(fsys, goyaml.New(), "bundle", schemas)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range result.Findings {
		out = append(out, f.Code+" "+f.Path+": "+f.Message)
	}
	return out
}

func TestOpen(t *testing.T) {
	fsys := memfs.New(map[string]string{
		"bundle/plan.md":            planText,
		"added/plan.schema.json":    schemaWith("added"),
		"default/plan.schema.json":  schemaWith("defaulted"),
		"default/other.schema.json": `{"type":"object","properties":{"schema":{"const":"workflow/log-entry/1"}}}`,
	})
	tests := []struct {
		name    string
		schemas wiring.Schemas
		want    []string
	}{
		{"no schema reads with a warning", wiring.Schemas{}, []string{"schema plan.md: schema file for workflow/plan/1 not found"}},
		{"a default schema applies", wiring.Schemas{Defaults: []string{"default"}}, []string{"schema plan.md: missing required key defaulted"}},
		{"an added schema wins over a default", wiring.Schemas{Added: []string{"added"}, Defaults: []string{"default"}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := codes(t, fsys, tt.schemas)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("findings %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOpenReturnsTheModel(t *testing.T) {
	fsys := memfs.New(map[string]string{"bundle/plan.md": planText})
	result, err := wiring.OpenWith(fsys, goyaml.New(), "bundle", wiring.Schemas{})
	if err != nil || result.Model == nil || result.Model.Plan == nil || result.Model.Plan.Header.Title != "P" {
		t.Errorf("result %+v error %v", result, err)
	}
}

func TestOpenErrors(t *testing.T) {
	fsys := memfs.New(map[string]string{"bundle/plan.md": planText, "d/a.schema.json": "{}"})
	tests := []struct {
		name    string
		schemas wiring.Schemas
		root    string
		message string
	}{
		{"added directory", wiring.Schemas{Added: []string{"nope"}}, "bundle", "read schema directory nope: "},
		{"default directory", wiring.Schemas{Added: []string{"d"}, Defaults: []string{"nope"}}, "bundle", "read schema directory nope: "},
		{"bundle", wiring.Schemas{}, "nope", "read bundle directory nope: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := wiring.OpenWith(fsys, goyaml.New(), tt.root, tt.schemas)
			if err == nil || !strings.HasPrefix(err.Error(), tt.message) || !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("error %v, want prefix %q", err, tt.message)
			}
			if result.Model != nil || result.Findings != nil {
				t.Errorf("result %+v", result)
			}
		})
	}
}

func TestOpenFamily(t *testing.T) {
	fsys := memfs.New(map[string]string{
		"family/roadmap.md":                 "roadmap",
		"family/b/plan.md":                  planText,
		"family/b/log/2026-10-20-x-aaaa.md": logText,
		"family/a/plan.md":                  "no frontmatter\n",
		"family/a/log/2026-10-20-x-aaaa.md": logText,
		"family/loose/plan.md":              planText,
		"added/plan.schema.json":            schemaWith("added"),
		"added/log-entry.schema.json":       `{"type":"object","properties":{"schema":{"const":"workflow/log-entry/1"}}}`,
	})
	members, family, err := wiring.OpenFamilyWith(fsys, goyaml.New(), "family", wiring.Schemas{Added: []string{"added"}})
	if err != nil || !family || len(members) != 2 {
		t.Fatalf("members %+v family %v error %v", members, family, err)
	}
	if members[0].Name != "a" || members[0].Result.Model != nil {
		t.Errorf("first member %+v", members[0])
	}
	if members[1].Name != "b" || members[1].Result.Model == nil || len(members[1].Result.Findings) != 0 {
		t.Errorf("second member %+v", members[1])
	}
}

func TestOpenFamilyWithNoMember(t *testing.T) {
	fsys := memfs.New(map[string]string{"family/roadmap.md": "roadmap"})
	members, family, err := wiring.OpenFamilyWith(fsys, goyaml.New(), "family", wiring.Schemas{})
	if err != nil || !family || members == nil || len(members) != 0 {
		t.Errorf("members %#v family %v error %v", members, family, err)
	}
}

func TestOpenFamilyOfABundle(t *testing.T) {
	fsys := memfs.New(map[string]string{"bundle/plan.md": planText, "bundle/roadmap.md": "x"})
	members, family, err := wiring.OpenFamilyWith(fsys, goyaml.New(), "bundle", wiring.Schemas{Added: []string{"nope"}})
	if err != nil || family || members != nil {
		t.Errorf("members %v family %v error %v", members, family, err)
	}
}

func TestOpenFamilyErrors(t *testing.T) {
	base := map[string]string{"family/roadmap.md": "r", "family/a/log/x.md": logText}
	tests := []struct {
		name    string
		schemas wiring.Schemas
		root    string
		message string
	}{
		{"root", wiring.Schemas{}, "nope", "read directory nope: "},
		{"schemas", wiring.Schemas{Added: []string{"nope"}}, "family", "read schema directory nope: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members, family, err := wiring.OpenFamilyWith(memfs.New(base), goyaml.New(), tt.root, tt.schemas)
			if err == nil || !strings.HasPrefix(err.Error(), tt.message) || members != nil {
				t.Errorf("members %v error %v", members, err)
			}
			if wantFamily := tt.name == "schemas"; family != wantFamily {
				t.Errorf("family %v, want %v", family, wantFamily)
			}
		})
	}
}

func TestOpenFamilyMemberError(t *testing.T) {
	fsys := memfs.New(map[string]string{"family/roadmap.md": "r", "family/a/log/x.md": logText})
	failing := &failingDir{FileSystem: fsys, path: "family/a"}
	members, family, err := wiring.OpenFamilyWith(failing, goyaml.New(), "family", wiring.Schemas{})
	if err == nil || !strings.HasPrefix(err.Error(), "read bundle directory family/a: ") || !family || members != nil {
		t.Errorf("members %v family %v error %v", members, family, err)
	}
}

// failingDir lets Family list a member and then fails the read of the same
// directory by the bundle walk, the way a directory that vanishes would.
type failingDir struct {
	*memfs.FileSystem
	path  string
	calls int
}

func (f *failingDir) ReadDir(p string) ([]fs.Entry, error) {
	if p == f.path {
		f.calls++
		if f.calls > 1 {
			return nil, errors.New("gone")
		}
	}
	return f.FileSystem.ReadDir(p)
}

func TestRegistry(t *testing.T) {
	fsys := memfs.New(map[string]string{"d/plan.schema.json": schemaWith("x")})
	r, err := wiring.RegistryOf(fsys, wiring.Schemas{Defaults: []string{"d"}})
	if err != nil || len(r.Findings()) != 0 {
		t.Errorf("findings %v error %v", r.Findings(), err)
	}
	r, err = wiring.RegistryOf(fsys, wiring.Schemas{Added: []string{"d"}, Defaults: []string{"d"}})
	if err != nil || len(r.Findings()) != 0 {
		t.Errorf("a schema in both tiers: findings %v error %v", r.Findings(), err)
	}
}
