package pages

import (
	"strconv"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Tone is the color that supports a status word. The word always carries the
// meaning; the tone only helps the eye.
type tone string

const (
	neutral   tone = "neutral"
	positive  tone = "positive"
	attention tone = "attention"
	risk      tone = "risk"
)

// Badge names the modifier of the badge of a status word: the color of the
// design system whose meaning matches the tone. A neutral word has none.
func (t tone) Badge() string {
	switch t {
	case positive:
		return "badge--green"
	case attention:
		return "badge--blue"
	case risk:
		return "badge--red"
	}
	return ""
}

// value is one value of a fact or of a table cell: a text, a link, a status
// word, an instant or code. A value with a URL is
// a link; one with a tone is a status word; one with a nonzero At is an
// instant shown with its age.
type value struct {
	Text     string
	URL      string
	External bool
	Tone     tone
	At       time.Time
	Age      string
	Code     bool
}

// fact is one labelled entry of a list of facts.
type fact struct {
	Label  string
	Values []value
}

// table is a table of values. ID is the id of the table, and each row may
// carry an id so a link can point at it.
type table struct {
	ID      string
	Caption string
	Head    []string
	Rows    []row
}

type row struct {
	ID    string
	Cells [][]value
}

func text(s string) value { return value{Text: s} }

func code(s string) value { return value{Text: s, Code: true} }

func word(s string, t tone) value { return value{Text: s, Tone: t} }

func link(s, url string) value { return value{Text: s, URL: url} }

// spoken turns a kebab-case state of the workflow into words.
func spoken[T ~string](s T) string { return strings.ReplaceAll(string(s), "-", " ") }

// texts returns one text value for each string.
func texts[T ~string](list []T) []value {
	var out []value
	for _, s := range list {
		out = append(out, text(string(s)))
	}
	return out
}

// instant shows a time with its age at now, or nothing for the zero time.
func instant(at, now time.Time) value {
	if at.IsZero() {
		return text("not recorded")
	}
	return value{At: at, Age: age(now.Sub(at))}
}

// age says how long ago something happened, in the largest whole unit.
func age(d time.Duration) string {
	unit := func(n int, name string) string {
		if n == 1 {
			return "1 " + name + " ago"
		}
		return strconv.Itoa(n) + " " + name + "s ago"
	}
	switch {
	case d < time.Minute:
		return "less than a minute ago"
	case d < time.Hour:
		return unit(int(d/time.Minute), "minute")
	case d < 48*time.Hour:
		return unit(int(d/time.Hour), "hour")
	}
	return unit(int(d/(24*time.Hour)), "day")
}

// count joins a number with a noun in the singular or the plural.
func count(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

func readState(s snapshot.State) value {
	switch s {
	case snapshot.Valid:
		return word("valid", positive)
	case snapshot.OutOfDate:
		return word("out of date", attention)
	}
	return word("invalid", risk)
}

func phaseStatus(s snapshot.PhaseStatus) value {
	switch s {
	case snapshot.Done:
		return word("done", positive)
	case snapshot.NeedsYou:
		return word("needs you", attention)
	}
	return word(spoken(s), neutral)
}

func decisionState(s workflow.DecisionState) value {
	switch s {
	case workflow.Settled:
		return word("settled", positive)
	case workflow.Paused:
		return word("paused", neutral)
	}
	return word(spoken(s), attention)
}

func lifecycle(s workflow.Status) value {
	if s == workflow.Deprecated {
		return word("deprecated", neutral)
	}
	return word(string(s), neutral)
}

func readiness(r workflow.Readiness) value {
	if r == workflow.Ready {
		return word("ready", positive)
	}
	return word(spoken(r), neutral)
}

func stage(s progress.Stage) value {
	switch s {
	case progress.Failing:
		return word("failing", risk)
	case progress.Validated, progress.DeliveryPrepared:
		return word(spoken(s), positive)
	}
	return word(spoken(s), neutral)
}

// proofClass names the class of the proof of an item. Only proven is proof;
// passed is an independent verdict whose freshness is not known, and accepted
// a failed verdict whose failures a decision accepts.
func proofClass(c snapshot.ProofClass) value {
	switch c {
	case snapshot.Proven:
		return word("proven", positive)
	case snapshot.Accepted:
		return word("accepted", positive)
	case snapshot.Passed:
		return word("passed", neutral)
	case snapshot.Failing, snapshot.Changed:
		return word(spoken(c), risk)
	case snapshot.Unvalidated:
		return word("not validated", neutral)
	}
	return word(spoken(c), attention)
}

func freshness(f progress.Freshness) value {
	switch f {
	case progress.Matches:
		return word("matches", positive)
	case progress.Differs:
		return word("differs", risk)
	}
	return word(spoken(f), neutral)
}

func outcome(o workflow.Outcome) value {
	switch o {
	case workflow.Pass:
		return word("pass", positive)
	case "":
		return word("no result", neutral)
	}
	return word(string(o), risk)
}

// accepted marks a failed or blocked criterion that a decision accepts. The
// outcome beside it keeps its tone, so the failure stays visible.
func accepted() value { return word("accepted", neutral) }

func severity(s workflow.Severity) value {
	if s == workflow.SeverityHigh {
		return word("high", risk)
	}
	return word(string(s), neutral)
}

func criterionStatus(s workflow.CriterionStatus) value {
	switch s {
	case workflow.CriterionMet:
		return word("met", positive)
	case workflow.CriterionOpen:
		return word("open", attention)
	}
	return word(string(s), neutral)
}

func closeOutResult(r workflow.CloseOutResult) value {
	switch r {
	case workflow.Met:
		return word("met", positive)
	case workflow.NotMet:
		return word("not met", risk)
	}
	return word(spoken(r), attention)
}

// needs names each entry kind of the "needs you" list.
var needs = map[snapshot.Need]string{
	snapshot.DecisionOpen:           "decision to settle",
	snapshot.CriterionFailing:       "failing criterion",
	snapshot.FindingOpen:            "critique finding without a disposition",
	snapshot.QuestionOpen:           "open question",
	snapshot.PageCorrectionOpen:     "page correction without a disposition",
	snapshot.ResearchCorrectionOpen: "research correction without a disposition",
	snapshot.NoteOpen:               "FIXME note without a disposition",
}

// origins name an actor as a person, an agent or a process.
var origins = map[provenance.Kind]string{
	provenance.Person:   "person",
	provenance.Producer: "agent",
	provenance.Process:  "process",
}

func actor(a provenance.Actor) string {
	name := origins[a.Kind] + " " + a.Name
	if a.Version != "" {
		name += " " + a.Version
	}
	return name
}

// verification is the verified mark of a plan, a decision or a work item.
func verification(p provenance.Provenance) value {
	switch p.Standing() {
	case provenance.WrittenByPerson, provenance.ConfirmedByPerson:
		return word("verified by "+strings.Join(p.People(), ", "), positive)
	case provenance.ConfirmedBeforeChange:
		return word("verified before its last change", attention)
	}
	return word("not verified", neutral)
}
