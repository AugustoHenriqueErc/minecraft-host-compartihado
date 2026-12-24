package client

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func TestMonitorRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	dir := filepath.Join(t.TempDir(), "run")
	start := func() *ipc.Server {
		s, err := ipc.Listen(dir, 2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	first := start()
	if err := first.Events.Publish(supervisor.Running); err != nil {
		t.Fatal(err)
	}
	var previous Observation
	calls := 0
	err := Monitor(ctx, dir, func(o Observation) {
		calls++
		switch calls {
		case 1:
			if o.State() != "RUNNING" || o.ReceivedAt.IsZero() {
				t.Fatal(o)
			}
			previous = o
			if err := first.Close(); err != nil {
				t.Fatal(err)
			}
		case 2:
			if o.State() != "UNKNOWN" || o.Last != previous.Last || o.ReceivedAt != previous.ReceivedAt {
				t.Fatal(o)
			}
			start()
		case 3:
			if o.State() != "STARTING" || !o.Last.Snapshot || o.Last.Cursor.InstanceID == previous.Last.Cursor.InstanceID {
				t.Fatal(o)
			}
			cancel()
		default:
			t.Fatal("reconexão duplicada")
		}
	})
	if calls != 3 || err != context.Canceled {
		t.Fatal(calls, err)
	}
}

func TestMonitorBackoff(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "absent")
	calls, waits := 0, 0
	err := monitor(t.Context(), dir, func(o Observation) {
		calls++
		if o.State() != "UNKNOWN" || !o.ReceivedAt.IsZero() {
			t.Fatal(o)
		}
	}, func(_ context.Context, limit time.Duration) error {
		if limit != min(250*time.Millisecond<<waits, 8*time.Second) {
			t.Fatal(limit)
		}
		waits++
		if waits == 8 {
			return context.Canceled
		}
		return nil
	})
	if err != context.Canceled || calls != 1 || waits != 8 {
		t.Fatal(calls, waits, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if waitRetry(ctx, time.Second) != context.Canceled {
		t.Fatal("cancelamento ignorado")
	}
}

func TestMonitorAuthorization(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	s, err := ipc.Listen(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	path := filepath.Join(dir, "supervisor.token")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 1
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := 0
	err = Monitor(ctx, dir, func(o Observation) {
		calls++
		if o.Current {
			t.Fatal("credencial recusada habilitou o estado")
		}
	})
	if !errors.Is(err, ErrUnauthorized) || calls != 1 {
		t.Fatal(calls, err)
	}
}
