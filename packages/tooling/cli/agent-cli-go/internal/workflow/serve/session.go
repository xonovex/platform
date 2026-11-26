package serve

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
)

// tokenParameter is the query parameter of the one-time token.
const tokenParameter = "token"

// secretSize is the number of random bytes of the token and of the secret.
const secretSize = 32

// session is the browser session of one server instance: the one-time token
// of the printed URL and the cookie secret that the token buys. Both live only
// in the memory of the instance.
type session struct {
	port   string
	token  string
	secret string
	used   atomic.Bool
}

func newSession(random io.Reader, port string) (*session, error) {
	token, err := draw(random)
	if err != nil {
		return nil, err
	}
	secret, err := draw(random)
	if err != nil {
		return nil, err
	}
	return &session{port: port, token: token, secret: secret}, nil
}

func draw(random io.Reader) (string, error) {
	b := make([]byte, secretSize)
	if _, err := io.ReadFull(random, b); err != nil {
		return "", fmt.Errorf("draw a session secret: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// host is the only Host header the server answers.
func (s *session) host() string { return net.JoinHostPort(Loopback, s.port) }

func (s *session) url() string {
	return "http://" + s.host() + "/?" + tokenParameter + "=" + s.token
}

// cookieName holds the port because a browser scopes a cookie by host and not
// by port, so two instances on the loopback address would otherwise overwrite
// each other's cookie.
func (s *session) cookieName() string { return "agent-cli-workflow-" + s.port }

func (s *session) cookie() *http.Cookie {
	return &http.Cookie{Name: s.cookieName(), Value: s.secret, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode}
}

// redeem reports whether token is the token of the session and no request
// redeemed it before.
func (s *session) redeem(token string) bool {
	return subtle.ConstantTimeCompare([]byte(token), []byte(s.token)) == 1 && s.used.CompareAndSwap(false, true)
}

// holds reports whether the request carries the cookie of the session. Every
// cookie of the name counts, so a cookie that another page set under the name
// does not hide the real one.
func (s *session) holds(r *http.Request) bool {
	for _, c := range r.CookiesNamed(s.cookieName()) {
		if subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.secret)) == 1 {
			return true
		}
	}
	return false
}
