package activity_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func entry(id, skill string, at time.Time, touched ...workflow.ConceptID) workflow.LogEntry {
	e := workflow.LogEntry{Meta: workflow.Meta{ID: workflow.ConceptID(id)}, Skill: skill, Action: workflow.Update, Touched: touched}
	e.Header.Generated = workflow.Event{By: skill + "/7.0.0", At: at}
	return e
}

func ids(entries []activity.Entry) []workflow.ConceptID {
	var out []workflow.ConceptID
	for _, e := range entries {
		out = append(out, e.Log.ID)
	}
	return out
}

var (
	morning = time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	noon    = time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
)

func model() workflow.Model {
	return workflow.Model{LogEntries: []workflow.LogEntry{
		entry("log/a", "writing-plan", morning, "plan"),
		// The same instant as log/a written with another offset.
		entry("log/b", "settling-questions", morning.In(time.FixedZone("CET", 3600)), "decisions/d-aaaa"),
		entry("log/c", "revising-plan", noon, "plan", "work/w-aaaa"),
	}}
}

// TestOfFollowsTheOrderOfTheLog keeps the order of log.md: newest first, and
// the concept ID ascending between runs of the same instant.
func TestOfFollowsTheOrderOfTheLog(t *testing.T) {
	got := activity.Of(model())
	if want := []workflow.ConceptID{"log/c", "log/a", "log/b"}; !reflect.DeepEqual(ids(got), want) {
		t.Errorf("entries %v, want %v", ids(got), want)
	}
	if want := (provenance.Actor{Kind: provenance.Producer, Name: "revising-plan", Version: "7.0.0"}); got[0].By != want || !got[0].At.Equal(noon) {
		t.Errorf("first entry by %+v at %v", got[0].By, got[0].At)
	}
}

func TestFor(t *testing.T) {
	if got, want := ids(activity.For(model(), "plan")), []workflow.ConceptID{"log/c", "log/a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("entries %v, want %v", got, want)
	}
	if got := activity.For(model(), "work/none"); got != nil {
		t.Errorf("entries %v, want none", ids(got))
	}
}

func TestLatest(t *testing.T) {
	if got, ok := activity.Latest(model()); !ok || !got.Equal(noon) {
		t.Errorf("latest %v %v, want %v", got, ok, noon)
	}
	if got, ok := activity.Latest(workflow.Model{}); ok || !got.IsZero() {
		t.Errorf("latest of no log %v %v", got, ok)
	}
}
