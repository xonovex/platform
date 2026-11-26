package check

import (
	"regexp"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

var (
	footnoteDefinition = regexp.MustCompile(`^ {0,3}\[\^([^\]` + ecma.WhitespaceClass + `]+)\]:`)
	footnoteReference  = regexp.MustCompile(`\[\^([^\]` + ecma.WhitespaceClass + `]+)\]`)
)

// footnoteFindings checks that every footnote label of the body names a
// sources id and has a definition, and warns about a source the body never
// cites.
func footnoteFindings(d okf.Document) []findings.Finding {
	var out []findings.Finding
	at := func(line int, message string) {
		out = append(out, report.Error(report.Footnote, d.Path, line, message))
	}
	sources := map[string]string{}
	var order []string
	entries, _ := d.Data["sources"].([]any)
	for i, entry := range entries {
		source, _ := entry.(map[string]any)
		if id, ok := source["id"].(string); ok {
			if _, seen := sources[id]; !seen {
				sources[id] = "/sources/" + strconv.Itoa(i) + "/id"
				order = append(order, id)
			}
		}
	}
	check := func(label string, line int) {
		if _, ok := sources[label]; !ok {
			at(line, "footnote [^"+label+"] matches no sources id")
		}
	}
	cited := map[string]int{}
	var citations []string
	defined := map[string]bool{}
	for i, text := range body.ProseLines(d.Body) {
		line := d.BodyLine + i
		references := text
		if definition := footnoteDefinition.FindStringSubmatchIndex(text); definition != nil {
			label := text[definition[2]:definition[3]]
			defined[label] = true
			check(label, line)
			references = text[definition[1]:]
		}
		for _, match := range footnoteReference.FindAllStringSubmatch(references, -1) {
			if _, seen := cited[match[1]]; !seen {
				cited[match[1]] = line
				citations = append(citations, match[1])
				check(match[1], line)
			}
		}
	}
	for _, label := range citations {
		if !defined[label] {
			at(cited[label], "footnote [^"+label+"] has no definition")
		}
	}
	for _, id := range order {
		if _, ok := cited[id]; !ok {
			out = append(out, report.Warning(report.Footnote, d.Path, d.LineOf(sources[id]), "source "+id+" is never cited in the body"))
		}
	}
	return out
}
