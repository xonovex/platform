//go:build integration

package parity_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/wiring"
)

// base is a valid eval bundle with a work package, ready and waiting work
// items, depends_on and decisions.
const base = "defining-work-items/evals/files/writes-an-approved-cut-under-an-existing-package/plans/invoice-feed"

const (
	portal  = "work/portal-invoice-feed-c5rt.md"
	publish = "work/publish-invoice-events-m2qd.md"
	retire  = "work/retire-nightly-export-q7wd.md"
	method  = "decisions/delivery-method-b3ne.md"
)

// edit is one change to a copy of the base bundle.
type edit struct {
	file string
	old  string
	new  string
}

// mutation breaks the base bundle in one way. rename moves a file before the
// edits apply; create adds a file.
type mutation struct {
	name   string
	edits  []edit
	rename [2]string
	create map[string]string
}

var mutations = []mutation{
	{name: "ready work that waits on a decision", edits: []edit{{retire, "readiness: waiting", "readiness: ready"}}},
	{name: "waiting work without waits_on", edits: []edit{{retire, "waits_on:\n  - decisions/nightly-retention-7k2f\n", ""}}},
	{name: "a depends_on cycle", edits: []edit{{publish, "criteria:", "depends_on:\n  - work/portal-invoice-feed-c5rt\ncriteria:"}}},
	{name: "a relation to its own file", edits: []edit{{portal, "  - work/publish-invoice-events-m2qd", "  - work/portal-invoice-feed-c5rt"}}},
	{name: "a relation to a missing file", edits: []edit{{portal, "  - work/publish-invoice-events-m2qd", "  - work/missing-item-zz22"}}},
	{name: "a parent that is no work package", edits: []edit{{portal, "kind: work-item", "kind: work-item\nparent: work/publish-invoice-events-m2qd"}}},
	{name: "a decision list naming work", edits: []edit{{publish, "  - decisions/delivery-method-b3ne", "  - work/portal-invoice-feed-c5rt"}}},
	{name: "a schema name outside the pattern", edits: []edit{{publish, "schema: workflow/work-item/1", "schema: workflow/work-item/one"}}},
	{name: "a schema version without a schema file", edits: []edit{{publish, "schema: workflow/work-item/1", "schema: workflow/work-item/2"}}},
	{name: "a value outside an enum", edits: []edit{{portal, "readiness: ready", "readiness: soon"}}},
	{name: "a missing required key", edits: []edit{{portal, "title: Show the feed in the portal\n", ""}}},
	{name: "a criterion id outside the pattern", edits: []edit{{portal, "  - id: c1", "  - id: x1"}}},
	{name: "an empty team", edits: []edit{{portal, "team: Portal", "team: \"\""}}},
	{name: "a repeated depends_on entry", edits: []edit{{portal, "  - work/publish-invoice-events-m2qd", "  - work/publish-invoice-events-m2qd\n  - work/publish-invoice-events-m2qd"}}},
	{name: "a list where a string belongs", edits: []edit{{portal, "team: Portal", "team: [Portal]"}}},
	{name: "an empty criteria list", edits: []edit{{portal, "criteria:\n  - id: c1\n    text: A published invoice is listed on the portal invoices page.\n    verification: Open the invoices page for a test customer.\n", "criteria: []\n"}}},
	{name: "a repeated criterion id", edits: []edit{{portal, "criteria:\n", "criteria:\n  - id: c1\n    text: Another.\n    verification: Look.\n"}}},
	{name: "a timestamp without an offset", edits: []edit{{portal, "at: 2026-10-22T09:00:00+02:00", "at: 2026-10-22T09:00:00"}}},
	{name: "a footnote without a source", edits: []edit{{portal, "\n---\n", "\n---\n\nSee the feed.[^feed]\n\n[^feed]: The feed.\n"}}},
	{name: "a source that is never cited", edits: []edit{{portal, "kind: work-item", "kind: work-item\nsources:\n  - {resource: https://example.org/feed, id: feed}"}}},
	{name: "a superseded_by without deprecation", edits: []edit{{method, "owner: Billing", "owner: Billing\nsuperseded_by: decisions/nightly-retention-7k2f"}}},
	{name: "a deprecated decision without a replacement", edits: []edit{{method, "owner: Billing", "owner: Billing\nstatus: deprecated"}}},
	{name: "a YAML anchor", edits: []edit{{portal, "team: Portal", "team: &team Portal"}}},
	{name: "a YAML alias without an anchor", edits: []edit{{portal, "team: Portal", "team: *team"}}},
	{name: "a YAML flow pair", edits: []edit{{portal, "team: Portal", "team: Portal\ntags: [a: 1]"}}},
	{name: "a duplicate key", edits: []edit{{portal, "team: Portal", "team: Portal\nteam: Billing"}}},
	{name: "a frontmatter that never closes", edits: []edit{{portal, "verification: Open the invoices page for a test customer.\n---", "verification: Open the invoices page for a test customer."}}},
	{name: "a file without frontmatter", edits: []edit{{portal, "---\ntype: Workflow Work Item", "type: Workflow Work Item"}}},
	{name: "a file without a type", edits: []edit{{portal, "type: Workflow Work Item\n", ""}}},
	{name: "a work item in the decisions directory", rename: [2]string{portal, "decisions/portal-invoice-feed-c5rt.md"}},
	{name: "a work file name without a suffix", rename: [2]string{portal, "work/PortalFeed.md"}},
	{name: "a root index of another version", create: map[string]string{"index.md": "---\nokf_version: \"0.1\"\n---\n"}},
	{name: "frontmatter in a nested index", create: map[string]string{"work/index.md": "---\ntype: Index\n---\n"}},
}

// checked counts the findings of the validator outside the generated files,
// which it leaves out for a directory whose files already have an error.
func checked(ref reference) int {
	count := 0
	for _, f := range ref.Findings {
		if !strings.HasPrefix(f.Message, "generated file ") {
			count++
		}
	}
	return count
}

func copyBundle(t *testing.T, from string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "bundle")
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
	return to
}

func apply(t *testing.T, dir string, m mutation) {
	t.Helper()
	if m.rename[0] != "" {
		if err := os.Rename(filepath.Join(dir, m.rename[0]), filepath.Join(dir, m.rename[1])); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range m.create {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range m.edits {
		file := filepath.Join(dir, e.file)
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), e.old) {
			t.Fatalf("%s holds no %q", e.file, e.old)
		}
		if err := os.WriteFile(file, []byte(strings.Replace(string(data), e.old, e.new, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestTheLibraryAgreesWithTheValidatorOnBrokenBundles breaks a valid bundle in
// one way per case. Each case must add a finding of the validator and of the
// library, so no case passes because nothing was found.
func TestTheLibraryAgreesWithTheValidatorOnBrokenBundles(t *testing.T) {
	skills := skillsDirectory(t)
	defaults, err := wiring.DefaultSchemas(skills)
	if err != nil {
		t.Fatal(err)
	}
	schemas := wiring.Schemas{Defaults: defaults}
	origin := filepath.Join(skills, filepath.FromSlash(base))
	before := validate(t, skills, origin)
	baseline, err := wiring.Open(origin, schemas)
	if err != nil {
		t.Fatal(err)
	}
	compare(t, "base", "", baseline, before)
	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			dir := copyBundle(t, origin)
			apply(t, dir, m)
			after := validate(t, skills, dir)
			result, err := wiring.Open(dir, schemas)
			if err != nil {
				t.Fatal(err)
			}
			compare(t, m.name, "", result, after)
			if checked(after) <= checked(before) {
				t.Errorf("the validator finds nothing new: %v", after.Findings)
			}
			if len(result.Findings) <= len(baseline.Findings) {
				t.Errorf("the library finds nothing new; the validator reports %v", after.Findings)
			}
		})
	}
}
