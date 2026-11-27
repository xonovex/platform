package pages

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"path"
	"slices"

	brand "github.com/xonovex/platform/packages/asset/asset-brand"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
)

// designSystem lists the stylesheets of the mirrored design system that the
// pages use, in the cascade order of its index.css.
var designSystem = []string{
	"tokens.css",
	"base.css",
	"components/actions.css",
	"components/badges.css",
	"components/code.css",
	"components/feedback.css",
	"chrome.css",
	"typography.css",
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
	files  map[string]serve.Asset
}

var siteAssets = mustAssets(newAssets(brand.DesignSystem, assets))

// newAssets builds the assets from the design-system directory of system and
// the assets directory of own: one stylesheet of the design system followed
// by the viewer's own rules, the script of the page chrome, and the fonts.
func newAssets(system, own fs.FS) (assetSet, error) {
	var style []byte
	for _, name := range designSystem {
		css, err := fs.ReadFile(system, "design-system/"+name)
		if err != nil {
			return assetSet{}, err
		}
		style = append(style, css...)
	}
	viewer, err := fs.ReadFile(own, "assets/style.css")
	if err != nil {
		return assetSet{}, err
	}
	chrome, err := fs.ReadFile(own, "assets/chrome.js")
	if err != nil {
		return assetSet{}, err
	}
	bodies := map[string][]byte{"style.css": append(style, viewer...), "chrome.js": chrome}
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
	set := assetSet{style: route.Assets + digest + "/style.css", chrome: route.Assets + digest + "/chrome.js", files: map[string]serve.Asset{}}
	for name, body := range bodies {
		set.files[digest+"/"+name] = serve.Asset{Type: mediaTypes[path.Ext(name)], Body: body}
	}
	return set, nil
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

// Asset implements serve.Pages.
func (Renderer) Asset(name string) (serve.Asset, bool) {
	asset, found := siteAssets.files[name]
	return asset, found
}
