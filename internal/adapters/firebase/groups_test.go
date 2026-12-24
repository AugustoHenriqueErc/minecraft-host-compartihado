package firebase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

type fakeTokens struct{}

func (fakeTokens) IDToken(_ context.Context, a auth.Account, _ string) (string, error) {
	if a.ProjectID != "demo" || a.UID != "owner" {
		return "", auth.ErrAccount
	}
	return "test", nil
}

func TestGroupRestart(t *testing.T) {
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := NewRegistry("demo", "demo-default-rtdb.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	input := group.Creation{Key: session.Key{ProjectID: "demo", GroupID: "first"}, UID: "owner", OperationID: "op1", InstallationID: "pc"}
	stored := "null"
	writes := 0
	offline := false
	reg.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("auth") != "test" {
			t.Fatal("autenticação ausente")
		}
		if offline {
			return nil, errors.New("privado")
		}
		if req.URL.Path == "/bootstrap/ownerUid.json" {
			return reply(200, `"owner"`), nil
		}
		if req.URL.Path != "/groups/first.json" {
			t.Fatal("grupo incorreto")
		}
		if req.Method == "GET" {
			return reply(200, stored), nil
		}
		writes++
		op, err := db.Get(input.OperationID)
		if err != nil || op.Status != session.Reconciling || op.Kind != session.CreateGroup {
			t.Fatal("intenção ausente")
		}
		if req.Method != "PUT" || req.Header.Get("If-Match") != "null_etag" {
			t.Fatal("escrita sem condição")
		}
		var raw json.RawMessage
		if json.NewDecoder(req.Body).Decode(&raw) != nil {
			t.Fatal("corpo inválido")
		}
		stored = string(raw)
		if stored != `{"creationId":"op1","ownerUid":"owner","state":{"generation":0,"phase":"FREE","schema":1}}` {
			t.Fatal("grupo incorreto")
		}
		offline = true
		return nil, errors.New("resposta perdida")
	})
	if err := group.NewCreator(reg, db).Create(t.Context(), input); err != session.ErrOffline {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	offline = false
	creator := group.NewCreator(reg, db)
	if err := creator.Create(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	op, err := db.Get("op1")
	if err != nil || op.Status != session.Completed {
		t.Fatal("confirmação ausente")
	}
	input.OperationID = "op2"
	if err := creator.Create(t.Context(), input); err != session.ErrExists {
		t.Fatal(err)
	}
	if writes != 1 {
		t.Fatal("criação repetida")
	}
}

func TestGroupBoundaries(t *testing.T) {
	if _, err := NewRegistry("demo", "demo.firebaseio.com.invalid", fakeTokens{}); err != session.ErrInvalid {
		t.Fatal("destino inválido")
	}
	reg, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	input := group.Creation{Key: session.Key{ProjectID: "demo", GroupID: "first"}, UID: "owner", OperationID: "op", InstallationID: "pc"}
	for _, body := range []string{"null", `"third"`} {
		reg.http.Transport = transport(func(*http.Request) (*http.Response, error) { return reply(200, body), nil })
		if err := reg.CheckOwner(t.Context(), input); err != group.ErrBootstrap {
			t.Fatal(err)
		}
	}
	input.Key.ProjectID = "other"
	if err := reg.Insert(t.Context(), input); err != session.ErrInvalid {
		t.Fatal(err)
	}
	input.Key.ProjectID = "demo"
	input.Key.GroupID = "../bootstrap"
	if err := reg.Insert(t.Context(), input); err != session.ErrInvalid {
		t.Fatal(err)
	}
}
