package firebase

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type initialFiles struct {
	*filesystem.Store
	free    int64
	uploads int
	corrupt bool
	revoked bool
}

func (s *initialFiles) DriveSpace(context.Context) (storage.DriveReading, error) {
	return storage.DriveReading{Known: true, Free: s.free, ObservedAt: time.Now()}, nil
}

func (s *initialFiles) Upload(ctx context.Context, id string, source io.Reader, n int64) (storage.ObjectReference, error) {
	s.uploads++
	return s.Store.Upload(ctx, id, source, n)
}

func (s *initialFiles) Complete(ctx context.Context, ref storage.ObjectReference) (storage.ObjectReference, error) {
	if s.revoked {
		return ref, storage.ErrPermission
	}
	got, err := s.Store.Complete(ctx, ref)
	got.FileID = "fixture"
	if s.corrupt {
		got.SHA256 = strings.Repeat("0", 64)
	}
	return got, err
}

func TestInitialPublication(t *testing.T) {
	t.Run("reaproveitar", func(t *testing.T) { testInitialPublication(t, false) })
	t.Run("substituir incompleto", func(t *testing.T) { testInitialPublication(t, true) })
}

const levelContent = "mundo do primeiro host"

func testInitialPublication(t *testing.T, partial bool) (root, stored, content string) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	root = t.TempDir()
	files, err := filesystem.New(root)
	if err != nil {
		t.Fatal(err)
	}
	objects := &initialFiles{Store: files, corrupt: true}
	r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	request := creationRequest()
	stored = initialState
	version := 0
	history := "null"
	const path = "/groups/first/state"
	const rev = "019b5124-7890-7c12-9123-abcdef123456"
	r.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == path+"/worlds/"+request.WorldID+"/history/"+rev+".json" && req.Method == "GET" {
			return reply(200, history), nil
		}
		if req.URL.Path != path+".json" {
			t.Fatal("caminho divergente")
		}
		tag := fmt.Sprintf("etag%d", version)
		if req.Method == "GET" {
			res := reply(200, stored)
			res.Header.Set("ETag", tag)
			return res, nil
		}
		if req.Method != "PUT" || req.Header.Get("If-Match") != tag {
			t.Fatal("escrita sem versão atual")
		}
		var value map[string]any
		if json.NewDecoder(req.Body).Decode(&value) != nil {
			t.Fatal("JSON inválido")
		}
		version++
		if value["generation"] != float64(version) {
			t.Fatal("geração incorreta")
		}
		switch version {
		case 1:
			value["session"].(map[string]any)["startedAt"] = 15000
		case 2:
			if value["phase"] != "UPLOADING" {
				t.Fatal("fase incorreta")
			}
		case 3:
			op, err := db.Get("publication")
			if err != nil || op.Result != "VERIFIED" || op.FileID != "fixture" || objects.corrupt {
				t.Fatal("objeto sem verificação")
			}
			world := value["worlds"].(map[string]any)[request.WorldID].(map[string]any)
			if value["phase"] != "FREE" || value["session"] != nil || world["head"] != rev {
				t.Fatal("publicação parcial")
			}
			entry, _ := json.Marshal(world["history"].(map[string]any)[rev])
			history = string(entry)
		default:
			t.Fatal("escrita duplicada")
		}
		b, _ := json.Marshal(value)
		stored = string(b)
		if version >= 2 {
			return nil, errors.New("resposta perdida")
		}
		return reply(200, stored), nil
	})
	lease, err := session.NewFirstWorlds(db, r, eligibleCreation{}).Reserve(ctx, "start", request)
	if err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	level, err := z.Create("world/level.dat")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = level.Write([]byte(levelContent)); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	content = data.String()
	intent := session.Intent{ID: "publication", FirstID: "start", Kind: session.FirstPublishKind, Lease: lease,
		Revision: session.Revision{ID: rev, ObjectID: "cb473024-54ec-4912-a117-a31ae9a1c709", SessionID: lease.SessionID},
		Size:     int64(len(content)), Digest: fmt.Sprintf("%x", sha256.Sum256([]byte(content))), ProfileHash: strings.Repeat("b", 64), UncompressedSize: int64(len(levelContent))}
	pub := session.NewInitialPublisher(db, r, objects, "drive", time.Now)
	if err = pub.ConfirmStopped(intent); err != nil {
		t.Fatal(err)
	}
	other := intent
	other.ID = "other"
	if err = pub.ConfirmStopped(other); err != session.ErrExists {
		t.Fatal("segunda publicação aceita", err)
	}
	if err = pub.Resume(ctx, intent.ID, nil); err != session.ErrUncertain || version != 2 {
		t.Fatal("transição não preservada", err)
	}
	if err = db.SetQuota("drive", intent.Size, 0); err != nil {
		t.Fatal(err)
	}
	if err = db.SetGroupQuota("drive", lease.Key, intent.Size); err != nil {
		t.Fatal(err)
	}
	wrong := session.NewInitialPublisher(db, r, objects, "other", time.Now)
	if err = wrong.Resume(ctx, intent.ID, strings.NewReader(content)); err != storage.ErrReservation {
		t.Fatal("conta divergente", err)
	}
	objects.free = intent.Size - 1
	if err = pub.Resume(ctx, intent.ID, strings.NewReader(content)); !errors.Is(err, storage.ErrInsufficientSpace) || objects.uploads != 0 {
		t.Fatal("envio sem saldo", err)
	}
	objects.free++
	firstContent := content
	if partial {
		firstContent = content[:4]
	}
	if err = pub.Resume(ctx, intent.ID, strings.NewReader(firstContent)); err != storage.ErrChanged || version != 2 {
		t.Fatal("objeto divergente aceito", err)
	}
	if pending, err := db.PendingReservations("drive"); err != nil || len(pending) != 1 || pending[0].Bytes != intent.Size {
		t.Fatal(pending, err)
	}
	objects.revoked = true
	if err = pub.Resume(ctx, intent.ID, strings.NewReader(content)); !errors.Is(err, storage.ErrPermission) || objects.uploads != 1 || version != 2 || history != "null" {
		t.Fatal("efeito após revogação", err)
	}
	if pending, err := db.PendingReservations("drive"); err != nil || len(pending) != 1 {
		t.Fatal("reserva perdida", pending, err)
	}
	objects.revoked = false
	objects.corrupt = false
	var source io.Reader
	wantPending, wantUploads := 0, 1
	if partial {
		wantPending, wantUploads = 1, 2
		if err = pub.Resume(ctx, intent.ID, strings.NewReader(content)); !errors.Is(err, storage.ErrInsufficientSpace) || objects.uploads != 1 {
			t.Fatal("ignorou a cota do objeto incompleto", err)
		}
		if err = db.SetQuota("drive", 2*intent.Size, 0); err != nil {
			t.Fatal(err)
		}
		if err = db.SetGroupQuota("drive", lease.Key, 2*intent.Size); err != nil {
			t.Fatal(err)
		}
		objects.free = 2 * intent.Size
		source = strings.NewReader(content)
	}
	if err = pub.Resume(ctx, intent.ID, source); err != session.ErrUncertain || version != 3 {
		t.Fatal("resposta incerta não preservada", err)
	}
	if pending, err := db.PendingReservations("drive"); err != nil || len(pending) != wantPending {
		t.Fatal(pending, err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pub = session.NewInitialPublisher(db, r, objects, "drive", time.Now)
	if partial {
		op, err := db.Get(intent.ID)
		if err != nil || len(op.Discarded) != 1 || op.Discarded[0] != intent.Revision.ObjectID || op.Revision != intent.Revision || op.ObjectID == "" || !strings.Contains(history, op.Publication().InitialPath()) || strings.Contains(history, intent.Revision.ObjectID) {
			t.Fatal("substituição divergente", op, history, err)
		}
		if _, err = files.Complete(ctx, storage.ObjectReference{ObjectID: intent.Revision.ObjectID, Path: intent.InitialPath(), Size: int64(len(firstContent)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(firstContent)))}); err != nil {
			t.Fatal("objeto anterior alterado", err)
		}
	}
	original := history
	before, err := db.Get(intent.ID)
	if err != nil {
		t.Fatal(err)
	}
	history = "null"
	if err = pub.Resume(ctx, intent.ID, strings.NewReader(content)); err == nil {
		t.Fatal("ausência da primeira referência foi tratada como confirmação")
	}
	after, err := db.Get(intent.ID)
	if err != nil || after.Version != before.Version || after.Status.Terminal() || version != 3 || objects.uploads != wantUploads {
		t.Fatal("ausência da referência repetiu efeitos ou perdeu a pendência", after, err)
	}
	history = original
	history = strings.Replace(history, "fixture", "different", 1)
	if err = pub.Resume(ctx, intent.ID, nil); err != session.ErrStale {
		t.Fatal("histórico divergente aceito", err)
	}
	history = original
	for range 2 {
		if err = pub.Resume(ctx, intent.ID, nil); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := db.PendingIDs()
	if err != nil || len(ids) != 0 || version != 3 || objects.uploads != wantUploads {
		t.Fatal("efeito duplicado ou diário pendente", ids, err)
	}
	return root, stored, content
}
