package okf

import (
	"regexp"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/timestamp"
)

const notWhite = "[^" + ecma.WhitespaceClass + "]"

var (
	heading     = regexp.MustCompile(`^#{1,6} ` + notWhite)
	indexEntry  = regexp.MustCompile(`^[*-] \[(?:[^\]\\]|\\` + ecma.DotClass + `)+\]\([^)` + ecma.WhitespaceClass + `]+\)(?: - ` + notWhite + ecma.DotClass + `*)?$`)
	dateHeading = regexp.MustCompile(`^## (` + ecma.DotClass + `*` + notWhite + `)$`)
	logTitle    = regexp.MustCompile(`^# ` + notWhite)
	logEntry    = regexp.MustCompile(`^[*-] ` + notWhite)
)

func failure(path string, line int, message string) findings.Finding {
	return report.Error(report.OKF, path, line, message)
}

func syntaxFailure(d Document) findings.Finding {
	return report.Error(report.Frontmatter, d.Path, d.Problem.Line, d.Problem.Message)
}

// Conformance checks every file of a bundle against the Open Knowledge Format:
// a concept document has frontmatter with a non-empty type, and index.md and
// log.md have the structure of an index and a log. It includes the findings of
// loading.
func Conformance(bundle Bundle) []findings.Finding {
	out := append([]findings.Finding(nil), bundle.Findings...)
	for _, document := range bundle.Documents {
		if document.Reserved {
			out = append(out, reservedFindings(document)...)
		} else {
			out = append(out, conceptFindings(document)...)
		}
	}
	return out
}

func frontmatterProblem(d Document) (findings.Finding, bool) {
	switch {
	case d.Block.Kind == Absent:
		return failure(d.Path, 1, "no frontmatter: a concept document starts with a --- line"), true
	case d.Block.Kind == Unclosed:
		return failure(d.Path, 1, "frontmatter is not closed by a --- line"), true
	case d.Problem != nil:
		return syntaxFailure(d), true
	case d.Data == nil:
		return failure(d.Path, 1, "frontmatter must be a YAML mapping"), true
	}
	return findings.Finding{}, false
}

func conceptFindings(d Document) []findings.Finding {
	if problem, ok := frontmatterProblem(d); ok {
		return []findings.Finding{problem}
	}
	value := d.Data["type"]
	text, isString := value.(string)
	switch {
	case value == nil:
		return []findings.Finding{failure(d.Path, 1, "frontmatter has no type")}
	case !isString:
		return []findings.Finding{failure(d.Path, d.LineOf("/type"), "type must be a string")}
	case ecma.Trim(text) == "":
		return []findings.Finding{failure(d.Path, d.LineOf("/type"), "type must not be empty")}
	}
	return nil
}

func reservedFindings(d Document) []findings.Finding {
	switch {
	case d.Block.Kind == Unclosed:
		return []findings.Finding{failure(d.Path, 1, "frontmatter is not closed by a --- line")}
	case d.Problem != nil:
		return []findings.Finding{syntaxFailure(d)}
	}
	var out []findings.Finding
	if d.Block.Kind == Present {
		object, isMapping := d.Value.(map[string]any)
		_, typed := object["type"]
		switch {
		case isMapping && typed:
			out = append(out, failure(d.Path, d.LineOf("/type"), d.Name+" is a reserved file name and cannot be a concept document"))
		case d.Path != "index.md":
			out = append(out, failure(d.Path, 1, "only the bundle root index.md has frontmatter, "+d.Path+" has none"))
		case !isMapping:
			out = append(out, failure(d.Path, 1, `the root index.md frontmatter holds only okf_version: "0.2"`))
		default:
			for _, key := range ecma.Keys(object) {
				if key != "okf_version" {
					out = append(out, failure(d.Path, d.LineOf(pointer.Key("", key)), "the root index.md frontmatter holds only okf_version, not "+key))
				} else if _, ok := object[key].(string); !ok {
					out = append(out, failure(d.Path, d.LineOf("/okf_version"), `okf_version is a quoted string such as "0.2"`))
				}
			}
		}
	}
	if d.Name == "index.md" {
		return append(out, indexStructure(d)...)
	}
	return append(out, logStructure(d)...)
}

func indexStructure(d Document) []findings.Finding {
	var out []findings.Finding
	headings := 0
	for i, text := range strings.Split(d.Body, "\n") {
		line := d.BodyLine + i
		switch {
		case ecma.Trim(text) == "":
		case heading.MatchString(text):
			headings++
		case !indexEntry.MatchString(text):
			out = append(out, failure(d.Path, line, "an index line is a # heading or an entry * [Title](url) - description"))
		case headings == 0:
			out = append(out, failure(d.Path, line, "an index entry must follow a # heading"))
		}
	}
	if headings == 0 {
		out = append(out, failure(d.Path, d.BodyLine, "an index needs a # heading"))
	}
	return out
}

func logStructure(d Document) []findings.Finding {
	const title = "a log starts with a # heading: # Directory Update Log"
	var out []findings.Finding
	titled, dated, previous := false, false, ""
	for i, text := range strings.Split(d.Body, "\n") {
		line := d.BodyLine + i
		if ecma.Trim(text) == "" {
			continue
		}
		if !titled {
			titled = true
			if logTitle.MatchString(text) {
				continue
			}
			out = append(out, failure(d.Path, line, title))
		}
		if m := dateHeading.FindStringSubmatch(text); m != nil {
			date := m[1]
			switch {
			case !timestamp.IsCalendarDate(date):
				out = append(out, failure(d.Path, line, "date heading "+date+" is not a YYYY-MM-DD date"))
			case previous != "" && ecma.Compare(date, previous) >= 0:
				out = append(out, failure(d.Path, line, "date headings run newest first, but "+date+" follows "+previous))
			}
			previous, dated = date, true
			continue
		}
		switch {
		case !logEntry.MatchString(text):
			out = append(out, failure(d.Path, line, "a log line is a ## YYYY-MM-DD heading or an entry starting with *"))
		case !dated:
			out = append(out, failure(d.Path, line, "a log entry must follow a ## YYYY-MM-DD heading"))
		}
	}
	if !titled {
		out = append(out, failure(d.Path, d.BodyLine, title))
	}
	return out
}
