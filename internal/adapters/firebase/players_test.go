package firebase

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/google/uuid"
)

func TestPlayerJournal(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	c := group.Command{Key: session.Key{ProjectID: "demo", GroupID: "first"}, UID: "owner", InstallationID: "pc", OperationID: "add"}
	id := uuid.MustParse("ab123456-7890-4abc-8123-1234567890ab")
	var current *group.Player
	tag := "null_etag"
	writes := 0
	offline := false
	reg.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if offline {
			return nil, errors.New("offline")
		}
		const path = "/groups/first/players"
		if req.Method == "GET" && req.URL.Path == path+".json" {
			b, _ := json.Marshal(map[uuid.UUID]*group.Player{id: current})
			return reply(200, string(b)), nil
		}
		if req.URL.Path != path+"/"+id.String()+".json" {
			t.Fatal("caminho inválido")
		}
		if req.Method == "GET" {
			if req.Header.Get("X-Firebase-ETag") != "true" {
				t.Fatal("leitura sem versão")
			}
			b, _ := json.Marshal(current)
			res := reply(200, string(b))
			res.Header.Set("ETag", tag)
			return res, nil
		}
		writes++
		if req.Method != "PUT" || req.Header.Get("If-Match") != tag {
			t.Fatal("escrita sem condição")
		}
		op, err := db.Get(c.OperationID)
		if err != nil || op.Status != session.Reconciling {
			t.Fatal("intenção não registrada")
		}
		switch c.OperationID {
		case "race":
			current = &group.Player{Name: "Other", OperationID: "concurrent"}
			tag = "concurrent"
			return reply(412, ""), nil
		case "denied":
			return reply(403, ""), nil
		}
		if json.NewDecoder(req.Body).Decode(&current) != nil {
			t.Fatal("registro inválido")
		}
		tag = c.OperationID
		offline = c.OperationID == "add"
		return nil, errors.New("resposta perdida")
	})
	players := group.NewPlayers(reg, db)
	if err := players.Register(ctx, c, id, "Alex"); err != session.ErrOffline {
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
	players = group.NewPlayers(reg, db)
	if err := players.Register(ctx, c, id, "Alex"); err != nil || writes != 1 {
		t.Fatal("cadastro repetido")
	}
	if err := players.Register(ctx, c, id, "Different"); err != session.ErrInvalid {
		t.Fatal("intenção trocada")
	}
	c.OperationID = "rename"
	if err := players.Rename(ctx, c, id, "add", "NewName"); err != nil {
		t.Fatal(err)
	}
	list, err := players.List(ctx, c)
	if err != nil || len(list) != 1 || list[id].Name != "NewName" {
		t.Fatal("UUID não preservado")
	}
	c.OperationID = "race"
	if err := players.Remove(ctx, c, id, "rename"); err != group.ErrPlayerConflict {
		t.Fatal(err)
	}
	c.OperationID = "stale"
	if err := players.Remove(ctx, c, id, "rename"); err != group.ErrPlayerConflict || writes != 3 {
		t.Fatal("versão desatualizada aceita")
	}
	c.OperationID = "denied"
	for range 2 {
		if err := players.Remove(ctx, c, id, "concurrent"); err != session.ErrDenied {
			t.Fatal(err)
		}
	}
	c.OperationID = "remove"
	if err := players.Remove(ctx, c, id, "concurrent"); err != nil || current != nil || writes != 5 {
		t.Fatal("remoção não reconciliada")
	}
}

func TestPlayerValidation(t *testing.T) {
	players := group.NewPlayers(nil, nil)
	c := group.Command{Key: session.Key{ProjectID: "demo", GroupID: "g"}, UID: "owner", InstallationID: "pc", OperationID: "op"}
	id := uuid.MustParse("ab123456-7890-4abc-8123-1234567890ab")
	for _, name := range []string{"", "a b", "12345678901234567", "a/b", "a\n"} {
		if err := players.Register(t.Context(), c, id, name); err != session.ErrInvalid {
			t.Fatal("nome inválido aceito")
		}
	}
	if err := players.Register(t.Context(), c, uuid.Nil, "Alex"); err != session.ErrInvalid {
		t.Fatal("UUID nulo aceito")
	}
	if err := players.Remove(t.Context(), c, id, ""); err != session.ErrInvalid {
		t.Fatal("remoção sem versão")
	}
}
