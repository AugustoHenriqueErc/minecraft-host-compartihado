package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/ziparchive"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type hostingDrive struct {
	reading storage.DriveReading
	failure error
	probes  int
}

func (d *hostingDrive) ProbeFolder(_ context.Context, _ storage.Folder, _ storage.ProbeJournal) error {
	d.probes++
	return d.failure
}

func (d *hostingDrive) DriveSpace(context.Context) (storage.DriveReading, error) {
	return d.reading, nil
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

type secondTokens struct{}

func (secondTokens) IDToken(_ context.Context, a auth.Account, _ string) (string, error) {
	if a.ProjectID != "demo" || a.UID != "second" {
		return "", auth.ErrAccount
	}
	return "second-test", nil
}

func TestHostReservation(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := NewRegistry("demo", "demo.firebaseio.com", secondTokens{})
	if err != nil {
		t.Fatal(err)
	}
	root, stored, content := testInitialPublication(t, true)
	var current hostState
	if err = json.Unmarshal([]byte(stored), &current); err != nil {
		t.Fatal(err)
	}
	req := creationRequest()
	req.UID = "second"
	req.SessionID = "dddd0000-1111-4234-8123-123456789abc"
	req.InstallationID = "bbbb0000-1111-4234-8123-123456789abc"
	req.Generation, req.Purpose = current.Generation, session.Host
	req.Base = current.Worlds[req.WorldID].Head
	revision := current.Worlds[req.WorldID].History[req.Base]
	files, err := filesystem.New(root)
	if err != nil {
		t.Fatal(err)
	}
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
		if call.Method != "PATCH" || call.Header.Get("If-Match") != "" {
			t.Fatal("escrita sem atualização parcial")
		}
		var next hostState
		if json.NewDecoder(call.Body).Decode(&next) != nil || next.Session == nil || next.Session.Base != req.Base || next.Session.Purpose != session.Host || string(next.Session.StartedAt) != `{".sv":"timestamp"}` {
			t.Fatal("reserva inválida")
		}
		if next.Worlds != nil || next.Schema != 0 || next.Generation != current.Generation+1 {
			t.Fatal("reserva substituiu catálogo ou omitiu geração")
		}
		next.Worlds, next.Schema = current.Worlds, current.Schema
		current = next
		current.Session.StartedAt = json.RawMessage("12345")
		offline = true
		return nil, errors.New("resposta perdida")
	})
	need := 1_000_000_000 + 2*revision.Size
	if err = db.SetQuota("drive", need, 0); err != nil {
		t.Fatal(err)
	}
	if err = db.SetGroupQuota("drive", req.Key, need); err != nil {
		t.Fatal(err)
	}
	folder := storage.Folder{ProjectID: req.Key.ProjectID, GroupID: req.Key.GroupID, AccountID: "drive", FolderID: "folder"}
	drive := &hostingDrive{}
	disk := storage.DiskReading{Volume: "local", Free: 3_500_000_000 + 2*revision.Uncompressed + revision.Size - 1, ObservedAt: time.Unix(1, 0)}
	disks := func() (storage.DiskReading, storage.DiskReading, error) {
		checks++
		return disk, disk, nil
	}
	h := session.NewHostWorlds(db, reg, session.NewHostingCapacity(folder, drive, db, disks))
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
	if _, err = h.Reserve(ctx, "host", req); !errors.Is(err, storage.ErrInsufficientSpace) || drive.probes != 0 {
		t.Fatal("disco insuficiente", err)
	}
	disk.Free++
	drive.failure = storage.ErrPermission
	if _, err = h.Reserve(ctx, "host", req); !errors.Is(err, storage.ErrPermission) {
		t.Fatal("pasta inacessível", err)
	}
	drive.failure = nil
	if _, err = h.Reserve(ctx, "host", req); !errors.Is(err, storage.ErrUnknownCapacity) {
		t.Fatal("saldo desconhecido", err)
	}
	drive.reading = storage.DriveReading{Known: true, Free: need - 1, ObservedAt: time.Unix(1, 0)}
	if _, err = h.Reserve(ctx, "host", req); !errors.Is(err, storage.ErrInsufficientSpace) {
		t.Fatal(err)
	}
	if pending, err := db.PendingIDs(); err != nil || len(pending) != 0 || writes != 0 {
		t.Fatal("reserva antes da elegibilidade")
	}
	drive.reading.Free++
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
	h = session.NewHostWorlds(db, reg, session.NewHostingCapacity(folder, drive, db, disks))
	offline = false
	other := creationRequest()
	other.InstallationID = req.InstallationID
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
	if err != nil || lease.Generation != 4 || lease.Base != req.Base || lease.StartedAt.UnixMilli() != 12345 || writes != 1 || checks != 5 || drive.probes != 4 {
		t.Fatal("retomada incorreta", err)
	}
	target := filepath.Join(t.TempDir(), "nova")
	d := session.WorldDownload{Objects: files, Disks: disks, Extract: ziparchive.ExtractOpen, Target: target, LevelPath: "world/level.dat", MaxFiles: 100, AllowedFiles: map[string]bool{"world/level.dat": true}, ProfileHash: strings.Repeat("c", 64)}
	if err = h.Stage(ctx, "host", d); !errors.Is(err, session.ErrBase) {
		t.Fatal("perfil local divergente", err)
	}
	d.ProfileHash = revision.Profile
	current.Session.StartedAt = json.RawMessage("12346")
	if err = h.Stage(ctx, "host", d); !errors.Is(err, session.ErrStale) {
		t.Fatal("reserva divergente", err)
	}
	current.Session.StartedAt = json.RawMessage("12345")
	source := filepath.Join(root, revision.Object.ID+".zip")
	damaged := bytes.Clone([]byte(content))
	damaged[0] ^= 1
	if err = os.WriteFile(source, damaged, 0600); err != nil {
		t.Fatal(err)
	}
	if err = h.Stage(ctx, "host", d); !errors.Is(err, storage.ErrChanged) {
		t.Fatal("download adulterado", err)
	}
	if _, err = os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("extração indevida", err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h = session.NewHostWorlds(db, reg, session.NewHostingCapacity(folder, drive, db, disks))
	changedRevision := revision
	changedRevision.Object.FileID = "outra-copia"
	current.Worlds[req.WorldID].History[req.Base] = changedRevision
	if err = h.Stage(ctx, "host", d); !errors.Is(err, session.ErrStale) {
		t.Fatal("referência alterada na retomada", err)
	}
	current.Worlds[req.WorldID].History[req.Base] = revision
	if err = os.WriteFile(source, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	// Interrompe primeiro antes da renomeação e depois antes da confirmação.
	d.Extract = func(ctx context.Context, file storage.Download, target string, c storage.ArchiveCheck) error {
		register := c.BeforeRename
		c.BeforeRename = func() error {
			if err := register(); err != nil {
				return err
			}
			return context.Canceled
		}
		return ziparchive.ExtractOpen(ctx, file, target, c)
	}
	if err = h.Stage(ctx, "host", d); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("destino criado antes da renomeação", err)
	}
	d.Extract = func(ctx context.Context, file storage.Download, target string, c storage.ArchiveCheck) error {
		if err := ziparchive.ExtractOpen(ctx, file, target, c); err != nil {
			return err
		}
		return session.ErrUncertain
	}
	if err = h.Stage(ctx, "host", d); !errors.Is(err, session.ErrUncertain) {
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
	h = session.NewHostWorlds(db, reg, session.NewHostingCapacity(folder, drive, db, disks))
	d.Extract = ziparchive.ExtractOpen
	disk.Free = 2_000_000_000 + revision.Size
	before, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if err = h.Stage(ctx, "host", d); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(target)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("pasta substituída", err)
	}
	got, err := os.ReadFile(filepath.Join(target, d.LevelPath))
	if err != nil || string(got) != levelContent {
		t.Fatal(string(got), err)
	}
	op, err := db.Get("host")
	if err != nil || op.Step != "STAGED" || op.Download == nil || op.Download.Object.SHA256 != revision.Digest || writes != 1 {
		t.Fatal(op, err)
	}

	t.Run("ativação local", func(t *testing.T) {
		previous := filepath.Join(filepath.Dir(target), "anterior")
		if err := os.Mkdir(previous, 0700); err != nil {
			t.Fatal(err)
		}
		old := filepath.Join(previous, "level.dat")
		if err := os.WriteFile(old, []byte("anterior"), 0600); err != nil {
			t.Fatal(err)
		}
		identity := func(_ context.Context, r session.Request, dir string) error {
			if r != req || dir != target {
				return session.ErrBase
			}
			return nil
		}
		reject := func(context.Context, session.Request, string) error { return session.ErrBase }
		if selected, err := h.Activate(ctx, "host", d, reject); !errors.Is(err, session.ErrBase) || selected != "" {
			t.Fatal(selected, err)
		}
		lost := func(context.Context, session.Request, string) error {
			current.Session.StartedAt = json.RawMessage("12346")
			return nil
		}
		if selected, err := h.Activate(ctx, "host", d, lost); !errors.Is(err, session.ErrStale) || selected != "" {
			t.Fatal(selected, err)
		}
		current.Session.StartedAt = json.RawMessage("12345")
		if saved, err := db.Get("host"); err != nil || saved.Step != "STAGED" {
			t.Fatal(saved, err)
		}
		if selected, err := h.Activate(ctx, "host", d, identity); err != nil || selected != target {
			t.Fatal(selected, err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		reopened, err := sqlite.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer reopened.Close()
		resumed := session.NewHostWorlds(reopened, reg, session.NewHostingCapacity(folder, drive, reopened, disks))
		if selected, err := resumed.Activate(ctx, "host", d, identity); err != nil || selected != target {
			t.Fatal(selected, err)
		}
		if saved, err := reopened.Get("host"); err != nil || saved.Step != "LOCAL_ACTIVE" || saved.Version != op.Version+1 {
			t.Fatal(saved, err)
		}
		if err = os.WriteFile(filepath.Join(target, d.LevelPath), []byte("progresso local"), 0600); err != nil {
			t.Fatal(err)
		}
		if selected, err := resumed.Activate(ctx, "host", d, identity); !errors.Is(err, storage.ErrChanged) || selected != "" {
			t.Fatal(selected, err)
		}
		if data, err := os.ReadFile(old); err != nil || string(data) != "anterior" {
			t.Fatal(string(data), err)
		}
	})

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

func TestHostReservationLaterGeneration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    int
		advance bool
		want    error
	}{
		{"aceita", 200, false, nil},
		{"concorrente", 403, true, session.ErrStale},
		{"revogada", 403, false, session.ErrDenied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, current := publishedFixture()
			req.Generation, current.Generation = 18, 18
			revision := current.Worlds[req.WorldID].History[req.Base]
			revision.Parent = req.WorldID
			current.Worlds[req.WorldID].History[req.Base] = revision
			reg, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
			if err != nil {
				t.Fatal(err)
			}
			writes := 0
			reg.http.Transport = transport(func(call *http.Request) (*http.Response, error) {
				if call.Method == "GET" {
					raw, _ := json.Marshal(current)
					res := reply(200, string(raw))
					res.Header.Set("ETag", "version")
					return res, nil
				}
				writes++
				var delta struct {
					Phase      session.Phase
					Generation uint64
					Session    *hostClaim
				}
				decoder := json.NewDecoder(call.Body)
				decoder.DisallowUnknownFields()
				if call.Method != "PATCH" || decoder.Decode(&delta) != nil || delta.Generation != 19 || delta.Phase != session.Preparing || delta.Session == nil {
					t.Fatal("reserva parcial inválida")
				}
				if tc.advance {
					current.Generation++
				}
				if tc.code == 200 {
					current.Generation, current.Phase, current.Session = delta.Generation, delta.Phase, delta.Session
					current.Session.StartedAt = json.RawMessage("12345")
				}
				return reply(tc.code, `{}`), nil
			})
			i := session.Intent{Kind: session.HostWorldKind, ID: "host", Lease: session.Lease{Request: req}}
			state, world, err := reg.InspectHost(t.Context(), i)
			if err != nil || state.Lease.Generation != 18 || !world.Matches(req) {
				t.Fatal(state, world, err)
			}
			if err = reg.ClaimHost(t.Context(), i, state.Version); !errors.Is(err, tc.want) || writes != 1 {
				t.Fatal(err, writes)
			}
			if tc.want == nil {
				state, _, err = reg.InspectHost(t.Context(), i)
				if err != nil || state.Lease.Generation != 19 || state.OperationID != "host" {
					t.Fatal(state, err)
				}
			}
		})
	}
}
