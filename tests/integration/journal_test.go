package integration_test

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/testkit/coordinator"
	"github.com/google/uuid"
)

type files struct {
	local, remote string
	failure       error
	partial       bool
	uploads       int
}

func (f *files) Inspect(i session.Intent) (session.ObjectState, storage.ObjectReference, error) {
	b, err := os.ReadFile(filepath.Join(f.remote, i.Revision.ObjectID))
	if os.IsNotExist(err) {
		return session.ObjectMissing, storage.ObjectReference{}, nil
	}
	if err != nil {
		return "", storage.ObjectReference{}, err
	}
	if int64(len(b)) != i.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != i.Digest {
		return session.ObjectIncomplete, storage.ObjectReference{}, nil
	}
	return session.ObjectVerified, storage.ObjectReference{}, nil
}
func (f *files) Upload(i session.Intent) error {
	if f.failure != nil {
		return f.failure
	}
	b, err := os.ReadFile(filepath.Join(f.local, i.ID))
	if err != nil {
		return err
	}
	f.uploads++
	target := filepath.Join(f.remote, i.Revision.ObjectID)
	if _, err = os.Stat(target); err == nil {
		return session.ErrExists
	}
	if f.partial {
		return errors.Join(os.WriteFile(target, b[:len(b)/2], 0600), session.ErrOffline)
	}
	return os.WriteFile(target, b, 0600)
}
func (f *files) Isolate(i session.Intent) error {
	src := filepath.Join(f.local, i.ID)
	return os.Rename(src, src+".isolated")
}

type remote struct {
	*coordinator.Memory
	lose      bool
	failure   error
	publishes int
}

func (c *remote) Publish(l session.Lease, r session.Revision) error {
	c.publishes++
	if err := c.Memory.Publish(l, r); err != nil {
		return err
	}
	if c.lose {
		return session.ErrUncertain
	}
	return nil
}

func (c *remote) Lookup(k session.Key, w, r string) (session.Revision, bool, error) {
	if c.failure != nil {
		return session.Revision{}, false, c.failure
	}
	return c.Memory.Lookup(k, w, r)
}

const firstObject = "cb473024-54ec-4912-a117-a31ae9a1c709"

type scenario struct {
	a, b   *sqlite.Store
	server minecraft
	c      *remote
	f      *files
	now    time.Time
	pub    session.Intent
	ids    []string
}

func db(t *testing.T, dir string) *sqlite.Store {
	t.Helper()
	s, err := sqlite.Open(dir)
	check(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func save(t *testing.T, s *sqlite.Store, o session.Operation) session.Operation {
	t.Helper()
	next, err := s.Save(o)
	check(t, err)
	return next
}

func scenarioA(t *testing.T) *scenario {
	t.Helper()
	dir := t.TempDir()
	x := &scenario{a: db(t, dir), b: db(t, t.TempDir()), now: time.Unix(100, 0).UTC(), f: &files{local: dir, remote: t.TempDir()}}
	x.c = &remote{Memory: coordinator.New(func() time.Time { return x.now })}
	r := seed(t, x.c.Memory, key)
	start, err := x.a.Begin(session.Intent{ID: "start", Kind: "START", RequestID: "req-start", Lease: session.Lease{Request: r}})
	check(t, err)
	l, err := session.NewInstallation("PC-A", x.c).Start(r, x.server.start)
	check(t, err)
	start.Status = session.Completed
	start.Result = "STARTED"
	save(t, x.a, start)
	for _, id := range []string{"checkpoint1", "checkpoint2"} {
		cp, err := x.a.Begin(session.Intent{ID: id, Kind: "CHECKPOINT", Lease: l})
		check(t, err)
		cp.Status = session.Completed
		cp.Result = id
		save(t, x.a, cp)
	}
	stop, err := x.a.Begin(session.Intent{ID: "stop", Kind: "STOP", RequestID: "req-stop", Lease: l})
	check(t, err)
	stop.Step = "FINAL_SAVE"
	stop.Status = session.Executing
	stop = save(t, x.a, stop)
	l = advance(t, x.c, l, session.Countdown, session.Stopping, session.Uploading)
	data := []byte("mundo descartável")
	x.pub = session.Intent{ID: "pub", Kind: "PUBLISH", Lease: l, Size: int64(len(data)), Digest: fmt.Sprintf("%x", sha256.Sum256(data)), Revision: session.Revision{ID: "second", ObjectID: firstObject, Parent: l.Base, SessionID: l.SessionID}}
	check(t, os.WriteFile(filepath.Join(dir, "pub"), data, 0600))
	invalid := x.pub
	invalid.ID = "checkpoint1"
	if _, err = x.a.ConfirmStop(stop, invalid); err == nil {
		t.Fatal("colisão ignorada")
	}
	before, err := x.a.Get("stop")
	check(t, err)
	if before.Status != session.Executing {
		t.Fatal("parada sem publicação após rollback")
	}
	_, err = x.a.ConfirmStop(stop, x.pub)
	check(t, err)
	return x
}

func (x *scenario) restart(t *testing.T) {
	t.Helper()
	check(t, x.a.Close())
	x.a = db(t, x.f.local)
}

func (x *scenario) resume(manual bool) error {
	p := session.Publisher{Journal: x.a, Remote: x.c, Storage: x.f, Now: func() time.Time { return x.now }, NewObjectID: x.newID}
	return p.Resume("pub", manual)
}

func (x *scenario) newID() string {
	id := uuid.Must(uuid.NewV7()).String()
	x.ids = append(x.ids, id)
	return id
}

func (x *scenario) startB(t *testing.T, expect error) session.Lease {
	t.Helper()
	s := read(t, x.c, key)
	r := request(key)
	r.Generation = s.Generation
	r.UID = "B"
	r.InstallationID = "PC-B"
	r.SessionID = "host-B"
	r.Purpose = session.Host
	r.Base = s.Head.ID
	o, err := x.b.Begin(session.Intent{ID: "startB", Kind: "START", Lease: session.Lease{Request: r}})
	check(t, err)
	var server minecraft
	l, err := session.NewInstallation("PC-B", x.c).Start(r, server.start)
	if err != expect {
		t.Fatalf("início de B: %v, esperado %v", err, expect)
	}
	if err != nil {
		if server.starts != 0 {
			t.Fatal("B iniciou sem reserva")
		}
		o.Status = session.Failed
	} else {
		o.Status = session.Completed
	}
	save(t, x.b, o)
	return l
}

func TestCA213InterruptedUpload(t *testing.T) {
	x := scenarioA(t)
	x.f.failure = session.ErrOffline
	if err := x.resume(false); err != session.ErrOffline {
		t.Fatal(err)
	}
	x.startB(t, session.ErrBusy)
	for n, delay := range []time.Duration{5, 15, 45} {
		x.restart(t)
		o, err := x.a.Get("pub")
		check(t, err)
		if o.Retries != n+1 || o.Status != session.Waiting || !o.Next.Equal(x.now.Add(delay*time.Second)) {
			t.Fatal(o)
		}
		x.now = o.Next.Add(-time.Nanosecond)
		if err = x.resume(true); err != session.ErrBusy {
			t.Fatal(err)
		}
		x.now = o.Next
		if err = x.resume(false); err != session.ErrOffline {
			t.Fatal(err)
		}
	}
	x.restart(t)
	x.f.failure = nil
	x.now = x.now.Add(time.Hour)
	if err := x.resume(false); err != session.ErrTransition {
		t.Fatal(err)
	}
	if x.f.uploads != 0 || read(t, x.c, key).Phase != session.Uploading {
		t.Fatal("reserva ou limite de tentativas violado")
	}
	bound, err := x.a.BindRetry("retry", "pub", x.pub.Lease)
	check(t, err)
	if bound.ID != x.pub.ID || bound.Revision != x.pub.Revision {
		t.Fatal(bound)
	}
	check(t, x.resume(true))
	check(t, x.resume(true))
	if x.server.starts != 1 || x.f.uploads != 1 || x.c.publishes != 1 {
		t.Fatal("efeito repetido")
	}
}

func TestCA211LostConfirmation(t *testing.T) {
	for _, advanceHead := range []bool{false, true} {
		x := scenarioA(t)
		x.c.lose = true
		if err := x.resume(false); err != session.ErrUncertain {
			t.Fatal(err)
		}
		b := x.startB(t, nil)
		if advanceHead {
			b = advance(t, x.c, b, session.Countdown, session.Stopping, session.Uploading)
			check(t, x.c.Memory.Publish(b, session.Revision{ID: "third", Parent: b.Base, SessionID: b.SessionID, ObjectID: "zip3"}))
		}
		before := read(t, x.c, key)
		x.restart(t)
		x.now = x.now.Add(5 * time.Second)
		check(t, x.resume(false))
		if read(t, x.c, key) != before || x.c.publishes != 1 || x.f.uploads != 1 {
			t.Fatal("retomada alterou estado remoto")
		}
		for _, id := range []string{"start", "checkpoint1", "checkpoint2", "stop", "pub"} {
			o, err := x.a.Get(id)
			check(t, err)
			if o.Status != session.Completed || o.Lease.SessionID != x.pub.Lease.SessionID {
				t.Fatal(o)
			}
		}
	}
}

func TestCA211ReuseAndIsolate(t *testing.T) {
	x := scenarioA(t)
	check(t, x.f.Upload(x.pub))
	x.c.failure = session.ErrDenied
	if err := x.resume(false); err != session.ErrDenied {
		t.Fatal(err)
	}
	x.restart(t)
	x.c.failure = nil
	check(t, x.resume(true))
	if x.f.uploads != 1 {
		t.Fatal("reenvio desnecessário")
	}
	x = scenarioA(t)
	l := advance(t, x.c, x.pub.Lease, session.Recovery)
	check(t, x.c.Invalidate(l))
	x.restart(t)
	if err := x.resume(false); err != session.ErrStale {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(x.f.local, "pub.isolated"))
	check(t, err)
	if x.c.publishes != 0 || x.f.uploads != 0 {
		t.Fatal("sessão inválida publicou")
	}
}

// currentPublication simula o contrato sem consulta a revisões anteriores.
type currentPublication struct{ *remote }

func (c currentPublication) Lookup(k session.Key, world, revision string) (session.Revision, bool, error) {
	s, err := c.Read(k, world)
	if err != nil {
		return session.Revision{}, false, err
	}
	if s.Head.ID != revision {
		return session.Revision{}, false, nil
	}
	return s.Head, true, nil
}

func TestLatestPublicationIsolatesUnconfirmedPredecessor(t *testing.T) {
	x := scenarioA(t)
	x.c.lose = true
	check(t, expect(x.resume(false), session.ErrUncertain))
	b := x.startB(t, nil)
	b = advance(t, x.c, b, session.Countdown, session.Stopping, session.Uploading)
	check(t, x.c.Memory.Publish(b, session.Revision{ID: "third", Parent: b.Base, SessionID: b.SessionID, ObjectID: "zip3"}))
	before := read(t, x.c, key)
	original, err := os.ReadFile(filepath.Join(x.f.local, "pub"))
	check(t, err)
	x.restart(t)
	x.now = x.now.Add(5 * time.Second)
	p := session.Publisher{Journal: x.a, Remote: currentPublication{x.c}, Storage: x.f, Now: func() time.Time { return x.now }, NewObjectID: x.newID}
	check(t, expect(p.Resume("pub", false), session.ErrStale))
	op, err := x.a.Get("pub")
	check(t, err)
	kept, err := os.ReadFile(filepath.Join(x.f.local, "pub.isolated"))
	check(t, err)
	if op.Status != session.Blocked || op.Reason != "DIVERGENT" || string(kept) != string(original) || read(t, x.c, key) != before || x.f.uploads != 1 || x.c.publishes != 1 {
		t.Fatal("retomada perdeu dados ou alterou a publicação atual", op)
	}
	x.restart(t)
	p.Journal = x.a
	for _, manual := range []bool{false, true} {
		check(t, expect(p.Resume("pub", manual), session.ErrTransition))
	}
	preserved, err := os.ReadFile(filepath.Join(x.f.local, "pub.isolated"))
	check(t, err)
	saved, err := x.a.Get("pub")
	check(t, err)
	if saved.Version != op.Version || saved.Status != session.Blocked || string(preserved) != string(original) || read(t, x.c, key) != before || x.f.uploads != 1 || x.c.publishes != 1 {
		t.Fatal("reinício reabriu a operação divergente", saved)
	}
}

func TestPublicationRejectsDifferentObject(t *testing.T) {
	x := scenarioA(t)
	wrong := x.pub.Revision
	wrong.ObjectID = "outro-objeto"
	check(t, x.c.Memory.Publish(x.pub.Lease, wrong))
	check(t, expect(x.resume(false), session.ErrStale))
	op, err := x.a.Get("pub")
	check(t, err)
	if op.Status != session.Blocked || op.Reason != "DIVERGENT" || x.f.uploads != 0 || x.c.publishes != 0 {
		t.Fatal("objeto divergente foi confirmado", op)
	}
}
