package main

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
)

type testVault struct{ secret string }

func (v *testVault) Load(context.Context, auth.Account) (string, error) { return v.secret, nil }
func (v *testVault) Save(_ context.Context, _ auth.Account, secret string) error {
	v.secret = secret
	return nil
}

type loginTransport struct{}

func (loginTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	claims := `{"aud":"demo","iss":"https://securetoken.google.com/demo","sub":"uid","email":"a@example.invalid","email_verified":true,"firebase":{"sign_in_provider":"google.com"},"exp":4102444800}`
	id := "header." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".signature"
	var body string
	switch r.URL.Host {
	case "oauth2.googleapis.com":
		body = `{"access_token":"access","id_token":"google"}`
	case "identitytoolkit.googleapis.com":
		body = `{"idToken":"` + id + `","localId":"uid","refreshToken":"first"}`
	case "securetoken.googleapis.com":
		if r.FormValue("refresh_token") != "first" {
			return nil, auth.ErrRefresh
		}
		body = `{"id_token":"` + id + `","user_id":"uid","refresh_token":"second"}`
	default:
		return nil, auth.ErrAccount
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": {"application/json"}}}, nil
}

func TestLoginRestart(t *testing.T) {
	original := http.DefaultTransport
	http.DefaultTransport = loginTransport{}
	defer func() { http.DefaultTransport = original }()
	dir := t.TempDir()
	o := loginOptions{web: filepath.Join(dir, "web.json"), desktop: filepath.Join(dir, "desktop.json"), interactive: true}
	if err := os.WriteFile(o.web, []byte(`{"projectId":"demo","apiKey":"fake"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(o.desktop, []byte(`{"installed":{"project_id":"demo","client_id":"123-demo.apps.googleusercontent.com","client_secret":"fake-secret"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	open := func(raw string) error {
		u, err := url.Parse(raw)
		if err != nil || strings.Contains(raw, "fake-secret") {
			t.Fatal("URL inválida")
		}
		q := u.Query()
		browser := http.Client{Transport: &http.Transport{}}
		res, err := browser.Get(q.Get("redirect_uri") + "?code=ok&state=" + q.Get("state"))
		if err != nil {
			return err
		}
		return res.Body.Close()
	}
	v := &testVault{}
	o.required = auth.Account{ProjectID: "demo", UID: "other"}
	if err := o.connect(t.Context(), dir, v, open); !errors.Is(err, errPendingAccount) || v.secret != "" {
		t.Fatal("conta divergente aceita", err)
	}
	o.required.UID = "uid"
	if err := o.connect(t.Context(), dir, v, open); err != nil || v.secret != "first" {
		t.Fatal("login", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "firebase-account.json"))
	if err != nil || strings.TrimSpace(string(b)) != `{"ProjectID":"demo","UID":"uid"}` {
		t.Fatal("seleção local inválida")
	}
	o.interactive = false
	if err := o.connect(t.Context(), dir, v, nil); err != nil || v.secret != "second" {
		t.Fatal("retomada", err)
	}
}
