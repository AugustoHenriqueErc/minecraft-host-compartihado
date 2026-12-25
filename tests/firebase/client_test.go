//go:build firebase

// Package firebase_test executa L07 apenas contra emuladores locais descartáveis.
package firebase_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"
)

const (
	database  = "127.0.0.1:9000"
	auth      = "127.0.0.1:9099"
	namespace = "demo-minehost-default-rtdb"
)

type fields = map[string]any
type account struct{ uid, token string }
type response struct {
	code int
	etag string
	body []byte
	err  error
}

var local = &http.Client{
	Timeout:       10 * time.Second,
	Transport:     &http.Transport{Proxy: nil},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func requireEmulators(t *testing.T) {
	t.Helper()
	if os.Getenv("FIREBASE_DATABASE_EMULATOR_HOST") != database || os.Getenv("FIREBASE_AUTH_EMULATOR_HOST") != auth {
		t.Fatal("use task test:firebase com os dois emuladores locais")
	}
}

func login(t *testing.T, name string) account {
	return loginWithProvider(t, name, "google.com", true)
}
func loginWithProvider(t *testing.T, name, provider string, verified bool) account {
	t.Helper()
	requireEmulators(t)
	identity, err := json.Marshal(fields{"sub": name, "email": name + "@example.test", "email_verified": verified})
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"providerId": {provider}, "id_token": {string(identity)}}
	payload, _ := json.Marshal(fields{"postBody": form.Encode(), "requestUri": "http://localhost", "returnSecureToken": true})
	res, err := local.Post("http://"+auth+"/identitytoolkit.googleapis.com/v1/accounts:signInWithIdp?key=demo", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var result struct {
		LocalID, IDToken string
		Error            struct{ Message string }
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.LocalID == "" || result.IDToken == "" {
		t.Fatalf("login fictício: HTTP %d %s", res.StatusCode, result.Error.Message)
	}
	return account{result.LocalID, result.IDToken}
}

func (a account) call(method, path string, body any, etag string) response {
	return a.callQuery(method, path, body, etag, nil)
}

func (a account) callQuery(method, path string, body any, etag string, query url.Values) response {
	data, err := json.Marshal(body)
	if err != nil {
		return response{err: err}
	}
	endpoint := "http://" + database + "/" + path + ".json?ns=" + namespace
	if query != nil {
		endpoint += "&" + query.Encode()
	}
	if a.token != "" && a.token != "owner" {
		endpoint += "&auth=" + url.QueryEscape(a.token)
	}
	req, err := http.NewRequest(method, endpoint, bytes.NewReader(data))
	if err != nil {
		return response{err: err}
	}
	if a.token == "owner" {
		req.Header.Set("Authorization", "Bearer owner")
	}
	req.Header.Set("Content-Type", "application/json")
	if method == "GET" && query == nil {
		req.Header.Set("X-Firebase-ETag", "true")
	}
	if etag != "" {
		req.Header.Set("If-Match", etag)
	}
	res, err := local.Do(req)
	if err != nil {
		return response{err: fmt.Errorf("falha HTTP local em %s %s", method, path)}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return response{res.StatusCode, res.Header.Get("ETag"), raw, err}
}

func (r response) expect(t *testing.T, codes ...int) {
	t.Helper()
	if r.err != nil {
		t.Fatal(r.err)
	}
	for _, code := range codes {
		if code == r.code {
			return
		}
	}
	t.Fatalf("HTTP %d, esperado %v: %.300s", r.code, codes, r.body)
}

func (a account) read(t *testing.T, path string) (state, string) {
	t.Helper()
	r := a.call("GET", path, nil, "")
	r.expect(t, 200)
	var s state
	if err := json.Unmarshal(r.body, &s); err != nil {
		t.Fatal(err)
	}
	if r.etag == "" {
		t.Fatal("ETag ausente")
	}
	return s, r.etag
}
