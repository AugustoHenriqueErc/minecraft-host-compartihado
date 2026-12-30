package integration_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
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
	reauth        atomic.Bool
	starts, stops int
	stopped       session.Lease
}

func (m *match) Authorize(_ context.Context, w supervisor.World) (supervisor.Principal, error) {
	if m.reauth.Load() {
		return supervisor.Principal{}, auth.ErrReauth
	}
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

func (m *match) Stop(l session.Lease, _ string) error {
	m.stops++
	if l.Phase != session.Stopping {
		return session.ErrStale
	}
	m.stopped = l
	return nil
}

func (m *match) Capture(l session.Lease, id string) (session.Capture, error) {
	if l != m.stopped || l.Phase != session.Stopping {
		return session.Capture{}, session.ErrStale
	}
	b := []byte("captura")
	return session.Capture{Size: int64(len(b)), UncompressedSize: int64(len(b)), Digest: fmt.Sprintf("%x", sha256.Sum256(b)), ProfileHash: strings.Repeat("b", 64), DriveAccount: "drive"}, os.WriteFile(filepath.Join(m.local, id), b, 0600)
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
	controller := supervisor.NewController(r.InstallationID, j, m, &busyOnce{remote: m.remote}, m, m, f, time.Now)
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
	m.reauth.Store(true)
	unauthorized, err := c.Submit(ctx, cmd)
	expect(err, "LOGIN_REQUIRED")
	if unauthorized.RequestID == "" {
		t.Fatal("identificador perdido na recusa de autenticação")
	}
	if _, err = j.LookupOperation(unauthorized.RequestID, ""); !errors.Is(err, session.ErrMissing) {
		t.Fatal("pedido registrado sem autenticação", err)
	}
	m.reauth.Store(false)
	cmd.RequestID = unauthorized.RequestID
	rejected, err := c.Submit(ctx, cmd)
	check(t, err)
	if rejected.Status != session.Failed || rejected.Failure == nil || rejected.Failure.Code != "RESERVATION_REJECTED" {
		t.Fatal(rejected)
	}
	cmd.RequestID = ""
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
	before, err := j.LookupOperation(stop.RequestID, "")
	check(t, err)
	m.reauth.Store(true)
	_, err = c.Submit(ctx, cmd)
	expect(err, "LOGIN_REQUIRED")
	_, err = c.Lookup(ctx, w, stop.RequestID, "")
	expect(err, "LOGIN_REQUIRED")
	m.reauth.Store(false)
	found, err := c.Lookup(ctx, w, stop.RequestID, "")
	check(t, err)
	if found != stop {
		t.Fatal("resultado perdido após reautorização", found)
	}
	again, err = c.Submit(ctx, cmd)
	check(t, err)
	if again != stop {
		t.Fatal(again)
	}
	after, err := j.LookupOperation(stop.RequestID, "")
	check(t, err)
	if after.Version != before.Version {
		t.Fatal("reautorização alterou a operação concluída")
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
	controller = supervisor.NewController(r.InstallationID, j, m, m.remote, m, m, f, func() time.Time { return pending.Next })
	_, err = controller.Submit(ctx, supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: pending.Revision.ID})
	if !errors.Is(err, session.ErrBusy) {
		t.Fatal("início permitido durante publicação", err)
	}
	m.denied.Store(true)
	if err = controller.RecoverPublications(ctx); !errors.Is(err, session.ErrDenied) {
		t.Fatal(err)
	}
	unchanged, err := j.Get(pending.ID)
	check(t, err)
	if unchanged.Version != pending.Version {
		t.Fatal("alteração sem autorização")
	}
	m.denied.Store(false)
	// O relógio da nova instância começa pouco antes do prazo persistido.
	origin := time.Now()
	controller = supervisor.NewController(r.InstallationID, j, m, m.remote, m, m, f, func() time.Time { return pending.Next.Add(time.Since(origin) - 50*time.Millisecond) })
	restarted, err := ipc.ListenWithController(run, 8, controller)
	check(t, err)
	defer restarted.Close()
	observer, err := client.Open(run)
	check(t, err)
	defer observer.Close()
	for {
		op, err := observer.Lookup(ctx, w, "", pending.ID)
		check(t, err)
		if op.Status == session.Completed {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(time.Millisecond):
		}
	}
	if time.Since(origin) < 50*time.Millisecond {
		t.Fatal("retomada antecipada")
	}
	check(t, observer.Close())
	check(t, restarted.Close())
	done, err := j.LookupOperation("", pending.ID)
	check(t, err)
	if done.Status != session.Completed || m.starts != 1 || m.stops != 1 || f.uploads != 1 || m.remote.publishes != 1 {
		t.Fatalf("%s, efeitos %d/%d/%d/%d", done.Status, m.starts, m.stops, f.uploads, m.remote.publishes)
	}
}
