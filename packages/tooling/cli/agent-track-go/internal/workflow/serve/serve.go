// Package serve is the live local server of the workflow viewer. It reads a
// bundle or a family into a Snapshot, reads it again on each change that the
// change port reports, and serves the pages, the change events, the diagram
// files and the tree checks to one browser session on the loopback interface.
// It defends against other sites and other pages in the browser, not against
// local programs of the same user, which can already read the printed URL.
package serve

import (
	"context"
	"fmt"
	"io"
	iofs "io/fs"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	agentworkflow "github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// Loopback is the only address the server listens on.
const Loopback = "127.0.0.1"

// readHeaderTimeout ends a connection that does not finish its request
// headers, so a stalled client holds no connection for long.
const readHeaderTimeout = 10 * time.Second

// Host is the part of the machine the server uses: the listening socket, the
// diagram files without following links, and the interrupt of the CLI.
type Host interface {
	Listen(network, address string) (net.Listener, error)
	Lstat(path string) (iofs.FileInfo, error)
	ReadFile(path string) ([]byte, error)
	NotifyInterrupt(parent context.Context) (context.Context, context.CancelFunc)
}

// Snapshots reads the bundle or the family of a request into the Snapshot
// that follows previous, with the hashes of the tree checks made so far.
type Snapshots interface {
	Snapshot(request agentworkflow.Request, previous snapshot.Snapshot, checks snapshot.Checks) (snapshot.Snapshot, error)
}

// Pages renders the pages of the viewer.
type Pages interface {
	// Page returns the HTML of the page that route.Parse found, or found false
	// when the Snapshot has no such document. version is the version of the
	// Snapshot, which the page hands to the live script so that it shows
	// the next version when the server publishes it.
	Page(s snapshot.Snapshot, version uint64, page route.Page) (html []byte, found bool, err error)
	// Missing returns the HTML of the page that answers a path with no page.
	// member is the member of the family that the path names, or empty.
	Missing(s snapshot.Snapshot, version uint64, member string) (html []byte, err error)
	// Asset returns the body and the media type of the asset at the name
	// under route.Assets, or found false. A name holds the digest of the
	// assets, so the server lets the browser keep what it returns.
	Asset(name string) (body []byte, mediaType string, found bool)
}

// Checker makes the tree checks of the work items of the model of the bundle
// at the directory bundle: of every item, or of the item id, which is not
// found when the model has no such item. treecheck.Checker is the one the CLI
// wires.
type Checker interface {
	Bundle(ctx context.Context, m workflow.Model, bundle string) map[workflow.ConceptID]treecheck.Result
	Item(ctx context.Context, m workflow.Model, bundle string, id workflow.ConceptID) (treecheck.Result, bool)
}

// Server serves the viewer. Every field is a port.
type Server struct {
	Host      Host
	Snapshots Snapshots
	Detector  change.Detector
	Pages     Pages
	Checker   Checker
	// Random is the source of the session token and the cookie secret.
	Random io.Reader
	Log    logging.Logger
	// Out receives the URL of the session.
	Out io.Writer
}

// Run reads the bundle of the request, listens on a random port of the
// loopback interface, prints the URL with the one-time token and serves until
// ctx ends or the CLI is interrupted. An error of the first read, such as
// outdated schemas, stops Run before it listens.
func (s Server) Run(ctx context.Context, request agentworkflow.Request) error {
	ctx, stop := s.Host.NotifyInterrupt(ctx)
	defer stop()
	viewer := newLive(s.Snapshots, s.Checker, request)
	if err := viewer.refresh(); err != nil {
		return err
	}
	listener, err := s.Host.Listen("tcp", net.JoinHostPort(Loopback, "0"))
	if err != nil {
		return fmt.Errorf("listen on %s: %w", Loopback, err)
	}
	session, err := s.open(listener)
	if err != nil {
		_ = listener.Close()
		return err
	}
	server := &http.Server{
		Handler:           handler{session: session, live: viewer, host: s.Host, pages: s.Pages, log: s.Log},
		ReadHeaderTimeout: readHeaderTimeout,
		// Each request ends with ctx, so an open event stream does not hold up
		// the shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	detected := make(chan struct{})
	go func() {
		defer close(detected)
		s.detect(ctx, viewer, request.Bundle)
	}()
	_, err = fmt.Fprintln(s.Out, session.url())
	if err == nil {
		select {
		case <-ctx.Done():
		case err = <-served:
		}
	}
	stop()
	<-detected
	if shutdown := server.Shutdown(context.Background()); err == nil {
		err = shutdown
	}
	return err
}

// open starts the session of the port the listener was given.
func (s Server) open(listener net.Listener) (*session, error) {
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		return nil, fmt.Errorf("read the port of %s: %w", listener.Addr(), err)
	}
	return newSession(s.Random, port)
}

// detect reads the bundle again on each change until ctx ends. A read that
// fails keeps the last Snapshot, and a detector that fails leaves the viewer
// at its last Snapshot, each with a warning. The first call of the detector
// is the only sign that its watch is in place, because a read that shows
// nothing new publishes no version, so it is announced on Log.
func (s Server) detect(ctx context.Context, viewer *live, bundle string) {
	var begun sync.Once
	err := s.Detector.Detect(ctx, filepath.FromSlash(bundle), func() {
		if err := viewer.refresh(); err != nil {
			s.Log.Warning("Reading " + bundle + " failed, so the viewer keeps the last read: " + err.Error())
		}
		begun.Do(func() { s.Log.Info("The viewer follows the changes of " + bundle + ".") })
	})
	if err != nil {
		s.Log.Warning("Changes of " + bundle + " are no longer followed: " + err.Error())
	}
}
