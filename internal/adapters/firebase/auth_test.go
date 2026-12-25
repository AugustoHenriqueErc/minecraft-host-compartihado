package firebase

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": {"application/json"}}}
}

type store struct{ secret string }

func (s *store) Load(context.Context, auth.Account) (string, error)     { return s.secret, nil }
func (s *store) Save(_ context.Context, _ auth.Account, v string) error { s.secret = v; return nil }

const claims = `{"aud":"demo","iss":"https://securetoken.google.com/demo","sub":"uid","email":"a@example.invalid","email_verified":true,"firebase":{"sign_in_provider":"google.com"},"exp":5000}`

func jwt(payload string) string {
	return "header." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".signature"
}
func client(t *testing.T) *Client {
	c, err := NewClient("demo", "key", "desktop", "test")
	if err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return time.Unix(1000, 0) }
	return c
}

func TestBrowserLoginAndRestart(t *testing.T) {
	c := client(t)
	v := &store{}
	m := auth.NewManager(v, c, c.now)
	var challenge string
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "oauth2.googleapis.com":
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if r.Form.Get("code") != "ok" || base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
				t.Fatal("PKCE incorreto")
			}
			return reply(200, `{"access_token":"test","id_token":"google"}`), nil
		case "identitytoolkit.googleapis.com":
			var body struct {
				PostBody          string
				ReturnSecureToken bool
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || !body.ReturnSecureToken || body.PostBody != "id_token=google&providerId=google.com" {
				t.Fatal("troca incorreta")
			}
			return reply(200, `{"idToken":"`+jwt(claims)+`","localId":"uid","refreshToken":"first"}`), nil
		case "securetoken.googleapis.com":
			if r.FormValue("refresh_token") != "first" {
				t.Fatal("credencial incorreta")
			}
			return reply(200, `{"id_token":"`+jwt(claims)+`","user_id":"uid","refresh_token":"second"}`), nil
		default:
			t.Fatal("destino inesperado")
			return nil, nil
		}
	})
	identity, err := c.Login(t.Context(), m, auth.Account{}, func(raw string) error {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal("URL inválida")
		}
		q := u.Query()
		challenge = q.Get("code_challenge")
		if q.Get("code_challenge_method") != "S256" || q.Get("state") == "" {
			t.Fatal("proteção ausente")
		}
		for _, tc := range []struct {
			state  string
			status int
		}{{"wrong", 400}, {q.Get("state"), 200}, {q.Get("state"), 409}} {
			res, err := http.Get(q.Get("redirect_uri") + "?code=ok&state=" + tc.state)
			if err != nil {
				t.Fatal("retorno local indisponível")
			}
			res.Body.Close()
			if res.StatusCode != tc.status {
				t.Fatal(res.StatusCode)
			}
		}
		return nil
	})
	if err != nil || identity.Email != "a@example.invalid" || identity.Account.UID != "uid" || v.secret != "first" {
		t.Fatalf("login falhou %v", err)
	}
	m = auth.NewManager(v, c, c.now)
	if _, err := m.IDToken(t.Context(), identity.Account, ""); err != nil || v.secret != "second" {
		t.Fatalf("renovação falhou %v", err)
	}
}

func TestInvalidIdentity(t *testing.T) {
	c := client(t)
	v := &store{}
	m := auth.NewManager(v, c, c.now)
	for _, change := range [][2]string{{"demo", "wrong"}, {"google.com/demo", "google.com/wrong"}, {"uid", "other"}, {"true", "false"}, {"google.com\"", "password\""}, {"5000", "1000"}} {
		id := jwt(strings.Replace(claims, change[0], change[1], 1))
		c.http.Transport = transport(func(*http.Request) (*http.Response, error) {
			return reply(200, `{"idToken":"`+id+`","localId":"uid","refreshToken":"first"}`), nil
		})
		if _, err := c.signIn(t.Context(), m, auth.Account{}, "google"); err != ErrLogin || v.secret != "" {
			t.Fatalf("identidade aceita %q", change)
		}
	}
}
func TestRefreshFailures(t *testing.T) {
	c := client(t)
	a := auth.Account{ProjectID: "demo", UID: "uid"}
	for _, tc := range []struct {
		status int
		body   string
		want   error
	}{
		{400, `{"error":{"message":"INVALID_REFRESH_TOKEN"}}`, auth.ErrReauth},
		{503, `{"error":{"message":"TOKEN_EXPIRED"}}`, auth.ErrRefresh},
		{400, `{"error":{"message":"privado"}}`, auth.ErrRefresh},
		{200, `{"user_id":"other","id_token":"` + jwt(claims) + `"}`, auth.ErrRefresh},
	} {
		c.http.Transport = transport(func(*http.Request) (*http.Response, error) { return reply(tc.status, tc.body), nil })
		if _, err := c.Refresh(t.Context(), a, "secret"); err != tc.want {
			t.Fatal("classificação incorreta")
		}
	}
}

func TestCancelledLogin(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client(t).Login(ctx, nil, auth.Account{}, func(string) error { t.Fatal("navegador acionado"); return nil }); err != context.Canceled {
		t.Fatal(err)
	}
}
