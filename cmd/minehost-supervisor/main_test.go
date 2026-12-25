package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func TestSupervisor(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mh")
	channel := filepath.Join(dir, "run")
	for _, want := range []supervisor.State{supervisor.Degraded, supervisor.Recovering} {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- run(ctx, dir, io.Discard, loginOptions{}) }()
		err := client.Monitor(ctx, channel, func(o client.Observation) {
			if o.Current && o.Last.State == want {
				cancel()
			}
		})
		if runErr := <-done; runErr != nil || err != context.Canceled {
			t.Fatal(runErr, err)
		}
		if _, err = os.Stat(channel); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("canal não removido")
		}
		db, err := sqlite.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		if want == supervisor.Degraded {
			_, err = db.Begin(session.Intent{ID: "op", Kind: "STOP", Lease: session.Lease{Request: session.Request{Key: session.Key{ProjectID: "demo", GroupID: "group"}, InstallationID: "pc", UID: "user", WorldID: "world", SessionID: "session"}}})
		} else {
			op, getErr := db.Get("op")
			if getErr != nil || op.Status != session.Pending || op.Version != 1 {
				t.Fatal("pendência alterada", getErr)
			}
		}
		if err = errors.Join(err, db.Close()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSupervisorPreservesExistingInstance(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mh")
	if err := ipc.EnsurePrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	s, err := ipc.Listen(filepath.Join(dir, "run"), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err = run(ctx, dir, io.Discard, loginOptions{}); !errors.Is(err, os.ErrExist) {
		t.Fatal("segunda instância aceita", err)
	}
	if _, err = os.Stat(filepath.Join(dir, "minehost.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("diário aberto antes da exclusividade")
	}
}
