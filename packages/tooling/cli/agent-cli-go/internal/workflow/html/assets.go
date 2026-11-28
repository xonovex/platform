package html

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"path"
	"slices"

	brand "github.com/xonovex/platform/packages/asset/asset-brand"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
)

// designSystem lists the stylesheets of the mirrored design system that the
// pages use, in the cascade order of its index.css.
var designSystem = []string{
	"tokens.css",
	"base.css",
	"components/actions.css",
	"components/badges.css",
	"components/cards.css",
	"components/catalog.css",
	"components/code.css",
	"components/feedback.css",
	"chrome.css",
	"typography.css",
}

// blocks lists the stylesheets of the viewer's own blocks under assets/css, in
// their cascade order. Each file holds the rules of one block, and all of them
// load in the components layer of the design system after intro.css.
var blocks = []string{
	"flat",
	"scroll",
	"text-wrap",
	"contrast",
	"forced-colors",
	"page-transition",
	"site-header",
	"nav-toggle",
	"layout",
	"sidebar-nav",
	"nav-motion",
	"header-tools",
	"live",
	"change-mark",
	"target-mark",
	"page-band",
	"breadcrumb",
	"page-head",
	"sequence",
	"page-section",
	"page-notices",
	"record-summary",
	"bar-list",
	"level",
	"status-mark",
	"stat",
	"meter",
	"pipeline",
	"change-card",
	"facts",
	"record-list",
	"record-group",
	"result",
	"item-list",
	"disclosure",
	"fold-motion",
	"document-text",
	"record-foot",
	"statement",
	"open-decision",
	"criteria-list",
	"blocker-list",
	"seed-list",
	"state-legend",
	"work-page",
	"work-summary",
	"step-totals",
	"work-package",
	"tree-check",
	"work-list",
	"title-list",
	"delivery-group",
	"dependency",
	"step-track",
	"result-pips",
	"criteria",
	"status-panel",
	"dependency-graph",
	"flow-phases",
	"flow-focus",
	"flow-controls",
	"flow-graph",
	"flow-legend",
	"flow-list",
	"needs-panel",
	"needs-list",
	"activity-list",
	"phase-map",
	"board",
	"findings-list",
	"diagram-list",
	"lfs-hint",
	"list-filter",
	"record-layout",
	"page-footer",
	"print",
}

// modules lists the scripts of the pages under assets/js: the composition
// root first, then the modules it imports. Each is served at its own path, so
// a module imports its siblings by a relative path.
var modules = []string{
	"main.js",
	"core/disclosure.js",
	"core/filter.js",
	"core/live.js",
	"core/morph.js",
	"core/neighbors.js",
	"core/outline.js",
	"core/owned.js",
	"core/relative-time.js",
	"core/update.js",
	"dom/change-mark.js",
	"dom/disclosure.js",
	"dom/filter.js",
	"dom/header-height.js",
	"dom/keep-place.js",
	"dom/live.js",
	"dom/morph.js",
	"dom/nav-popover.js",
	"dom/neighbors.js",
	"dom/outline.js",
	"dom/owned.js",
	"dom/print.js",
	"dom/relative-time.js",
	"dom/side-column.js",
	"dom/twin.js",
	"dom/update.js",
}

// fontsDir is the directory of the fonts that typography.css names relative
// to itself, so the fonts are served at the same place relative to the one
// stylesheet.
const fontsDir = "assets/fonts"

var mediaTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
}

// assetSet is every asset of the pages under a name that starts with the
// digest of the set, so a name always means the same bytes.
type assetSet struct {
	style  string
	chrome string
	// script is the composition root of the modules, and imports are the
	// modules it imports, which a page loads ahead of their use.
	script  string
	imports []string
	files   map[string]asset
}

// asset is a stylesheet, a script or a font that the pages load.
type asset struct {
	body      []byte
	mediaType string
}

var siteAssets = mustAssets(newAssets(brand.DesignSystem, assets))

// newAssets builds the assets from the design-system directory of system and
// the assets directory of own: one stylesheet of the design system followed
// by the viewer's own rules, the script of the page chrome, the modules and
// the fonts.
func newAssets(system, own fs.FS) (assetSet, error) {
	var style []byte
	for _, name := range designSystem {
		css, err := fs.ReadFile(system, "design-system/"+name)
		if err != nil {
			return assetSet{}, err
		}
		style = append(style, css...)
	}
	viewer, err := viewerStyle(own)
	if err != nil {
		return assetSet{}, err
	}
	chrome, err := fs.ReadFile(own, "assets/chrome.js")
	if err != nil {
		return assetSet{}, err
	}
	bodies := map[string][]byte{"style.css": append(style, viewer...), "chrome.js": chrome}
	for _, name := range modules {
		body, err := fs.ReadFile(own, "assets/js/"+name)
		if err != nil {
			return assetSet{}, err
		}
		bodies["js/"+name] = body
	}
	// The pattern is constant and valid, so Glob cannot fail.
	fonts, _ := fs.Glob(system, "design-system/"+fontsDir+"/*")
	for _, font := range fonts {
		if ext := path.Ext(font); ext == ".woff2" || ext == ".ttf" {
			body, err := fs.ReadFile(system, font)
			if err != nil {
				return assetSet{}, err
			}
			bodies[fontsDir+"/"+path.Base(font)] = body
		}
	}
	digest := digestOf(bodies)
	set := assetSet{style: route.AssetURL(digest + "/style.css"), chrome: route.AssetURL(digest + "/chrome.js"), script: route.AssetURL(digest + "/js/" + modules[0]), files: map[string]asset{}}
	for _, name := range modules[1:] {
		set.imports = append(set.imports, route.AssetURL(digest+"/js/"+name))
	}
	for name, body := range bodies {
		set.files[digest+"/"+name] = asset{body: body, mediaType: mediaTypes[path.Ext(name)]}
	}
	return set, nil
}

// viewerStyle joins the stylesheets of the blocks in the order of blocks: the
// introduction, then the rules of every block, indented one level inside one
// components layer, with a blank line between two blocks.
func viewerStyle(own fs.FS) ([]byte, error) {
	out, err := fs.ReadFile(own, "assets/css/intro.css")
	if err != nil {
		return nil, err
	}
	out = append(out, "@layer components {\n"...)
	for i, name := range blocks {
		css, err := fs.ReadFile(own, "assets/css/"+name+".css")
		if err != nil {
			return nil, err
		}
		if i > 0 {
			out = append(out, '\n')
		}
		for _, line := range bytes.SplitAfter(css, []byte("\n")) {
			if len(line) > 1 {
				out = append(out, "  "...)
			}
			out = append(out, line...)
		}
	}
	return append(out, "}\n"...), nil
}

// digestOf is the first 16 hexadecimal digits of the SHA-256 of the names and
// bodies in the order of the names.
func digestOf(bodies map[string][]byte) string {
	names := make([]string, 0, len(bodies))
	for name := range bodies {
		names = append(names, name)
	}
	slices.Sort(names)
	sum := sha256.New()
	for _, name := range names {
		sum.Write([]byte(name + "\x00"))
		sum.Write(bodies[name])
		sum.Write([]byte{0})
	}
	return hex.EncodeToString(sum.Sum(nil))[:16]
}

// mustAssets stops the program on an asset that cannot be read. The assets
// are part of the binary, so this happens only to a binary built wrong.
func mustAssets(set assetSet, err error) assetSet {
	if err != nil {
		panic("the assets of the workflow pages: " + err.Error())
	}
	return set
}

// Asset implements serve.Pages: the asset at the name, which starts with the
// digest of the assets.
func (Renderer) Asset(name string) ([]byte, string, bool) {
	a, found := siteAssets.files[name]
	return a.body, a.mediaType, found
}
