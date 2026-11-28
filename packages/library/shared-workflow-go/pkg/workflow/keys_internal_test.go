package workflow

import (
	"slices"
	"sort"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
)

// headerText holds every header key but verified, which has two shapes.
const headerText = "title: T\ndescription: D\ngenerated: {by: skill/1, at: 2026-10-20T10:00:00Z}\nstatus: stable\nstale_after: 2027-01-01T00:00:00Z\n" +
	"sources:\n  - {resource: r, id: i, title: t, author: a, last_modified: 2026-09-01T00:00:00Z, usage_count: 1}\ntags: [a]\nresource: r\n"

var verifiedShapes = []string{
	"verified: {by: a/1, at: 2026-10-21T10:00:00Z}\n",
	"verified:\n  - {by: a/1, at: 2026-10-21T10:00:00Z}\n",
}

// fixtures holds, for each document type, a file path and a document that
// carries one entry for every list the decoder reads.
var fixtures = map[string][2]string{
	"Workflow Plan": {"plan.md", "owners: [o]\nrepositories:\n  - {name: n, resource: r}\nsuccess_criteria:\n  - {id: s1, text: t}\nskills_to_consult: [s]\n"},
	"Workflow Decision": {"decisions/d-aaaa.md", "state: settled\nowner: o\ndepends_on: [decisions/a-aaaa]\nblocks: [work/w-aaaa]\nsupersedes: [decisions/b-aaaa]\nsuperseded_by: decisions/c-aaaa\n" +
		"answers:\n  - {research: research/r-aaaa, question: q}\naccepts:\n  - {work: work/w-aaaa, criterion: c1}\n"},
	"Workflow Work Item": {"work/w-aaaa.md", "kind: work-item\nparent: work/p-aaaa\nteam: t\nrepository: r\nreadiness: ready\nwaits_on: [decisions/a-aaaa]\ndepends_on: [work/x-aaaa]\ndecisions: [decisions/a-aaaa]\n" +
		"criteria:\n  - {id: c1, text: t, verification: v}\nskills_to_consult: [s]\n"},
	"Workflow Log Entry": {"log/2026-10-20-x-aaaa.md", "skill: revising-plan\naction: Update\nauthorization: a\naccount: a\ntouched: [plan]\n" +
		"dispositions:\n  - {source: s, item: i, disposition: applied, rationale: r, touched: [plan]}\n"},
	"Workflow Research": {"research/r-aaaa.md", "subject: s\nkind: k\nroles: [r]\nquestions:\n  - {id: q, text: t}\ncorrects: [plan]\npage_corrections:\n  - {id: p1, page: p, text: t}\nskills_to_consult: [s]\n"},
	"Workflow Critique": {"critiques/c-aaaa.md", "plan: plan\nlenses: [red-team]\nblind: true\n" +
		"findings:\n  - {id: f1, title: t, severity: high, confidence: likely, pass: first, review: confirmed, section: s, failure_mode: m, evidence: e, direction: d}\n"},
	"Workflow Implementation Notes": {"implementation/w-aaaa/notes.md", "work: work/w-aaaa\nworktree: w\nbranch: b\ntasks:\n  - {id: t1, concern: c, summary: s}\n" +
		"decision_notes:\n  - {decision: decisions/a-aaaa, location: a.go:1, note: n}\nchecks:\n  - {command: c, result: r}\nself_check:\n  - {criterion: c1, result: met}\n"},
	"Workflow Verdict": {"verdicts/v-aaaa.md", "work: work/w-aaaa\nworktree_hash_method: git\nworktree_hash: abc\nchange_hash_method: git\nchange_hash: def\nsource: independent\n" +
		"results:\n  - {criterion: c1, result: pass, evidence: e}\n"},
	"Workflow Commit Message":           {"deliveries/w-aaaa/commit-messages/c-aaaa.md", "work: work/w-aaaa\nbranch: b\nfollows: deliveries/w-aaaa/commit-messages/b-aaaa\npaths: [a.go]\n"},
	"Workflow Pull Request Description": {"deliveries/w-aaaa/pull-request.md", "work: work/w-aaaa\nbase: main\nhead: b\nverdict: verdicts/v-aaaa\nverdict_matches: true\n"},
	"Workflow Inline Comment":           {"deliveries/w-aaaa/comments/abcd.md", "work: work/w-aaaa\npath: a.go\nline: 1\nside: right\nmarker: m\nlabel: decision\ndecision: decisions/a-aaaa\n"},
	"Workflow Close-out Record": {"close-out.md", "plan: plan\npackage: work/p-aaaa\nresult: met\nsource: independent\n" +
		"criteria:\n  - {criterion: c, success_criterion: s1, status: gated, gate: g, owner: o, evidence: e}\n" +
		"blockers:\n  - {name: n, kind: residue, owner: o, gates: [g]}\nregister:\n  - {question: q, owner: o, recommendation: r, recorded: true}\nseeds:\n  - {title: t}\n"},
}

const roadmapFixture = "changes:\n  - {bundle: a, depends_on: [b]}\n"

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// TestReadKeysAreTheKeysTheDecodersRead decodes a complete document of every
// type, in both shapes of verified, and compares the key paths that the
// decoders read with the list of ReadKeys. A decoder that reads a key the list
// lacks, or a list that holds a key no decoder reads, fails here.
func TestReadKeysAreTheKeysTheDecodersRead(t *testing.T) {
	read := map[string]map[string]bool{}
	trace := func(documentType, path string) {
		if read[documentType] == nil {
			read[documentType] = map[string]bool{}
		}
		read[documentType][path] = true
	}
	head := func(name, schema string) string {
		return "type: " + name + "\nschema: " + schema + "\n" + headerText
	}
	text := func(name, schema, extra, verified string) string {
		return "---\n" + head(name, schema) + verified + extra + "---\nbody\n"
	}
	schemas := map[string]string{}
	for _, document := range ReadKeys() {
		schemas[document.Type] = document.Schema
	}
	for _, verified := range verifiedShapes {
		var source okf.Source
		for name, fixture := range fixtures {
			source.Files = append(source.Files, okf.File{Path: fixture[0], Text: text(name, schemas[name], fixture[1], verified)})
		}
		decode(okf.Load(source, goyaml.New()), trace)
		d := okf.Load(okf.Source{Files: []okf.File{{Path: "roadmap.md", Text: text(roadmapType, roadmapSchema, roadmapFixture, verified)}}}, goyaml.New()).Documents[0]
		if roadmap, found := decodeRoadmap(d, trace); roadmap == nil || len(found) != 0 {
			t.Fatalf("the roadmap fixture does not decode: %v", found)
		}
	}
	for _, document := range ReadKeys() {
		got, want := sorted(read[document.Type]), slices.Clone(document.Keys)
		sort.Strings(want)
		if !slices.Equal(got, want) {
			for _, key := range got {
				if !slices.Contains(want, key) {
					t.Errorf("%s: a decoder reads %s, which the list does not hold", document.Type, key)
				}
			}
			for _, key := range want {
				if !slices.Contains(got, key) {
					t.Errorf("%s: the list holds %s, which no decoder reads", document.Type, key)
				}
			}
		}
		delete(read, document.Type)
	}
	for name := range read {
		t.Errorf("%s: a decoder reads keys of a type the list does not hold", name)
	}
	if len(fixtures)+1 != len(ReadKeys()) {
		t.Errorf("%d fixtures for %d types", len(fixtures)+1, len(ReadKeys()))
	}
}
