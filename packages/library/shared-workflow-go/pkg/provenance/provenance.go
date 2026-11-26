// Package provenance answers who wrote and who confirmed each document of a
// bundle, from its generated and verified keys and the actor rule of
// recording-handoff: a person is human:<id>, an automated process is
// process:<id>, and a skill or tool is <producer>/<version>. Trust comes only
// from a person. It reads the typed model only.
package provenance

import (
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Kind is what an actor is.
type Kind string

const (
	// Person is an actor of the form human:<id>.
	Person Kind = "person"
	// Process is an actor of the form process:<id>.
	Process Kind = "process"
	// Producer is a skill or tool, an actor of the form <producer>/<version>.
	Producer Kind = "producer"
)

// Actor is one actor of a generated or verified entry. Name is the id of a
// person or process or the name of a producer; Version is empty unless the
// actor is a producer.
type Actor struct {
	Kind    Kind
	Name    string
	Version string
}

// ParseActor reads an actor as the frontmatter writes it. A text of no known
// form, which the schema rejects, is a producer without a version.
func ParseActor(by string) Actor {
	if id, ok := strings.CutPrefix(by, "human:"); ok {
		return Actor{Kind: Person, Name: id}
	}
	if id, ok := strings.CutPrefix(by, "process:"); ok {
		return Actor{Kind: Process, Name: id}
	}
	name, version, _ := strings.Cut(by, "/")
	return Actor{Kind: Producer, Name: name, Version: version}
}

// Confirmation is one verified entry. Current is true when it is not older
// than the last change of the content, generated.at, so it confirms the
// content as it is now.
type Confirmation struct {
	By      Actor
	At      time.Time
	Current bool
}

// Standing is how far a person stands behind a document.
type Standing string

const (
	// WrittenByPerson is content a person wrote by hand.
	WrittenByPerson Standing = "written-by-person"
	// ConfirmedByPerson is content a skill or process drafted and a person
	// confirmed after its last change.
	ConfirmedByPerson Standing = "confirmed-by-person"
	// ConfirmedBeforeChange is content that a person confirmed only before its
	// last change.
	ConfirmedBeforeChange Standing = "confirmed-before-change"
	// Unconfirmed is content that a skill or process wrote and no person
	// confirmed.
	Unconfirmed Standing = "unconfirmed"
)

// Provenance is who wrote one document, when its content last changed, and
// who confirmed it.
type Provenance struct {
	Document      workflow.ConceptID
	Written       Actor
	At            time.Time
	Confirmations []Confirmation
}

// Of derives the provenance of one document.
func Of(meta workflow.Meta) Provenance {
	p := Provenance{Document: meta.ID, Written: ParseActor(meta.Header.Generated.By), At: meta.Header.Generated.At}
	for _, e := range meta.Header.Verified {
		p.Confirmations = append(p.Confirmations, Confirmation{By: ParseActor(e.By), At: e.At, Current: !e.At.Before(p.At)})
	}
	return p
}

// All derives the provenance of every document of a model, in concept ID
// order.
func All(m workflow.Model) []Provenance {
	var out []Provenance
	for _, meta := range m.Documents() {
		out = append(out, Of(meta))
	}
	return out
}

// Standing tells how far a person stands behind the document.
func (p Provenance) Standing() Standing {
	if p.Written.Kind == Person {
		return WrittenByPerson
	}
	standing := Unconfirmed
	for _, c := range p.Confirmations {
		switch {
		case c.By.Kind != Person:
		case c.Current:
			return ConfirmedByPerson
		default:
			standing = ConfirmedBeforeChange
		}
	}
	return standing
}

// People lists the people who wrote or confirmed the document, each once, in
// the order they appear.
func (p Provenance) People() []string {
	var out []string
	seen := map[string]bool{}
	add := func(a Actor) {
		if a.Kind == Person && !seen[a.Name] {
			seen[a.Name] = true
			out = append(out, a.Name)
		}
	}
	add(p.Written)
	for _, c := range p.Confirmations {
		add(c.By)
	}
	return out
}
