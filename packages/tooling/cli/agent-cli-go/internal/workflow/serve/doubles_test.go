package serve

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-launch-go/pkg/oshost/oshosttest"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	agentworkflow "github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
)

// port is the port of the in-memory listener of oshosttest.
const port = "40000"

var (
	// token and secret are what newSession draws from randomness.
	randomness = strings.Repeat("t", secretSize) + strings.Repeat("s", secretSize)
	token      = base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("t", secretSize)))
	secret     = base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("s", secretSize)))
)

// read is one call of Snapshots.
type read struct {
	request  agentworkflow.Request
	previous snapshot.Snapshot
	checks   snapshot.Checks
}

// snapshots answers each read with the next Snapshot of answers, the last one
// again once they run out, and fails while err is set.
type snapshots struct {
	mu      sync.Mutex
	answers []snapshot.Snapshot
	reads   []read
	err     error
}

func (s *snapshots) Snapshot(request agentworkflow.Request, previous snapshot.Snapshot, checks snapshot.Checks) (snapshot.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads = append(s.reads, read{request: request, previous: previous, checks: checks})
	if s.err != nil {
		return snapshot.Snapshot{}, s.err
	}
	next := s.answers[0]
	if len(s.answers) > 1 {
		s.answers = s.answers[1:]
	}
	return next, nil
}

func (s *snapshots) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *snapshots) all() []read {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]read{}, s.reads...)
}

// pages renders the path and the version, finds no page under /missing and
// fails under /broken, and has one asset, a stylesheet of one rule. Its page
// for a path with no page names the member, and fails for the member
// missing-broken.
type pages struct{}

const stylesheet = "body { margin: 0; }\n"

func (pages) Asset(name string) ([]byte, string, bool) {
	if name != "d1/style.css" {
		return nil, "", false
	}
	return []byte(stylesheet), "text/css; charset=utf-8", true
}

func (pages) Page(s snapshot.Snapshot, version uint64, page route.Page) ([]byte, bool, error) {
	path := page.URL()
	switch {
	case strings.HasPrefix(path, "/missing"):
		return nil, false, nil
	case strings.HasPrefix(path, "/broken"):
		return nil, false, errors.New("template of " + path)
	}
	return []byte(s.Path + " " + path + " " + strconv.FormatUint(version, 10)), true, nil
}

func (pages) Missing(s snapshot.Snapshot, version uint64, member string) ([]byte, error) {
	if member == "missing-broken" {
		return nil, errors.New("template of the missing page")
	}
	return []byte("no page of " + s.Path + " [" + member + "] " + strconv.FormatUint(version, 10)), nil
}

// check is one call of the checker; item is empty for a check of a bundle.
type check struct {
	bundle string
	item   workflow.ConceptID
}

// checker answers each item from results, and finds no item that results
// does not hold.
type checker struct {
	results map[workflow.ConceptID]treecheck.Result
	calls   []check
}

func (c *checker) Bundle(_ context.Context, _ workflow.Model, bundle string) map[workflow.ConceptID]treecheck.Result {
	c.calls = append(c.calls, check{bundle: bundle})
	return c.results
}

func (c *checker) Item(_ context.Context, _ workflow.Model, bundle string, id workflow.ConceptID) (treecheck.Result, bool) {
	c.calls = append(c.calls, check{bundle: bundle, item: id})
	result, found := c.results[id]
	return result, found
}

// syncBuffer is a buffer that the server's goroutines and the test share.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func newLog() (logging.Logger, *syncBuffer) {
	var out syncBuffer
	return logging.New(&out, &out, false, false), &out
}

// bundleOf is a valid bundle with the current work items.
func bundleOf(at, name string, items ...workflow.ConceptID) snapshot.Bundle {
	view := snapshot.View{}
	for _, item := range items {
		view.Items = append(view.Items, snapshot.Item{Work: item})
	}
	return snapshot.Bundle{Path: at, Name: name, View: &view}
}

// lone is the Snapshot of the bundle /work/plans/refunds with two work items.
func lone() snapshot.Snapshot {
	return snapshot.Snapshot{Path: "/work/plans/refunds", Bundles: []snapshot.Bundle{bundleOf("/work/plans/refunds", "", "work/api-k3ne", "work/email-c5rt")}}
}

// edited is the Snapshot after the n-th edit of its first bundle by a run, so
// each n gives a Snapshot that shows something new.
func edited(s snapshot.Snapshot, n int) snapshot.Snapshot {
	bundles := append([]snapshot.Bundle{}, s.Bundles...)
	bundles[0].RunChange = time.Date(2026, time.November, 20, 12, n, 0, 0, time.UTC)
	s.Bundles = bundles
	return s
}

// family is the Snapshot of the family /work/plans/shop with the members
// payments and checkout, which was never valid.
func family() snapshot.Snapshot {
	return snapshot.Snapshot{Path: "/work/plans/shop", Family: &snapshot.Family{}, Bundles: []snapshot.Bundle{
		bundleOf("/work/plans/shop/payments", "payments", "work/charge-k3ne"),
		{Path: "/work/plans/shop/checkout", Name: "checkout"},
	}}
}

// fixture is a handler of a session on port over the Snapshots of answers,
// read once, with the host and the checker.
type fixture struct {
	handler   handler
	host      *oshosttest.Fake
	snapshots *snapshots
	checker   *checker
	log       *syncBuffer
}

func newFixture(t *testing.T, answers ...snapshot.Snapshot) fixture {
	t.Helper()
	f := fixture{host: oshosttest.New(), snapshots: &snapshots{answers: answers}, checker: &checker{}}
	session, err := newSession(strings.NewReader(randomness), port)
	if err != nil {
		t.Fatal(err)
	}
	viewer := newLive(f.snapshots, f.checker, agentworkflow.Request{Bundle: answers[0].Path})
	if err := viewer.refresh(); err != nil {
		t.Fatal(err)
	}
	log, out := newLog()
	f.log = out
	f.handler = handler{session: session, live: viewer, host: f.host, pages: pages{}, log: log}
	return f
}

// get is a GET of target that the browser of the session sends from its own
// page.
func get(target string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.Host = "127.0.0.1:" + port
	r.AddCookie(&http.Cookie{Name: "agent-cli-workflow-" + port, Value: secret})
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return r
}

// bare is a GET of target with the Host header of the session and nothing
// else.
func bare(target string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.Host = "127.0.0.1:" + port
	return r
}

func (f fixture) serve(r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	return w
}
