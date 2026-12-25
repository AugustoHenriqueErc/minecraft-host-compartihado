package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func invoke(t *testing.T, want int, args ...string) (string, string) {
	t.Helper()
	var out, diag bytes.Buffer
	if code := execute(t.Context(), args, strings.NewReader(""), &out, &diag); code != want {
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
	for _, args := range [][]string{{"group", "list", "extra", "--dir", t.TempDir()}, {"world", "list", "--world", "extra", "--dir", t.TempDir()}, {"supervisor", "inventado"}, {"supervisor", "status", "extra"}, {"supervisor", "status", "--dir", "relativo"}, {"status", "--dir", t.TempDir(), "--world", "../", "--project", "demo", "--group", "first"}, {"status", "--chave=ficticia"}, {"status", "--project", "demo", "--dir", t.TempDir()}, {"group", "select", "../", "--dir", t.TempDir()}, {"world", "select", "invalido", "--dir", t.TempDir()}, {"world", "select"}} {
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
	server.SetCatalog(supervisor.NewCatalog(auth.Account{ProjectID: "demo"}, nil, fakeCatalog{}))
	out, diag = invoke(t, 0, args...)
	if !strings.Contains(out, rev) || !strings.Contains(out, "OPERATOR") || !strings.Contains(out, "Partida UNKNOWN") || diag != "" {
		t.Fatal(out, diag)
	}
	server.SetCatalog(supervisor.NewCatalog(auth.Account{ProjectID: "demo"}, nil, fakeCatalog{denied: true}))
	out, diag = invoke(t, 1, args...)
	if out != "" || !strings.Contains(diag, "OPERATION_DENIED") {
		t.Fatal(out, diag)
	}
}

func TestSelectContext(t *testing.T) {
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server, err := ipc.Listen(filepath.Join(dir, "run"), 8)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetCatalog(supervisor.NewCatalog(auth.Account{ProjectID: "demo", UID: "user"}, db, fakeCatalog{}))
	run := func(code int, want string, args ...string) {
		t.Helper()
		out, diag := invoke(t, code, append([]string{"--dir", dir}, args...)...)
		if !strings.Contains(out+diag, want) {
			t.Fatal(out, diag)
		}
	}
	const id = "019b5123-4567-7abc-8def-123456789abc"
	run(0, "Nenhum grupo", "group", "list")
	run(1, "NO_SELECTION", "world", "list")
	run(1, "NO_SELECTION", "status")
	run(0, "Grupo first", "group", "select", "first")
	run(1, "NO_WORLD", "status")
	run(0, "Casa", "world", "list")
	run(1, "NO_WORLD", "status")
	run(0, id, "world", "select", id)
	run(0, "Grupo first", "status")
	run(1, "OPERATION_DENIED", "group", "select", "denied")
	run(0, "Grupo other", "status", "--group", "other", "--project", "demo", "--world", id)
	run(0, "Grupo first", "status")
	run(0, "Grupo second", "group", "select", "second")
	out, diag := invoke(t, 0, "group", "list", "--dir", dir)
	if !strings.Contains(out, "first") || !strings.Contains(out, "second") || !strings.Contains(out, "OPERATOR") || strings.Contains(out, "denied") || diag != "" {
		t.Fatal(out, diag)
	}
	run(1, "NO_WORLD", "status")
}

type fakeCatalog struct{ denied bool }

func (f fakeCatalog) Role(_ context.Context, _ auth.Account, k session.Key) (session.Role, error) {
	if f.denied || k.GroupID == "denied" {
		return "", session.ErrDenied
	}
	return session.Operator, nil
}
func (f fakeCatalog) World(_ context.Context, a auth.Account, w supervisor.World) (supervisor.WorldInfo, error) {
	if w.Key.ProjectID != a.ProjectID || w.WorldID != "019b5123-4567-7abc-8def-123456789abc" {
		return supervisor.WorldInfo{}, session.ErrInvalid
	}
	role, err := f.Role(context.Background(), a, w.Key)
	return supervisor.WorldInfo{Role: role, Head: "019b5124-7890-7c12-9123-abcdef123456"}, err
}
func (fakeCatalog) Worlds(context.Context, auth.Account, session.Key) ([]supervisor.WorldSummary, error) {
	return []supervisor.WorldSummary{{Name: "Casa", ID: "019b5123-4567-7abc-8def-123456789abc", Head: "019b5124-7890-7c12-9123-abcdef123456"}}, nil
}
