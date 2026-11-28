package check

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/timestamp"
)

const (
	slugSuffixRule = "<slug>-<suffix>: a lowercase kebab-case slug of at most 48 characters, a hyphen and 4 characters from a-z and 2-7"
	suffixRule     = "<suffix>: 4 characters from a-z and 2-7"
	logNameRule    = "<YYYY-MM-DD>-<skill>-<suffix>"
	maxSlug        = 48
)

var (
	slug        = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	suffix      = regexp.MustCompile(`^[a-z2-7]{4}$`)
	slugSuffix  = regexp.MustCompile(`^(` + ecma.DotClass + `+)-([a-z2-7]{4})$`)
	logName     = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2})-(` + ecma.DotClass + `+)-([a-z2-7]{4})$`)
	workSubtree = regexp.MustCompile(`^(?:implementation|deliveries)/`)
)

func isSlugSuffix(name string) bool {
	match := slugSuffix.FindStringSubmatch(name)
	return match != nil && slug.MatchString(match[1]) && utf8.RuneCountInString(match[1]) <= maxSlug
}

func isLogName(name string) bool {
	match := logName.FindStringSubmatch(name)
	return match != nil && timestamp.IsCalendarDate(match[1]) && slug.MatchString(match[2])
}

func named(expected string) func(string) bool {
	return func(name string) bool { return name == expected }
}

// place is where the files of one type live: the directory, a rule for the
// file name without .md, and the text that names both in a finding.
type place struct {
	text      string
	directory *regexp.Regexp
	name      func(string) bool
	rule      string
}

func exactly(directory string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:` + directory + `)$`)
}

var places = map[string]place{
	"Workflow Plan":                     {"plan.md", exactly(""), named("plan"), ""},
	CloseOut:                            {"close-out.md", exactly(""), named("close-out"), ""},
	Research:                            {"research/", exactly("research"), isSlugSuffix, slugSuffixRule},
	Decision:                            {"decisions/", exactly("decisions"), isSlugSuffix, slugSuffixRule},
	Critique:                            {"critiques/", exactly("critiques"), isSlugSuffix, slugSuffixRule},
	WorkItem:                            {"work/", exactly("work"), isSlugSuffix, slugSuffixRule},
	"Workflow Verdict":                  {"verdicts/", exactly("verdicts"), isSlugSuffix, slugSuffixRule},
	LogEntry:                            {"log/", exactly("log"), isLogName, logNameRule},
	ImplementationNotes:                 {"implementation/<work-id>/notes.md", exactly("implementation/[^/]+"), named("notes"), ""},
	CommitMessage:                       {"deliveries/<work-id>/commit-messages/", exactly("deliveries/[^/]+/commit-messages"), isSlugSuffix, slugSuffixRule},
	"Workflow Pull Request Description": {"deliveries/<work-id>/pull-request.md", exactly("deliveries/[^/]+"), named("pull-request"), ""},
	"Workflow Inline Comment":           {"deliveries/<work-id>/comments/", exactly("deliveries/[^/]+/comments"), suffix.MatchString, suffixRule},
}

// placementFindings checks that a file of a known type lives in its directory
// under a file name of its rule, and that a work item directory under
// implementation/ or deliveries/ is a slug with a suffix.
func placementFindings(d okf.Document) []findings.Finding {
	kind := d.Type()
	p, known := places[kind]
	if !known {
		return nil
	}
	misplaced := func(message string) []findings.Finding {
		return []findings.Finding{report.Error(report.Placement, d.Path, d.LineOf("/type"), message)}
	}
	if !p.directory.MatchString(d.Directory) {
		return misplaced("a " + kind + " belongs at " + p.text)
	}
	segments := strings.Split(d.Directory, "/")
	work := ""
	if len(segments) > 1 {
		work = segments[1]
	}
	if workSubtree.MatchString(d.Directory) && !isSlugSuffix(work) {
		return misplaced("work item directory " + work + " does not match " + slugSuffixRule)
	}
	if !p.name(strings.TrimSuffix(d.Name, ".md")) {
		if strings.HasSuffix(p.text, ".md") {
			return misplaced("a " + kind + " belongs at " + p.text)
		}
		return misplaced("file name " + d.Name + " does not match " + p.rule)
	}
	return nil
}
