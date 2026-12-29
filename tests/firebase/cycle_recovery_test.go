//go:build firebase && bootstrap

package firebase_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/firebase"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

type hostTransport struct {
	offline bool
	writes  int
}

func (h *hostTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if h.offline || req.URL.Host != "demo-minehost.firebaseio.com" || req.URL.Path != "/groups/c4-adapter/state.json" {
		return nil, session.ErrOffline
	}
	r := req.Clone(req.Context())
	r.Host, r.URL.Host, r.URL.Scheme = database, database, "http"
	r.URL.RawQuery += "&ns=" + namespace
	res, err := local.Transport.RoundTrip(r)
	if r.Method == "PATCH" {
		h.writes++
		if err == nil && res.StatusCode == 200 {
			res.Body.Close()
			h.offline = true
			return nil, io.ErrUnexpectedEOF
		}
	}
	return res, err
}

type hostEligibility struct{}

func (hostEligibility) CheckHosting(_ context.Context, r session.Request, w session.PublishedWorld) error {
	if !w.Matches(r) {
		return session.ErrBase
	}
	return nil
}

func checkHostAdapter(t *testing.T, owner, host account, world string, free cycleState) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	free.Worlds = map[string]fields{world: free.Worlds[world]}
	fixture := account{token: "owner"}
	fixture.call("PUT", "groups/c4-adapter", fields{"ownerUid": owner.uid, "creationId": "fixture", "members": fields{host.uid: fields{"role": "ADMIN"}}, "state": free}, "").expect(t, 200)
	transport := &hostTransport{}
	original := http.DefaultTransport
	http.DefaultTransport = transport
	defer func() { http.DefaultTransport = original }()
	reg, err := firebase.NewRegistry("demo-minehost", "demo-minehost.firebaseio.com", emulatorOwner{host})
	must(err)
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	must(err)
	defer func() { db.Close() }()
	r := session.Request{Key: session.Key{ProjectID: "demo-minehost", GroupID: "c4-adapter"}, Generation: free.Generation,
		UID: host.uid, WorldID: world, Name: "Casa", Base: free.Worlds[world]["head"].(string), Purpose: session.Host, InstallationID: uuid.NewString(), SessionID: uuid.NewString()}
	h := session.NewHostWorlds(db, reg, hostEligibility{})
	if _, err = h.Reserve(t.Context(), "host", r); !errors.Is(err, session.ErrUncertain) {
		t.Fatal(err)
	}
	must(db.Close())
	db, err = sqlite.Open(dir)
	must(err)
	transport.offline = false
	h = session.NewHostWorlds(db, reg, hostEligibility{})
	lease, err := h.Reserve(t.Context(), "host", r)
	must(err)
	if lease.Generation != free.Generation+1 || lease.SessionID != r.SessionID || lease.Phase != session.Preparing || transport.writes != 1 {
		t.Fatal("adaptador repetiu ou perdeu a reserva", lease, transport.writes)
	}
}

// latestRemote limita a consulta do publicador à evidência atual do emulador.
// A execução remota pelo controlador permanece uma entrega posterior à C4.
type latestRemote struct {
	t       *testing.T
	account account
	path    string
	offline bool
	writes  int
}

func (r *latestRemote) Read(k session.Key, world string) (session.Snapshot, error) {
	if r.offline {
		return session.Snapshot{}, session.ErrOffline
	}
	s, _ := cycleRead(r.t, r.account, r.path)
	record := s.Worlds[world]
	head := record["head"].(string)
	entry := record["history"].(fields)[head].(fields)
	parent, _ := entry["parent"].(string)
	snapshot := session.Snapshot{Generation: s.Generation, Phase: session.Phase(s.Phase), Head: session.Revision{ID: head, Parent: parent, SessionID: entry["sessionId"].(string), ObjectID: entry["object"].(fields)["objectId"].(string)}}
	if s.Session != nil {
		snapshot.Active = cycleLease(k, s)
	}
	return snapshot, nil
}
func (r *latestRemote) Lookup(k session.Key, world, id string) (session.Revision, bool, error) {
	s, err := r.Read(k, world)
	return s.Head, s.Head.ID == id, err
}
func (r *latestRemote) Publish(session.Lease, session.Revision) error {
	r.writes++
	return session.ErrInvalid
}
func cycleLease(k session.Key, s cycleState) session.Lease {
	c := s.Session
	return session.Lease{Request: session.Request{Key: k, WorldID: c["worldId"].(string), Name: c["name"].(string), UID: c["uid"].(string), InstallationID: c["installationId"].(string), SessionID: c["sessionId"].(string), Base: c["baseRevisionId"].(string), Purpose: session.Host, Generation: s.Generation}, Phase: session.Phase(s.Phase), StartedAt: time.UnixMilli(int64(c["startedAt"].(float64))).UTC()}
}

type isolatedCapture struct {
	path    string
	effects int
}

func (f *isolatedCapture) Inspect(session.Intent) (session.ObjectState, storage.ObjectReference, error) {
	f.effects++
	return "", storage.ObjectReference{}, session.ErrInvalid
}
func (f *isolatedCapture) Upload(session.Intent) error  { f.effects++; return session.ErrInvalid }
func (f *isolatedCapture) Isolate(session.Intent) error { return os.Rename(f.path, f.path+".isolated") }

func checkCurrentPublication(t *testing.T, a account, path, world string, upload cycleState, published fields, divergent bool) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	key := session.Key{ProjectID: "demo-minehost", GroupID: "c4"}
	lease := cycleLease(key, upload)
	revision := published["head"].(string)
	entry := published["history"].(fields)[revision].(fields)
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	must(err)
	defer func() { db.Close() }()
	stop, err := db.Begin(session.Intent{ID: "stop", Kind: "STOP", Lease: lease})
	must(err)
	stop.Step, stop.Status = "FINAL_SAVE", session.Executing
	stop, err = db.Save(stop)
	must(err)
	op, err := db.ConfirmStop(stop, session.Intent{ID: "pub", Kind: "PUBLISH", Lease: lease, Size: 20, Digest: entry["sha256"].(string), Revision: session.Revision{ID: revision, Parent: lease.Base, SessionID: lease.SessionID, ObjectID: entry["object"].(fields)["objectId"].(string)}})
	must(err)
	op.Step, op.Status, op.Result = "PUBLISH", session.Executing, "VERIFIED"
	_, err = db.Save(op)
	must(err)
	capture := &isolatedCapture{path: filepath.Join(dir, "capture")}
	const content = "progresso local preservado"
	must(os.WriteFile(capture.path, []byte(content), 0600))
	must(db.Close())
	db, err = sqlite.Open(dir)
	must(err)
	remote := &latestRemote{t: t, account: a, path: path, offline: true}
	now := time.Unix(100, 0)
	publisher := session.Publisher{Journal: db, Remote: remote, Storage: capture, Now: func() time.Time { return now }, NewObjectID: uuid.NewString}
	if err = publisher.Resume("pub", false); !errors.Is(err, session.ErrOffline) {
		t.Fatal(err)
	}
	pending, err := db.Get("pub")
	must(err)
	if pending.Status != session.Waiting || capture.effects != 0 || remote.writes != 0 {
		t.Fatal("falha de consulta repetiu efeitos", pending)
	}
	now = pending.Next
	remote.offline = false
	err = publisher.Resume("pub", false)
	if divergent {
		if !errors.Is(err, session.ErrStale) {
			t.Fatal(err)
		}
		saved, err := db.Get("pub")
		must(err)
		if saved.Status != session.Blocked || saved.Reason != "DIVERGENT" {
			t.Fatal(saved)
		}
		data, err := os.ReadFile(capture.path + ".isolated")
		must(err)
		if string(data) != content {
			t.Fatal("captura perdida")
		}
		must(db.Close())
		db, err = sqlite.Open(dir)
		must(err)
		publisher.Journal = db
		if err = publisher.Resume("pub", true); !errors.Is(err, session.ErrTransition) {
			t.Fatal(err)
		}
	} else {
		must(err)
		saved, err := db.Get("pub")
		must(err)
		if saved.Status != session.Completed || saved.Result != "PUBLISHED" {
			t.Fatal(saved)
		}
	}
	if capture.effects != 0 || remote.writes != 0 {
		t.Fatal("reconciliação repetiu envio ou publicação")
	}
}
