package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/testkit/coordinator"
	"github.com/google/uuid"
)

func TestAcknowledgeIsolation(t *testing.T) {
	ctx := t.Context()
	r := request(key)
	r.InstallationID, r.WorldID, r.SessionID = uuid.NewString(), uuid.Must(uuid.NewV7()).String(), uuid.NewString()
	base := uuid.Must(uuid.NewV7()).String()
	memory := coordinator.New(time.Now)
	check(t, memory.Init(key, r.UID))
	l, err := memory.Reserve(r)
	check(t, err)
	l = advance(t, memory, l, session.Uploading)
	check(t, memory.Publish(l, session.Revision{ID: base, ObjectID: uuid.NewString(), SessionID: l.SessionID}))
	f := &files{local: t.TempDir(), remote: t.TempDir()}
	m := &match{r: r, remote: &remote{Memory: memory, lose: true}, local: f.local}
	dir := t.TempDir()
	j := db(t, dir)
	now := time.Now()
	remote := currentPublication{m.remote}
	c := supervisor.NewController(r.InstallationID, j, m, remote, m, m, f, func() time.Time { return now })
	w := supervisor.World{Key: key, WorldID: r.WorldID}
	start, err := c.Submit(ctx, supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: base})
	check(t, err)
	stopID := uuid.NewString()
	_, err = c.Submit(ctx, supervisor.Command{World: w, RequestID: stopID, SessionID: start.Lease.SessionID})
	check(t, expect(err, session.ErrUncertain))
	stop, err := c.Lookup(ctx, w, stopID, "")
	check(t, err)
	id := stop.PublicationID
	op, err := j.Get(id)
	check(t, err)
	_, err = c.AcknowledgeIsolation(ctx, w, id, true)
	check(t, expect(err, session.ErrTransition))

	// Outro host avança o mundo e mantém uma nova sessão ativa.
	b := r
	b.Purpose, b.InstallationID, b.SessionID = session.Host, uuid.NewString(), uuid.NewString()
	s, err := memory.Read(key, r.WorldID)
	check(t, err)
	b.Base, b.Generation = s.Head.ID, s.Generation
	l, err = memory.Reserve(b)
	check(t, err)
	l = advance(t, memory, l, session.Running, session.Countdown, session.Stopping, session.Uploading)
	latest := uuid.Must(uuid.NewV7()).String()
	check(t, memory.Publish(l, session.Revision{ID: latest, Parent: l.Base, SessionID: l.SessionID, ObjectID: uuid.NewString()}))
	s, err = memory.Read(key, r.WorldID)
	check(t, err)
	b.Base, b.Generation, b.SessionID = s.Head.ID, s.Generation, uuid.NewString()
	l, err = memory.Reserve(b)
	check(t, err)
	before, err := memory.Read(key, r.WorldID)
	check(t, err)
	now = op.Next
	check(t, expect(c.RecoverPublications(ctx), session.ErrStale))
	blocked, err := j.Get(id)
	check(t, err)
	original, err := os.ReadFile(filepath.Join(f.local, id+".isolated"))
	check(t, err)

	_, err = c.AcknowledgeIsolation(ctx, w, id, false)
	check(t, expect(err, session.ErrInvalid))
	m.denied.Store(true)
	_, err = c.AcknowledgeIsolation(ctx, w, id, true)
	check(t, expect(err, session.ErrDenied))
	m.denied.Store(false)
	for _, field := range []*string{&m.r.UID, &m.r.InstallationID} {
		old := *field
		*field = uuid.NewString()
		_, err = c.AcknowledgeIsolation(ctx, w, id, true)
		check(t, expect(err, session.ErrDenied))
		*field = old
	}
	for _, field := range []*string{&w.Key.ProjectID, &w.Key.GroupID, &w.WorldID} {
		old := *field
		*field = uuid.Must(uuid.NewV7()).String()
		_, err = c.AcknowledgeIsolation(ctx, w, id, true)
		check(t, expect(err, session.ErrDenied))
		*field = old
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = c.AcknowledgeIsolation(cancelled, w, id, true)
	check(t, expect(err, context.Canceled))
	unchanged, err := j.Get(id)
	check(t, err)
	if unchanged.Version != blocked.Version {
		t.Fatal("recusa alterou o diário")
	}
	run := filepath.Join(t.TempDir(), "run")
	server, err := ipc.ListenWithController(run, 8, c)
	check(t, err)
	defer server.Close()
	api, err := client.Open(run)
	check(t, err)
	defer api.Close()
	check(t, server.Events.Publish(supervisor.Degraded))
	receipt, err := api.AcknowledgeIsolation(ctx, w, id, true)
	check(t, err)
	if receipt.Status != session.Failed || receipt.Failure == nil || receipt.Failure.Code != "ISOLATION_ACKNOWLEDGED" {
		t.Fatal(receipt)
	}
	saved, err := j.Get(id)
	check(t, err)
	m.denied.Store(true)
	_, err = c.AcknowledgeIsolation(ctx, w, id, true)
	check(t, expect(err, session.ErrDenied))
	m.denied.Store(false)
	_, err = api.AcknowledgeIsolation(ctx, w, id, true)
	check(t, err)
	again, err := j.Get(id)
	check(t, err)
	after, err := memory.Read(key, r.WorldID)
	check(t, err)
	kept, err := os.ReadFile(filepath.Join(f.local, id+".isolated"))
	check(t, err)
	ids, err := j.PendingIDs()
	check(t, err)
	if saved.Version != again.Version || len(ids) != 0 || string(kept) != string(original) || after != before || f.uploads != 1 || m.remote.publishes != 1 {
		t.Fatal("reconhecimento repetiu efeitos ou alterou dados", saved, again, ids)
	}
	check(t, expect(saved.Resume(now, true), session.ErrTransition))
	// A instância anterior também pode iniciar novamente após a liberação por B.
	l = advance(t, memory, l, session.Running, session.Countdown, session.Stopping, session.Uploading)
	latest = uuid.Must(uuid.NewV7()).String()
	check(t, memory.Publish(l, session.Revision{ID: latest, Parent: l.Base, SessionID: l.SessionID, ObjectID: uuid.NewString()}))
	next, err := c.Submit(ctx, supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: latest})
	check(t, err)
	if next.Status != session.Completed || m.starts != 2 {
		t.Fatal("instalação continuou bloqueada", next)
	}
	// Repetir o reconhecimento antigo não remove o vínculo da nova partida.
	_, err = c.AcknowledgeIsolation(ctx, w, id, true)
	check(t, err)
	check(t, api.Close())
	check(t, server.Close())
	check(t, j.Close())
	j = db(t, dir)
	c = supervisor.NewController(r.InstallationID, j, m, remote, m, m, f, time.Now)
	_, err = c.AcknowledgeIsolation(ctx, w, id, true)
	check(t, err)
	again, err = j.Get(id)
	check(t, err)
	if again.Version != saved.Version || again.Result != "ISOLATION_ACKNOWLEDGED" {
		t.Fatal("reinício reabriu o diário", again)
	}
}
