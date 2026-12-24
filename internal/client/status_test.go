package client

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func TestLocalStatus(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	dir := filepath.Join(t.TempDir(), "run")
	open := func() (*ipc.Server, *Client) {
		s, err := ipc.Listen(dir, 2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := s.Close(); err != nil {
				t.Error(err)
			}
		})
		c, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return s, c
	}
	s, c := open()
	initial, err := c.Status(ctx)
	if err != nil || initial != s.Events.Status() {
		t.Fatal(initial, err)
	}
	for _, state := range []supervisor.State{supervisor.Recovering, supervisor.Running} {
		if err = s.Events.Publish(state); err != nil {
			t.Fatal(err)
		}
	}
	end := errors.New("fim")
	var updates []supervisor.Update
	err = c.Watch(ctx, initial.Cursor, func(u supervisor.Update) error {
		updates = append(updates, u)
		if u.Latest == u.Cursor.Sequence {
			return end
		}
		return nil
	})
	if err != end || len(updates) != 2 || updates[0].Snapshot || updates[0].State != supervisor.Recovering || updates[1].Snapshot || updates[1].State != supervisor.Running {
		t.Fatal(updates, err)
	}
	if err = s.Events.Publish(supervisor.Degraded); err != nil {
		t.Fatal(err)
	}
	snapshot := func() {
		t.Helper()
		err := c.Watch(ctx, initial.Cursor, func(u supervisor.Update) error {
			if u != s.Events.Status() {
				t.Fatal(u)
			}
			return end
		})
		if err != end {
			t.Fatal(err)
		}
	}
	snapshot()
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, c = open()
	snapshot()
	watch, stop := context.WithCancel(ctx)
	defer stop()
	err = c.Watch(watch, supervisor.Cursor{}, func(supervisor.Update) error { stop(); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = c.Status(ctx); err != nil {
		t.Fatal(err)
	}
}

// O processo filho só recebe o caminho de execução. A credencial fica no arquivo.
func TestStatusAcrossProcesses(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if dir := os.Getenv("MINEHOST_TEST_IPC_DIR"); dir != "" {
		c, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		u, err := c.Status(ctx)
		if err != nil || u.State != supervisor.Running || u.Cursor.Sequence != 1 {
			t.Fatal("consulta entre processos falhou", err)
		}
		end := errors.New("estado recebido")
		err = c.Watch(ctx, supervisor.Cursor{}, func(initial supervisor.Update) error {
			if initial != u {
				t.Fatal("estado inicial divergente")
			}
			return end
		})
		if err != end {
			t.Fatal(err)
		}
		return
	}
	dir := filepath.Join(t.TempDir(), "run")
	s, err := ipc.Listen(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Events.Publish(supervisor.Running); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestStatusAcrossProcesses$")
	cmd.Env = append(os.Environ(), "MINEHOST_TEST_IPC_DIR="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cliente separado: %v, %s", err, out)
	}
}
