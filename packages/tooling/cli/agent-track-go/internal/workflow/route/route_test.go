package route

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

var allSlugs = []Slug{Research, Decisions, Critiques, Work, Validation, Delivery, Log, Diagrams, Findings}

// pages lists one page of every kind, in a lone bundle and in a member of a
// family, with a document ID that needs escaping.
func pages() map[bool][]Page {
	out := map[bool][]Page{}
	for _, family := range []bool{false, true} {
		bundle := ""
		if family {
			bundle = "check out"
			out[true] = append(out[true], Page{Kind: Family})
		}
		out[family] = append(out[family],
			Page{Kind: Overview, Bundle: bundle},
			Page{Kind: Document, Bundle: bundle, Document: "decisions/web pages-epb2"},
			Page{Kind: Document, Bundle: bundle, Document: "plan"},
			Page{Kind: Document, Bundle: bundle, Document: "flow"},
			Page{Kind: Flow, Bundle: bundle},
		)
		for _, slug := range allSlugs {
			out[family] = append(out[family], Page{Kind: Section, Bundle: bundle, Section: slug})
		}
	}
	return out
}

func TestParseGivesBackThePageOfEveryURL(t *testing.T) {
	for family, list := range pages() {
		for _, want := range list {
			u := want.URL()
			decoded, err := url.PathUnescape(u)
			if err != nil {
				t.Fatalf("%v: %v", want, err)
			}
			got, ok := Parse(decoded, family)
			if !ok || !reflect.DeepEqual(got, want) {
				t.Errorf("Parse(%q, family %v) = %v, %v; want %v", decoded, family, got, ok, want)
			}
		}
	}
}

func TestTheURLOfEveryKindIsTheSchemeOfItsPath(t *testing.T) {
	for _, tc := range []struct {
		page Page
		want string
	}{
		{Page{Kind: Family}, "/"},
		{Page{Kind: Overview}, "/"},
		{Page{Kind: Overview, Bundle: "a b"}, "/a%20b/"},
		{Page{Kind: Section, Section: Work}, "/work/"},
		{Page{Kind: Section, Bundle: "m", Section: Validation}, "/m/verdicts/"},
		{Page{Kind: Document, Document: "decisions/x y-k3ne"}, "/decisions/x%20y-k3ne"},
		{Page{Kind: Document, Bundle: "m", Document: "plan"}, "/m/plan"},
		{Page{Kind: Flow}, "/flow/"},
		{Page{Kind: Flow, Bundle: "m", View: FlowView{Old: true}}, "/m/flow/?old=show"},
	} {
		if got := tc.page.URL(); got != tc.want {
			t.Errorf("%v: URL = %q, want %q", tc.page, got, tc.want)
		}
	}
}

func TestAnUnknownPathIsNotFound(t *testing.T) {
	for _, tc := range []struct {
		path   string
		family bool
	}{
		{"", false},
		{"decisions/", false},
		{"/unknown/", false},
		{"/decisions/web/", false},
		{"/flow/x/", false},
		{"", true},
		{"/member", true},
		{"//work/", true},
		{"/member/unknown/", true},
	} {
		if got, ok := Parse(tc.path, tc.family); ok {
			t.Errorf("Parse(%q, family %v) = %v, want not found", tc.path, tc.family, got)
		}
	}
}

func TestACheckURLGivesBackItsQuery(t *testing.T) {
	for _, tc := range []struct {
		bundle string
		item   workflow.ConceptID
		back   string
	}{
		{"", "", "/"},
		{"check out", "work/api-k3ne", "/check out/work/api-k3ne#criterion&x"},
	} {
		u, err := url.Parse(CheckURL(tc.bundle, tc.item, tc.back))
		if err != nil || u.Path != Check {
			t.Fatalf("%v: %v, path %q", tc, err, u.Path)
		}
		bundle, item, back := ParseCheck(u.Query())
		if bundle != tc.bundle || item != tc.item || back != tc.back {
			t.Errorf("ParseCheck = %q, %q, %q; want %q, %q, %q", bundle, item, back, tc.bundle, tc.item, tc.back)
		}
	}
	if got, want := CheckURL("m", "", "/m/"), "/_/check?bundle=m&return=%2Fm%2F"; got != want {
		t.Errorf("CheckURL = %q, want %q", got, want)
	}
}

func TestAFileURLGivesBackItsFile(t *testing.T) {
	for _, tc := range []struct {
		bundle, name, url string
		family            bool
	}{
		{"", "order #2?.svg", Files + "diagrams/order%20%232%3F.svg", false},
		{"checkout", "flow.png", Files + "checkout/diagrams/flow.png", true},
	} {
		if got := FileURL(tc.bundle, tc.name); got != tc.url {
			t.Errorf("FileURL = %q, want %q", got, tc.url)
		}
		decoded, _ := url.PathUnescape(tc.url)
		bundle, name, ok := ParseFile(decoded[len(Files):], tc.family)
		if !ok || bundle != tc.bundle || name != tc.name {
			t.Errorf("ParseFile(%q) = %q, %q, %v", decoded, bundle, name, ok)
		}
	}
	if _, _, ok := ParseFile("flow.svg", false); ok {
		t.Error("a file outside the diagrams directory has a path in the scheme")
	}
}

func TestAnAssetURLIsUnderTheAssetsPrefix(t *testing.T) {
	if got := AssetURL("d1/style.css"); got != "/_/assets/d1/style.css" {
		t.Errorf("AssetURL = %q", got)
	}
}

func TestAnEventsURLGivesBackTheVersionOfItsPage(t *testing.T) {
	u, err := url.Parse(EventsURL(7))
	if err != nil || u.Path != Events || ParseEvents(u.Query()) != "7" {
		t.Errorf("EventsURL = %q, error %v", EventsURL(7), err)
	}
	if got := ParseEvents(url.Values{}); got != "" {
		t.Errorf("a query without a version names %q", got)
	}
}
