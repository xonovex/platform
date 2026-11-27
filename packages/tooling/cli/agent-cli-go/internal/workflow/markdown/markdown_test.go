package markdown

import (
	"reflect"
	"strings"
	"testing"
)

// resolver sends a destination that starts with https to another site, gone.md
// nowhere and any other link to /page/, and shows the image a.svg, the pointer
// p.png and no other image.
type resolver struct{}

func (resolver) Link(destination string) Link {
	switch {
	case strings.HasPrefix(destination, "https:"), strings.HasPrefix(destination, "mailto:"):
		return Link{Href: destination, External: true}
	case destination == "gone.md":
		return Link{}
	}
	return Link{Href: "/page/" + destination}
}

func (resolver) Image(destination string) Image {
	switch destination {
	case "a.svg":
		return Image{Kind: Shown, Source: "/_/files/diagrams/a.svg"}
	case "p.png":
		return Image{Kind: Pointer}
	}
	return Image{}
}

func render(t *testing.T, markdown string) Rendered {
	t.Helper()
	return Render(markdown, resolver{})
}

func TestRawHTMLOfABodyIsNeverRendered(t *testing.T) {
	html := string(render(t, "Text <script>alert(1)</script> <img src=x onerror=alert(2)>\n\n<div onclick=\"alert(3)\">block</div>\n\n<iframe src=\"https://example.com\"></iframe>\n").HTML)
	for _, banned := range []string{"<script", "<img", "<div", "<iframe", "onerror", "onclick"} {
		if strings.Contains(html, banned) {
			t.Errorf("the body renders %s:\n%s", banned, html)
		}
	}
	if strings.Count(html, "<!-- raw HTML omitted -->") != 5 {
		t.Errorf("want each piece of raw HTML marked as omitted:\n%s", html)
	}
}

func TestLinksFollowTheResolver(t *testing.T) {
	html := string(render(t, "[in](decisions/a.md) [out](https://example.com/x) <https://auto.example> mail@example.com www.bare.example [gone](gone.md) [script](javascript:alert(1))\n").HTML)
	for _, want := range []string{
		`<a href="/page/decisions/a.md">in</a>`,
		`<a href="https://example.com/x" rel="noreferrer">out</a>`,
		`<a href="https://auto.example" rel="noreferrer">https://auto.example</a>`,
		`<a href="mailto:mail@example.com" rel="noreferrer">mail@example.com</a>`,
		`<a href="/page/http://www.bare.example">www.bare.example</a>`,
		" gone ",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the body lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `href="javascript`) {
		t.Errorf("a script URL is a link:\n%s", html)
	}
}

func TestImagesAreShownOnlyFromTheSourceOfTheResolver(t *testing.T) {
	html := string(render(t, "![Flow](a.svg) ![Order *flow*](p.png) ![](p.png) ![Elsewhere](https://img.example/x.png) [![Linked](a.svg)](decisions/a.md)\n").HTML)
	for _, want := range []string{
		`<img src="/_/files/diagrams/a.svg" alt="Flow">`,
		`<span class="lfs-hint">Order flow: ` + PointerHint + `</span>`,
		`<span class="lfs-hint">` + PointerHint + `</span>`,
		" Elsewhere ",
		`<a href="/page/decisions/a.md"><img src="/_/files/diagrams/a.svg" alt="Linked"></a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the body lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "img.example") {
		t.Errorf("an image of another site is shown:\n%s", html)
	}
}

func TestHeadingsMoveOneLevelDownAndTheOutlineLinksTheirIDs(t *testing.T) {
	r := render(t, "# Decision\n\nText.\n\n## Options *considered*\n\n```\n# not a heading\n```\n\n# Decision\n\n###### Deep\n\n# !!\n\nSetext\n------\n")
	html := string(r.HTML)
	for _, want := range []string{
		`<h2 id="section-decision">Decision</h2>`,
		`<h3 id="section-options-considered">Options <em>considered</em></h3>`,
		`<h2 id="section-decision-2">Decision</h2>`,
		`<h6 id="section-deep">Deep</h6>`,
		`<h2 id="section-2">!!</h2>`,
		`<h3 id="section-setext">Setext</h3>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the body lacks %s:\n%s", want, html)
		}
	}
	want := []Heading{
		{Level: 1, Text: "Decision", ID: "section-decision"},
		{Level: 2, Text: "Options considered", ID: "section-options-considered"},
		{Level: 1, Text: "Decision", ID: "section-decision-2"},
		{Level: 6, Text: "Deep", ID: "section-deep"},
		{Level: 1, Text: "!!", ID: "section-2"},
	}
	if !reflect.DeepEqual(r.Outline, want) {
		t.Errorf("outline %+v, want %+v", r.Outline, want)
	}
}

func TestAnEmptyHeadingHasNoOutlineEntry(t *testing.T) {
	r := render(t, "#\n\nA line\nthat wraps\n===\n\nRead <https://example.com>\n---\n")
	if html := string(r.HTML); len(r.Outline) != 0 || !strings.Contains(html, `<h2 id="section-a-line-that-wraps">`) || !strings.Contains(html, `<h3 id="section-read-https-example-com">`) {
		t.Errorf("outline %+v\n%s", r.Outline, r.HTML)
	}
}

func TestFootnotesLinkBackToTheText(t *testing.T) {
	html := string(render(t, "See[^n].\n\n[^n]: A note.\n").HTML)
	if !strings.Contains(html, `<a href="#fn:1" class="footnote-ref" role="doc-noteref">1</a>`) || !strings.Contains(html, `role="doc-backlink">back to the text</a>`) {
		t.Errorf("footnotes:\n%s", html)
	}
}

func TestTheHintIsANodeOfItsOwnKind(t *testing.T) {
	h := &hint{alt: "x"}
	h.Dump(nil, 0)
	if h.Kind() != hintKind {
		t.Error("the hint has another kind")
	}
}

func TestAnAnchorIsTheIDOfTheHeadingThatAFragmentNames(t *testing.T) {
	r := Render("# Options considered\n", resolver{})
	if got := Anchor("options-considered"); got != r.Outline[0].ID || Anchor("Options Considered") != got {
		t.Errorf("Anchor = %q, heading id %q", got, r.Outline[0].ID)
	}
}
