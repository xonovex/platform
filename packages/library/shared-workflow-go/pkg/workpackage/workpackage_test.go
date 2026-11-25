package workpackage_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"
)

type option func(*workflow.WorkItem)

func parent(id string) option {
	return func(w *workflow.WorkItem) { w.Parent = workflow.ConceptID(id) }
}
func deprecated() option {
	return func(w *workflow.WorkItem) { w.Header.Status = workflow.Deprecated }
}
func waitsOn(ids ...workflow.ConceptID) option {
	return func(w *workflow.WorkItem) { w.Readiness, w.WaitsOn = workflow.Waiting, ids }
}
func dependsOn(ids ...workflow.ConceptID) option {
	return func(w *workflow.WorkItem) { w.DependsOn = ids }
}

func item(id string, options ...option) workflow.WorkItem {
	w := workflow.WorkItem{Kind: workflow.Item, Readiness: workflow.Ready}
	w.ID = workflow.ConceptID(id)
	for _, o := range options {
		o(&w)
	}
	return w
}

func pkg(id string, options ...option) workflow.WorkItem {
	w := item(id, options...)
	w.Kind = workflow.WorkPackage
	return w
}

func decision(id string) workflow.Decision {
	d := workflow.Decision{}
	d.ID = workflow.ConceptID(id)
	return d
}

func ids(items []workflow.WorkItem) []workflow.ConceptID {
	var out []workflow.ConceptID
	for _, i := range items {
		out = append(out, i.ID)
	}
	return out
}

func TestPackages(t *testing.T) {
	model := workflow.Model{WorkItems: []workflow.WorkItem{
		item("work/a", parent("work/p1")),
		item("work/b", parent("work/p1"), deprecated()),
		item("work/c"),
		item("work/d", deprecated()),
		pkg("work/p1"),
		pkg("work/p2"),
		item("work/e", parent("work/p2")),
		item("work/orphan", parent("work/missing")),
	}}
	got := workpackage.Packages(model)
	if len(got) != 3 {
		t.Fatalf("packages: %d", len(got))
	}
	want := []struct {
		id    workflow.ConceptID
		items []workflow.ConceptID
	}{
		{"work/p1", []workflow.ConceptID{"work/a", "work/b"}},
		{"work/p2", []workflow.ConceptID{"work/e"}},
		{"", []workflow.ConceptID{"work/c"}},
	}
	for i, w := range want {
		if got[i].ID() != w.id || !reflect.DeepEqual(ids(got[i].Items), w.items) {
			t.Errorf("package %d: id %q items %v", i, got[i].ID(), ids(got[i].Items))
		}
	}
	if got[0].File == nil || got[0].File.Kind != workflow.WorkPackage || got[2].File != nil {
		t.Error("file of the packages")
	}
	if current := got[0].Current(); !reflect.DeepEqual(ids(current), []workflow.ConceptID{"work/a"}) {
		t.Errorf("current %v", ids(current))
	}
}

func TestPackagesWithoutImplicitPackage(t *testing.T) {
	tests := []struct {
		name  string
		items []workflow.WorkItem
		count int
	}{
		{"empty model", nil, 0},
		{"only deprecated parentless", []workflow.WorkItem{item("work/d", deprecated())}, 0},
		{"only a package file", []workflow.WorkItem{pkg("work/p")}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := workpackage.Packages(workflow.Model{WorkItems: tt.items}); len(got) != tt.count {
				t.Errorf("packages %d, want %d", len(got), tt.count)
			}
		})
	}
}

func TestReadyAndWaiting(t *testing.T) {
	model := workflow.Model{
		Decisions: []workflow.Decision{decision("decisions/a"), decision("decisions/b")},
		WorkItems: []workflow.WorkItem{
			item("work/r1"),
			item("work/w1", waitsOn("decisions/b", "decisions/gone", "decisions/a")),
			item("work/r2", deprecated()),
			item("work/w2", waitsOn("decisions/a"), deprecated()),
			item("work/r3"),
		},
	}
	p := workpackage.Packages(model)[0]
	if got := ids(p.Ready()); !reflect.DeepEqual(got, []workflow.ConceptID{"work/r1", "work/r3"}) {
		t.Errorf("ready %v", got)
	}
	waiting := p.Waiting(model)
	if len(waiting) != 1 || waiting[0].Item.ID != "work/w1" {
		t.Fatalf("waiting %+v", waiting)
	}
	var names []workflow.ConceptID
	for _, d := range waiting[0].Decisions {
		names = append(names, d.ID)
	}
	if !reflect.DeepEqual(names, []workflow.ConceptID{"decisions/b", "decisions/a"}) {
		t.Errorf("decisions %v", names)
	}
}

func TestOrder(t *testing.T) {
	// U+FFFF sorts before U+1F600 by code point and after it in UTF-16.
	high, low := "work/\U0001F600", "work/￿"
	tests := []struct {
		name  string
		items []workflow.WorkItem
		want  []workflow.ConceptID
	}{
		{"empty", nil, nil},
		{"no dependency keeps ID order", []workflow.WorkItem{item("work/b"), item("work/a")}, []workflow.ConceptID{"work/a", "work/b"}},
		{"a dependency comes first", []workflow.WorkItem{item("work/a", dependsOn("work/c")), item("work/b"), item("work/c")}, []workflow.ConceptID{"work/b", "work/c", "work/a"}},
		{"a chain and a join", []workflow.WorkItem{
			item("work/a", dependsOn("work/b", "work/c")), item("work/b", dependsOn("work/d")), item("work/c", dependsOn("work/d")), item("work/d"),
		}, []workflow.ConceptID{"work/d", "work/b", "work/c", "work/a"}},
		{"a dependency outside the package does not constrain", []workflow.WorkItem{item("work/a", dependsOn("work/elsewhere")), item("work/b")}, []workflow.ConceptID{"work/a", "work/b"}},
		{"a deprecated dependency does not constrain", []workflow.WorkItem{item("work/a", dependsOn("work/z")), item("work/z", deprecated())}, []workflow.ConceptID{"work/a"}},
		{"ties follow UTF-16 order", []workflow.WorkItem{item(low), item(high)}, []workflow.ConceptID{workflow.ConceptID(high), workflow.ConceptID(low)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ids(workpackage.Package{Items: tt.items}.Order())
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("order %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCloseOut(t *testing.T) {
	explicit := workflow.Model{CloseOut: &workflow.CloseOut{Package: "work/p", Result: workflow.Met}}
	implicit := workflow.Model{CloseOut: &workflow.CloseOut{Result: workflow.NotMet}}
	file := pkg("work/p")
	tests := []struct {
		name   string
		model  workflow.Model
		pkg    workpackage.Package
		result workflow.CloseOutResult
	}{
		{"no record", workflow.Model{}, workpackage.Package{File: &file}, ""},
		{"record of the package", explicit, workpackage.Package{File: &file}, workflow.Met},
		{"record of another package", explicit, workpackage.Package{}, ""},
		{"record of the implicit package", implicit, workpackage.Package{}, workflow.NotMet},
		{"implicit record against a package file", implicit, workpackage.Package{File: &file}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pkg.CloseOut(tt.model)
			if (got == nil) != (tt.result == "") || (got != nil && got.Result != tt.result) {
				t.Errorf("close-out %+v, want result %q", got, tt.result)
			}
		})
	}
}

func TestCloseOutIsACopy(t *testing.T) {
	model := workflow.Model{CloseOut: &workflow.CloseOut{Result: workflow.Met}}
	got := workpackage.Package{}.CloseOut(model)
	got.Result = workflow.NotMet
	if model.CloseOut.Result != workflow.Met {
		t.Error("the model changed")
	}
}
