package open_test

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

const (
	planSchema = `{"type":"object","required":["REQUIRED"],"properties":{"schema":{"const":"workflow/plan/1"}}}`
	planText   = "---\ntype: Workflow Plan\nschema: workflow/plan/1\ntitle: P\ngenerated: {by: s/1, at: 2026-10-20T10:00:00Z}\nadded: yes\n---\n"
	logText    = "---\ntype: Workflow Log Entry\nschema: workflow/log-entry/1\ntitle: L\ngenerated: {by: s/1, at: 2026-10-20T10:00:00Z}\n---\n"
)

func schemaWith(required string) string { return strings.Replace(planSchema, "REQUIRED", required, 1) }

// tiers names the added and default schema directories of one file system.
type tiers struct{ added, defaults []string }

func registry(fsys fs.Reader, schemas tiers) (schema.Registry, error) {
	return open.Registry(open.Directories{Files: fsys, Paths: schemas.added}, open.Directories{Files: fsys, Paths: schemas.defaults})
}

func read(fsys fs.Reader, root string, schemas tiers) (open.Member, error) {
	r, err := registry(fsys, schemas)
	if err != nil {
		return open.Member{}, err
	}
	source, result, err := open.Bundle(fsys, goyaml.New(), root, r)
	return open.Member{Source: source, Result: result}, err
}

func family(fsys fs.Reader, root string, schemas tiers) (open.FamilyResult, bool, error) {
	r, err := registry(fsys, schemas)
	if err != nil {
		return open.FamilyResult{}, false, err
	}
	return open.Family(fsys, goyaml.New(), root, r)
}

func codes(t *testing.T, fsys fs.Reader, schemas tiers) []string {
	t.Helper()
	member, err := read(fsys, "bundle", schemas)
	if err != nil {
		t.Fatal(err)
	}
	result := member.Result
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
		schemas tiers
		want    []string
	}{
		{"no schema reads with a warning", tiers{}, []string{"schema plan.md: schema file for workflow/plan/1 not found"}},
		{"a default schema applies", tiers{defaults: []string{"default"}}, []string{"schema plan.md: missing required key defaulted"}},
		{"an added schema wins over a default", tiers{added: []string{"added"}, defaults: []string{"default"}}, nil},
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
	member, err := read(fsys, "bundle", tiers{})
	result := member.Result
	if err != nil || result.Model == nil || result.Model.Plan == nil || result.Model.Plan.Header.Title != "P" {
		t.Errorf("result %+v error %v", result, err)
	}
}

func TestOpenErrors(t *testing.T) {
	fsys := memfs.New(map[string]string{"bundle/plan.md": planText, "d/a.schema.json": "{}"})
	tests := []struct {
		name    string
		schemas tiers
		root    string
		message string
	}{
		{"added directory", tiers{added: []string{"nope"}}, "bundle", "read schema directory nope: "},
		{"default directory", tiers{added: []string{"d"}, defaults: []string{"nope"}}, "bundle", "read schema directory nope: "},
		{"bundle", tiers{}, "nope", "read bundle directory nope: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			member, err := read(fsys, tt.root, tt.schemas)
			result := member.Result
			if err == nil || !strings.HasPrefix(err.Error(), tt.message) || !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("error %v, want prefix %q", err, tt.message)
			}
			if result.Model != nil || result.Findings != nil {
				t.Errorf("result %+v", result)
			}
		})
	}
}

const roadmapText = "---\ntype: Workflow Roadmap\nschema: workflow/roadmap/1\nchanges:\n  - bundle: a\n    depends_on: []\n  - bundle: b\n    depends_on: [a]\n---\n"

func TestOpenFamily(t *testing.T) {
	fsys := memfs.New(map[string]string{
		"family/roadmap.md":                 roadmapText,
		"family/b/plan.md":                  planText,
		"family/b/log/2026-10-20-x-aaaa.md": logText,
		"family/a/plan.md":                  "no frontmatter\n",
		"family/a/log/2026-10-20-x-aaaa.md": logText,
		"family/loose/plan.md":              planText,
		"added/plan.schema.json":            schemaWith("added"),
		"added/log-entry.schema.json":       `{"type":"object","properties":{"schema":{"const":"workflow/log-entry/1"}}}`,
	})
	result, isFamily, err := family(fsys, "family", tiers{added: []string{"added"}})
	if err != nil || !isFamily || len(result.Members) != 2 {
		t.Fatalf("result %+v family %v error %v", result, isFamily, err)
	}
	members := result.Members
	if members[0].Name != "a" || members[0].Result.Model != nil {
		t.Errorf("first member %+v", members[0])
	}
	if members[1].Name != "b" || members[1].Result.Model == nil || len(members[1].Result.Findings) != 0 {
		t.Errorf("second member %+v", members[1])
	}
	if files := members[1].Source.Files; len(files) != 2 || files[0].Path != "plan.md" || files[1].Path != "log/2026-10-20-x-aaaa.md" {
		t.Errorf("second member files %+v, want the files it was read from", files)
	}
	if len(result.RoadmapFindings) != 1 || result.RoadmapFindings[0].Path != "roadmap.md" || result.RoadmapFindings[0].Code != "schema" {
		t.Errorf("roadmap findings %v, want the warning for the roadmap schema the registry lacks", result.RoadmapFindings)
	}
	wantChanges := []workflow.RoadmapChange{{Bundle: "a"}, {Bundle: "b", DependsOn: []string{"a"}}}
	if result.Roadmap == nil || !reflect.DeepEqual(result.Roadmap.Changes, wantChanges) {
		t.Errorf("roadmap %+v, want the changes %+v from the same read", result.Roadmap, wantChanges)
	}
}

func TestOpenFamilyChecksTheRoadmapAgainstTheMembers(t *testing.T) {
	fsys := memfs.New(map[string]string{
		"family/roadmap.md":                 "---\ntype: Workflow Roadmap\nschema: workflow/roadmap/1\nchanges:\n  - bundle: a\n    depends_on: [ghost]\n---\n",
		"family/a/log/2026-10-20-x-aaaa.md": logText,
		"family/b/log/2026-10-20-x-aaaa.md": logText,
		"schemas/roadmap.schema.json":       `{"$id": "workflow/roadmap/1", "type": "object", "required": ["changes"]}`,
		"schemas/log-entry.schema.json":     `{"type":"object","properties":{"schema":{"const":"workflow/log-entry/1"}}}`,
	})
	result, isFamily, err := family(fsys, "family", tiers{defaults: []string{"schemas"}})
	if err != nil || !isFamily {
		t.Fatalf("family %v error %v", isFamily, err)
	}
	var got []string
	for _, f := range result.RoadmapFindings {
		got = append(got, f.Path+":"+strconv.Itoa(f.Line)+": "+f.Message)
	}
	if result.Roadmap != nil {
		t.Errorf("a roadmap with a failing finding is decoded: %+v", result.Roadmap)
	}
	want := []string{
		"roadmap.md:4: member bundle is not listed in changes: b",
		"roadmap.md:6: depends_on names no member bundle: ghost",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("roadmap findings %q, want %q", got, want)
	}
}

func TestOpenFamilyWithNoMember(t *testing.T) {
	fsys := memfs.New(map[string]string{"family/roadmap.md": roadmapText})
	result, isFamily, err := family(fsys, "family", tiers{})
	if err != nil || !isFamily || result.Members == nil || len(result.Members) != 0 {
		t.Errorf("result %#v family %v error %v", result, isFamily, err)
	}
}

func TestOpenFamilyOfABundle(t *testing.T) {
	fsys := memfs.New(map[string]string{"bundle/plan.md": planText, "bundle/roadmap.md": "x"})
	result, isFamily, err := family(fsys, "bundle", tiers{})
	if err != nil || isFamily || result.Members != nil || result.RoadmapFindings != nil || result.Roadmap != nil {
		t.Errorf("result %v family %v error %v", result, isFamily, err)
	}
}

func TestOpenFamilyErrors(t *testing.T) {
	base := map[string]string{"family/roadmap.md": "r", "family/a/log/x.md": logText}
	tests := []struct {
		name    string
		schemas tiers
		root    string
		message string
	}{
		{"root", tiers{}, "nope", "read directory nope: "},
		{"schemas", tiers{added: []string{"nope"}}, "family", "read schema directory nope: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, isFamily, err := family(memfs.New(base), tt.root, tt.schemas)
			if err == nil || !strings.HasPrefix(err.Error(), tt.message) || result.Members != nil || result.RoadmapFindings != nil {
				t.Errorf("result %v error %v", result, err)
			}
			if isFamily {
				t.Error("family = true, want false on an error before the family is known")
			}
		})
	}
}

func TestOpenFamilyRoadmapError(t *testing.T) {
	fsys := memfs.New(map[string]string{"family/roadmap.md": "r", "family/a/log/x.md": logText})
	failing := &failingFile{FileSystem: fsys, path: "family/roadmap.md"}
	result, isFamily, err := family(failing, "family", tiers{})
	if err == nil || !strings.HasPrefix(err.Error(), "read roadmap family/roadmap.md: ") || !isFamily || result.Members != nil || result.RoadmapFindings != nil {
		t.Errorf("result %v family %v error %v", result, isFamily, err)
	}
}

func TestOpenFamilyMemberError(t *testing.T) {
	fsys := memfs.New(map[string]string{"family/roadmap.md": "r", "family/a/log/x.md": logText})
	failing := &failingDir{FileSystem: fsys, path: "family/a"}
	result, isFamily, err := family(failing, "family", tiers{})
	if err == nil || !strings.HasPrefix(err.Error(), "read bundle directory family/a: ") || !isFamily || result.Members != nil || result.RoadmapFindings != nil {
		t.Errorf("result %v family %v error %v", result, isFamily, err)
	}
}

// failingFile fails the read of one file.
type failingFile struct {
	*memfs.FileSystem
	path string
}

func (f *failingFile) ReadFile(p string) ([]byte, error) {
	if p == f.path {
		return nil, errors.New("gone")
	}
	return f.FileSystem.ReadFile(p)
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
	r, err := registry(fsys, tiers{defaults: []string{"d"}})
	if err != nil || len(r.Findings()) != 0 {
		t.Errorf("findings %v error %v", r.Findings(), err)
	}
	r, err = registry(fsys, tiers{added: []string{"d"}, defaults: []string{"d"}})
	if err != nil || len(r.Findings()) != 0 {
		t.Errorf("a schema in both tiers: findings %v error %v", r.Findings(), err)
	}
}

func TestRegistryTiersReadTheirOwnFileSystems(t *testing.T) {
	added := memfs.New(map[string]string{"s/plan.schema.json": schemaWith("from-added")})
	defaults := memfs.New(map[string]string{"s/plan.schema.json": schemaWith("added")})
	r, err := open.Registry(open.Directories{Files: added, Paths: []string{"s"}}, open.Directories{Files: defaults, Paths: []string{"s"}})
	if err != nil {
		t.Fatal(err)
	}
	source, result, err := open.Bundle(memfs.New(map[string]string{"bundle/plan.md": planText}), goyaml.New(), "bundle", r)
	if len(source.Files) != 1 || source.Files[0].Path != "plan.md" || source.Files[0].Text != planText {
		t.Errorf("source %+v, want the plan as read", source)
	}
	if err != nil || len(result.Findings) != 1 || result.Findings[0].Message != "missing required key from-added" {
		t.Errorf("findings %v error %v, want the added schema to apply", result.Findings, err)
	}
}

func TestRegistryWithoutDirectoriesNeedsNoFileSystem(t *testing.T) {
	r, err := open.Registry(open.Directories{}, open.Directories{})
	if err != nil || len(r.Findings()) != 0 {
		t.Errorf("findings %v error %v", r.Findings(), err)
	}
}
