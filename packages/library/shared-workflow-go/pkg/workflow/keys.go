package workflow

import "sort"

// DocumentKeys lists the keys the decoder of one document type reads. A key
// path joins key names with a dot, and a name that holds a list of objects
// carries [] before the dot of the keys of its entries, as in findings[].review.
// A container is listed before its entries, so a schema must define it too.
type DocumentKeys struct {
	// Type is the type name of the document, as in its type key.
	Type string
	// Schema is the schema name the library reads for the type.
	Schema string
	// Keys holds the key paths, the header keys first.
	Keys []string
}

// headerKeys are the keys every document shares; the schemas define them in
// the common header that each type extends.
var headerKeys = []string{
	"type", "schema", "title", "description",
	"generated", "generated.by", "generated.at",
	"verified", "verified.by", "verified.at", "verified[].by", "verified[].at",
	"status", "stale_after",
	"sources", "sources[].resource", "sources[].id", "sources[].title", "sources[].author", "sources[].last_modified", "sources[].usage_count",
	"tags", "resource",
}

// ownKeys are the keys each type reads beyond the header.
var ownKeys = map[string][]string{
	"Workflow Plan": {
		"owners", "repositories", "repositories[].name", "repositories[].resource",
		"success_criteria", "success_criteria[].id", "success_criteria[].text", "skills_to_consult",
	},
	"Workflow Decision": {
		"state", "owner", "depends_on", "blocks", "supersedes", "superseded_by",
		"answers", "answers[].research", "answers[].question",
		"accepts", "accepts[].work", "accepts[].criterion",
	},
	"Workflow Work Item": {
		"kind", "parent", "team", "repository", "readiness", "waits_on", "depends_on", "decisions",
		"criteria", "criteria[].id", "criteria[].text", "criteria[].verification", "skills_to_consult",
	},
	"Workflow Log Entry": {
		"skill", "action", "authorization", "account", "touched",
		"dispositions", "dispositions[].source", "dispositions[].item", "dispositions[].disposition", "dispositions[].rationale", "dispositions[].touched",
	},
	"Workflow Research": {
		"subject", "kind", "roles", "questions", "questions[].id", "questions[].text", "corrects",
		"page_corrections", "page_corrections[].id", "page_corrections[].page", "page_corrections[].text", "skills_to_consult",
	},
	"Workflow Critique": {
		"plan", "lenses", "blind", "findings",
		"findings[].id", "findings[].title", "findings[].severity", "findings[].confidence", "findings[].pass", "findings[].review",
		"findings[].section", "findings[].failure_mode", "findings[].evidence", "findings[].direction",
	},
	"Workflow Implementation Notes": {
		"work", "worktree", "branch", "tasks", "tasks[].id", "tasks[].concern", "tasks[].summary",
		"decision_notes", "decision_notes[].decision", "decision_notes[].location", "decision_notes[].note",
		"checks", "checks[].command", "checks[].result", "self_check", "self_check[].criterion", "self_check[].result",
	},
	"Workflow Verdict": {
		"work", "worktree_hash_method", "worktree_hash", "change_hash_method", "change_hash", "source",
		"results", "results[].criterion", "results[].result", "results[].evidence",
	},
	"Workflow Commit Message":           {"work", "branch", "follows", "paths"},
	"Workflow Pull Request Description": {"work", "base", "head", "verdict", "verdict_matches"},
	"Workflow Inline Comment":           {"work", "path", "line", "side", "marker", "label", "decision"},
	"Workflow Close-out Record": {
		"plan", "package", "result", "source",
		"criteria", "criteria[].criterion", "criteria[].success_criterion", "criteria[].status", "criteria[].gate", "criteria[].owner", "criteria[].evidence",
		"blockers", "blockers[].name", "blockers[].kind", "blockers[].owner", "blockers[].gates",
		"register", "register[].question", "register[].owner", "register[].recommendation", "register[].recorded",
		"seeds", "seeds[].title",
	},
	roadmapType: {"changes", "changes[].bundle", "changes[].depends_on"},
}

// ReadKeys returns, for every document type of the model and for the roadmap,
// the keys the decoders read, sorted by type name. A consumer checks the
// schemas it loaded against the list before it reads a bundle: a schema that
// lacks a key leaves the typed field of that key empty.
func ReadKeys() []DocumentKeys {
	schemas := map[string]string{roadmapType: roadmapSchema}
	for name, k := range kinds {
		schemas[name] = k.schema
	}
	out := make([]DocumentKeys, 0, len(schemas))
	for name, schema := range schemas {
		keys := append(append([]string(nil), headerKeys...), ownKeys[name]...)
		out = append(out, DocumentKeys{Type: name, Schema: schema, Keys: keys})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}
