package serve

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
)

func TestTheURLCarriesTheTokenOnTheLoopbackAddress(t *testing.T) {
	f := newFixture(t, lone())
	if got, want := f.handler.session.url(), "http://127.0.0.1:"+port+"/?token="+token; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
}

func TestTheTokenAndTheSecretAreDrawnApart(t *testing.T) {
	s, err := newSession(strings.NewReader(randomness), port)
	if err != nil || s.token != token || s.secret != secret || s.token == s.secret {
		t.Errorf("session %+v, error %v", s, err)
	}
}

func TestASessionWithoutRandomnessFails(t *testing.T) {
	for _, random := range []string{"", strings.Repeat("t", secretSize)} {
		if _, err := newSession(strings.NewReader(random), port); err == nil || !strings.Contains(err.Error(), "draw a session secret") {
			t.Errorf("newSession with %d random bytes: %v", len(random), err)
		}
	}
	failure := errors.New("no entropy")
	if _, err := newSession(iotest.ErrReader(failure), port); !errors.Is(err, failure) {
		t.Errorf("newSession = %v", err)
	}
}

func TestTheTokenBuysTheCookieAndARedirectWithoutTheToken(t *testing.T) {
	f := newFixture(t, lone())
	w := f.serve(bare("/?token=" + token))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("status %d, location %q", w.Code, w.Header().Get("Location"))
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies %v", cookies)
	}
	c := cookies[0]
	if c.Name != "agent-cli-workflow-"+port || c.Value != secret || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Errorf("cookie %+v", c)
	}
	if strings.Contains(w.Body.String(), token) || strings.Contains(w.Header().Get("Location"), token) {
		t.Errorf("the redirect reveals the token: %q %v", w.Body.String(), w.Header())
	}
}

func TestTheTokenBuysOneCookieOnly(t *testing.T) {
	f := newFixture(t, lone())
	if w := f.serve(bare("/?token=wrong")); w.Code != http.StatusForbidden {
		t.Fatalf("a wrong token: status %d", w.Code)
	}
	if w := f.serve(bare("/?token=" + token)); w.Code != http.StatusSeeOther {
		t.Fatalf("the token after a wrong one: status %d", w.Code)
	}
	w := f.serve(bare("/?token=" + token))
	if w.Code != http.StatusForbidden || len(w.Result().Cookies()) != 0 {
		t.Errorf("the token again: status %d, cookies %v", w.Code, w.Result().Cookies())
	}
}

func TestABrowserWithTheCookieIsSentPastTheToken(t *testing.T) {
	f := newFixture(t, lone())
	w := f.serve(get("/work?token=used&page=2"))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/work?page=2" || len(w.Result().Cookies()) != 0 {
		t.Errorf("status %d, location %q, cookies %v", w.Code, w.Header().Get("Location"), w.Result().Cookies())
	}
}

func TestTheRedirectOfTheTokenStaysOnTheServer(t *testing.T) {
	for target, want := range map[string]string{
		"//evil.example/x?token=" + token + "&a=1": "/evil.example/x?a=1",
		`/\evil.example?token=` + token:            "/evil.example",
		"/decisions?token=" + token:                "/decisions",
	} {
		f := newFixture(t, lone())
		r := bare("/")
		r.URL.Path, r.URL.RawQuery, _ = strings.Cut(target, "?")
		if w := f.serve(r); w.Code != http.StatusSeeOther || w.Header().Get("Location") != want {
			t.Errorf("%s: status %d, location %q, want %q", target, w.Code, w.Header().Get("Location"), want)
		}
	}
}

func TestARequestWithoutTheCookieOfTheSessionIsRefused(t *testing.T) {
	f := newFixture(t, lone())
	for name, cookies := range map[string][]*http.Cookie{
		"no cookie":                     nil,
		"another secret":                {{Name: "agent-cli-workflow-" + port, Value: "guess"}},
		"the secret under another port": {{Name: "agent-cli-workflow-40001", Value: secret}},
	} {
		r := bare("/")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		if w := f.serve(r); w.Code != http.StatusForbidden {
			t.Errorf("%s: status %d", name, w.Code)
		}
	}
	r := bare("/")
	r.AddCookie(&http.Cookie{Name: "agent-cli-workflow-" + port, Value: "planted"})
	r.AddCookie(&http.Cookie{Name: "agent-cli-workflow-" + port, Value: secret})
	if w := f.serve(r); w.Code != http.StatusOK {
		t.Errorf("a planted cookie beside the real one: status %d", w.Code)
	}
}

func TestTwoInstancesKeepTheirOwnCookies(t *testing.T) {
	first := newFixture(t, lone())
	second := newFixture(t, lone())
	other, err := newSession(strings.NewReader(strings.Repeat("u", secretSize)+strings.Repeat("v", secretSize)), "40001")
	if err != nil {
		t.Fatal(err)
	}
	second.handler.session = other
	redeemed := second.serve(func() *http.Request {
		r := bare("/?token=" + other.token)
		r.Host = "127.0.0.1:40001"
		return r
	}())
	secondCookie := redeemed.Result().Cookies()[0]
	if secondCookie.Name == "agent-cli-workflow-"+port {
		t.Fatalf("both instances name their cookie %s", secondCookie.Name)
	}
	toSecond := func(cookies ...*http.Cookie) int {
		r := httptestRequest("127.0.0.1:40001", cookies...)
		return second.serve(r).Code
	}
	firstCookie := &http.Cookie{Name: "agent-cli-workflow-" + port, Value: secret}
	if code := toSecond(firstCookie); code != http.StatusForbidden {
		t.Errorf("the cookie of the first instance at the second: status %d", code)
	}
	if code := toSecond(firstCookie, secondCookie); code != http.StatusOK {
		t.Errorf("both cookies at the second: status %d", code)
	}
	if code := first.serve(httptestRequest("127.0.0.1:"+port, firstCookie, secondCookie)).Code; code != http.StatusOK {
		t.Errorf("both cookies at the first: status %d", code)
	}
}

func httptestRequest(host string, cookies ...*http.Cookie) *http.Request {
	r := bare("/")
	r.Host = host
	for _, c := range cookies {
		r.AddCookie(c)
	}
	return r
}
