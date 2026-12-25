package firebase

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type capacityCheck struct {
	calls int
	err   error
}

func (c *capacityCheck) CheckHosting(_ context.Context, r session.Request, w session.PublishedWorld) error {
	if !w.Matches(r) {
		return session.ErrBase
	}
	c.calls++
	return c.err
}

func TestAuthority(t *testing.T) {
	r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewAuthority(r, auth.Account{ProjectID: "demo", UID: "owner"}, "pc", &capacityCheck{})
	if err != nil {
		t.Fatal(err)
	}
	w := supervisor.World{Key: session.Key{ProjectID: "demo", GroupID: "first"}, WorldID: creationRequest().WorldID}
	role, owner, head := "null", `"owner"`, `"019b5124-7890-7c12-9123-abcdef123456"`
	r.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.Query().Get("auth") != "test" {
			t.Fatal("consulta inválida")
		}
		switch req.URL.Path {
		case "/groups/first/state/worlds/" + w.WorldID + "/head.json":
			return reply(200, head), nil
		case "/groups/first/members/owner/role.json":
			return reply(200, role), nil
		case "/groups/first/ownerUid.json":
			return reply(200, owner), nil
		default:
			t.Fatal("caminho inválido")
			return nil, session.ErrInvalid
		}
	})
	verify := func(want session.Role, cause error) {
		t.Helper()
		p, err := a.Authorize(t.Context(), w)
		if err != cause || p.Role != want || err == nil && (p.UID != "owner" || p.InstallationID != "pc") {
			t.Fatal(p, err)
		}
	}
	verify(session.Owner, nil)
	owner = `"other"`
	role = `"OPERATOR"`
	verify(session.Operator, nil)
	role = `"ADMIN"`
	verify(session.Admin, nil)
	role = `"OWNER"`
	verify("", session.ErrDenied)
	role = "null"
	verify("", session.ErrDenied)
	head = "null"
	verify("", session.ErrMissing)
	w.Key.ProjectID = "other"
	verify("", session.ErrInvalid)
}

func TestPrepareHosting(t *testing.T) {
	req, data := publishedFixture()
	r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	gate := &capacityCheck{}
	a, err := NewAuthority(r, auth.Account{ProjectID: "demo", UID: req.UID}, req.InstallationID, gate)
	if err != nil {
		t.Fatal(err)
	}
	r.http.Transport = transport(func(q *http.Request) (*http.Response, error) {
		if q.Method != "GET" || q.URL.Path != "/groups/first/state.json" {
			t.Fatal("acesso inesperado")
		}
		b, err := json.Marshal(data)
		res := reply(200, string(b))
		res.Header.Set("ETag", "v1")
		return res, err
	})
	p := supervisor.Principal{UID: req.UID, InstallationID: req.InstallationID, Role: session.Operator}
	cmd := supervisor.Command{World: supervisor.World{Key: req.Key, WorldID: req.WorldID}, RequestID: "start", BaseRevisionID: req.Base}
	lease, err := a.Prepare(t.Context(), p, cmd)
	if err != nil || lease.SessionID == "" || lease.Name != req.Name || lease.Generation != 3 || gate.calls != 1 {
		t.Fatal(err)
	}
	verify := func(want error) {
		t.Helper()
		if l, err := a.Prepare(t.Context(), p, cmd); err != want || l != (session.Lease{}) {
			t.Fatal(err)
		}
	}
	gate.err = session.ErrOffline
	verify(session.ErrOffline)
	cmd.BaseRevisionID = req.WorldID
	verify(session.ErrBase)
	data.Phase = session.Preparing
	verify(session.ErrBusy)
	p.UID = "other"
	verify(session.ErrDenied)
	if gate.calls != 2 {
		t.Fatal("verificação de espaço indevida")
	}
}
