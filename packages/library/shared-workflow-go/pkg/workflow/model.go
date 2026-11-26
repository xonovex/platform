// Package workflow is the typed model of a Workflow bundle: one Go type for
// each document type of schema version 1, read from the frontmatter of a
// bundle that passed its checks. A document of a type the package does not
// know belongs to an extension and stays out of the model; a known type with
// another schema version is a finding, never a guess.
package workflow

import (
	"sort"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/timestamp"
)

// ConceptID is the path of a file inside its bundle without .md.
type ConceptID string

// Status is the lifecycle of a document.
type Status string

const (
	// Draft is content a skill wrote that the invoker has not confirmed.
	Draft Status = "draft"
	// Stable is confirmed content; an absent status means stable.
	Stable Status = "stable"
	// Deprecated is content that is no longer current.
	Deprecated Status = "deprecated"
)

// Event records who produced or confirmed content, and when.
type Event struct {
	By string
	At time.Time
}

// Source is one entry of the sources of a document. LastModified is the zero
// time and UsageCount zero when absent.
type Source struct {
	Resource     string
	ID           string
	Title        string
	Author       string
	LastModified time.Time
	UsageCount   int
}

// Header holds the keys every Workflow document shares. StaleAfter is the zero
// time when absent.
type Header struct {
	Type        string
	Schema      string
	Title       string
	Description string
	Generated   Event
	Verified    []Event
	Status      Status
	StaleAfter  time.Time
	Sources     []Source
	Tags        []string
	Resource    string
}

// Meta identifies a document and keeps what the typed fields do not name:
// Frontmatter holds every key, unknown ones included, and Body the markdown
// after the frontmatter.
type Meta struct {
	ID          ConceptID
	Path        string
	Header      Header
	Frontmatter map[string]any
	Body        string
}

// Model holds the documents of one bundle by type, each list in concept ID
// order. Plan and CloseOut are nil when the bundle has none.
type Model struct {
	Plan                *Plan
	Decisions           []Decision
	WorkItems           []WorkItem
	LogEntries          []LogEntry
	Research            []Research
	Critiques           []Critique
	ImplementationNotes []ImplementationNotes
	Verdicts            []Verdict
	CommitMessages      []CommitMessage
	PullRequests        []PullRequest
	InlineComments      []InlineComment
	CloseOut            *CloseOut
}

// Decision returns the decision with an ID.
func (m Model) Decision(id ConceptID) (Decision, bool) { return find(m.Decisions, id) }

// WorkItem returns the work item or work package with an ID.
func (m Model) WorkItem(id ConceptID) (WorkItem, bool) { return find(m.WorkItems, id) }

// Documents returns the identity and header of every document of the model,
// in concept ID order.
func (m Model) Documents() []Meta {
	var out []Meta
	if m.Plan != nil {
		out = append(out, m.Plan.Meta)
	}
	out = appendMeta(out, m.Decisions)
	out = appendMeta(out, m.WorkItems)
	out = appendMeta(out, m.LogEntries)
	out = appendMeta(out, m.Research)
	out = appendMeta(out, m.Critiques)
	out = appendMeta(out, m.ImplementationNotes)
	out = appendMeta(out, m.Verdicts)
	out = appendMeta(out, m.CommitMessages)
	out = appendMeta(out, m.PullRequests)
	out = appendMeta(out, m.InlineComments)
	if m.CloseOut != nil {
		out = append(out, m.CloseOut.Meta)
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i].ID, out[j].ID) })
	return out
}

func appendMeta[T Document](out []Meta, list []T) []Meta {
	for _, d := range list {
		out = append(out, d.Metadata())
	}
	return out
}

// Document is any typed Workflow document: each embeds Meta.
type Document interface{ Metadata() Meta }

// Metadata returns the identity and header of a document.
func (m Meta) Metadata() Meta { return m }

func find[T Document](list []T, id ConceptID) (T, bool) {
	index := sort.Search(len(list), func(i int) bool { return !less(list[i].Metadata().ID, id) })
	if index < len(list) && list[index].Metadata().ID == id {
		return list[index], true
	}
	var zero T
	return zero, false
}

// kind is one known document type: its schema version 1 and how to add a
// document of it to a model.
type kind struct {
	schema string
	add    func(*Model, Meta, fields)
}

var kinds = map[string]kind{
	"Workflow Plan":                     {"workflow/plan/1", addPlan},
	"Workflow Decision":                 {"workflow/decision/1", addDecision},
	"Workflow Work Item":                {"workflow/work-item/1", addWorkItem},
	"Workflow Log Entry":                {"workflow/log-entry/1", addLogEntry},
	"Workflow Research":                 {"workflow/research/1", addResearch},
	"Workflow Critique":                 {"workflow/critique/1", addCritique},
	"Workflow Implementation Notes":     {"workflow/implementation-notes/1", addImplementationNotes},
	"Workflow Verdict":                  {"workflow/verdict/1", addVerdict},
	"Workflow Commit Message":           {"workflow/commit-message/1", addCommitMessage},
	"Workflow Pull Request Description": {"workflow/pull-request/1", addPullRequest},
	"Workflow Inline Comment":           {"workflow/inline-comment/1", addInlineComment},
	"Workflow Close-out Record":         {"workflow/close-out/1", addCloseOut},
}

// Decode reads the Workflow documents of a bundle into a model. It expects a
// bundle whose Open Knowledge Format, schema and relation checks pass; the
// findings name what the model itself cannot hold.
func Decode(bundle okf.Bundle) (Model, []findings.Finding) { return decode(bundle, nil) }

func decode(bundle okf.Bundle, trace tracer) (Model, []findings.Finding) {
	var model Model
	var out []findings.Finding
	for _, id := range bundle.SortedIDs() {
		d := bundle.Concepts[id]
		k, known := kinds[d.Type()]
		if !known || d.Data == nil {
			continue
		}
		f := reading(d, trace)
		if problem, wrong := versionFinding(d, f, k.schema); wrong {
			out = append(out, problem)
			continue
		}
		k.add(&model, metaOf(d, f), f)
	}
	return model, out
}

// versionFinding reports a document whose schema key is not the one version
// the library reads.
func versionFinding(d okf.Document, f fields, want string) (findings.Finding, bool) {
	name := f.text("schema")
	if name == want {
		return findings.Finding{}, false
	}
	return report.Error(report.Model, d.Path, d.LineOf("/schema"), "this library reads "+want+", not "+name), true
}

func metaOf(d okf.Document, f fields) Meta {
	return Meta{ID: ConceptID(d.ID), Path: d.Path, Header: header(f), Frontmatter: d.Data, Body: d.Body}
}

func header(f fields) Header {
	status := Status(f.text("status"))
	if status == "" {
		status = Stable
	}
	var sources []Source
	for _, s := range f.objects("sources") {
		sources = append(sources, Source{
			Resource:     s.text("resource"),
			ID:           s.text("id"),
			Title:        s.text("title"),
			Author:       s.text("author"),
			LastModified: s.time("last_modified"),
			UsageCount:   s.integer("usage_count"),
		})
	}
	return Header{
		Type:        f.text("type"),
		Schema:      f.text("schema"),
		Title:       f.text("title"),
		Description: f.text("description"),
		Generated:   event(f.object("generated")),
		Verified:    verified(f),
		Status:      status,
		StaleAfter:  f.time("stale_after"),
		Sources:     sources,
		Tags:        f.texts("tags"),
		Resource:    f.text("resource"),
	}
}

func event(f fields) Event { return Event{By: f.text("by"), At: f.time("at")} }

// verified reads one bare event or a list of events.
func verified(f fields) []Event {
	if single, ok := f.get("verified").(map[string]any); ok {
		return []Event{event(f.within(single, "verified."))}
	}
	var out []Event
	for _, e := range f.objects("verified") {
		out = append(out, event(e))
	}
	return out
}

// tracer receives the type name and the key path of every key a decoder reads.
// The key list of ReadKeys is held equal to what it sees.
type tracer func(documentType, path string)

// fields reads typed values out of a frontmatter mapping. A missing key or a
// value of another type reads as the zero value; the schema layer has already
// rejected a wrong type for every key the model reads. path is the key path of
// the mapping, empty at the root, and read is nil unless a trace listens.
type fields struct {
	data map[string]any
	path string
	read func(path string)
}

func reading(d okf.Document, trace tracer) fields {
	f := fields{data: d.Data}
	if trace != nil {
		f.read = func(path string) { trace(d.Type(), path) }
	}
	return f
}

func (f fields) get(key string) any {
	if f.read != nil {
		f.read(f.path + key)
	}
	return f.data[key]
}

func (f fields) within(data map[string]any, prefix string) fields {
	return fields{data: data, path: f.path + prefix, read: f.read}
}

func (f fields) text(key string) string {
	value, _ := f.get(key).(string)
	return value
}

func (f fields) id(key string) ConceptID { return ConceptID(f.text(key)) }

func (f fields) flag(key string) bool {
	value, _ := f.get(key).(bool)
	return value
}

func (f fields) integer(key string) int {
	value, _ := f.get(key).(float64)
	return int(value)
}

func (f fields) time(key string) time.Time {
	instant, _ := timestamp.Parse(f.text(key))
	return instant
}

func (f fields) texts(key string) []string {
	items, _ := f.get(key).([]any)
	var out []string
	for _, item := range items {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out
}

func (f fields) ids(key string) []ConceptID {
	var out []ConceptID
	for _, text := range f.texts(key) {
		out = append(out, ConceptID(text))
	}
	return out
}

func (f fields) object(key string) fields {
	value, _ := f.get(key).(map[string]any)
	return f.within(value, key+".")
}

func (f fields) objects(key string) []fields {
	items, _ := f.get(key).([]any)
	var out []fields
	for _, item := range items {
		if object, ok := item.(map[string]any); ok {
			out = append(out, f.within(object, key+"[]."))
		}
	}
	return out
}
