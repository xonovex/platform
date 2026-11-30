package serve

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
)

// pagePolicy is the Content-Security-Policy of a page: its own scripts, style,
// fonts and images only, and no frame, form or base URL.
const pagePolicy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// assetCache lets the browser keep an asset, because the name of an asset
// holds the digest of the assets, so one name always serves the same bytes.
const assetCache = "private, max-age=31536000, immutable"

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
	case path == route.Events:
		h.events(w, r)
	case path == route.Check:
		h.check(w, r)
	case strings.HasPrefix(path, route.Assets):
		h.asset(w, strings.TrimPrefix(path, route.Assets))
	case strings.HasPrefix(path, route.Files):
		h.file(w, strings.TrimPrefix(path, route.Files))
	default:
		h.page(w, path, r.URL.RawQuery)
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
	redirect(w, http.StatusSeeOther, target)
}

// page renders the page at the path. The query of the flow page holds its
// view: a query outside the canonical form goes to the canonical URL, so each
// view has one URL. Every other page has no query and ignores one. A path or
// a view that names no page gets the page that says so.
func (h handler) page(w http.ResponseWriter, path, query string) {
	latest, _ := h.live.current()
	page, found := route.Parse(path, latest.snapshot.Family != nil)
	if found && page.Kind == route.Flow {
		view, canonical, valid := route.ParseFlow(query)
		page.View = view
		if valid && !canonical {
			redirect(w, http.StatusFound, page.URL())
			return
		}
		found = valid
	}
	status := http.StatusOK
	var html []byte
	var err error
	if found {
		html, found, err = h.pages.Page(latest.snapshot, latest.version, page)
	}
	if !found && err == nil {
		status = http.StatusNotFound
		html, err = h.pages.Missing(latest.snapshot, latest.version, page.Bundle)
	}
	if err != nil {
		h.log.Error("Rendering the page " + path + " failed: " + err.Error())
		refuse(w, http.StatusInternalServerError)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Security-Policy", pagePolicy)
	w.WriteHeader(status)
	_, _ = w.Write(html)
}

func (h handler) asset(w http.ResponseWriter, name string) {
	body, mediaType, found := h.pages.Asset(name)
	if !found {
		refuse(w, http.StatusNotFound)
		return
	}
	header := w.Header()
	header.Set("Content-Type", mediaType)
	header.Set("Cache-Control", assetCache)
	_, _ = w.Write(body)
}

// events streams one event for each Snapshot the page has not shown. The
// page names its version in the URL of the stream, and a browser that
// reconnects names the last event it received in Last-Event-ID; without
// either the stream starts with the latest version.
func (h handler) events(w http.ResponseWriter, r *http.Request) {
	shown := r.Header.Get("Last-Event-ID")
	if shown == "" {
		shown = route.ParseEvents(r.URL.Query())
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
	bundle, item, back := route.ParseCheck(r.URL.Query())
	err := h.live.check(r.Context(), bundle, item)
	switch {
	case errors.Is(err, errUnknown):
		refuse(w, http.StatusNotFound)
	case err != nil:
		h.log.Error("Reading the bundle after the tree check failed: " + err.Error())
		refuse(w, http.StatusInternalServerError)
	default:
		redirect(w, http.StatusSeeOther, local(back))
	}
}

// local turns a path into a path of this server: one that starts with a
// single slash, which a browser cannot read as the start of another host.
func local(path string) string { return "/" + strings.TrimLeft(path, `/\`) }

func redirect(w http.ResponseWriter, status int, target string) {
	w.Header().Set("Location", target)
	w.WriteHeader(status)
}

// refusalPolicy is the Content-Security-Policy of a refusal, which loads
// nothing.
const refusalPolicy = "default-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// refuse answers with the status and its name only, so no refusal echoes the
// request. The name is a whole HTML document, because a browser shows the
// refusal as a page and a page needs a title and a language. The document
// loads nothing, so a meta element gives it the width of a phone.
func refuse(w http.ResponseWriter, status int) {
	text := http.StatusText(status)
	header := w.Header()
	header.Del("Content-Length")
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Security-Policy", refusalPolicy)
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, "<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>%s</title></head><body><main><h1>%s</h1></main></body></html>\n", text, text)
}
