package serve

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
)

// stream is a response writer that hands each flushed chunk to the test, and
// fails a write or a flush while its error is set. A test that waits for a
// chunk that never comes ends at the timeout of go test.
type stream struct {
	header   http.Header
	status   int
	pending  strings.Builder
	chunks   chan string
	writeErr error
	flushErr error
}

func newStream() *stream { return &stream{header: http.Header{}, chunks: make(chan string, 8)} }

func (s *stream) Header() http.Header { return s.header }
func (s *stream) WriteHeader(status int) {
	s.status = status
}

func (s *stream) Write(p []byte) (int, error) {
	if s.writeErr != nil {
		return 0, s.writeErr
	}
	return s.pending.Write(p)
}

func (s *stream) FlushError() error {
	if s.flushErr != nil {
		return s.flushErr
	}
	s.chunks <- s.pending.String()
	s.pending.Reset()
	return nil
}

// open streams the events of target until the returned function ends the
// request and waits for the handler to return.
func (f fixture) open(t *testing.T, r *http.Request, w *stream) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(r.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.handler.ServeHTTP(w, r.WithContext(ctx))
	}()
	return func() {
		cancel()
		<-done
	}
}

func next(w *stream) string {
	return <-w.chunks
}

func TestAStreamWithoutAVersionStartsWithTheLatest(t *testing.T) {
	f := newFixture(t, lone(), edited(lone(), 1))
	w := newStream()
	end := f.open(t, get(route.Events), w)
	defer end()
	if chunk := next(w); chunk != "id: 1\nevent: change\ndata: 1\n\n" {
		t.Errorf("first chunk %q", chunk)
	}
	if w.status != http.StatusOK || w.header.Get("Content-Type") != "text/event-stream" || w.header.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("status %d, headers %v", w.status, w.header)
	}
	if err := f.handler.live.refresh(); err != nil {
		t.Fatal(err)
	}
	if chunk := next(w); chunk != "id: 2\nevent: change\ndata: 2\n\n" {
		t.Errorf("chunk after a change %q", chunk)
	}
}

func TestAPageGetsAnEventOnlyForAVersionItDoesNotShow(t *testing.T) {
	f := newFixture(t, lone(), edited(lone(), 1))
	w := newStream()
	end := f.open(t, get(route.Events+"?since=1"), w)
	defer end()
	if chunk := next(w); chunk != "" {
		t.Errorf("the stream of a page at the latest version began with %q", chunk)
	}
	if err := f.handler.live.refresh(); err != nil {
		t.Fatal(err)
	}
	if chunk := next(w); chunk != "id: 2\nevent: change\ndata: 2\n\n" {
		t.Errorf("chunk %q", chunk)
	}
}

func TestAReadThatShowsNothingNewKeepsTheVersion(t *testing.T) {
	read := lone()
	again := lone()
	again.At = read.At.Add(time.Minute)
	f := newFixture(t, read, again, edited(lone(), 1))
	w := newStream()
	end := f.open(t, get(route.Events+"?since=1"), w)
	defer end()
	if chunk := next(w); chunk != "" {
		t.Errorf("the stream of a page at the latest version began with %q", chunk)
	}
	if err := f.handler.live.refresh(); err != nil {
		t.Fatal(err)
	}
	if latest, _ := f.handler.live.current(); latest.version != 1 || !latest.snapshot.At.Equal(read.At) {
		t.Errorf("a read with nothing new gave version %d of %v", latest.version, latest.snapshot.At)
	}
	if err := f.handler.live.refresh(); err != nil {
		t.Fatal(err)
	}
	if chunk := next(w); chunk != "id: 2\nevent: change\ndata: 2\n\n" {
		t.Errorf("the first event after the reads is %q", chunk)
	}
}

func TestAReconnectingBrowserNamesTheLastEventItGot(t *testing.T) {
	f := newFixture(t, lone())
	r := get(route.Events + "?since=0")
	r.Header.Set("Last-Event-ID", "1")
	w := newStream()
	end := f.open(t, r, w)
	defer end()
	if chunk := next(w); chunk != "" {
		t.Errorf("chunk %q for an event the browser got", chunk)
	}
}

func TestAStreamEndsWhenItsRequestEnds(t *testing.T) {
	f := newFixture(t, lone())
	w := newStream()
	end := f.open(t, get(route.Events), w)
	next(w)
	end()
}

func TestAStreamEndsWhenTheBrowserIsGone(t *testing.T) {
	f := newFixture(t, lone())
	for name, w := range map[string]*stream{
		"write": {header: http.Header{}, chunks: make(chan string, 1), writeErr: errors.New("broken pipe")},
		"flush": {header: http.Header{}, chunks: make(chan string, 1), flushErr: errors.New("broken pipe")},
	} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			f.handler.ServeHTTP(w, get(route.Events))
		}()
		<-done
		if w.status != http.StatusOK {
			t.Errorf("%s: status %d", name, w.status)
		}
	}
}
