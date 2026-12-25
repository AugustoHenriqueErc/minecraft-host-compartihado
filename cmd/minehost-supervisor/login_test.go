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
	"sync/atomic"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type testVault struct{ secret string }

func (v *testVault) Load(context.Context, auth.Account) (string, error) { return v.secret, nil }
func (v *testVault) Save(_ context.Context, _ auth.Account, secret string) error {
	v.secret = secret
	return nil
}

const worldID = "019b5123-4567-7abc-8def-123456789abc"
const revisionID = "019b5124-7890-7c12-9123-abcdef123456"

type loginTransport struct{ revoked atomic.Bool }

func (l *loginTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	claims := `{"aud":"demo","iss":"https://securetoken.google.com/demo","sub":"uid","email":"a@example.invalid","email_verified":true,"firebase":{"sign_in_provider":"google.com"},"exp":4102444800}`
	id := "header." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".signature"
	var body string
	switch r.URL.Host {
	case "demo-default-rtdb.firebaseio.com":
		if r.Method != "GET" || r.URL.Query().Get("auth") != id {
			return nil, auth.ErrAccount
		}
		switch r.URL.Path {
		case "/groups/test/invitations.json":
			if r.URL.Query().Get("orderBy") != `"email"` || r.URL.Query().Get("equalTo") != `"a@example.invalid"` {
				return nil, auth.ErrAccount
			}
			body = `{"invite":{"issuerUid":"owner","email":"a@example.invalid","issuedAt":1000}}`
		case "/groups/test/state/worlds.json":
			body = `{"` + worldID + `":{"name":"Casa","head":"` + revisionID + `"}}`
		case "/groups/test/state/worlds/" + worldID + "/head.json":
			body = `"` + revisionID + `"`
		case "/groups/test/members/uid/role.json":
			if l.revoked.Load() {
				return &http.Response{StatusCode: 403, Body: http.NoBody}, nil
			}
			body = `"OPERATOR"`
		default:
			return nil, auth.ErrAccount
		}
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
	transport := &loginTransport{}
	http.DefaultTransport = transport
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
	if _, err := o.connect(t.Context(), dir, v, open); !errors.Is(err, errPendingAccount) || v.secret != "" {
		t.Fatal("conta divergente aceita", err)
	}
	o.required.UID = "uid"
	if _, err := o.connect(t.Context(), dir, v, open); err != nil || v.secret != "first" {
		t.Fatal("login", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "firebase-account.json"))
	if err != nil || strings.TrimSpace(string(b)) != `{"ProjectID":"demo","UID":"uid"}` {
		t.Fatal("seleção local inválida")
	}
	o.interactive = false
	writeWeb := func(host string) {
		t.Helper()
		if err := os.WriteFile(o.web, []byte(`{"projectId":"demo","apiKey":"fake","databaseURL":"https://`+host+`/"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeWeb("other-default-rtdb.firebaseio.com")
	if _, err := o.connect(t.Context(), dir, v, nil); !errors.Is(err, errDatabase) {
		t.Fatal(err)
	}
	writeWeb("demo-default-rtdb.firebaseio.com")
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	o.selections = db
	read, err := o.connect(t.Context(), dir, v, nil)
	if err != nil || v.secret != "second" {
		t.Fatal("retomada", err)
	}

	run := filepath.Join(dir, "run")
	server, err := ipc.Listen(run, 8)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	c, err := client.Open(run)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	w := supervisor.World{Key: session.Key{ProjectID: "demo", GroupID: "test"}, WorldID: worldID}
	expect := func(code string) {
		t.Helper()
		info, err := c.GetWorld(ctx, w)
		var fault *client.CommandError
		if !errors.As(err, &fault) || fault.Code != code || info != (supervisor.WorldInfo{}) {
			t.Fatal(code, err)
		}
	}
	expect("NOT_READY")
	server.SetCatalog(read)
	preview, err := c.PreviewInvitation(ctx, w.Key)
	if err != nil || preview.ExpiresMS != 604801000 {
		t.Fatal("consulta do convite", err)
	}
	if _, err = c.PreviewInvitation(ctx, session.Key{ProjectID: "other", GroupID: "test"}); err == nil {
		t.Fatal("projeto divergente aceito")
	}
	info, err := c.GetWorld(ctx, w)
	if err != nil || info.Head != revisionID || info.Role != session.Operator {
		t.Fatal("consulta", err)
	}
	if _, err = c.Select(ctx, supervisor.World{Key: session.Key{GroupID: "test"}}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Select(ctx, w); err != nil {
		t.Fatal(err)
	}
	if selected, err := c.Selection(ctx, false); err != nil || selected != w {
		t.Fatal(selected, err)
	}
	if groups, err := c.ListGroups(ctx); err != nil || len(groups) != 1 || groups[0].Key != w.Key || groups[0].Role != session.Operator {
		t.Fatal(groups, err)
	}
	if k, worlds, err := c.ListWorlds(ctx); err != nil || k != w.Key || len(worlds) != 1 || worlds[0].Name != "Casa" || worlds[0].Head != revisionID {
		t.Fatal(worlds, err)
	}
	transport.revoked.Store(true)
	if groups, err := c.ListGroups(ctx); err != nil || len(groups) != 0 {
		t.Fatal("grupo revogado", err)
	}
	if _, _, err := c.ListWorlds(ctx); err == nil {
		t.Fatal("mundo revogado", err)
	}
	if _, err = c.Selection(ctx, false); err == nil {
		t.Fatal("seleção exposta após revogação")
	}
	expect("OPERATION_DENIED")
	w.Key.ProjectID = "other"
	expect("INVALID_WORLD")
	w.WorldID = "../"
	if _, err = c.GetWorld(ctx, w); !errors.Is(err, session.ErrInvalid) {
		t.Fatal(err)
	}
}
