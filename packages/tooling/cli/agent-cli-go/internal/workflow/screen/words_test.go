package screen

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

func TestEveryStateHasItsWord(t *testing.T) {
	for _, c := range []struct{ got, want Value }{
		{readState(snapshot.Valid), word("valid", Positive)},
		{readState(snapshot.OutOfDate), word("out of date", Attention)},
		{readState(snapshot.Invalid), word("invalid", Risk)},
		{itemState("unknown-state"), word("unknown state", Neutral)},
		{packageState(snapshot.PackageClosedOut), word("closed out", Positive)},
		{packageState(snapshot.PackageToValidate), word("to validate", Attention)},
		{packageState(snapshot.PackageWaiting), word("waiting", Neutral)},
		{proofClass(snapshot.Proven), word("proven", Positive)},
		{proofClass(snapshot.Accepted), word("accepted", Positive)},
		{proofClass("unknown-class"), word("unknown class", Neutral)},
		{decisionState(workflow.Decision{State: workflow.Paused}), word("paused", Neutral)},
		{decisionState(workflow.Decision{State: workflow.Open}), word("open", Attention)},
		{criterionStatus(workflow.CriterionMet), word("met", Positive)},
		{criterionStatus(workflow.CriterionOpen), word("open", Attention)},
		{criterionStatus(workflow.CriterionGated), word("gated", Neutral)},
		{closeOutResult(workflow.Met), word("met", Positive)},
		{closeOutResult(workflow.NotMet), word("not met", Risk)},
		{closeOutResult(workflow.PartlyMet), word("partly met", Attention)},
		{freshness(progress.NotCheckable), word("not checkable", Neutral)},
		{verification(provenance.Provenance{Written: provenance.Actor{Kind: provenance.Producer}, Confirmations: []provenance.Confirmation{{By: provenance.Actor{Kind: provenance.Person, Name: "dana"}}}}), word("verified before its last change", Attention)},
		{verification(provenance.Provenance{Written: provenance.Actor{Kind: provenance.Person, Name: "dana"}}), word("verified by dana", Positive)},
		{yesNo(true), text("yes")},
		{yesNo(false), text("no")},
	} {
		if c.got != c.want {
			t.Errorf("%+v, want %+v", c.got, c.want)
		}
	}
	if got := origin(provenance.Actor{Kind: provenance.Person, Name: "dana"}); got != "dana" {
		t.Errorf("the origin of a person is %q", got)
	}
	if got := origin(provenance.Actor{Kind: provenance.Process, Name: "ci"}); got != "process" {
		t.Errorf("the origin of a process is %q", got)
	}
}

func TestAnAgeNamesItsLargestUnit(t *testing.T) {
	for d, want := range map[time.Duration]string{30 * time.Second: "less than a minute ago", time.Minute: "1 minute ago", 3 * time.Hour: "3 hours ago", time.Hour: "1 hour ago", 25 * time.Hour: "25 hours ago", 50 * time.Hour: "2 days ago"} {
		if got := age(d); got != want {
			t.Errorf("age(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestAListOfValuesReadsAsASentence(t *testing.T) {
	a, b, c := text("a"), text("b"), text("c")
	for _, test := range []struct {
		in   []Value
		want []Value
	}{
		{nil, nil},
		{[]Value{a}, []Value{a}},
		{[]Value{a, b}, []Value{a, text(" and "), b}},
		{[]Value{a, b, c}, []Value{a, text(", "), b, text(" and "), c}},
	} {
		if got := joined(test.in); !reflect.DeepEqual(got, test.want) {
			t.Errorf("joined(%v) = %v, want %v", test.in, got, test.want)
		}
	}
}
