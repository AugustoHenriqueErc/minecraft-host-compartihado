package firebase

import (
	"context"
	"net/http"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type unusedPreparation struct{}

func (unusedPreparation) Prepare(context.Context, supervisor.Principal, supervisor.Command) (session.Lease, error) {
	panic("consulta não prepara partida")
}

func TestAuthority(t *testing.T) {
	r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewAuthority(r, auth.Account{ProjectID: "demo", UID: "owner"}, "pc", unusedPreparation{})
	if err != nil {
		t.Fatal(err)
	}
	w := supervisor.World{Key: session.Key{ProjectID: "demo", GroupID: "first"}, WorldID: "world"}
	role, owner, head := "null", `"owner"`, `"rev"`
	r.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.Query().Get("auth") != "test" {
			t.Fatal("consulta inválida")
		}
		switch req.URL.Path {
		case "/groups/first/state/worlds/world/head.json":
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
