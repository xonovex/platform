package html

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
)

func TestASheetWiderThanItsFitIsNotMarkedAndSaysThatItScrolls(t *testing.T) {
	scrolls := `aria-label="Flow of the documents. It scrolls sideways. The list of links gives every link in words."`
	wide := rendered(t, large(), "/flow/?inner=draw&fold=none")
	if !strings.Contains(wide, `<div class="flow-graph__sheet" data-widths="1212 1520 1840">`) || !strings.Contains(wide, scrolls) || strings.Contains(wide, `data-fits`) {
		t.Errorf("the page of a drawing wider than every width marks a sheet as one that fits or does not say that the drawing scrolls")
	}
	fits := rendered(t, large(), "/flow/")
	if !strings.Contains(fits, `<div class="flow-graph__sheet" data-widths="1212" data-fits="true">`) || strings.Contains(fits, scrolls) {
		t.Errorf("the page of a drawing that fits does not mark its sheet or says that the drawing scrolls")
	}
}

func TestTheStylesheetShowsTheSheetOfEachWidthOfTheViewModel(t *testing.T) {
	style, _, _ := (Renderer{}).Asset(strings.TrimPrefix(siteAssets.style, route.Assets))
	page := rendered(t, large(), "/flow/?fold=none")
	widths := regexp.MustCompile(`<div class="flow-graph__sheet" data-widths="(\d+)"`).FindAllStringSubmatch(page, -1)
	if len(widths) != 3 {
		t.Fatalf("the page has the sheets %v", widths)
	}
	for i, width := range widths {
		for _, want := range []string{`.flow-graph__sheet:not([data-widths~="` + width[1] + `"])`, `@container flow (min-width: ` + width[1] + `px)`} {
			if !strings.Contains(string(style), want) {
				t.Errorf("the stylesheet lacks %s for the sheet %d", want, i)
			}
		}
	}
}

func TestTheFrameOfASheetIsItsLargestSize(t *testing.T) {
	for size, want := range map[int]string{1206: "1809", 315: "472.5", 44: "66"} {
		if got := grown(size); got != want {
			t.Errorf("grown(%d) = %q, want %q", size, got, want)
		}
	}
	page := rendered(t, loyalty(t), "/flow/")
	frame := regexp.MustCompile(`<svg class="flow-graph__frame" width="([0-9.]+)" height="([0-9.]+)" viewBox="0 0 (\d+) (\d+)" aria-hidden="true"></svg>\n<svg class="flow-graph__(strip|drawing)" [^>]*width="(\d+)" height="(\d+)" viewBox="0 0 (\d+) (\d+)"`).FindAllStringSubmatch(page, -1)
	if len(frame) != 2 {
		t.Fatalf("the page has the frames %v", frame)
	}
	for _, f := range frame {
		width, _ := strconv.Atoi(f[6])
		height, _ := strconv.Atoi(f[7])
		if f[1] != grown(width) || f[2] != grown(height) || f[3] != f[6] || f[4] != f[7] || f[8] != f[6] || f[9] != f[7] {
			t.Errorf("the frame of the %s is %s by %s in the box %s by %s, for a drawing of %s by %s", f[5], f[1], f[2], f[3], f[4], f[6], f[7])
		}
	}
}

func TestAViewWithoutDocumentsHasNoDrawingAndNoPhaseSteps(t *testing.T) {
	empty := rendered(t, refunds(t), "/flow/?phases=")
	if !strings.Contains(empty, `<p class="empty-state__title">The view shows no documents.</p>`) {
		t.Error("the page of a view without documents does not say so")
	}
	for _, absent := range []string{`class="flow-phases"`, `class="flow-graph__drawing"`, `class="flow-legend__key"`} {
		if strings.Contains(empty, absent) {
			t.Errorf("the page of a view without documents has %s", absent)
		}
	}
	if !strings.Contains(empty, `<span class="flow-graph__changes">10 phases hidden</span>`) || !strings.Contains(empty, `<a class="flow-graph__reset button button--secondary button--sm" href="/flow/" data-keep-place>Reset the view</a>`) {
		t.Error("the page of a view without phases does not name the change or has no reset link")
	}
}

func TestOnlyAChangedViewHasTheResetLink(t *testing.T) {
	if got := rendered(t, loyalty(t), "/flow/"); strings.Contains(got, "Reset the view") {
		t.Error("the default view has a reset link")
	}
	if got := rendered(t, loyalty(t), "/flow/?focus=work/points-api-r2xk"); strings.Contains(got, "Reset the view") {
		t.Error("a focus view of the default controls has a reset link")
	}
}

func TestOnlyALinkToAnotherViewOfTheFlowKeepsThePlace(t *testing.T) {
	focus := rendered(t, loyalty(t), "/flow/?focus=work/points-api-r2xk")
	if !strings.Contains(focus, `<a class="flow-graph__node" id="flow-work/points-api-r2xk" href="/work/points-api-r2xk" data-box=`) {
		t.Error("the box of the focus, which leads to the page of its document, keeps the place")
	}
	if !regexp.MustCompile(`<a class="flow-graph__node" id="[^"]+" href="/flow/\?focus=[^"]+" data-keep-place data-box=`).MatchString(focus) {
		t.Error("a box that leads to another focus does not keep the place")
	}
}
