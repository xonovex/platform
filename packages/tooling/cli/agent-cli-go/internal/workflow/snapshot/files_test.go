package snapshot

import (
	"reflect"
	"testing"
)

func TestTheViewListsTheDocumentsOfExtensionTypesWithTheirFrontmatterAsText(t *testing.T) {
	files := fixture(t, "order-refunds")
	files["notes/idea.md"] = "---\ntype: Team Note\ntitle: An idea\n---\n# Idea\n\nText.\n"
	read := readOf(t, "plans/order-refunds", files)
	view := OfBundle(Snapshot{}, read, at).Bundles[0].View
	want := []Extension{{ID: "notes/idea", Path: "notes/idea.md", Frontmatter: "type: Team Note\ntitle: An idea\n", Body: "# Idea\n\nText.\n"}}
	if view == nil || !reflect.DeepEqual(view.Extensions, want) {
		t.Fatalf("extensions %+v, want %+v", view, want)
	}
}

func TestTheViewKeepsTheDiagramsOfItsRead(t *testing.T) {
	read := refunds(t)
	read.Diagrams = []Diagram{{Name: "flow.svg"}, {Name: "order.png", Pointer: true}}
	view := OfBundle(Snapshot{}, read, at).Bundles[0].View
	read.Diagrams[0].Name = "changed.svg"
	if want := []Diagram{{Name: "flow.svg"}, {Name: "order.png", Pointer: true}}; !reflect.DeepEqual(view.Diagrams, want) || len(view.Extensions) != 0 {
		t.Errorf("diagrams %+v, extensions %+v; want a copy of the diagrams of the read and no extension", view.Diagrams, view.Extensions)
	}
}

func TestOnlyTheImageTypesOfThePagesAreImages(t *testing.T) {
	for name, want := range map[string]bool{"flow.svg": true, "FLOW.PNG": true, "flow.puml": false, "flow.dot": false, "flow.jpg": false, "flow": false} {
		if got := (Diagram{Name: name}).Image(); got != want {
			t.Errorf("Image of %q = %v, want %v", name, got, want)
		}
	}
}
