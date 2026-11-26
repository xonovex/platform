package check

import (
	"sort"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// relationKeys are the frontmatter keys that hold concept IDs.
var relationKeys = []string{"depends_on", "blocks", "supersedes", "superseded_by", "waits_on", "decisions", "parent", "decision", "touched"}

// target is one concept ID of a relation key and the pointer of its value.
type target struct {
	id string
	at string
}

func targets(d okf.Document, key string) []target {
	switch value := d.Data[key].(type) {
	case string:
		return []target{{value, pointer.Key("", key)}}
	case []any:
		var out []target
		for i, item := range value {
			if id, ok := item.(string); ok {
				out = append(out, target{id, pointer.Index(pointer.Key("", key), i)})
			}
		}
		return out
	}
	return nil
}

func lists(value any, id string) bool {
	items, _ := value.([]any)
	for _, item := range items {
		if item == id {
			return true
		}
	}
	return false
}

func fail(d okf.Document, at string, message string) findings.Finding {
	return report.Error(report.Relation, d.Path, d.LineOf(at), message)
}

// Relations checks the rules between files that the typed model relies on: no
// relation refers to its own file, supersession is recorded on both sides,
// readiness agrees with waits_on, parent and decision point at the right type,
// entry ids are unique in a file, an answer, a disposition, a close-out
// criterion and a self-check result name an entry of the file they point at,
// footnotes match the sources, every file lives at its place, and depends_on has no cycle. Whether the generated index and
// log files are current is a check of the writer, not of the model.
func Relations(bundle okf.Bundle) []findings.Finding {
	var out []findings.Finding
	for _, id := range bundle.SortedIDs() {
		d := bundle.Concepts[id]
		if d.Data == nil || !IsWorkflow(d) {
			continue
		}
		for _, key := range relationKeys {
			for _, t := range targets(d, key) {
				if t.id == d.ID {
					out = append(out, fail(d, t.at, key+" refers to this file itself"))
				}
			}
		}
		switch d.Type() {
		case Decision:
			out = append(out, decisionFindings(bundle, d)...)
			out = append(out, answersFindings(bundle, d)...)
		case WorkItem:
			out = append(out, workFindings(bundle, d)...)
		case LogEntry:
			out = append(out, dispositionFindings(bundle, d)...)
		case CloseOut:
			out = append(out, closeOutFindings(bundle, d)...)
		case ImplementationNotes:
			out = append(out, selfCheckFindings(bundle, d)...)
		}
		out = append(out, decisionTargetFindings(bundle, d)...)
		out = append(out, uniqueIDFindings(d)...)
		out = append(out, footnoteFindings(d)...)
		out = append(out, placementFindings(d)...)
	}
	return append(out, cycleFindings(bundle)...)
}

// resolved returns the document a relation names when it is another file with
// frontmatter; the schema layer reports every other case.
func resolved(bundle okf.Bundle, d okf.Document, id string) (okf.Document, bool) {
	other, ok := bundle.Concepts[id]
	return other, ok && other.Data != nil && id != d.ID
}

func decisionFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	var out []findings.Finding
	replacement, replaced := d.Data["superseded_by"].(string)
	deprecated := d.Data["status"] == "deprecated"
	if deprecated && !replaced {
		out = append(out, fail(d, "/status", "a deprecated decision names its replacement in superseded_by"))
	}
	if replaced {
		if !deprecated {
			out = append(out, fail(d, "/superseded_by", "superseded_by is set but status is not deprecated"))
		}
		if other, ok := resolved(bundle, d, replacement); ok {
			switch {
			case other.Type() != Decision:
				out = append(out, fail(d, "/superseded_by", "superseded_by does not resolve to a decision: "+replacement))
			case !lists(other.Data["supersedes"], d.ID):
				out = append(out, fail(d, "/superseded_by", replacement+" does not list this decision in supersedes"))
			}
		}
	}
	for _, t := range targets(d, "supersedes") {
		other, ok := resolved(bundle, d, t.id)
		switch {
		case !ok:
		case other.Type() != Decision:
			out = append(out, fail(d, t.at, "supersedes does not resolve to a decision: "+t.id))
		case other.Data["status"] != "deprecated":
			out = append(out, fail(d, t.at, "supersedes "+t.id+", which is not deprecated"))
		case other.Data["superseded_by"] != d.ID:
			out = append(out, fail(d, t.at, "supersedes "+t.id+", whose superseded_by is not this decision"))
		}
	}
	return out
}

func workFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	var out []findings.Finding
	waits, _ := d.Data["waits_on"].([]any)
	waiting := len(waits) > 0
	switch d.Data["readiness"] {
	case "waiting":
		if !waiting {
			out = append(out, fail(d, "/readiness", "readiness is waiting but waits_on names no decision"))
		}
	case "ready":
		if waiting {
			out = append(out, report.Warning(report.Relation, d.Path, d.LineOf("/waits_on"), "readiness is ready but waits_on still names decisions"))
		}
	}
	for _, t := range targets(d, "parent") {
		if other, ok := resolved(bundle, d, t.id); ok && (other.Type() != WorkItem || other.Data["kind"] != "work-package") {
			out = append(out, fail(d, t.at, "parent is not a work package: "+t.id))
		}
	}
	return out
}

func decisionTargetFindings(bundle okf.Bundle, d okf.Document) []findings.Finding {
	var out []findings.Finding
	for _, t := range targets(d, "decision") {
		if other, ok := resolved(bundle, d, t.id); ok && other.Type() != Decision {
			out = append(out, fail(d, t.at, "decision does not resolve to a "+Decision+": "+t.id))
		}
	}
	return out
}

// uniqueIDKeys are the keys whose entries carry an id that is unique in a file.
var uniqueIDKeys = []string{"sources", "criteria", "success_criteria", "findings", "page_corrections"}

func uniqueIDFindings(d okf.Document) []findings.Finding {
	var out []findings.Finding
	for _, key := range uniqueIDKeys {
		entries, _ := d.Data[key].([]any)
		seen := map[string]int{}
		for i, entry := range entries {
			object, _ := entry.(map[string]any)
			id, ok := object["id"].(string)
			if !ok {
				continue
			}
			if first, repeated := seen[id]; repeated {
				out = append(out, fail(d, pointer.Key(pointer.Index(pointer.Key("", key), i), "id"), "id "+id+" is already used by "+key+"["+strconv.Itoa(first)+"]"))
				continue
			}
			seen[id] = i
		}
	}
	return out
}

// cycleFindings finds the depends_on cycles between work items with Tarjan's
// algorithm. A self-reference is left to the rule that reports it.
func cycleFindings(bundle okf.Bundle) []findings.Finding {
	var items []string
	for _, id := range bundle.SortedIDs() {
		if d := bundle.Concepts[id]; d.Data != nil && d.Type() == WorkItem {
			items = append(items, id)
		}
	}
	isItem := map[string]bool{}
	for _, id := range items {
		isItem[id] = true
	}
	type mark struct{ index, low int }
	marks := map[string]*mark{}
	onStack := map[string]bool{}
	var stack []string
	var cycles [][]string
	var visit func(id string)
	visit = func(id string) {
		m := &mark{len(marks), len(marks)}
		marks[id] = m
		stack = append(stack, id)
		onStack[id] = true
		for _, t := range targets(bundle.Concepts[id], "depends_on") {
			if !isItem[t.id] || t.id == id {
				continue
			}
			if known := marks[t.id]; known == nil {
				visit(t.id)
				m.low = min(m.low, marks[t.id].low)
			} else if onStack[t.id] {
				m.low = min(m.low, known.index)
			}
		}
		if m.low != m.index {
			return
		}
		var component []string
		for {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[top] = false
			component = append(component, top)
			if top == id {
				break
			}
		}
		if len(component) > 1 {
			sort.Slice(component, func(i, j int) bool { return ecma.Less(component[i], component[j]) })
			cycles = append(cycles, component)
		}
	}
	for _, id := range items {
		if marks[id] == nil {
			visit(id)
		}
	}
	var out []findings.Finding
	for _, cycle := range cycles {
		first := bundle.Concepts[cycle[0]]
		out = append(out, fail(first, "/depends_on", "depends_on forms a cycle: "+strings.Join(cycle, ", ")))
	}
	return out
}
