package firebase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type eligibilityCheck func(session.PublishedWorld) error

func (e eligibilityCheck) CheckHosting(_ context.Context, _ session.Request, w session.PublishedWorld) error {
	return e(w)
}

func publishedFixture() (session.Request, hostState) {
	req := creationRequest()
	req.Purpose = session.Host
	req.Generation = 3
	req.Base = "019b5124-7890-7c12-9123-abcdef123456"
	const id = "cb473024-54ec-4912-a117-a31ae9a1c709"
	entry := initialRevision{SessionID: "dddd0000-1111-4234-8123-123456789abc", Author: "admin", Profile: strings.Repeat("a", 64), Digest: strings.Repeat("b", 64), Size: 42, Uncompressed: 55, Published: "2026-12-24T12:00:00Z", Object: initialObject{ID: id, FileID: "file", Path: "worlds/" + req.WorldID + "/snapshots/" + id + ".zip"}}
	return req, hostState{Schema: 1, Phase: session.Free, Generation: 3, Worlds: map[string]hostedWorld{req.WorldID: {Name: req.Name, Head: req.Base, History: map[string]initialRevision{req.Base: entry}}}}
}

func TestHostReservation(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	req, current := publishedFixture()
	writes, checks := 0, 0
	offline := false
	reg.http.Transport = transport(func(call *http.Request) (*http.Response, error) {
		if offline {
			return nil, errors.New("offline")
		}
		if call.URL.Path != "/groups/first/state.json" {
			t.Fatal("grupo errado")
		}
		if call.Method == "GET" {
			body, _ := json.Marshal(current)
			res := reply(200, string(body))
			res.Header.Set("ETag", "etag3")
			return res, nil
		}
		writes++
		op, err := db.Get("host")
		if err != nil || op.Status != session.Reconciling || op.Kind != session.HostWorldKind {
			t.Fatal("intenção ausente")
		}
		if call.Method != "PUT" || call.Header.Get("If-Match") != "etag3" {
			t.Fatal("escrita sem versão")
		}
		var next hostState
		if json.NewDecoder(call.Body).Decode(&next) != nil || next.Session == nil || next.Session.Base != req.Base || next.Session.Purpose != session.Host || string(next.Session.StartedAt) != `{".sv":"timestamp"}` {
			t.Fatal("reserva inválida")
		}
		before, _ := json.Marshal(current.Worlds)
		after, _ := json.Marshal(next.Worlds)
		if string(before) != string(after) {
			t.Fatal("catálogo perdido")
		}
		current = next
		current.Session.StartedAt = json.RawMessage("12345")
		offline = true
		return nil, errors.New("resposta perdida")
	})
	check := eligibilityCheck(func(w session.PublishedWorld) error {
		checks++
		if w.Object.Size != 42 || w.Head != req.Base {
			t.Fatal("revisão incorreta")
		}
		if checks == 1 {
			return storage.ErrInsufficientSpace
		}
		return nil
	})
	h := session.NewHostWorlds(db, reg, check)
	stale := req
	stale.Generation = 4
	if _, err = h.Reserve(ctx, "wrong", stale); err != session.ErrStale {
		t.Fatal(err)
	}
	stale = req
	stale.Base = "019b5124-7890-7c12-9123-abcdef123457"
	if _, err = h.Reserve(ctx, "old", stale); err != session.ErrBase {
		t.Fatal(err)
	}
	if _, err = h.Reserve(ctx, "host", req); err != storage.ErrInsufficientSpace {
		t.Fatal(err)
	}
	if pending, err := db.PendingIDs(); err != nil || len(pending) != 0 || writes != 0 {
		t.Fatal("reserva antes da elegibilidade")
	}
	if _, err = h.Reserve(ctx, "host", req); err != session.ErrUncertain {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h = session.NewHostWorlds(db, reg, check)
	offline = false
	other := creationRequest()
	other.Key.GroupID = "second"
	if _, err = db.Begin(session.Intent{Kind: session.FirstWorldKind, ID: "other", Lease: session.Lease{Request: other}}); err != session.ErrBusy {
		t.Fatal("criação concorrente permitida", err)
	}
	changed := req
	changed.SessionID = "abab0000-1111-4234-8123-123456789abd"
	if _, err = h.Reserve(ctx, "host", changed); err != session.ErrInvalid {
		t.Fatal("sessão divergente aceita", err)
	}
	lease, err := h.Reserve(ctx, "host", req)
	if err != nil || lease.Generation != 4 || lease.Base != req.Base || lease.StartedAt.UnixMilli() != 12345 || writes != 1 || checks != 2 {
		t.Fatal("retomada incorreta", err)
	}
}

func TestHostPreservesUnsupportedCatalog(t *testing.T) {
	req, state := publishedFixture()
	reg, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	reg.http.Transport = transport(func(call *http.Request) (*http.Response, error) {
		if call.Method != "GET" {
			t.Fatal("escrita indevida")
		}
		b, _ := json.Marshal(state)
		res := reply(200, string(b))
		res.Header.Set("ETag", "version")
		return res, nil
	})
	op := session.Intent{Kind: session.HostWorldKind, ID: "host", Lease: session.Lease{Request: req}}
	state.Worlds["other"] = state.Worlds[req.WorldID]
	if err := reg.ClaimHost(t.Context(), op, "version"); err != session.ErrInvalid {
		t.Fatal(err)
	}
	delete(state.Worlds, "other")
	if err := reg.ClaimHost(t.Context(), op, "outdated"); err != session.ErrStale {
		t.Fatal(err)
	}
	state.Worlds[req.WorldID].History["another"] = initialRevision{}
	if err := reg.ClaimHost(t.Context(), op, "version"); err != session.ErrBase {
		t.Fatal(err)
	}
}
