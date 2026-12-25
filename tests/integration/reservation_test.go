package integration_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/testkit/coordinator"
)

var key = session.Key{ProjectID: "project", GroupID: "group"}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func request(k session.Key) session.Request {
	return session.Request{Key: k, WorldID: "world", Name: "Casa", UID: "A", InstallationID: "PC-A", SessionID: "init", Purpose: session.Create}
}

func advance(t *testing.T, c session.Coordinator, l session.Lease, phases ...session.Phase) session.Lease {
	t.Helper()
	for _, p := range phases {
		next, err := c.Advance(l, p)
		check(t, err)
		l = next
	}
	return l
}

func read(t *testing.T, c session.Coordinator, k session.Key) session.Snapshot {
	t.Helper()
	s, err := c.Read(k, "world")
	check(t, err)
	return s
}

func seed(t *testing.T, c *coordinator.Memory, k session.Key) session.Request {
	t.Helper()
	check(t, c.Init(k, "A"))
	check(t, c.AddMember(k, "B", session.Operator))
	r := request(k)
	l, err := c.Reserve(r)
	check(t, err)
	l = advance(t, c, l, session.Uploading)
	check(t, c.Publish(l, session.Revision{ID: "first", ObjectID: "zip", SessionID: l.SessionID}))
	s := read(t, c, k)
	if s.Generation != 3 || s.Phase != session.Free || s.Head.ID != "first" {
		t.Fatal(s)
	}
	r.Generation = s.Generation
	r.Base = s.Head.ID
	r.Purpose = session.Host
	r.SessionID = "host-A"
	return r
}

// racePair sincroniza o início e coleta os dois resultados antes de conferir o estado.
func racePair(run func(int) error) [2]error {
	var ready, done sync.WaitGroup
	var results [2]error
	gate := make(chan struct{})
	ready.Add(2)
	done.Add(2)
	for n := range 2 {
		go func() { defer done.Done(); ready.Done(); <-gate; results[n] = run(n) }()
	}
	ready.Wait()
	close(gate)
	done.Wait()
	return results
}

type minecraft struct{ starts int }

func (m *minecraft) start() error { m.starts++; return nil }

func TestCA02ExclusiveStart(t *testing.T) {
	for round := range 100 {
		c := coordinator.New(time.Now)
		r := seed(t, c, key)
		hosts := [2]*session.Installation{session.NewInstallation("PC-A", c), session.NewInstallation("PC-B", c)}
		var servers [2]minecraft
		results := racePair(func(n int) error {
			req := r
			if n == 1 {
				req.UID = "B"
				req.SessionID = "host-B"
			}
			_, err := hosts[n].Start(req, servers[n].start)
			return err
		})
		winner := 0
		if results[0] != nil {
			winner = 1
		}
		s := read(t, c, key)
		if results[winner] != nil || !errors.Is(results[1-winner], session.ErrBusy) || servers[winner].starts != 1 || servers[1-winner].starts != 0 || s.Phase != session.Running || s.Generation != 5 || s.Active.UID != [2]string{"A", "B"}[winner] || s.Head.ID != "first" {
			t.Fatalf("rodada %d: %v %+v %+v", round, results, servers, s)
		}
	}
}

func TestInstallationRejectsSecondGroup(t *testing.T) {
	for _, other := range []session.Key{
		{ProjectID: "other", GroupID: key.GroupID},
		{ProjectID: key.ProjectID, GroupID: "other"},
	} {
		c := coordinator.New(time.Now)
		requests := [2]session.Request{seed(t, c, key), seed(t, c, other)}
		requests[1].SessionID = "host-other"
		host := session.NewInstallation("pc", c)
		var server minecraft
		results := racePair(func(n int) error { _, err := host.Start(requests[n], server.start); return err })
		winner := 0
		if results[0] != nil {
			winner = 1
		}
		if server.starts != 1 || results[winner] != nil || results[1-winner] != session.ErrBusy {
			t.Fatal(other, results, server)
		}
		active := read(t, c, requests[winner].Key)
		idle := read(t, c, requests[1-winner].Key)
		if active.Phase != session.Running || active.Active.SessionID != requests[winner].SessionID || idle.Phase != session.Free || idle.Generation != 3 || idle.Head.ID != "first" {
			t.Fatal(active, idle)
		}
	}
}

func TestCA13ConcurrentInit(t *testing.T) {
	c := coordinator.New(time.Now)
	results := racePair(func(n int) error { return c.Init(key, []string{"A", "B"}[n]) })
	if !((results[0] == nil && results[1] == session.ErrExists) || (results[1] == nil && results[0] == session.ErrExists)) {
		t.Fatal(results)
	}
	s := read(t, c, key)
	if s.Generation != 0 || s.Phase != session.Free {
		t.Fatal(s)
	}
	c = coordinator.New(time.Now)
	r := seed(t, c, key)
	before := read(t, c, key)
	if c.Init(key, "B") != session.ErrExists || read(t, c, key) != before {
		t.Fatal("init sobrescreveu o grupo")
	}
	r.Purpose = session.Create
	r.Base = ""
	if _, err := c.Reserve(r); err != session.ErrExists {
		t.Fatal(err)
	}
	r.WorldID = "other"
	if _, err := c.Reserve(r); err != session.ErrExists {
		t.Fatal(err)
	}
	r.UID = "B"
	r.Name = "Novo"
	if _, err := c.Reserve(r); err != session.ErrDenied {
		t.Fatal(err)
	}
}

func TestCA07RejectInvalidatedPublisher(t *testing.T) {
	c := coordinator.New(time.Now)
	r := seed(t, c, key)
	l, err := c.Reserve(r)
	check(t, err)
	old := advance(t, c, l, session.Running, session.Countdown, session.Stopping, session.Uploading)
	rev := session.Revision{ID: "second", ObjectID: "new-zip", SessionID: old.SessionID, Parent: old.Base}
	bad := rev
	bad.Parent = "different"
	if c.Publish(old, bad) != session.ErrBase {
		t.Fatal("aceitou base divergente")
	}
	recovery := advance(t, c, old, session.Recovery)
	check(t, c.Invalidate(recovery))
	if _, err := c.Reserve(r); err != session.ErrStale {
		t.Fatal(err)
	}
	r.Generation = read(t, c, key).Generation
	r.UID = "B"
	r.InstallationID = "PC-B"
	r.SessionID = "host-B"
	_, err = c.Reserve(r)
	check(t, err)
	before := read(t, c, key)
	if c.Publish(old, rev) != session.ErrStale || read(t, c, key) != before || before.Head.ID != "first" {
		t.Fatal("publicação antiga alterou a sessão nova")
	}
}

type lostReply struct{ session.Coordinator }

func (c lostReply) Reserve(r session.Request) (session.Lease, error) {
	if _, err := c.Coordinator.Reserve(r); err != nil {
		return session.Lease{}, err
	}
	return session.Lease{}, session.ErrUncertain
}

func TestLostReservationReplyBlocksLocalStart(t *testing.T) {
	c := coordinator.New(time.Now)
	r := seed(t, c, key)
	other := seed(t, c, session.Key{ProjectID: "project", GroupID: "other"})
	host := session.NewInstallation("PC-A", lostReply{c})
	var server minecraft
	if _, err := host.Start(r, server.start); err != session.ErrUncertain {
		t.Fatal(err)
	}
	if err := host.Reconcile(); err != session.ErrBusy {
		t.Fatal(err)
	}
	if _, err := host.Start(other, server.start); err != session.ErrBusy {
		t.Fatal(err)
	}
	if server.starts != 0 || read(t, c, key).Phase != session.Preparing || read(t, c, other.Key).Phase != session.Free {
		t.Fatal("início sem confirmação")
	}
}

func TestPublishedSessionAllowsNextStart(t *testing.T) {
	c := coordinator.New(time.Now)
	r := seed(t, c, key)
	host := session.NewInstallation("PC-A", c)
	var server minecraft
	l, err := host.Start(r, server.start)
	check(t, err)
	l = advance(t, c, l, session.Countdown, session.Stopping, session.Uploading)
	rev := session.Revision{ID: "second", ObjectID: "new-zip", SessionID: l.SessionID, Parent: l.Base}
	check(t, c.Publish(l, rev))
	check(t, host.Reconcile())
	s := read(t, c, key)
	if s.Head != rev || s.Phase != session.Free || s.Generation != l.Generation+1 {
		t.Fatal(s)
	}
	r.Generation = s.Generation
	r.SessionID = "new"
	if _, err := host.Start(r, server.start); err != session.ErrBase {
		t.Fatal(err)
	}
	r.Base = s.Head.ID
	_, err = host.Start(r, server.start)
	check(t, err)
	if server.starts != 2 {
		t.Fatal(server)
	}
}
