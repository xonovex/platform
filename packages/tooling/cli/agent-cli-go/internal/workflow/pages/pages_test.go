package pages

import (
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

func shop() snapshot.Snapshot {
	plan := &workflow.Plan{}
	plan.Header.Title = "Payments <API>"
	return snapshot.Snapshot{Path: "plans/shop", Family: &snapshot.Family{}, Bundles: []snapshot.Bundle{
		{Path: "plans/shop/payments", Name: "payments", View: &snapshot.View{Model: workflow.Model{Plan: plan}}},
		{Path: "plans/shop/checkout", Name: "checkout", View: &snapshot.View{}, OutOfDateSince: time.Date(2026, time.November, 26, 9, 0, 0, 0, time.UTC)},
		{Path: "plans/shop/<script>", Name: "<script>"},
	}}
}

func TestTheOverviewListsEveryBundleWithItsState(t *testing.T) {
	html, found, err := Renderer{}.Page(shop(), 7, "/")
	if err != nil || !found {
		t.Fatalf("found %v, error %v", found, err)
	}
	page := string(html)
	for _, want := range []string{
		`<html lang="en" data-version="7">`,
		`<script src="` + serve.ScriptPath + `" defer></script>`,
		"<title>plans/shop</title>",
		"<li>plans/shop/payments: valid, Payments &lt;API&gt;</li>",
		"<li>plans/shop/checkout: out-of-date</li>",
		"<li>plans/shop/&lt;script&gt;: invalid</li>",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the overview lacks %s:\n%s", want, page)
		}
	}
	if strings.Contains(page, "<script>") {
		t.Errorf("the overview renders a path as markup:\n%s", page)
	}
}

func TestOnlyTheOverviewIsAPage(t *testing.T) {
	for _, path := range []string{"", "/decisions", "/index.html"} {
		if html, found, err := (Renderer{}).Page(shop(), 1, path); found || err != nil || html != nil {
			t.Errorf("%q: found %v, error %v", path, found, err)
		}
	}
}
