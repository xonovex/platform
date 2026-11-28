package html

import (
	"regexp"
	"strings"
	"testing"
)

func TestADrawingWiderThanItsFitKeepsItsPhaseStepsAndSaysThatItScrolls(t *testing.T) {
	steps, fitted := `<nav class="flow-phases" aria-label="Phases of the drawing">`, `<nav class="flow-phases" data-fits="true" aria-label="Phases of the drawing">`
	scrolls := `aria-label="Flow of the documents. It scrolls sideways. The list below gives every link in words."`
	wide := rendered(t, large(), "/flow/?inner=draw&fold=none")
	if !strings.Contains(wide, steps) || !strings.Contains(wide, scrolls) {
		t.Errorf("the page of a drawing wider than its fit has no phase steps for every width or does not say that the drawing scrolls")
	}
	fits := rendered(t, large(), "/flow/")
	if !strings.Contains(fits, fitted) || strings.Contains(fits, scrolls) {
		t.Errorf("the page of a drawing that fits does not mark its phase steps or says that the drawing scrolls")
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
