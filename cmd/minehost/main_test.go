package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func invoke(t *testing.T, want int, args ...string) (string, string) {
	t.Helper()
	var out, diag bytes.Buffer
	if code := execute(t.Context(), args, &out, &diag); code != want {
		t.Fatalf("saída %d em vez de %d: %s %s", code, want, out.String(), diag.String())
	}
	return out.String(), diag.String()
}

func TestHelpAndValidation(t *testing.T) {
	for _, args := range [][]string{{"help", "status"}, {"status", "--help"}, {"supervisor", "status", "-h"}} {
		out, diag := invoke(t, 0, args...)
		if !strings.Contains(out, "Uso") || !strings.Contains(out, "--dir") || !strings.Contains(out, "Opções") || diag != "" {
			t.Fatal(out, diag)
		}
	}
	for _, args := range [][]string{{"supervisor", "inventado"}, {"supervisor", "status", "extra"}, {"supervisor", "status", "--dir", "relativo"}, {"status", "--dir", t.TempDir(), "--world", "../", "--project", "demo", "--group", "first"}, {"status", "--chave=ficticia"}, {"status", "--dir", t.TempDir()}} {
		out, diag := invoke(t, 2, args...)
		if out != "" || diag == "" || strings.Contains(diag, "ficticia") {
			t.Fatal(out, diag)
		}
	}
}

func TestQueries(t *testing.T) {
	dir := t.TempDir()
	out, diag := invoke(t, 1, "--dir", dir, "supervisor", "status")
	if !strings.Contains(out, "UNKNOWN") || diag == "" {
		t.Fatal(out, diag)
	}
	server, err := ipc.Listen(filepath.Join(dir, "run"), 8)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if err = server.Events.Publish(supervisor.Degraded); err != nil {
		t.Fatal(err)
	}
	out, diag = invoke(t, 0, "supervisor", "status", "--dir", dir)
	if !strings.Contains(out, "DEGRADED") || diag != "" {
		t.Fatal(out, diag)
	}
	const id = "019b5123-4567-7abc-8def-123456789abc"
	const rev = "019b5124-7890-7c12-9123-abcdef123456"
	args := []string{"--dir", dir, "status", "--project", "demo", "--group", "first", "--world", id}
	server.SetCatalog(&supervisor.Catalog{Read: func(_ context.Context, w supervisor.World) (supervisor.WorldInfo, error) {
		if w.Key.ProjectID != "demo" || w.Key.GroupID != "first" || w.WorldID != id {
			return supervisor.WorldInfo{}, session.ErrInvalid
		}
		return supervisor.WorldInfo{Head: rev, Role: session.Operator}, nil
	}})
	out, diag = invoke(t, 0, args...)
	if !strings.Contains(out, rev) || !strings.Contains(out, "OPERATOR") || !strings.Contains(out, "Partida UNKNOWN") || diag != "" {
		t.Fatal(out, diag)
	}
	server.SetCatalog(&supervisor.Catalog{Read: func(context.Context, supervisor.World) (supervisor.WorldInfo, error) {
		return supervisor.WorldInfo{}, session.ErrDenied
	}})
	out, diag = invoke(t, 1, args...)
	if out != "" || !strings.Contains(diag, "OPERATION_DENIED") {
		t.Fatal(out, diag)
	}
}
