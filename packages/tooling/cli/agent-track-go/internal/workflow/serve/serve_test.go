package serve

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"

	agentworkflow "github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// detector reports once when it begins and again for each value the test
// sends on changes, then fails with err once changes is closed, or returns
// nil when its context ends. It hands its root to the test and closes ended
// when it returns.
type detector struct {
	roots   chan string
	changes chan struct{}
	ended   chan struct{}
	err     error
}

func newDetector() *detector {
	return &detector{roots: make(chan string, 1), changes: make(chan struct{}), ended: make(chan struct{})}
}

func (d *detector) Detect(ctx context.Context, root string, changed func()) error {
	defer close(d.ended)
	d.roots <- root
	changed()
	for {
		select {
		case <-ctx.Done():
			return nil
		case _, open := <-d.changes:
			if !open {
				return d.err
			}
			changed()
		}
	}
}

// lines hands each line the server prints to the test.
type lines struct{ printed chan string }

func (l lines) Write(p []byte) (int, error) {
	l.printed <- strings.TrimSuffix(string(p), "\n")
	return len(p), nil
}

// running is a server that runs on the fake host until stop is called.
type running struct {
	host      *oshosttest.Fake
	snapshots *snapshots
	detector  *detector
	log       *syncBuffer
	url       string
	client    *http.Client
	stop      func() error
}

func start(t *testing.T, answers ...snapshot.Snapshot) running {
	t.Helper()
	log, out := newLog()
	r := running{host: oshosttest.New(), snapshots: &snapshots{answers: answers}, detector: newDetector(), log: out}
	printed := lines{printed: make(chan string, 1)}
	server := Server{Host: r.host, Snapshots: r.snapshots, Detector: r.detector, Pages: pages{}, Random: strings.NewReader(randomness), Log: log, Out: printed}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- server.Run(ctx, agentworkflow.Request{Bundle: "/work/plans/refunds", Skills: "/skills"})
	}()
	r.url = <-printed.printed
	listener, found := r.host.Listener("tcp", "127.0.0.1:"+port)
	if !found {
		t.Fatal("the server did not listen on 127.0.0.1")
	}
	jar, _ := cookiejar.New(nil)
	r.client = &http.Client{Jar: jar, Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		return listener.Dial()
	}}}
	r.stop = func() error {
		cancel()
		return <-done
	}
	return r
}

func TestRunListensOnTheLoopbackAddressAndPrintsTheURL(t *testing.T) {
	r := start(t, lone())
	if r.url != "http://127.0.0.1:"+port+"/?token="+token {
		t.Errorf("printed %q", r.url)
	}
	if root := <-r.detector.roots; root != "/work/plans/refunds" {
		t.Errorf("the detector watches %q", root)
	}
	response, err := r.client.Get(r.url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Request.URL.String() != "http://127.0.0.1:"+port+"/" || !strings.HasPrefix(string(body), "/work/plans/refunds / ") {
		t.Errorf("status %d at %s, body %q", response.StatusCode, response.Request.URL, body)
	}
	if err := r.stop(); err != nil {
		t.Errorf("Run = %v", err)
	}
	if listener, _ := r.host.Listener("tcp", "127.0.0.1:"+port); !listener.Closed() {
		t.Error("the listener is still open")
	}
	if reads := r.snapshots.all(); reads[0].request.Skills != "/skills" {
		t.Errorf("the read had the request %+v", reads[0].request)
	}
}

func TestAChangeReachesAnOpenEventStream(t *testing.T) {
	r := start(t, lone(), lone(), edited(lone(), 1))
	<-r.detector.roots
	if _, err := r.client.Get(r.url); err != nil {
		t.Fatal(err)
	}
	response, err := r.client.Get("http://127.0.0.1:" + port + route.Events)
	if err != nil {
		t.Fatal(err)
	}
	events := bufio.NewReader(response.Body)
	first := event(t, events)
	r.detector.changes <- struct{}{}
	if second := event(t, events); second == first {
		t.Errorf("the change kept the version %s", first)
	}
	// The in-memory connection has no buffer, so the stream ends on the side
	// of the browser before the server stops.
	_ = response.Body.Close()
	if err := r.stop(); err != nil {
		t.Errorf("Run = %v", err)
	}
	if log := r.log.String(); strings.Count(log, "The viewer follows the changes of /work/plans/refunds.") != 1 {
		t.Errorf("the log does not announce the start of the detector once:\n%s", log)
	}
}

// event reads the stream up to the id of the next event.
func event(t *testing.T, events *bufio.Reader) string {
	t.Helper()
	for {
		line, err := events.ReadString('\n')
		if err != nil {
			t.Fatalf("the stream ended: %v", err)
		}
		if id, found := strings.CutPrefix(line, "id: "); found {
			return strings.TrimSpace(id)
		}
	}
}

func TestAReadThatFailsAfterAChangeKeepsTheLastSnapshot(t *testing.T) {
	r := start(t, lone())
	<-r.detector.roots
	r.snapshots.fail(errors.New("plan.md is gone"))
	r.detector.changes <- struct{}{}
	close(r.detector.changes)
	if err := r.stop(); err != nil {
		t.Errorf("Run = %v", err)
	}
	if !strings.Contains(r.log.String(), "Reading /work/plans/refunds failed, so the viewer keeps the last read: plan.md is gone") {
		t.Errorf("log %q", r.log.String())
	}
}

func TestADetectorThatFailsIsReported(t *testing.T) {
	r := start(t, lone())
	<-r.detector.roots
	r.detector.err = errors.New("watch limit")
	close(r.detector.changes)
	// A stop before the detector returns would end it without its error.
	<-r.detector.ended
	if err := r.stop(); err != nil {
		t.Errorf("Run = %v", err)
	}
	if !strings.Contains(r.log.String(), "Changes of /work/plans/refunds are no longer followed: watch limit") {
		t.Errorf("log %q", r.log.String())
	}
}

func TestOutdatedSchemasStopRunBeforeItListens(t *testing.T) {
	host := oshosttest.New()
	outdated := agentworkflow.OutdatedSchemasError{Plugin: agentworkflow.DefaultPlugin}
	server := Server{Host: host, Snapshots: &snapshots{err: outdated}, Random: strings.NewReader(randomness), Out: io.Discard}
	if err := server.Run(context.Background(), agentworkflow.Request{Bundle: "/work/plans/refunds"}); !errors.As(err, &agentworkflow.OutdatedSchemasError{}) {
		t.Errorf("Run = %v", err)
	}
	if _, listened := host.Listener("tcp", "127.0.0.1:"+port); listened {
		t.Error("Run listened")
	}
}

// listening opens the listener of the test.
type listening struct {
	*oshosttest.Fake
	listener net.Listener
}

func (l listening) Listen(string, string) (net.Listener, error) { return l.listener, nil }

// failing is a listener whose Accept fails.
type failing struct{ closed bool }

func (f *failing) Accept() (net.Conn, error) { return nil, errors.New("accept: too many open files") }
func (f *failing) Close() error {
	f.closed = true
	return nil
}
func (f *failing) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 40000} }

type unnamed struct{ failing }

func (unnamed) Addr() net.Addr { return &net.UnixAddr{Name: "socket", Net: "unix"} }

func TestRunFails(t *testing.T) {
	refunds := agentworkflow.Request{Bundle: "/work/plans/refunds"}
	newServer := func(host Host, random io.Reader, out io.Writer) Server {
		log, _ := newLog()
		return Server{Host: host, Snapshots: &snapshots{answers: []snapshot.Snapshot{lone()}}, Detector: newDetector(), Pages: pages{}, Random: random, Log: log, Out: out}
	}
	fake := oshosttest.New()
	fake.ListenErr = errors.New("address in use")
	if err := newServer(fake, strings.NewReader(randomness), io.Discard).Run(context.Background(), refunds); err == nil || err.Error() != "listen on 127.0.0.1: address in use" {
		t.Errorf("a listen that fails: %v", err)
	}

	nameless := &unnamed{}
	if err := newServer(listening{oshosttest.New(), nameless}, strings.NewReader(randomness), io.Discard).Run(context.Background(), refunds); err == nil || !strings.Contains(err.Error(), "read the port of socket") || !nameless.closed {
		t.Errorf("an address without a port: %v, closed %v", err, nameless.closed)
	}

	empty := oshosttest.New()
	if err := newServer(empty, iotest.ErrReader(errors.New("no entropy")), io.Discard).Run(context.Background(), refunds); err == nil || !strings.Contains(err.Error(), "no entropy") {
		t.Errorf("no randomness: %v", err)
	}
	if listener, _ := empty.Listener("tcp", "127.0.0.1:"+port); !listener.Closed() {
		t.Error("the listener stayed open without a session")
	}

	if err := newServer(listening{oshosttest.New(), &failing{}}, strings.NewReader(randomness), lines{printed: make(chan string, 1)}).Run(context.Background(), refunds); err == nil || !strings.Contains(err.Error(), "too many open files") {
		t.Errorf("a listener that fails: %v", err)
	}

	if err := newServer(oshosttest.New(), strings.NewReader(randomness), broken{}).Run(context.Background(), refunds); err == nil || err.Error() != "closed terminal" {
		t.Errorf("an output that fails: %v", err)
	}
}

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, errors.New("closed terminal") }
