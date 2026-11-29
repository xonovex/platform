package markdown

import (
	"reflect"
	"strings"
	"testing"
)

// resolver sends a destination that starts with https to another site, gone.md
// nowhere and any other link to /page/, and shows the image a.svg, the pointer
// p.png and no other image. The entries 2 and 3 of a body name a record.
type resolver struct{}

func (resolver) Entry(number int) Entry {
	if number == 2 || number == 3 {
		n := string(rune('0' + number))
		return Entry{ID: "entry-" + n, Back: "#row-" + n, Text: "row " + n}
	}
	return Entry{}
}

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
	return Render(markdown, resolver{}, Whole)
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

func TestTheHeadingsOfABodyThatStartsAtLevelOneMoveTwoLevelsDownAndTheOutlineLinksTheirIDs(t *testing.T) {
	source := "# Decision\n\nText.\n\n## Options *considered*\n\n```\n# not a heading\n```\n\n# Decision\n\n###### Deep\n\n# !!\n\nSetext\n------\n"
	r := render(t, source)
	html := string(r.HTML)
	for _, want := range []string{
		`<h3 id="section-decision">Decision</h3>`,
		`<h4 id="section-options-considered">Options <em>considered</em></h4>`,
		`<h3 id="section-decision-2">Decision</h3>`,
		`<h6 id="section-deep">Deep</h6>`,
		`<h3 id="section-2">!!</h3>`,
		`<h4 id="section-setext">Setext</h4>`,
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
	if got := Outline(source, resolver{}, Whole); !reflect.DeepEqual(got, want) {
		t.Errorf("Outline gives %+v, want the outline of Render %+v", got, want)
	}
}

func TestTheShallowestHeadingOfAWholeBodyHasLevelThreeWhateverLevelTheBodyStartsAt(t *testing.T) {
	for source, want := range map[string][]string{
		"## Work item\n\nText.\n\n### Checks\n\n## Notes\n": {`<h3 id="section-work-item">`, `<h4 id="section-checks">`, `<h3 id="section-notes">`},
		"#### Deep\n\nText.\n\n##### Deeper\n":              {`<h3 id="section-deep">`, `<h4 id="section-deeper">`},
		"### Late\n\n# Top\n":                               {`<h5 id="section-late">`, `<h3 id="section-top">`},
		"Text with no heading.\n":                           {"<p>Text with no heading.</p>"},
	} {
		html := string(render(t, source).HTML)
		for _, part := range want {
			if !strings.Contains(html, part) {
				t.Errorf("the body %q lacks %s:\n%s", source, part, html)
			}
		}
	}
}

func TestABlockOfCodeIsABoxThatTakesTheKeyboardFocusAndShowsItsTextAsText(t *testing.T) {
	open := `<pre role="group" tabindex="0" aria-label="Code"><code>`
	for source, want := range map[string]string{
		"```sh\ngo test ./... && echo \"<done>\"\n```\n": open + "go test ./... &amp;&amp; echo &quot;&lt;done&gt;&quot;\n</code></pre>",
		"Text.\n\n    one\n    two\n":                    open + "one\ntwo\n</code></pre>",
		"```\n```\n":                                     open + "</code></pre>",
	} {
		if html := string(render(t, source).HTML); !strings.Contains(html, want) {
			t.Errorf("the body %q lacks %s:\n%s", source, want, html)
		}
	}
}

func TestAnEmptyHeadingHasNoOutlineEntry(t *testing.T) {
	r := render(t, "#\n\nA line\nthat wraps\n===\n\nRead <https://example.com>\n---\n")
	if html := string(r.HTML); len(r.Outline) != 0 || !strings.Contains(html, `<h3 id="section-a-line-that-wraps">`) || !strings.Contains(html, `<h4 id="section-read-https-example-com">`) {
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

func TestATableStandsInABoxThatScrollsAndTakesTheFocus(t *testing.T) {
	html := string(render(t, "Before.\n\n| Name | Value |\n| --- | --- |\n| a | 1 |\n\nAfter.\n").HTML)
	open := `<div class="document-text__table" role="group" tabindex="0" aria-label="Table">` + "\n<table>"
	if !strings.Contains(html, open) || !strings.Contains(html, "</table>\n</div>\n<p>After.</p>") {
		t.Errorf("the table has no box of its own:\n%s", html)
	}
	if strings.Count(html, "<div") != 1 {
		t.Errorf("a box stands around something else than the table:\n%s", html)
	}
}

func TestTheBoxOfATableIsANodeOfItsOwnKind(t *testing.T) {
	box := &scroll{}
	box.Dump(nil, 0)
	if box.Kind() != scrollKind {
		t.Error("the box has another kind")
	}
}

func TestAnAnchorIsTheIDOfTheHeadingThatAFragmentNames(t *testing.T) {
	r := Render("# Options considered\n", resolver{}, Whole)
	if got := Anchor("options-considered"); got != r.Outline[0].ID || Anchor("Options Considered") != got {
		t.Errorf("Anchor = %q, heading id %q", got, r.Outline[0].ID)
	}
}

func TestTheOpeningSectionAndTheRestOfABodyShareTheIDsOfTheWholeBody(t *testing.T) {
	source := "# Decision\n\nThe text[^n].\n\n## Options\n\n# Reason\n\n## Options\n\n# Decision\n\n[^n]: A note.\n"
	opening, found := OpeningOf(source, resolver{})
	if !found || opening != (Section{Heading: Heading{Level: 1, Text: "Decision", ID: "section-decision"}, More: true}) {
		t.Fatalf("the opening is %+v, found %v", opening, found)
	}
	first, rest := Render(source, resolver{}, Opening), Render(source, resolver{}, Rest)
	for _, c := range []struct {
		part      Rendered
		has, lack []string
		outline   []Heading
	}{
		{first, []string{"<p>The text", `<h3 id="section-options">Options</h3>`}, []string{"section-decision", "Reason", "A note."}, []Heading{{Level: 2, Text: "Options", ID: "section-options"}}},
		{rest, []string{`<h2 id="section-reason">Reason</h2>`, `<h3 id="section-options-2">Options</h3>`, `<h2 id="section-decision-2">Decision</h2>`, "A note."}, []string{"The text"}, []Heading{{Level: 1, Text: "Reason", ID: "section-reason"}, {Level: 2, Text: "Options", ID: "section-options-2"}, {Level: 1, Text: "Decision", ID: "section-decision-2"}}},
	} {
		html := string(c.part.HTML)
		for _, want := range c.has {
			if !strings.Contains(html, want) {
				t.Errorf("the part lacks %s:\n%s", want, html)
			}
		}
		for _, unwanted := range c.lack {
			if strings.Contains(html, unwanted) {
				t.Errorf("the part holds %s:\n%s", unwanted, html)
			}
		}
		if !reflect.DeepEqual(c.part.Outline, c.outline) {
			t.Errorf("outline %+v, want %+v", c.part.Outline, c.outline)
		}
	}
	if got := Outline("## Decision\n\n### Deep\n", resolver{}, Opening); !reflect.DeepEqual(got, []Heading{{Level: 3, Text: "Deep", ID: "section-deep"}}) {
		t.Errorf("the outline of an opening of level 2 is %+v", got)
	}
	if html := string(Render("## Decision\n\n### Deep\n", resolver{}, Opening).HTML); !strings.Contains(html, `<h3 id="section-deep">Deep</h3>`) {
		t.Errorf("a heading below an opening of level 2 is %s", html)
	}
	if html := string(Render("## Decision\n\nThe text.\n\n# Reason\n\n## Options\n", resolver{}, Rest).HTML); !strings.Contains(html, `<h2 id="section-reason">Reason</h2>`) || !strings.Contains(html, `<h2 id="section-options">Options</h2>`) {
		t.Errorf("the rest after an opening of level 2 is %s", html)
	}
	if only, _ := OpeningOf("# Decision\n\nThe text.\n", resolver{}); only.More {
		t.Error("a body that is its opening section has more")
	}
}

func TestABodyWithoutAnOpeningSectionIsItsRest(t *testing.T) {
	for _, source := range []string{"Text first.\n\n# Decision\n\nText.\n", "#\n\nText.\n", "# Decision\n\n# Reason\n\nText.\n", "# Decision\n"} {
		if _, found := OpeningOf(source, resolver{}); found {
			t.Errorf("%q has an opening section", source)
		}
		if got := Render(source, resolver{}, Opening).HTML; got != "" {
			t.Errorf("the opening of %q is %s", source, got)
		}
		if got, whole := Render(source, resolver{}, Rest).HTML, Render(source, resolver{}, Whole).HTML; got != whole {
			t.Errorf("the rest of %q is %s, want %s", source, got, whole)
		}
	}
}

func TestANumberedEntryThatNamesARecordTakesItsIDAndALinkBackToIt(t *testing.T) {
	source := "1. One\n2. Two\n   - More of two\n\nBetween.\n\n2. Two again\n3. > A quote\n\n- 2. Nested\n\nText.\n\n3. Three again\n"
	html := string(render(t, source).HTML)
	for _, want := range []string{
		"<li>One</li>",
		`<li id="entry-2">Two <a href="#row-2" class="document-text__back">row 2</a>`,
		"<li>Two again</li>",
		`<li id="entry-3"> <a href="#row-3" class="document-text__back">row 3</a>` + "\n<blockquote>",
		"<li>Three again</li>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the body lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, backClass) != 2 {
		t.Errorf("an entry of a nested list or a second entry of a number has a link back:\n%s", html)
	}
	want := []Entry{{ID: "entry-2", Back: "#row-2", Text: "row 2"}, {ID: "entry-3", Back: "#row-3", Text: "row 3"}}
	if got := Entries(source, resolver{}); !reflect.DeepEqual(got, want) {
		t.Errorf("the entries are %+v, want %+v", got, want)
	}
	if got := Entries("5. Five\n\nText.\n", resolver{}); got != nil {
		t.Errorf("a body without an entry that names a record has %+v", got)
	}
}
