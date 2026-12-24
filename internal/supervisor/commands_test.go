package supervisor_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

type authority struct {
	principal supervisor.Principal
	prepared  int
}

func (a *authority) Authorize(context.Context, supervisor.World) (supervisor.Principal, error) {
	return a.principal, nil
}
func (a *authority) Prepare(_ context.Context, p supervisor.Principal, c supervisor.Command) (session.Lease, error) {
	a.prepared++
	l := session.Lease{Request: session.Request{Key: c.Key, UID: p.UID, InstallationID: p.InstallationID, WorldID: c.WorldID, Name: "Casa", SessionID: uuid.NewString(), Base: c.BaseRevisionID, Generation: 3, Purpose: session.Host}}
	if c.SessionID != "" {
		l.SessionID = c.SessionID
		l.Phase = session.Running
		l.StartedAt = time.Unix(100, 0).UTC()
	}
	return l, nil
}

func TestCommandReplay(t *testing.T) {
	for _, kind := range []string{"START", "STOP"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			ctx := t.Context()
			person := supervisor.Principal{UID: "owner", InstallationID: uuid.NewString(), Role: session.Owner}
			a := &authority{principal: person}
			open := func() *sqlite.Store {
				db, err := sqlite.Open(dir)
				if err != nil {
					t.Fatal(err)
				}
				return db
			}
			db := open()
			defer func() { db.Close() }()
			c := supervisor.NewCommands(db, a)
			cmd := supervisor.Command{World: supervisor.World{Key: session.Key{ProjectID: "demo", GroupID: "grupo"}, WorldID: uuid.Must(uuid.NewV7()).String()}, RequestID: uuid.NewString()}
			if kind == "START" {
				cmd.BaseRevisionID = uuid.Must(uuid.NewV7()).String()
			} else {
				cmd.SessionID = uuid.NewString()
			}
			var wg sync.WaitGroup
			accepted := make(chan string, 8)
			for range 8 {
				wg.Go(func() {
					op, fresh, err := c.Accept(ctx, cmd)
					if err != nil || op.Kind != kind || op.Status != session.Pending {
						t.Errorf("aceite incorreto: %v", err)
					}
					if fresh {
						accepted <- op.ID
					}
				})
			}
			wg.Wait()
			if len(accepted) != 1 || a.prepared != 1 {
				t.Fatal("aceite repetido")
			}
			id := <-accepted
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			db = open()
			c = supervisor.NewCommands(db, a)
			op, err := c.Lookup(ctx, cmd.World, cmd.RequestID, "")
			if err != nil || op.ID != id {
				t.Fatal("pedido perdido", err)
			}
			other := cmd
			other.RequestID = uuid.NewString()
			if _, _, err = c.Accept(ctx, other); err != session.ErrBusy {
				t.Fatal("comando concorrente aceito", err)
			}
			replay, fresh, err := c.Accept(ctx, cmd)
			if err != nil || fresh || replay.ID != id {
				t.Fatal("pendência reenviada", err)
			}
			op.Status = session.Completed
			op, err = db.Save(op)
			if err != nil {
				t.Fatal(err)
			}
			again, fresh, err := c.Accept(ctx, cmd)
			if err != nil || fresh || again.ID != id || again.Status != session.Completed || again.Version != op.Version {
				t.Fatal("operação reaberta", err)
			}
			byID, err := c.Lookup(ctx, cmd.World, "", id)
			if err != nil || byID.ID != id {
				t.Fatal(err)
			}
			changed := cmd
			if kind == "START" {
				changed.BaseRevisionID = uuid.Must(uuid.NewV7()).String()
			} else {
				changed.SessionID = uuid.NewString()
			}
			if _, _, err = c.Accept(ctx, changed); err != supervisor.ErrRequestMismatch {
				t.Fatal("parâmetros divergentes", err)
			}
			deny := func(other supervisor.Command) {
				t.Helper()
				if _, _, err := c.Accept(ctx, other); err != session.ErrDenied {
					t.Fatal("repetição sem autorização", err)
				}
				if _, err := c.Lookup(ctx, other.World, "", id); err != session.ErrDenied {
					t.Fatal("consulta sem autorização", err)
				}
			}
			other = cmd
			other.Key.ProjectID = "outro"
			deny(other)
			other = cmd
			other.Key.GroupID = "outro"
			deny(other)
			other = cmd
			other.WorldID = uuid.Must(uuid.NewV7()).String()
			deny(other)
			a.principal.UID = "outro"
			deny(cmd)
			a.principal = person
			a.principal.InstallationID = uuid.NewString()
			deny(cmd)
			a.principal = person
			a.principal.Role = ""
			deny(cmd)
		})
	}
}
