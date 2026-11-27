package serve

import (
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// The routes of the server. Every other path is a page.
const (
	// EventsPath streams a server-sent event for each new Snapshot.
	EventsPath = "/_/events"
	// CheckPath runs a tree check and returns to a page.
	CheckPath = "/_/check"
	// ScriptPath serves the live script that reloads a page on an event.
	ScriptPath = "/_/live.js"
	// AssetsPath is the prefix of the stylesheet, the scripts and the fonts
	// that the pages load.
	AssetsPath = "/_/assets/"
	// FilesPath is the prefix of the diagram files.
	FilesPath = "/_/files/"
)

// pagePolicy is the Content-Security-Policy of a page: its own scripts, style,
// fonts and images only, and no frame, form or base URL.
const pagePolicy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// assetCache lets the browser keep an asset, because the name of an asset
// holds the digest of the assets, so one name always serves the same bytes.
const assetCache = "private, max-age=31536000, immutable"

//go:embed live.js
var script []byte

// handler admits the requests of the session and routes them.
type handler struct {
	session *session
	live    *live
	host    Host
	pages   Pages
	log     logging.Logger
}

// ServeHTTP sets the headers of every response, refuses a request that is not
// a GET of the session's own page, trades the one-time token for the cookie,
// and routes the rest.
func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		header.Set("Allow", http.MethodGet)
		refuse(w, http.StatusMethodNotAllowed)
		return
	}
	if r.Host != h.session.host() {
		refuse(w, http.StatusForbidden)
		return
	}
	// A browser without fetch metadata sends no Sec-Fetch-Site, and then the
	// cookie and the Host header are the only checks.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		refuse(w, http.StatusForbidden)
		return
	}
	query := r.URL.Query()
	if query.Has(tokenParameter) {
		h.redeem(w, r, query)
		return
	}
	if !h.session.holds(r) {
		refuse(w, http.StatusForbidden)
		return
	}
	switch path := r.URL.Path; {
	case path == EventsPath:
		h.events(w, r)
	case path == CheckPath:
		h.check(w, r)
	case path == ScriptPath:
		header.Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(script)
	case strings.HasPrefix(path, AssetsPath):
		h.asset(w, strings.TrimPrefix(path, AssetsPath))
	case strings.HasPrefix(path, FilesPath):
		h.file(w, strings.TrimPrefix(path, FilesPath))
	default:
		h.page(w, path)
	}
}

// redeem sets the cookie for the one-time token, or keeps the cookie the
// request holds, and sends the browser to the same URL without the token, so
// the token stays out of the address bar and of every later request.
func (h handler) redeem(w http.ResponseWriter, r *http.Request, query url.Values) {
	if !h.session.holds(r) {
		if !h.session.redeem(query.Get(tokenParameter)) {
			refuse(w, http.StatusForbidden)
			return
		}
		http.SetCookie(w, h.session.cookie())
	}
	query.Del(tokenParameter)
	target := local(r.URL.Path)
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	redirect(w, target)
}

func (h handler) page(w http.ResponseWriter, path string) {
	latest, _ := h.live.current()
	html, found, err := h.pages.Page(latest.snapshot, latest.version, path)
	switch {
	case err != nil:
		h.log.Error("Rendering the page " + path + " failed: " + err.Error())
		refuse(w, http.StatusInternalServerError)
	case !found:
		refuse(w, http.StatusNotFound)
	default:
		header := w.Header()
		header.Set("Content-Type", "text/html; charset=utf-8")
		header.Set("Content-Security-Policy", pagePolicy)
		_, _ = w.Write(html)
	}
}

func (h handler) asset(w http.ResponseWriter, name string) {
	asset, found := h.pages.Asset(name)
	if !found {
		refuse(w, http.StatusNotFound)
		return
	}
	header := w.Header()
	header.Set("Content-Type", asset.Type)
	header.Set("Cache-Control", assetCache)
	_, _ = w.Write(asset.Body)
}

// events streams one event for each Snapshot the page has not shown. The
// page names its version in the since parameter, and a browser that
// reconnects names the last event it received in Last-Event-ID; without
// either the stream starts with the latest version.
func (h handler) events(w http.ResponseWriter, r *http.Request) {
	shown := r.Header.Get("Last-Event-ID")
	if shown == "" {
		shown = r.URL.Query().Get("since")
	}
	controller := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	for {
		latest, published := h.live.current()
		if version := strconv.FormatUint(latest.version, 10); version != shown {
			if _, err := fmt.Fprintf(w, "id: %s\nevent: change\ndata: %s\n\n", version, version); err != nil {
				return
			}
			shown = version
		}
		if err := controller.Flush(); err != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-published:
		}
	}
}

// check runs the tree check of the bundle and item of the query and returns
// to the page the return parameter names.
func (h handler) check(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	err := h.live.check(r.Context(), query.Get("bundle"), workflow.ConceptID(query.Get("item")))
	switch {
	case errors.Is(err, errUnknown):
		refuse(w, http.StatusNotFound)
	case err != nil:
		h.log.Error("Reading the bundle after the tree check failed: " + err.Error())
		refuse(w, http.StatusInternalServerError)
	default:
		redirect(w, local(query.Get("return")))
	}
}

// local turns a path into a path of this server: one that starts with a
// single slash, which a browser cannot read as the start of another host.
func local(path string) string { return "/" + strings.TrimLeft(path, `/\`) }

func redirect(w http.ResponseWriter, target string) {
	w.Header().Set("Location", target)
	w.WriteHeader(http.StatusSeeOther)
}

// refusalPolicy is the Content-Security-Policy of a refusal, which loads
// nothing.
const refusalPolicy = "default-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// refuse answers with the status and its name only, so no refusal echoes the
// request. The name is a whole HTML document, because a browser shows the
// refusal as a page and a page needs a title and a language.
func refuse(w http.ResponseWriter, status int) {
	text := http.StatusText(status)
	header := w.Header()
	header.Del("Content-Length")
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Security-Policy", refusalPolicy)
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, "<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><title>%s</title></head><body><main><h1>%s</h1></main></body></html>\n", text, text)
}
