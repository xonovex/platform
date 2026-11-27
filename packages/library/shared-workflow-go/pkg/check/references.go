package check

import (
	"regexp"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
)

var pageCorrection = regexp.MustCompile(`^p[0-9]+$`)

// entry is one object of a list key and the pointer of its list item.
type entry struct {
	fields map[string]any
	at     string
}

// entries returns the objects of a list key; any other item is the schema's.
func entries(d okf.Document, key string) []entry {
	var out []entry
	items, _ := d.Data[key].([]any)
	for i, item := range items {
		if fields, ok := item.(map[string]any); ok {
			out = append(out, entry{fields, pointer.Index(pointer.Key("", key), i)})
		}
	}
	return out
}

// entryIDs returns the ids of the entries of a list key.
func entryIDs(d okf.Document, key string) map[string]bool {
	ids := map[string]bool{}
	for _, e := range entries(d, key) {
		if id, ok := e.fields["id"].(string); ok {
			ids[id] = true
		}
	}
	return ids
}

// correctedBy returns the research file that lists id in corrects, or "".
func correctedBy(bundle okf.Bundle, id string) string {
	for _, other := range bundle.SortedIDs() {
		d := bundle.Concepts[other]
		if d.Data != nil && d.Type() == Research && lists(d.Data["corrects"], id) {
			return other
		}
	}
	return ""
}

// lookup returns the document that a string key of an entry names, when it is
// a file with frontmatter; the schema layer reports every other case.
func lookup(bundle okf.Bundle, e entry, key string) (string, okf.Document, bool) {
	id, ok := e.fields[key].(string)
	if !ok {
		return "", okf.Document{}, false
	}
	other, found := bundle.Concepts[id]
	return id, other, found && other.Data != nil
}

// answersFindings checks that each answer names a question of a current
// research file. A research file that does not exist is the schema's finding,
// and a question that no decision answers is no finding.
func answersFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	var out []findings.Finding
	for _, e := range entries(d, "answers") {
		research, target, ok := lookup(bundle, e, "research")
		if !ok {
			continue
		}
		at := pointer.Key(e.at, "research")
		question, isText := e.fields["question"].(string)
		corrector := correctedBy(bundle, research)
		switch {
		case target.Type() != Research:
			out = append(out, fail(d, at, "answers research does not resolve to a "+Research+": "+research))
		case target.Data["status"] == "deprecated":
			out = append(out, fail(d, at, "answers research is deprecated: "+research))
		case corrector != "":
			out = append(out, fail(d, at, "answers research is corrected by "+corrector+": "+research))
		case isText && !entryIDs(target, "questions")[question]:
			out = append(out, fail(d, pointer.Key(e.at, "question"), "answers question is not a question of "+research+": "+question))
		}
	}
	return out
}

// acceptsFindings checks that each acceptance names a criterion of a work item
// and that only a settled decision a person verified carries one. A work item
// that does not exist is the schema's finding.
func acceptsFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	var out []findings.Finding
	list := entries(d, "accepts")
	if len(list) > 0 && d.Data["state"] != "settled" {
		out = append(out, fail(d, "/accepts", "accepts names criteria but state is not settled"))
	}
	if len(list) > 0 && !humanVerified(d.Data["verified"]) {
		out = append(out, fail(d, "/accepts", "accepts names criteria but no human: actor verified the decision"))
	}
	for _, e := range list {
		work, target, ok := lookup(bundle, e, "work")
		if !ok {
			continue
		}
		criterion, isText := e.fields["criterion"].(string)
		switch {
		case target.Type() != WorkItem:
			out = append(out, fail(d, pointer.Key(e.at, "work"), "accepts work does not resolve to a "+WorkItem+": "+work))
		case isText && !entryIDs(target, "criteria")[criterion]:
			out = append(out, fail(d, pointer.Key(e.at, "criterion"), "accepts criterion is not a criteria id of "+work+": "+criterion))
		}
	}
	return out
}

// humanVerified reports a verified value, one event or a list of them, with an
// event by a person.
func humanVerified(value any) bool {
	events, isList := value.([]any)
	if !isList {
		events = []any{value}
	}
	for _, event := range events {
		object, _ := event.(map[string]any)
		if by, ok := object["by"].(string); ok && strings.HasPrefix(by, "human:") {
			return true
		}
	}
	return false
}

// dispositionFindings checks the item of a disposition against the critique or
// research file it names as source. A source that is free text, or a file that
// does not exist, is left to the schema.
func dispositionFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	var out []findings.Finding
	for _, e := range entries(d, "dispositions") {
		item, isText := e.fields["item"].(string)
		source, target, ok := lookup(bundle, e, "source")
		if !ok || !isText {
			continue
		}
		at := pointer.Key(e.at, "item")
		switch {
		case target.Type() == Critique && !entryIDs(target, "findings")[item]:
			out = append(out, fail(d, at, "dispositions item is not a finding of "+source+": "+item))
		case target.Type() == Research && pageCorrection.MatchString(item) && !entryIDs(target, "page_corrections")[item]:
			out = append(out, fail(d, at, "dispositions item is not a page correction of "+source+": "+item))
		}
	}
	return out
}

// closeOutFindings checks that each criterion of a close-out names a success
// criterion of the plan the close-out names.
func closeOutFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	return idFindings(bundle, d, "plan", "criteria", "success_criterion", "success_criteria")
}

// selfCheckFindings checks that each self-check result of implementation notes
// names a criterion of the work item the notes name.
func selfCheckFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	return idFindings(bundle, d, "work", "self_check", "criterion", "criteria")
}

// idFindings checks the field of each entry of a list key against the ids of a
// list key of the file that the owner key names. An owner that is not a file
// with frontmatter is left to the schema.
func idFindings(bundle okf.Bundle, d okf.Document, owner, list, field, ids string) []findings.Finding {
	id, _ := d.Data[owner].(string)
	target, found := bundle.Concepts[id]
	if !found || target.Data == nil {
		return nil
	}
	known := entryIDs(target, ids)
	var out []findings.Finding
	for _, e := range entries(d, list) {
		if value, isText := e.fields[field].(string); isText && !known[value] {
			out = append(out, fail(d, pointer.Key(e.at, field), list+" "+field+" is not a "+ids+" id of "+id+": "+value))
		}
	}
	return out
}
