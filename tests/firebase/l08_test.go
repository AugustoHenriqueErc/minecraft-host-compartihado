//go:build firebase && bootstrap

package firebase_test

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
	"testing/iotest"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/firebase"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	identity "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

type emulatorOwner struct{ account }

func (a emulatorOwner) IDToken(_ context.Context, who identity.Account, _ string) (string, error) {
	if who.UID != a.uid || who.ProjectID != "demo-minehost" {
		return "", session.ErrDenied
	}
	return a.token, nil
}

// A elegibilidade da máquina é simulada. O publicador ainda confere a cota.
func (emulatorOwner) CheckCreation(context.Context, session.Request) error { return nil }

type cutResponse struct{ writes int }

func (c *cutResponse) RoundTrip(req *http.Request) (*http.Response, error) {
	cliRead := req.Method == "GET" && strings.HasPrefix(req.URL.Path, "/groups/cli/")
	if req.URL.Host != "demo-minehost.firebaseio.com" || (!cliRead && !strings.HasPrefix(req.URL.Path, "/groups/l08/state")) {
		return nil, errors.New("destino inesperado")
	}
	r := req.Clone(req.Context())
	r.Host, r.URL.Host, r.URL.Scheme = database, database, "http"
	r.URL.RawQuery += "&ns=" + namespace
	if r.Method == "PUT" {
		c.writes++
		if c.writes > 3 {
			return nil, errors.New("gravação repetida")
		}
	}
	res, err := local.Transport.RoundTrip(r)
	// Reserva, início do envio e publicação. Descartar só a última resposta aceita.
	if err == nil && r.Method == "PUT" && c.writes == 3 && res.StatusCode == 200 {
		res.Body.Close()
		return nil, io.ErrUnexpectedEOF
	}
	return res, err
}

type localObjects struct{ *filesystem.Store }

func (localObjects) DriveSpace(context.Context) (storage.DriveReading, error) {
	return storage.DriveReading{Known: true, Free: 1 << 30, ObservedAt: time.Now()}, nil
}
func (l localObjects) Complete(ctx context.Context, ref storage.ObjectReference) (storage.ObjectReference, error) {
	verified, err := l.Store.Complete(ctx, ref)
	verified.FileID = "local"
	return verified, err
}

func TestL08Local(t *testing.T) {
	store, err := filesystem.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runL08(t, uuid.Must(uuid.NewV7()).String(), localObjects{store}, store)
}

type l08Store interface {
	session.InitialObjects
	Delete(context.Context, storage.ObjectReference) error
}

type countedUploads struct {
	l08Store
	uploads int
}

func (s *countedUploads) Upload(ctx context.Context, id string, r io.Reader, n int64) (storage.ObjectReference, error) {
	s.uploads++
	return s.l08Store.Upload(ctx, id, r, n)
}

func runL08(t *testing.T, world string, sender l08Store, reader storage.ObjectStore) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	owner := emulatorOwner{login(t, "l08-owner")}
	fixture := account{token: "owner"}
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	fixture.call("PUT", "groups/l08", fields{"ownerUid": owner.uid, "creationId": "init", "state": state{Schema: 1, Phase: "FREE"}}, "").expect(t, 200)
	cut := &cutResponse{}
	// Teste serial. Só o Registry usa o transporte padrão durante o ensaio.
	original := http.DefaultTransport
	http.DefaultTransport = cut
	defer func() { http.DefaultTransport = original }()
	reg, err := firebase.NewRegistry("demo-minehost", "demo-minehost.firebaseio.com", owner)
	must(err)
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	must(err)
	defer func() {
		if db != nil {
			must(db.Close())
		}
	}()
	objects := &countedUploads{l08Store: sender}
	pub := session.NewInitialPublisher(db, reg, objects, "drive", time.Now)
	reopen := func() {
		must(db.Close())
		db, err = sqlite.Open(dir)
		must(err)
		pub = session.NewInitialPublisher(db, reg, objects, "drive", time.Now)
	}
	request := session.Request{Key: session.Key{ProjectID: "demo-minehost", GroupID: "l08"}, UID: owner.uid, WorldID: world, Name: "Ensaio", Purpose: session.Create, InstallationID: uuid.NewString(), SessionID: uuid.NewString()}
	lease, err := session.NewFirstWorlds(db, reg, owner).Reserve(ctx, "start", request)
	must(err)
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	w, err := z.CreateHeader(&zip.FileHeader{Name: "world/level.dat", Method: zip.Store})
	must(err)
	const size = 16 << 20
	_, err = w.Write(make([]byte, size))
	must(err)
	must(z.Close())
	intent := session.Intent{ID: "publication", FirstID: "start", Kind: session.FirstPublishKind, Lease: lease,
		Revision: session.Revision{ID: uuid.Must(uuid.NewV7()).String(), SessionID: lease.SessionID, ObjectID: uuid.NewString()},
		Size:     int64(data.Len()), UncompressedSize: size, Digest: fmt.Sprintf("%x", sha256.Sum256(data.Bytes())), ProfileHash: strings.Repeat("b", 64)}
	must(db.SetQuota("drive", 2*intent.Size, 0))
	must(db.SetGroupQuota("drive", lease.Key, 2*intent.Size))
	must(pub.ConfirmStopped(intent))
	t.Logf("revisão=%s objeto inicial=%s bytes=%d sha256=%s", intent.Revision.ID, intent.Revision.ObjectID, intent.Size, intent.Digest)
	interrupted := io.MultiReader(bytes.NewReader(data.Bytes()[:12<<20]), iotest.ErrReader(io.ErrUnexpectedEOF))
	if err = pub.Resume(ctx, intent.ID, interrupted); !errors.Is(err, io.ErrUnexpectedEOF) || objects.uploads != 1 || cut.writes != 2 {
		t.Fatal("corte não confirmado", err)
	}
	pending, err := db.PendingReservations("drive")
	must(err)
	before := owner.call("GET", "groups/l08/state", nil, "")
	before.expect(t, 200)
	var active struct {
		Phase   string
		Session struct{ SessionID string }
		Worlds  map[string]json.RawMessage
	}
	must(json.Unmarshal(before.body, &active))
	if len(pending) != 1 || pending[0].ObjectID != intent.Revision.ObjectID || active.Phase != "UPLOADING" || active.Session.SessionID != lease.SessionID || len(active.Worlds) != 0 {
		t.Fatal("reserva perdida ou publicação antecipada")
	}
	t.Log("corte: UPLOADING, reserva mantida, sem head, histórico ou checkpoints")
	reopen()
	if err = pub.Resume(ctx, intent.ID, bytes.NewReader(data.Bytes())); !errors.Is(err, session.ErrUncertain) || cut.writes != 3 || objects.uploads != 2 {
		t.Fatal("perda da confirmação não reproduzida", err)
	}
	saved := owner.call("GET", "groups/l08/state", nil, "")
	saved.expect(t, 200)
	op, err := db.Get(intent.ID)
	must(err)
	current := op.Publication()
	var published struct {
		Phase      string
		Generation int
		Session    json.RawMessage
		Worlds     map[string]struct {
			Head        string
			History     map[string]json.RawMessage
			Checkpoints map[string]json.RawMessage
		}
	}
	must(json.Unmarshal(saved.body, &published))
	record := published.Worlds[world]
	if op.Result != "VERIFIED" || published.Phase != "FREE" || published.Generation != 3 || published.Session != nil || len(published.Worlds) != 1 || record.Head != intent.Revision.ID || len(record.History) != 1 || record.History[record.Head] == nil || len(record.Checkpoints) != 0 {
		t.Fatal("estado publicado divergente")
	}
	t.Logf("resposta perdida: FREE, head=%s objeto=%s histórico=1 checkpoints=0", record.Head, current.Revision.ObjectID)
	reopen()
	for range 2 {
		must(pub.Resume(ctx, intent.ID, nil))
	}
	after := owner.call("GET", "groups/l08/state", nil, "")
	after.expect(t, 200)
	ids, err := db.PendingIDs()
	must(err)
	if len(ids) != 0 || after.etag == "" || after.etag != saved.etag || cut.writes != 3 || objects.uploads != 2 {
		t.Fatal("efeito duplicado ou diário pendente")
	}
	ref := storage.ObjectReference{ObjectID: current.Revision.ObjectID, FileID: op.FileID, Path: current.InitialPath(), Size: intent.Size, UncompressedSize: size, SHA256: intent.Digest}
	pending, err = db.PendingReservations("drive")
	must(err)
	if current.Revision.ObjectID == intent.Revision.ObjectID {
		if len(pending) != 0 || len(op.Discarded) != 0 {
			t.Fatal("reserva de bytes não conciliada")
		}
	} else if len(pending) != 1 || pending[0].ObjectID != intent.Revision.ObjectID || len(op.Discarded) != 1 || op.Discarded[0] != intent.Revision.ObjectID {
		t.Fatal("objeto parcial sem reserva")
	} else {
		t.Log("objeto parcial preservado com reserva de bytes")
	}
	download, err := reader.Read(ctx, ref)
	must(err)
	hash := sha256.New()
	n, err := io.Copy(hash, download)
	must(errors.Join(err, download.Close()))
	if n != intent.Size || fmt.Sprintf("%x", hash.Sum(nil)) != intent.Digest {
		t.Fatal("leitura divergente")
	}
	must(sender.Delete(ctx, ref))
	t.Log("retomada: ETag preservada, sem escrita adicional, leitura e limpeza confirmadas")
}
