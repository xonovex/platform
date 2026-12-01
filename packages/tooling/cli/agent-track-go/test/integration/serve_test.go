//go:build integration
// +build integration

package integration

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// viewer is one running instance of agent-track serve.
type viewer struct {
	url  *url.URL
	base string
	port string
	log  *stderr
}

// stderr is the standard error of a viewer, which the test reads while the
// viewer writes it.
type stderr struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *stderr) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *stderr) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

// following waits until the viewer announces that its detector watches the
// bundle, so a change from then on is seen.
func (v viewer) following(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if strings.Contains(v.log.String(), "The viewer follows the changes of ") {
			return
		}
	}
	t.Fatalf("the detector did not start\n%s", v.log)
}

// startViewer runs agent-track serve on the bundle and reads the URL it prints.
// The cleanup interrupts the instance and expects it to stop cleanly.
func startViewer(t *testing.T, bundle string) viewer {
	t.Helper()
	cmd := exec.Command(testBinary(t), "serve", "--skills", filepath.Join(workflowPlugin(t), "skills"), bundle)
	cmd.Env = isolatedEnv(t.TempDir())
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	log := &stderr{}
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		if err := cmd.Wait(); err != nil {
			t.Errorf("serve ended with %v\n%s", err, log)
		}
	})
	lines := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(stdout).ReadString('\n')
		lines <- strings.TrimSpace(line)
		_, _ = io.Copy(io.Discard, stdout)
	}()
	var line string
	select {
	case line = <-lines:
	case <-time.After(30 * time.Second):
		t.Fatalf("serve printed no URL\n%s", log)
	}
	u, err := url.Parse(line)
	if err != nil || u.Port() == "" {
		t.Fatalf("serve printed %q (%v)\n%s", line, err, log)
	}
	return viewer{url: u, base: u.Scheme + "://" + u.Host, port: u.Port(), log: log}
}

func (v viewer) cookieName() string { return "agent-track-" + v.port }

// browser is an HTTP client with a cookie jar that does not follow redirects,
// so each test sees every response of the server.
func browser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// admit redeems the token of the viewer with the client and returns the
// response of the redemption.
func admit(t *testing.T, client *http.Client, v viewer) *http.Response {
	t.Helper()
	response := send(t, client, http.MethodGet, v.url.String(), nil)
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("the token got %d", response.StatusCode)
	}
	return response
}

// send makes one request, applies edit to it first, and reads the body.
func send(t *testing.T, client *http.Client, method, target string, edit func(*http.Request)) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(request)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(body))
	return response
}

func body(response *http.Response) string {
	b, _ := io.ReadAll(response.Body)
	return string(b)
}

func copyBundle(t *testing.T, to string) {
	t.Helper()
	if err := os.CopyFS(to, os.DirFS(evalBundle(t))); err != nil {
		t.Fatal(err)
	}
}

func TestWorkflowServeListensOnlyOnTheLoopbackAddressAndPrintsAOneTimeToken(t *testing.T) {
	v := startViewer(t, evalBundle(t))
	if v.url.Scheme != "http" || v.url.Hostname() != "127.0.0.1" || v.url.Path != "/" || len(v.url.Query().Get("token")) < 40 {
		t.Fatalf("serve printed %s", v.url)
	}
	connection, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", v.port), 5*time.Second)
	if err != nil {
		t.Fatalf("the loopback address refused: %v", err)
	}
	_ = connection.Close()

	others := []string{"::1"}
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range addresses {
		if network, ok := address.(*net.IPNet); ok && !network.IP.IsLoopback() && !network.IP.IsLinkLocalUnicast() {
			others = append(others, network.IP.String())
		}
	}
	for _, other := range others {
		if connection, err := net.DialTimeout("tcp", net.JoinHostPort(other, v.port), 2*time.Second); err == nil {
			_ = connection.Close()
			t.Errorf("the viewer answered on %s", other)
		}
	}

	if runtime.GOOS == "linux" {
		listening := listeningAddresses(t, v.port)
		if len(listening) != 1 || listening[0] != "0100007F" {
			t.Errorf("the sockets that listen on port %s are bound to %v, want 127.0.0.1 only", v.port, listening)
		}
	}
}

// listeningAddresses reads the kernel's table of TCP sockets and returns the
// local address, in its hexadecimal form, of every socket that listens on the
// port.
func listeningAddresses(t *testing.T, port string) []string {
	t.Helper()
	number, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf(":%04X", number)
	var found []string
	for _, table := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		text, err := os.ReadFile(table)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(text), "\n")[1:] {
			fields := strings.Fields(line)
			// The state 0A is LISTEN.
			if len(fields) > 3 && fields[3] == "0A" && strings.HasSuffix(fields[1], want) {
				found = append(found, strings.TrimSuffix(fields[1], want))
			}
		}
	}
	return found
}

func TestWorkflowServeAdmitsOnlyTheBrowserOfEachInstance(t *testing.T) {
	first := startViewer(t, evalBundle(t))
	second := startViewer(t, evalBundle(t))
	client := browser(t)

	for _, v := range []viewer{first, second} {
		response := admit(t, client, v)
		if location := response.Header.Get("Location"); location != "/" {
			t.Errorf("the token sends the browser to %q", location)
		}
		cookies := response.Cookies()
		if len(cookies) != 1 || cookies[0].Name != v.cookieName() || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Path != "/" {
			t.Errorf("the token sets %+v", cookies)
		}
		if response := send(t, client, http.MethodGet, v.base+"/", nil); response.StatusCode != http.StatusOK {
			t.Errorf("the page of %s got %d", v.port, response.StatusCode)
		}
		if response := send(t, browser(t), http.MethodGet, v.url.String(), nil); response.StatusCode != http.StatusForbidden || len(response.Cookies()) != 0 {
			t.Errorf("the token was redeemed twice: %d", response.StatusCode)
		}
	}
	if cookies := client.Jar.Cookies(first.url); len(cookies) != 2 || cookies[0].Name == cookies[1].Name {
		t.Errorf("the two instances share a cookie: %v", cookies)
	}

	cookieOf := func(v viewer) *http.Cookie {
		for _, c := range client.Jar.Cookies(v.url) {
			if c.Name == v.cookieName() {
				return c
			}
		}
		t.Fatalf("no cookie of %s", v.port)
		return nil
	}
	firstCookie, secondCookie := cookieOf(first), cookieOf(second)
	bare := &http.Client{Timeout: 10 * time.Second, CheckRedirect: client.CheckRedirect}
	withCookie := func(c *http.Cookie) func(*http.Request) {
		return func(r *http.Request) { r.AddCookie(c) }
	}
	for _, refusal := range []struct {
		name   string
		client *http.Client
		method string
		edit   func(*http.Request)
		status int
	}{
		{"no cookie", bare, http.MethodGet, nil, http.StatusForbidden},
		{"the cookie of the other instance", bare, http.MethodGet, withCookie(secondCookie), http.StatusForbidden},
		{"the secret of the other instance", bare, http.MethodGet, withCookie(&http.Cookie{Name: first.cookieName(), Value: secondCookie.Value}), http.StatusForbidden},
		{"another host name", client, http.MethodGet, func(r *http.Request) { r.Host = "localhost:" + first.port }, http.StatusForbidden},
		{"the host of the other instance", client, http.MethodGet, func(r *http.Request) { r.Host = "127.0.0.1:" + second.port }, http.StatusForbidden},
		{"a cross-site request", client, http.MethodGet, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"a same-site request from another port", client, http.MethodGet, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }, http.StatusForbidden},
		{"POST", client, http.MethodPost, nil, http.StatusMethodNotAllowed},
		{"PUT", client, http.MethodPut, nil, http.StatusMethodNotAllowed},
		{"DELETE", client, http.MethodDelete, nil, http.StatusMethodNotAllowed},
		{"HEAD", client, http.MethodHead, nil, http.StatusMethodNotAllowed},
		{"OPTIONS", client, http.MethodOptions, nil, http.StatusMethodNotAllowed},
	} {
		if response := send(t, refusal.client, refusal.method, first.base+"/", refusal.edit); response.StatusCode != refusal.status {
			t.Errorf("%s: status %d, want %d", refusal.name, response.StatusCode, refusal.status)
		}
	}
	for _, site := range []string{"same-origin", "none"} {
		edit := func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", site) }
		if response := send(t, bare, http.MethodGet, first.base+"/", func(r *http.Request) { edit(r); r.AddCookie(firstCookie) }); response.StatusCode != http.StatusOK {
			t.Errorf("Sec-Fetch-Site %s: status %d", site, response.StatusCode)
		}
	}
}

// watchEvents opens the event stream of an admitted client and returns a
// function that waits for the next version within a duration. It returns after
// the detector has started and the first versions are drained, so a change
// made afterwards is reported.
func watchEvents(t *testing.T, client *http.Client, v viewer) func(time.Duration) (uint64, bool) {
	t.Helper()
	client.Timeout = 0
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, v.base+"/_/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(request)
	if err != nil || response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("events: %v, %+v", err, response)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	versions := make(chan uint64, 16)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			if data, found := strings.CutPrefix(scanner.Text(), "data: "); found {
				version, _ := strconv.ParseUint(data, 10, 64)
				versions <- version
			}
		}
		close(versions)
	}()
	next := func(within time.Duration) (uint64, bool) {
		select {
		case version, open := <-versions:
			return version, open
		case <-time.After(within):
			return 0, false
		}
	}

	if _, open := next(10 * time.Second); !open {
		t.Fatalf("the event stream sent no version\n%s", v.log)
	}
	v.following(t)
	for drained := true; drained; {
		_, drained = next(300 * time.Millisecond)
	}
	return next
}

func TestAChangeInAFamilyOfTwentyBundlesReachesAnOpenPageWithinTwoSeconds(t *testing.T) {
	family := filepath.Join(t.TempDir(), "family")
	for member := range 20 {
		copyBundle(t, filepath.Join(family, fmt.Sprintf("member-%02d", member)))
	}
	writeFile(t, filepath.Join(family, "roadmap.md"), "# Roadmap\n", 0o644)
	v := startViewer(t, family)
	client := browser(t)
	admit(t, client, v)
	next := watchEvents(t, client, v)

	plan := filepath.Join(family, "member-17", "plan.md")
	text, err := os.ReadFile(plan)
	if err != nil {
		t.Fatal(err)
	}
	changed := time.Now()
	writeFile(t, plan, string(text)+"\nOne more line.\n", 0o644)
	if _, open := next(2 * time.Second); !open {
		t.Fatalf("no event within 2 s of the change\n%s", v.log)
	}
	t.Logf("the event came %v after the change", time.Since(changed))
}

func TestEveryResponseOfTheViewerSendsNoReferrerAndAGetAnswersATreeCheck(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "bundle")
	copyBundle(t, bundle)
	writeFile(t, filepath.Join(bundle, "diagrams", "lead.svg"), "<svg xmlns=\"http://www.w3.org/2000/svg\"/>", 0o644)
	v := startViewer(t, bundle)
	client := browser(t)
	token := admit(t, client, v)
	page := send(t, client, http.MethodGet, v.base+"/", nil)
	script := regexp.MustCompile(`<script type="module" src="([^"]+)"`).FindStringSubmatch(body(page))
	if script == nil {
		t.Fatal("the page names no script")
	}
	responses := map[string]*http.Response{
		"the token":     token,
		"a refusal":     send(t, browser(t), http.MethodGet, v.base+"/", nil),
		"a page":        page,
		"a lost page":   send(t, client, http.MethodGet, v.base+"/nowhere", nil),
		"the script":    send(t, client, http.MethodGet, v.base+script[1], nil),
		"a diagram":     send(t, client, http.MethodGet, v.base+"/_/files/diagrams/lead.svg", nil),
		"a POST":        send(t, client, http.MethodPost, v.base+"/_/check", nil),
		"a tree check":  send(t, client, http.MethodGet, v.base+"/_/check?return=/", nil),
		"a lost item":   send(t, client, http.MethodGet, v.base+"/_/check?item=work/none-x1y2", nil),
		"an item check": send(t, client, http.MethodGet, v.base+"/_/check?item=work/retire-nightly-export-q7wd&return=/", nil),
	}
	ctx, cancel := context.WithCancel(context.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, v.base+"/_/events", nil)
	client.Timeout = 0
	events, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	responses["the events"] = events
	cancel()
	_ = events.Body.Close()
	for name, response := range responses {
		if got := response.Header.Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("%s (%d): Referrer-Policy %q", name, response.StatusCode, got)
		}
	}
	for name, status := range map[string]int{"the script": http.StatusOK, "a tree check": http.StatusSeeOther, "an item check": http.StatusSeeOther, "a lost item": http.StatusNotFound, "a POST": http.StatusMethodNotAllowed} {
		if responses[name].StatusCode != status {
			t.Errorf("%s: status %d, want %d\n%s", name, responses[name].StatusCode, status, v.log)
		}
	}
	if location := responses["a tree check"].Header.Get("Location"); location != "/" {
		t.Errorf("the tree check returns to %q", location)
	}
}

const scriptedDiagram = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><script>document.documentElement.setAttribute("data-ran", "yes")</script></svg>`

func TestOnlyARegularFileInTheDiagramsDirectoryIsServedAndItIsServedInert(t *testing.T) {
	root := t.TempDir()
	bundle := filepath.Join(root, "bundle")
	copyBundle(t, bundle)
	diagrams := filepath.Join(bundle, "diagrams")
	writeFile(t, filepath.Join(diagrams, "lead.svg"), scriptedDiagram, 0o644)
	writeFile(t, filepath.Join(diagrams, "nested", "inner.svg"), scriptedDiagram, 0o644)
	writeFile(t, filepath.Join(root, "secret.svg"), scriptedDiagram, 0o644)
	if err := os.Symlink(filepath.Join(root, "secret.svg"), filepath.Join(diagrams, "link.svg")); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(root, "linked")
	copyBundle(t, linked)
	if err := os.Symlink(diagrams, filepath.Join(linked, "diagrams")); err != nil {
		t.Fatal(err)
	}

	v := startViewer(t, bundle)
	client := browser(t)
	admit(t, client, v)
	response := send(t, client, http.MethodGet, v.base+"/_/files/diagrams/lead.svg", nil)
	if response.StatusCode != http.StatusOK || body(response) != scriptedDiagram {
		t.Fatalf("the diagram got %d", response.StatusCode)
	}
	for header, want := range map[string]string{
		"Content-Security-Policy": "default-src 'none'; sandbox",
		"X-Content-Type-Options":  "nosniff",
		"Content-Disposition":     "attachment",
		"Content-Type":            "image/svg+xml",
	} {
		if got := response.Header.Get(header); got != want {
			t.Errorf("%s: %q, want %q", header, got, want)
		}
	}
	for _, refused := range []string{"diagrams/link.svg", "diagrams/nested/inner.svg", "diagrams/nested", "diagrams/missing.svg", "plan.md", "diagrams/..%2Fplan.md", "diagrams/%2E%2E/plan.md"} {
		if response := send(t, client, http.MethodGet, v.base+"/_/files/"+refused, nil); response.StatusCode != http.StatusNotFound || strings.Contains(body(response), "svg") {
			t.Errorf("%s: status %d", refused, response.StatusCode)
		}
	}

	viaLink := startViewer(t, linked)
	client = browser(t)
	admit(t, client, viaLink)
	if response := send(t, client, http.MethodGet, viaLink.base+"/_/files/diagrams/lead.svg", nil); response.StatusCode != http.StatusNotFound {
		t.Errorf("a diagrams directory that is a link was followed: %d", response.StatusCode)
	}
}

// headlessChromium is the headless Chromium of the Playwright browsers that
// the development shell provides on Linux.
func headlessChromium(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the development shell provides headless Chromium on Linux only")
	}
	browsers := os.Getenv("PLAYWRIGHT_BROWSERS_PATH")
	matches, _ := filepath.Glob(filepath.Join(browsers, "chromium_headless_shell-*", "chrome-headless-shell-*", "chrome-headless-shell"))
	if browsers == "" || len(matches) != 1 {
		t.Fatalf("no headless Chromium under PLAYWRIGHT_BROWSERS_PATH %q: enter the development shell", browsers)
	}
	return matches[0]
}

// dumpDOM opens the address in headless Chromium and returns the document
// that its scripts leave.
func dumpDOM(t *testing.T, chromium, address string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, chromium, "--user-data-dir="+t.TempDir(), "--dump-dom", address)
	cmd.Env = isolatedEnv(t.TempDir())
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); ctx.Err() != nil {
		t.Fatalf("Chromium did not finish: %v", err)
	}
	return stdout.String()
}

func TestAScriptInADiagramThatIsOpenedDirectlyDoesNotRun(t *testing.T) {
	chromium := headlessChromium(t)

	// The same diagram from a server that sets no header runs its script, so
	// the probe can see a script that runs.
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = io.WriteString(w, scriptedDiagram)
	}))
	t.Cleanup(control.Close)
	if dom := dumpDOM(t, chromium, control.URL+"/lead.svg"); !strings.Contains(dom, `data-ran="yes"`) {
		t.Fatalf("the script of the control did not run:\n%s", dom)
	}

	bundle := filepath.Join(t.TempDir(), "bundle")
	copyBundle(t, bundle)
	writeFile(t, filepath.Join(bundle, "diagrams", "lead.svg"), scriptedDiagram, 0o644)
	v := startViewer(t, bundle)
	dom := dumpDOM(t, chromium, v.base+"/_/files/diagrams/lead.svg?token="+v.url.Query().Get("token"))
	if strings.Contains(dom, "data-ran") {
		t.Errorf("the script of the diagram ran:\n%s", dom)
	}
	if strings.Contains(dom, http.StatusText(http.StatusForbidden)) || strings.Contains(dom, http.StatusText(http.StatusNotFound)) {
		t.Errorf("the viewer refused the browser:\n%s", dom)
	}
	if response := send(t, browser(t), http.MethodGet, v.url.String(), nil); response.StatusCode != http.StatusForbidden {
		t.Errorf("the browser did not redeem the token: %d", response.StatusCode)
	}
}

const runMark = "A run is writing to this bundle now."

func TestTheViewerMarksARunOnItsBundlePageAndFamilyCardUntilANewerLogEntry(t *testing.T) {
	family := filepath.Join(t.TempDir(), "shop")
	fixture := filepath.Join("..", "..", "internal", "workflow", "workflowtest", "testdata", "plans", "shop")
	if err := os.CopyFS(family, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(family, "payments-api")
	v := startViewer(t, family)
	client := browser(t)
	admit(t, client, v)
	next := watchEvents(t, client, v)
	client.Timeout = 10 * time.Second

	readPage := func(path string) string {
		page := send(t, client, http.MethodGet, v.base+path, nil)
		if page.StatusCode != http.StatusOK {
			t.Fatalf("%s got %d\n%s", path, page.StatusCode, v.log)
		}
		return body(page)
	}
	pagesShow := func(shown bool) bool {
		wantMarks := 0
		if shown {
			wantMarks = 1
		}
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
			page := readPage("/")
			if strings.Contains(readPage("/payments-api/"), runMark) == shown &&
				strings.Count(page, "Run in progress") == wantMarks &&
				strings.Contains(page, `data-announce="A run is writing to Payments API."`) == shown {
				return true
			}
			next(200 * time.Millisecond)
		}
		return false
	}
	if !pagesShow(false) {
		t.Fatalf("a fresh copy of the family shows a run in progress\n%s", v.log)
	}

	plan := filepath.Join(bundle, "plan.md")
	text, err := os.ReadFile(plan)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, plan, string(text)+"\nOne more line.\n", 0o644)
	if !pagesShow(true) {
		t.Fatalf("the member page and its family card did not show a run after the write\n%s", v.log)
	}

	// A log instant carries whole seconds; the entry that ends the run is
	// generated after the write of the document.
	ends := time.Now().UTC().Add(time.Minute).Truncate(time.Second)
	entry := fmt.Sprintf("---\ntype: Workflow Log Entry\nschema: workflow/log-entry/1\ntitle: Edit the plan\ndescription: Edited the plan.\ngenerated: {by: recording-handoff/7.0.0, at: %s}\nskill: recording-handoff\naction: Update\ntouched:\n  - plan\n---\n\nEdited the plan.\n", ends.Format(time.RFC3339))
	writeFile(t, filepath.Join(bundle, "log", ends.Format("2006-01-02")+"-recording-handoff-b2c3.md"), entry, 0o644)
	if !pagesShow(false) {
		t.Fatalf("a run still shows after a newer log entry is written\n%s", v.log)
	}
}

// TestEveryFlowControlWorksBehindAReverseProxyThatEncodesTheQueryAgain puts a
// reverse proxy in front of the viewer that decodes the query and encodes it
// again with sorted names, as the reverse proxy of the Go library does under
// a non-default urlmaxqueryparams setting, which a module that declares a Go
// version before 1.24 gets. Each control of the flow page then answers its
// view, never a 404 or a redirect.
func TestEveryFlowControlWorksBehindAReverseProxyThatEncodesTheQueryAgain(t *testing.T) {
	v := startViewer(t, evalBundle(t))
	target, err := url.Parse(v.base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(&httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Host = target.Host
		r.Out.URL.RawQuery = r.In.URL.Query().Encode()
	}})
	defer proxy.Close()
	client := browser(t)
	if response := send(t, client, http.MethodGet, proxy.URL+v.url.RequestURI(), nil); response.StatusCode != http.StatusSeeOther {
		t.Fatalf("the token through the proxy got %d", response.StatusCode)
	}
	flow := send(t, client, http.MethodGet, proxy.URL+"/flow/", nil)
	if flow.StatusCode != http.StatusOK {
		t.Fatalf("the flow page through the proxy got %d", flow.StatusCode)
	}
	links := regexp.MustCompile(`class="flow-controls__link" href="([^"]+)"`).FindAllStringSubmatch(body(flow), -1)
	lists := 0
	for _, link := range links {
		href, _, _ := strings.Cut(html.UnescapeString(link[1]), "#")
		if strings.Count(href, "phases=") > 1 || strings.Count(href, "links=") > 1 {
			lists++
		}
		if response := send(t, client, http.MethodGet, proxy.URL+href, nil); response.StatusCode != http.StatusOK {
			t.Errorf("the control %s through the proxy got %d, location %q", href, response.StatusCode, response.Header.Get("Location"))
		}
	}
	if len(links) < 10 || lists == 0 {
		t.Errorf("the flow page has %d controls, %d of them with a list of several items", len(links), lists)
	}
}
