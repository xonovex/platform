package loader_test

import (
	"errors"
	"path"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

var errBoom = errors.New("boom")

// double wraps memfs so a test can list a path as a link to something that
// exists and make chosen operations fail.
type double struct {
	*memfs.FileSystem
	links    map[string]bool
	readDir  map[string]error
	readFile map[string]error
	stat     map[string]error
}

func newDouble(files map[string]string) *double {
	return &double{FileSystem: memfs.New(files), links: map[string]bool{}, readDir: map[string]error{}, readFile: map[string]error{}, stat: map[string]error{}}
}

func (d *double) ReadDir(p string) ([]fs.Entry, error) {
	if err := d.readDir[p]; err != nil {
		return nil, err
	}
	entries, err := d.FileSystem.ReadDir(p)
	for i, e := range entries {
		if d.links[path.Join(p, e.Name)] {
			entries[i].IsLink, entries[i].IsDir = true, false
		}
	}
	return entries, err
}

func (d *double) ReadFile(p string) ([]byte, error) {
	if err := d.readFile[p]; err != nil {
		return nil, err
	}
	return d.FileSystem.ReadFile(p)
}

func (d *double) Stat(p string) (fs.Info, error) {
	if err := d.stat[p]; err != nil {
		return fs.Info{}, err
	}
	return d.FileSystem.Stat(p)
}

func fileMap(source okf.Source) map[string]string {
	out := map[string]string{}
	for _, f := range source.Files {
		out[f.Path] = f.Text
	}
	return out
}

func TestBundle(t *testing.T) {
	fsys := memfs.New(map[string]string{
		"root/plan.md":                 "plan",
		"root/work/a.md":               "work a",
		"root/work/notes.txt":          "not markdown",
		"root/work/b.MD":               "wrong case",
		"root/work/deep/er/c.md":       "deep",
		"root/.hidden/x.md":            "hidden directory",
		"root/work/.secret.md":         "hidden file",
		"root/.md":                     "hidden by its leading dot",
		"root/empty/keep.txt":          "directory with no markdown",
		"root/bad.md":                  "caf\xc3\xa9 \xff end \xc3",
		"root/dir.md/inner.md":         "a directory named like a file",
		"elsewhere/other.md":           "outside the root",
		"root/not-md-suffix/readme.md": "r",
	})
	fsys.Symlink("root/link.md")
	fsys.Symlink("root/work/linked-dir")
	source, err := loader.Bundle(fsys, "root")
	if err != nil {
		t.Fatal(err)
	}
	wantFiles := map[string]string{
		"plan.md":                 "plan",
		"work/a.md":               "work a",
		"work/deep/er/c.md":       "deep",
		"bad.md":                  "café � end �",
		"dir.md/inner.md":         "a directory named like a file",
		"not-md-suffix/readme.md": "r",
	}
	if got := fileMap(source); !reflect.DeepEqual(got, wantFiles) {
		t.Errorf("files %v", got)
	}
	sort.Strings(source.Links)
	if want := []string{"link.md", "work/linked-dir"}; !reflect.DeepEqual(source.Links, want) {
		t.Errorf("links %v, want %v", source.Links, want)
	}
	sort.Strings(source.Directories)
	wantDirectories := []string{"", "dir.md", "empty", "not-md-suffix", "work", "work/deep", "work/deep/er"}
	if !reflect.DeepEqual(source.Directories, wantDirectories) {
		t.Errorf("directories %v, want %v", source.Directories, wantDirectories)
	}
}

func TestBundleErrors(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*double)
		root    string
		message string
	}{
		{"missing root", func(*double) {}, "missing", "read bundle directory missing: "},
		{"nested directory", func(d *double) { d.readDir["root/work"] = errBoom }, "root", "read bundle directory root/work: "},
		{"file", func(d *double) { d.readFile["root/work/a.md"] = errBoom }, "root", "read bundle file root/work/a.md: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDouble(map[string]string{"root/work/a.md": "a"})
			tt.prepare(d)
			source, err := loader.Bundle(d, tt.root)
			if err == nil || !strings.HasPrefix(err.Error(), tt.message) {
				t.Fatalf("error %v, want prefix %q", err, tt.message)
			}
			if tt.name == "missing root" && !errors.Is(err, fs.ErrNotExist) {
				t.Error("the error does not wrap ErrNotExist")
			}
			if tt.name != "missing root" && !errors.Is(err, errBoom) {
				t.Error("the error does not wrap the cause")
			}
			if len(source.Files) != 0 || len(source.Directories) != 0 || len(source.Links) != 0 {
				t.Errorf("source %+v", source)
			}
		})
	}
}

func TestRoadmap(t *testing.T) {
	file, err := loader.Roadmap(memfs.New(map[string]string{"root/roadmap.md": "a\xffb"}), "root")
	if err != nil || file.Path != "roadmap.md" || file.Text != "a\ufffdb" {
		t.Errorf("file %+v, error %v, want the text with its invalid byte replaced", file, err)
	}
}

func TestRoadmapError(t *testing.T) {
	d := newDouble(map[string]string{"root/roadmap.md": "r"})
	d.readFile["root/roadmap.md"] = errBoom
	file, err := loader.Roadmap(d, "root")
	if err == nil || !strings.HasPrefix(err.Error(), "read roadmap root/roadmap.md: ") || !errors.Is(err, errBoom) || file != (okf.File{}) {
		t.Errorf("file %+v, error %v", file, err)
	}
}

func TestFamily(t *testing.T) {
	member := func(name string) map[string]string {
		return map[string]string{"root/" + name + "/log/2026-10-20-x-aaaa.md": "log"}
	}
	merge := func(maps ...map[string]string) map[string]string {
		out := map[string]string{}
		for _, m := range maps {
			for k, v := range m {
				out[k] = v
			}
		}
		return out
	}
	roadmap := map[string]string{"root/roadmap.md": "roadmap"}
	tests := []struct {
		name    string
		files   map[string]string
		members []string
		family  bool
	}{
		{"members in UTF-16 order", merge(roadmap, member("b"), member("a"), member("￿"), member("\U0001F600")), []string{"a", "b", "\U0001F600", "￿"}, true},
		{"only the directories that hold log/", merge(roadmap, member("a"), map[string]string{
			"root/no-log/plan.md": "p", "root/file-log/log": "a file", "root/stray.md": "s", "root/.hidden/log/x.md": "hidden",
		}), []string{"a"}, true},
		{"a family with no member", roadmap, nil, true},
		{"no roadmap", merge(member("a"), map[string]string{"root/readme.md": "r"}), nil, false},
		{"a plan.md beside the roadmap", merge(roadmap, member("a"), map[string]string{"root/plan.md": "p"}), nil, false},
		{"a log directory beside the roadmap", merge(roadmap, map[string]string{"root/log/x.md": "l"}), nil, false},
		{"a log file beside the roadmap", merge(roadmap, map[string]string{"root/log": "file"}, member("a")), []string{"a"}, true},
		{"roadmap.md is a directory", map[string]string{"root/roadmap.md/x.md": "x"}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members, family, err := loader.Family(memfs.New(tt.files), "root")
			if err != nil || family != tt.family || !reflect.DeepEqual(members, tt.members) {
				t.Errorf("members %q family %v error %v, want %q %v", members, family, err, tt.members, tt.family)
			}
		})
	}
}

func TestFamilyRoadmapLink(t *testing.T) {
	fsys := memfs.New(map[string]string{"root/a/log/x.md": "l"})
	fsys.Symlink("root/roadmap.md")
	if members, family, err := loader.Family(fsys, "root"); err != nil || family || members != nil {
		t.Errorf("members %v family %v error %v", members, family, err)
	}
}

func TestFamilyErrors(t *testing.T) {
	t.Run("root", func(t *testing.T) {
		_, family, err := loader.Family(memfs.New(nil), "root")
		if err == nil || !strings.HasPrefix(err.Error(), "read directory root: ") || !errors.Is(err, fs.ErrNotExist) || family {
			t.Errorf("family %v error %v", family, err)
		}
	})
	t.Run("member", func(t *testing.T) {
		d := newDouble(map[string]string{"root/roadmap.md": "r", "root/a/log/x.md": "l"})
		d.readDir["root/a"] = errBoom
		members, family, err := loader.Family(d, "root")
		if err == nil || !strings.HasPrefix(err.Error(), "read directory root/a: ") || !errors.Is(err, errBoom) || family || members != nil {
			t.Errorf("members %v family %v error %v", members, family, err)
		}
	})
}

func TestSkillSchemaDirectories(t *testing.T) {
	fsys := memfs.New(map[string]string{
		"skills/b/assets/schemas/x.schema.json":       "{}",
		"skills/a/assets/schemas/y.schema.json":       "{}",
		"skills/\U0001F600/assets/schemas/z.json":     "{}",
		"skills/￿/assets/schemas/z.json":              "{}",
		"skills/no-schemas/assets/other.txt":          "x",
		"skills/no-assets/readme.md":                  "x",
		"skills/schemas-file/assets/schemas":          "a file, not a directory",
		"skills/.hidden/assets/schemas/h.schema.json": "{}",
		"skills/loose.md":                             "a file among the skills",
	})
	got, err := loader.SkillSchemaDirectories(fsys, "skills")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"skills/a/assets/schemas",
		"skills/b/assets/schemas",
		"skills/\U0001F600/assets/schemas",
		"skills/￿/assets/schemas",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("directories %q, want %q", got, want)
	}
}

func TestSkillSchemaDirectoriesErrors(t *testing.T) {
	t.Run("skills directory", func(t *testing.T) {
		got, err := loader.SkillSchemaDirectories(memfs.New(nil), "skills")
		if err == nil || !strings.HasPrefix(err.Error(), "read skills directory skills: ") || !errors.Is(err, fs.ErrNotExist) || got != nil {
			t.Errorf("directories %v error %v", got, err)
		}
	})
	t.Run("stat", func(t *testing.T) {
		d := newDouble(map[string]string{"skills/a/assets/schemas/x.schema.json": "{}"})
		d.stat["skills/a/assets/schemas"] = errBoom
		got, err := loader.SkillSchemaDirectories(d, "skills")
		if err == nil || !strings.HasPrefix(err.Error(), "stat skills/a/assets/schemas: ") || !errors.Is(err, errBoom) || got != nil {
			t.Errorf("directories %v error %v", got, err)
		}
	})
}

func TestSchemas(t *testing.T) {
	d := newDouble(map[string]string{
		"one/b.schema.json":            "b",
		"one/a.schema.json":            "a",
		"one/c.schema.json.bak":        "ignored",
		"one/notes.txt":                "ignored",
		"one/bad.schema.json":          "\xff{}",
		"one/real.schema.json":         "linked file",
		"one/dir.schema.json/x":        "a directory by the name of a schema",
		"one/folder.schema.json/inner": "target of a link to a directory",
		"two/z.schema.json":            "z",
		"empty/readme.md":              "none",
	})
	d.links["one/real.schema.json"] = true
	d.links["one/folder.schema.json"] = true
	d.Symlink("one/dangling.schema.json")
	got, err := loader.Schemas(d, []string{"one", "empty", "two"}, loader.Default)
	if err != nil {
		t.Fatal(err)
	}
	want := []schema.Source{
		{File: "one/a.schema.json", Text: "a", Tier: loader.Default},
		{File: "one/b.schema.json", Text: "b", Tier: loader.Default},
		{File: "one/bad.schema.json", Text: "�{}", Tier: loader.Default},
		{File: "one/real.schema.json", Text: "linked file", Tier: loader.Default},
		{File: "two/z.schema.json", Text: "z", Tier: loader.Default},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sources %+v, want %+v", got, want)
	}
}

func TestSchemasTiers(t *testing.T) {
	fsys := memfs.New(map[string]string{"d/a.schema.json": "a"})
	for _, tier := range []int{loader.Added, loader.Default} {
		got, err := loader.Schemas(fsys, []string{"d"}, tier)
		if err != nil || len(got) != 1 || got[0].Tier != tier {
			t.Errorf("tier %d: %+v %v", tier, got, err)
		}
	}
	if loader.Added >= loader.Default {
		t.Error("an added directory must come before a default one")
	}
	if got, err := loader.Schemas(fsys, nil, loader.Added); err != nil || got != nil {
		t.Errorf("no directory: %v %v", got, err)
	}
}

func TestSchemasErrors(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		got, err := loader.Schemas(memfs.New(nil), []string{"missing"}, loader.Added)
		if err == nil || !strings.HasPrefix(err.Error(), "read schema directory missing: ") || !errors.Is(err, fs.ErrNotExist) || got != nil {
			t.Errorf("sources %v error %v", got, err)
		}
	})
	t.Run("file", func(t *testing.T) {
		d := newDouble(map[string]string{"d/a.schema.json": "a"})
		d.readFile["d/a.schema.json"] = errBoom
		got, err := loader.Schemas(d, []string{"d"}, loader.Added)
		if err == nil || !strings.HasPrefix(err.Error(), "read schema d/a.schema.json: ") || !errors.Is(err, errBoom) || got != nil {
			t.Errorf("sources %v error %v", got, err)
		}
	})
}
