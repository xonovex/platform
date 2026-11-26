package check

import (
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// change is one entry of the changes of a roadmap, as far as it is well formed
// enough to name a bundle.
type change struct {
	bundle    string
	hasBundle bool
	depends   []dependency
}

// dependency is one name of a depends_on list and its index.
type dependency struct {
	name  string
	index int
}

func changeOf(entry any) change {
	object, _ := entry.(map[string]any)
	var c change
	c.bundle, c.hasBundle = object["bundle"].(string)
	list, _ := object["depends_on"].([]any)
	for i, item := range list {
		if name, ok := item.(string); ok {
			c.depends = append(c.depends, dependency{name, i})
		}
	}
	return c
}

// Roadmap checks the changes of the roadmap of a family against the names of
// its member bundles: every member is listed once, every bundle and every
// depends_on name is a member, no change depends on itself, and the
// dependencies form no cycle. The schema reports a roadmap whose changes are
// missing or malformed, so only the entries that name a bundle are checked
// here, and a roadmap whose changes are no list has no finding.
func Roadmap(d okf.Document, members []string) []findings.Finding {
	entries, ok := d.Data["changes"].([]any)
	if !ok {
		return nil
	}
	isMember := make(map[string]bool, len(members))
	for _, member := range members {
		isMember[member] = true
	}
	fail := func(at, message string) findings.Finding {
		return report.Error(report.Relation, d.Path, d.LineOf(at), message)
	}
	var out []findings.Finding
	var listed []string
	first := map[string]int{}
	edges := map[string][]string{}
	for position, entry := range entries {
		c := changeOf(entry)
		base := pointer.Index(pointer.Key("", "changes"), position)
		if c.hasBundle {
			at := pointer.Key(base, "bundle")
			_, repeated := first[c.bundle]
			switch {
			case !isMember[c.bundle]:
				out = append(out, fail(at, "bundle names no member bundle: "+c.bundle))
			case repeated:
				out = append(out, fail(at, "bundle is listed twice: "+c.bundle))
			default:
				first[c.bundle] = position
				listed = append(listed, c.bundle)
			}
		}
		for _, dep := range c.depends {
			at := pointer.Index(pointer.Key(base, "depends_on"), dep.index)
			switch {
			case !isMember[dep.name]:
				out = append(out, fail(at, "depends_on names no member bundle: "+dep.name))
			case c.hasBundle && dep.name == c.bundle:
				out = append(out, fail(at, "depends_on refers to the change itself: "+dep.name))
			case c.hasBundle && isMember[c.bundle]:
				edges[c.bundle] = append(edges[c.bundle], dep.name)
			}
		}
	}
	for _, member := range members {
		if _, isListed := first[member]; !isListed {
			out = append(out, fail("/changes", "member bundle is not listed in changes: "+member))
		}
	}
	for _, cycle := range cycles(listed, edges) {
		at := pointer.Key(pointer.Index(pointer.Key("", "changes"), first[cycle[0]]), "depends_on")
		out = append(out, fail(at, "depends_on forms a cycle: "+strings.Join(cycle, ", ")))
	}
	return out
}
