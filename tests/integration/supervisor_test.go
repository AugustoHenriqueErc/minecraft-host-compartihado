package integration_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/testkit/coordinator"
	"github.com/google/uuid"
)

type busyOnce struct {
	*remote
	rejected bool
}

func (b *busyOnce) Reserve(r session.Request) (session.Lease, error) {
	if !b.rejected {
		b.rejected = true
		return session.Lease{}, session.ErrBusy
	}
	return b.remote.Reserve(r)
}

type match struct {
	r             session.Request
	remote        *remote
	local         string
	denied        atomic.Bool
	starts, stops int
}

func (m *match) Authorize(_ context.Context, w supervisor.World) (supervisor.Principal, error) {
	if m.denied.Load() || w.Key != m.r.Key || w.WorldID != m.r.WorldID {
		return supervisor.Principal{}, session.ErrDenied
	}
	return supervisor.Principal{UID: m.r.UID, InstallationID: m.r.InstallationID, Role: session.Owner}, nil
}

func (m *match) Prepare(_ context.Context, _ supervisor.Principal, cmd supervisor.Command) (session.Lease, error) {
	s, err := m.remote.Read(cmd.Key, cmd.WorldID)
	if err != nil || cmd.SessionID != "" {
		return s.Active, err
	}
	if s.Phase != session.Free {
		return session.Lease{}, session.ErrBusy
	}
	r := m.r
	r.Purpose, r.SessionID, r.Base, r.Generation = session.Host, uuid.NewString(), s.Head.ID, s.Generation
	return session.Lease{Request: r}, nil
}

func (m *match) Start(r session.Request) error {
	m.starts++
	s, err := m.remote.Read(r.Key, r.WorldID)
	if err != nil || s.Active.Request != r || s.Phase != session.Preparing {
		return session.ErrStale
	}
	return nil
}

func (m *match) Stop(l session.Lease, id string) (int64, string, error) {
	m.stops++
	if l.Phase != session.Stopping {
		return 0, "", session.ErrStale
	}
	b := []byte("captura")
	return int64(len(b)), fmt.Sprintf("%x", sha256.Sum256(b)), os.WriteFile(filepath.Join(m.local, id), b, 0600)
}

func TestSupervisorMatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r := request(key)
	r.InstallationID, r.WorldID, r.SessionID = uuid.NewString(), uuid.Must(uuid.NewV7()).String(), uuid.NewString()
	base := uuid.Must(uuid.NewV7()).String()
	memory := coordinator.New(func() time.Time { return time.Unix(100, 0).UTC() })
	check(t, memory.Init(key, r.UID))
	l, err := memory.Reserve(r)
	check(t, err)
	l = advance(t, memory, l, session.Uploading)
	check(t, memory.Publish(l, session.Revision{ID: base, ObjectID: uuid.NewString(), SessionID: l.SessionID}))
	f := &files{local: t.TempDir(), remote: t.TempDir()}
	m := &match{r: r, remote: &remote{Memory: memory, lose: true}, local: f.local}
	dir := t.TempDir()
	j := db(t, dir)
	controller := supervisor.NewController(r.InstallationID, j, m, &busyOnce{remote: m.remote}, m, f)
	run := filepath.Join(t.TempDir(), "run")
	server, err := ipc.ListenWithController(run, 8, controller)
	check(t, err)
	defer server.Close()
	c, err := client.Open(run)
	check(t, err)
	defer c.Close()
	expect := func(err error, code string) {
		t.Helper()
		var failure *client.CommandError
		if !errors.As(err, &failure) || failure.Code != code {
			t.Fatalf("esperado %s, recebido %v", code, err)
		}
	}
	w := supervisor.World{Key: key, WorldID: r.WorldID}
	cmd := supervisor.Command{World: w, BaseRevisionID: base}
	_, err = c.Submit(ctx, cmd)
	expect(err, "NOT_READY")
	check(t, server.Events.Publish(supervisor.Running))
	rejected, err := c.Submit(ctx, cmd)
	check(t, err)
	if rejected.Status != session.Failed || rejected.Failure == nil || rejected.Failure.Code != "RESERVATION_REJECTED" {
		t.Fatal(rejected)
	}
	start, err := c.Submit(ctx, cmd)
	check(t, err)
	if start.Status != session.Completed || start.SessionID == "" {
		t.Fatal(start)
	}
	cmd.RequestID = start.RequestID
	again, err := c.Submit(ctx, cmd)
	check(t, err)
	if again != start {
		t.Fatal(again)
	}
	cmd.BaseRevisionID = uuid.Must(uuid.NewV7()).String()
	_, err = c.Submit(ctx, cmd)
	expect(err, "REQUEST_MISMATCH")
	m.denied.Store(true)
	_, err = c.Lookup(ctx, w, start.RequestID, "")
	expect(err, "OPERATION_DENIED")
	m.denied.Store(false)
	cmd = supervisor.Command{World: w, SessionID: start.SessionID}
	stop, err := c.Submit(ctx, cmd)
	check(t, err)
	if stop.Status != session.Completed || stop.PublicationID == "" {
		t.Fatal(stop)
	}
	cmd.RequestID = stop.RequestID
	again, err = c.Submit(ctx, cmd)
	check(t, err)
	if again != stop {
		t.Fatal(again)
	}
	pub, err := c.Lookup(ctx, w, "", stop.PublicationID)
	check(t, err)
	if pub.Status != session.Waiting {
		t.Fatal(pub)
	}
	check(t, c.Close())
	check(t, server.Close())
	check(t, j.Close())
	j = db(t, dir)
	pending, err := j.LookupOperation("", stop.PublicationID)
	check(t, err)
	publisher := session.Publisher{Journal: j, Remote: m.remote, Storage: f, Now: func() time.Time { return pending.Next }, NewObjectID: uuid.NewString}
	check(t, publisher.Resume(pending.ID, false))
	done, err := j.LookupOperation("", pending.ID)
	check(t, err)
	if done.Status != session.Completed || m.starts != 1 || m.stops != 1 || f.uploads != 1 || m.remote.publishes != 1 {
		t.Fatalf("%s, efeitos %d/%d/%d/%d", done.Status, m.starts, m.stops, f.uploads, m.remote.publishes)
	}
}
