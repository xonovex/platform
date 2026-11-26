//go:build integration

package parity_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/osfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/loader"
)

// bundleDirectories lists every directory under root that holds log/, which
// makes it a bundle, in path order.
func bundleDirectories(t *testing.T, root string) []string {
	t.Helper()
	var dirs []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "log" {
			dirs = append(dirs, filepath.Dir(path))
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(dirs)
	return dirs
}

type fixmeNote struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// referenceNotes runs plan-bundle.py fixme on a bundle.
func referenceNotes(t *testing.T, skills, dir string) []fixmeNote {
	t.Helper()
	command := exec.Command("uv", "run", "--quiet", filepath.Join(skills, "recording-handoff", "scripts", "plan-bundle.py"), "fixme", dir, "--format", "json")
	command.Dir = t.TempDir()
	output, err := command.Output()
	if err != nil {
		t.Fatalf("plan-bundle.py fixme %s: %v", dir, err)
	}
	var parsed struct {
		Notes []fixmeNote `json:"notes"`
	}
	if err := json.Unmarshal(output, &parsed); err != nil {
		t.Fatalf("parse the notes of %s: %v\n%s", dir, err, output)
	}
	return parsed.Notes
}

// libraryNotes reads a bundle from disk and finds its notes with pkg/body.
func libraryNotes(t *testing.T, dir string) []fixmeNote {
	t.Helper()
	source, err := loader.Bundle(osfs.New(), dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	out := []fixmeNote{}
	for _, n := range body.Notes(source.Files) {
		out = append(out, fixmeNote{Path: n.Path, Line: n.Line, Text: n.Text})
	}
	return out
}

func compareNotes(t *testing.T, skills, dir, name string) int {
	t.Helper()
	want, got := referenceNotes(t, skills, dir), libraryNotes(t, dir)
	if want == nil {
		want = []fixmeNote{}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: the library found\n%+v\nplan-bundle.py fixme found\n%+v", name, got, want)
	}
	return len(want)
}

const head = "---\ntype: Workflow Decision\nschema: workflow/decision/1\ntitle: \"FIXME: a value\"\ndescription: <!-- FIXME in the frontmatter -->\n---\n"

// mentions holds a document for each note form and for each kind of mention
// that is not a note, so both tools must agree on every one.
var mentions = map[string]string{
	"plan.md": head + "# Plan\n\n<!-- FIXME: a comment note -->\n<!-- FIXME without a colon -->\n<!--\n  FIXME: a comment\n  over lines\n-->\n" +
		"The cap holds. <!-- FIXME: a comment after text --> Then more.\nFIXME: a line note\n  FIXME: indented\n\tFIXME: after a tab\n" +
		"- FIXME: dash\n* FIXME: star\n+ FIXME: plus\n12. FIXME: numbered\n  - FIXME: nested\nFIXME: trailing white space \t \n" +
		"FIXME: a line <!-- FIXME: and its comment -->\n<!-- `x` FIXME -->\n<!-- `é` FIXME: über -->\n",
	"decisions/mentions-aaaa.md": head + "Run `FIXME: x` and `<!-- FIXME: y -->` here.\n`FIXME: z`\n" +
		"```\nFIXME: in a backtick fence\n<!-- FIXME: in a fence -->\n```\n~~~md\nFIXME: in a tilde fence\n~~~\n" +
		"````\n```\n~~~\nFIXME: still inside\n````\n<!-- see\n```\nFIXME: hidden\n```\n-->\n" +
		"This line says FIXME: mid-sentence.\nfixme: lower\nFixme: mixed\n<!-- fixme -->\n~~FIXME: struck~~\nFIXME later\n- FIXME soon\n" +
		"> FIXME: quoted\n-FIXME: tight\n1) FIXME: paren\n<!-- note: FIXME: inner -->\n<!-- a\nFIXME: inside a comment\n-->\n",
	"notes/no-frontmatter.md":  "FIXME: a file without frontmatter\n<!-- FIXME: here too -->\n",
	"notes/unclosed.md":        "---\ntitle: x\nFIXME: an unclosed frontmatter is body\n",
	"notes/crlf.md":            "---\r\ntitle: x\r\n---\r\nFIXME: a\r\nFIXME: b\rFIXME: c\r\n<!-- FIXME:\r\n two -->\r\n",
	"notes/bom.md":             "\ufeff---\ntitle: x\n---\nFIXME: after a byte order mark\n",
	"notes/bom-plain.md":       "\ufeffFIXME: a byte order mark without frontmatter\n",
	"Zeta.md":                  "FIXME: upper case sorts first\n",
	"index.md":                 "FIXME: a generated index\n",
	"log.md":                   "FIXME: the generated log\n",
	"decisions/index.md":       "FIXME: a generated index\n",
	"log/2026-11-26-x-aaaa.md": "FIXME: a log entry\n<!-- FIXME: a log entry -->\n",
	"notes/log/inner.md":       "FIXME: only the log directory of the bundle is skipped\n",
	"notes/readme.txt":         "FIXME: not a Markdown file\n",
}

// TestTheLibraryFindsTheNotesOfTheValidator covers c6: pkg/body and
// plan-bundle.py fixme find the same notes in documents with each note form
// and each kind of mention, and in every bundle of the workflow plugin and of
// this repository.
func TestTheLibraryFindsTheNotesOfTheValidator(t *testing.T) {
	if _, err := exec.LookPath("uv"); err != nil {
		t.Fatal("uv runs the reference validator and must be on PATH")
	}
	skills := skillsDirectory(t)
	t.Run("each note form and each mention", func(t *testing.T) {
		dir := t.TempDir()
		for path, text := range mentions {
			file := filepath.Join(dir, filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if found := compareNotes(t, skills, dir, "mentions"); found < 25 {
			t.Errorf("the documents hold %d notes; every note form must be present", found)
		}
	})
	t.Run("every bundle", func(t *testing.T) {
		roots := []string{filepath.Dir(skills), filepath.Join(skills, "..", "..", "..", "..", "..", "plans")}
		checked, found := 0, 0
		for _, root := range roots {
			for _, dir := range bundleDirectories(t, root) {
				name, _ := filepath.Rel(filepath.Dir(skills), dir)
				found += compareNotes(t, skills, dir, name)
				checked++
			}
		}
		if checked == 0 {
			t.Fatal("no bundle was found")
		}
		t.Logf("compared the notes of %d bundles, %d notes", checked, found)
	})
}
