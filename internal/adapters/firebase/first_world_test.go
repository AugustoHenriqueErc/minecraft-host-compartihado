package firebase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type eligibleCreation struct{}

func (eligibleCreation) CheckCreation(context.Context, session.Request) error { return nil }

func creationRequest() session.Request {
	return session.Request{
		Key: session.Key{ProjectID: "demo", GroupID: "first"}, Purpose: session.Create, Name: "Casa", UID: "owner",
		WorldID:        "019b5123-4567-7abc-8def-123456789abc",
		InstallationID: "abab0000-1111-4234-8123-123456789abc",
		SessionID:      "cdcd0000-1111-4234-8123-123456789abc",
	}
}

const initialState = `{"schema":1,"phase":"FREE","generation":0}`

func TestFirstWorldRecovery(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	req := creationRequest()
	writes := 0
	offline := false
	stored := initialState
	r.http.Transport = transport(func(call *http.Request) (*http.Response, error) {
		if offline {
			return nil, errors.New("sem rede")
		}
		if call.Method == "GET" {
			if call.Header.Get("X-Firebase-ETag") != "true" {
				t.Fatal("leitura sem ETag")
			}
			body := stored
			if call.URL.Path == "/groups/other/state.json" {
				body = initialState
			}
			res := reply(200, body)
			res.Header.Set("ETag", `"zero"`)
			return res, nil
		}
		writes++
		op, err := db.Get("op")
		if err != nil || op.Status != session.Reconciling || op.Lease.Request != req {
			t.Fatal("intenção ausente")
		}
		if call.Method != "PUT" || call.URL.Path != "/groups/first/state.json" || call.Header.Get("If-Match") != `"zero"` {
			t.Fatal("escrita incorreta")
		}
		var state firstState
		if json.NewDecoder(call.Body).Decode(&state) != nil || state.Session == nil || string(state.Session.StartedAt) != `{".sv":"timestamp"}` {
			t.Fatal("horário não atribuído pelo servidor")
		}
		state.Session.StartedAt = json.RawMessage("15000")
		body, _ := json.Marshal(state)
		stored = string(body)
		offline = true
		return nil, errors.New("resposta perdida")
	})
	if err = db.SetQuota("account", storage.CreateDriveFloor+1, 1); err != nil {
		t.Fatal(err)
	}
	if err = db.SetGroupQuota("account", req.Key, storage.CreateDriveFloor); err != nil {
		t.Fatal(err)
	}
	folder := storage.Folder{AccountID: "account", FolderID: "folder", ProjectID: req.Key.ProjectID, GroupID: req.Key.GroupID}
	disk := storage.DiskReading{Volume: "world", Free: storage.CreateLocalFloor - 1, ObservedAt: time.Unix(1, 0)}
	drive := &hostingDrive{}
	disks := func() (storage.DiskReading, storage.DiskReading, error) { return disk, disk, nil }
	service := session.NewFirstWorlds(db, r, session.NewHostingCapacity(folder, drive, db, disks))
	blocked := func(want error) {
		t.Helper()
		if _, err := service.Reserve(ctx, "op", req); !errors.Is(err, want) {
			t.Fatal(err)
		}
		if ids, err := db.PendingIDs(); err != nil || len(ids) != 0 || writes != 0 {
			t.Fatal("reservou antes de confirmar os pisos", ids, err)
		}
	}
	blocked(storage.ErrInsufficientSpace)
	if drive.probes != 0 {
		t.Fatal("consultou o Drive sem espaço local")
	}
	disk.Free++
	blocked(storage.ErrUnknownCapacity)
	drive.reading = storage.DriveReading{Known: true, Free: storage.CreateDriveFloor, ObservedAt: time.Unix(1, 0)}
	blocked(storage.ErrInsufficientSpace)
	drive.reading.Free++
	if _, err = service.Reserve(ctx, "op", req); err != session.ErrUncertain {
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
	disk.Free = 0
	service = session.NewFirstWorlds(db, r, session.NewHostingCapacity(folder, drive, db, disks))
	offline = false
	empty, err := sqlite.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	if _, err = session.NewFirstWorlds(empty, r, eligibleCreation{}).Reserve(ctx, "op", req); !errors.Is(err, session.ErrStale) {
		t.Fatal("retomada sem diário")
	}
	if _, err = empty.Get("op"); err == nil {
		t.Fatal("intenção criada a partir de reserva remota")
	}
	other := req
	other.Key.GroupID = "other"
	if _, err = session.NewFirstWorlds(db, r, eligibleCreation{}).Reserve(ctx, "other", other); err != session.ErrBusy {
		t.Fatalf("segunda reserva: %v", err)
	}
	changed := req
	changed.Name = "Outro"
	if _, err = service.Reserve(ctx, "op", changed); err != session.ErrInvalid {
		t.Fatal("identidade divergente")
	}
	for range 2 {
		lease, err := service.Reserve(ctx, "op", req)
		if err != nil || lease.Generation != 1 || lease.Phase != session.Preparing || lease.StartedAt.UnixMilli() != 15000 || writes != 1 {
			t.Fatalf("retomada incorreta: %v", err)
		}
	}
	op, err := db.Get("op")
	if err != nil || op.Status != session.Executing || op.Step != "RESERVED" {
		t.Fatal("diário divergente")
	}
}

func TestFirstWorldRejectsInvalidState(t *testing.T) {
	r, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	req := creationRequest()
	for _, body := range []string{"null", `{"schema":1,"phase":"FREE"}`, `{"schema":1,"generation":0,"phase":"FREE","worlds":{"w":true}}`, `{"schema":1,"generation":1,"phase":"PREPARING"}`} {
		r.http.Transport = transport(func(call *http.Request) (*http.Response, error) {
			if call.Method != "GET" {
				t.Fatal("escrita indevida")
			}
			res := reply(200, body)
			res.Header.Set("ETag", "v")
			return res, nil
		})
		_, err := r.InspectFirst(t.Context(), session.Intent{ID: "op", Kind: session.FirstWorldKind, Lease: session.Lease{Request: req}})
		if err != session.ErrMissing && err != session.ErrInvalid {
			t.Fatal(err)
		}
	}
}

func TestFirstWorldPreconditionLost(t *testing.T) {
	db, err := sqlite.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	writes, reads := 0, 0
	stored := initialState
	r.http.Transport = transport(func(call *http.Request) (*http.Response, error) {
		if call.Method == "GET" {
			reads++
			res := reply(200, stored)
			res.Header.Set("ETag", "version")
			return res, nil
		}
		writes++
		var state firstState
		if json.NewDecoder(call.Body).Decode(&state) != nil {
			t.Fatal("estado inválido")
		}
		state.Session.UID = "admin"
		state.Session.InstallationID = "abab0000-1111-4234-8123-123456789abd"
		state.Session.OperationID = "winner"
		state.Session.StartedAt = json.RawMessage("123")
		data, _ := json.Marshal(state)
		stored = string(data)
		return reply(412, ""), nil
	})
	_, err = session.NewFirstWorlds(db, r, eligibleCreation{}).Reserve(t.Context(), "loser", creationRequest())
	if err != session.ErrBusy || reads != 2 || writes != 1 {
		t.Fatalf("disputa não reconciliada: %v", err)
	}
}
