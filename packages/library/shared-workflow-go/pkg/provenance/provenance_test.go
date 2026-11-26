package provenance_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func at(minute int) time.Time { return time.Date(2026, 11, 26, 10, minute, 0, 0, time.UTC) }

func meta(id, by string, minute int, verified ...workflow.Event) workflow.Meta {
	m := workflow.Meta{ID: workflow.ConceptID(id)}
	m.Header.Generated = workflow.Event{By: by, At: at(minute)}
	m.Header.Verified = verified
	return m
}

func TestParseActor(t *testing.T) {
	tests := []struct {
		by   string
		want provenance.Actor
	}{
		{"human:deorder", provenance.Actor{Kind: provenance.Person, Name: "deorder"}},
		{"process:nightly-sync", provenance.Actor{Kind: provenance.Process, Name: "nightly-sync"}},
		{"settling-questions/7.0.0", provenance.Actor{Kind: provenance.Producer, Name: "settling-questions", Version: "7.0.0"}},
		{"plain", provenance.Actor{Kind: provenance.Producer, Name: "plain"}},
	}
	for _, tt := range tests {
		t.Run(tt.by, func(t *testing.T) {
			if got := provenance.ParseActor(tt.by); got != tt.want {
				t.Errorf("actor %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestStanding(t *testing.T) {
	person := func(name string, minute int) workflow.Event {
		return workflow.Event{By: "human:" + name, At: at(minute)}
	}
	tests := []struct {
		name string
		meta workflow.Meta
		want provenance.Standing
	}{
		{"written by a person", meta("plan", "human:ann", 5), provenance.WrittenByPerson},
		{"drafted and confirmed after the last change", meta("plan", "writing-plan/7.0.0", 5, person("ann", 5)), provenance.ConfirmedByPerson},
		{"confirmed before the last change", meta("plan", "revising-plan/7.0.0", 5, person("ann", 4)), provenance.ConfirmedBeforeChange},
		{"an earlier and a current confirmation", meta("plan", "revising-plan/7.0.0", 5, person("ann", 4), person("bob", 6)), provenance.ConfirmedByPerson},
		{"confirmed by a process only", meta("plan", "writing-plan/7.0.0", 5, workflow.Event{By: "process:sync", At: at(6)}), provenance.Unconfirmed},
		{"never confirmed", meta("plan", "critiquing-plan/7.0.0", 5), provenance.Unconfirmed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := provenance.Of(tt.meta).Standing(); got != tt.want {
				t.Errorf("standing %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOf(t *testing.T) {
	got := provenance.Of(meta("decisions/d-aaaa", "settling-questions/7.0.0", 5,
		workflow.Event{By: "human:ann", At: at(4)}, workflow.Event{By: "human:bob", At: at(5)}, workflow.Event{By: "human:ann", At: at(9)}))
	want := provenance.Provenance{
		Document: "decisions/d-aaaa",
		Written:  provenance.Actor{Kind: provenance.Producer, Name: "settling-questions", Version: "7.0.0"},
		At:       at(5),
		Confirmations: []provenance.Confirmation{
			{By: provenance.Actor{Kind: provenance.Person, Name: "ann"}, At: at(4)},
			{By: provenance.Actor{Kind: provenance.Person, Name: "bob"}, At: at(5), Current: true},
			{By: provenance.Actor{Kind: provenance.Person, Name: "ann"}, At: at(9), Current: true},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("provenance\n got %+v\nwant %+v", got, want)
	}
	if people := got.People(); !reflect.DeepEqual(people, []string{"ann", "bob"}) {
		t.Errorf("people %v", people)
	}
	if people := provenance.Of(meta("plan", "human:cy", 1, workflow.Event{By: "process:x", At: at(2)}, workflow.Event{By: "human:cy", At: at(2)})).People(); !reflect.DeepEqual(people, []string{"cy"}) {
		t.Errorf("people %v", people)
	}
}

func TestAllFollowsConceptIDOrder(t *testing.T) {
	m := workflow.Model{
		Plan:      &workflow.Plan{Meta: meta("plan", "writing-plan/7.0.0", 1)},
		Decisions: []workflow.Decision{{Meta: meta("decisions/a-aaaa", "human:ann", 2)}},
		Verdicts:  []workflow.Verdict{{Meta: meta("verdicts/w-aaaa", "validating-work-item/7.0.0", 3)}},
	}
	var ids []workflow.ConceptID
	for _, p := range provenance.All(m) {
		ids = append(ids, p.Document)
	}
	if want := []workflow.ConceptID{"decisions/a-aaaa", "plan", "verdicts/w-aaaa"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("documents %v, want %v", ids, want)
	}
}
