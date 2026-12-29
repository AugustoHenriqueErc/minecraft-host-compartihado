package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

func TestMatchCommandValidation(t *testing.T) {
	world, base := uuid.Must(uuid.NewV7()).String(), uuid.Must(uuid.NewV7()).String()
	flags := []string{"--dir", t.TempDir(), "--project", "demo", "--group", "first", "--world", world}
	for _, args := range [][]string{
		{"start"}, {"start", "--base", "invalid"}, {"start", "--base", base, "--request-id", "../secret"},
		{"start", "--base", base, "--request-id", ""}, {"start", "extra", "--base", base},
		{"stop"}, {"stop", world}, {"stop", "../secret"}, {"operation", "../secret"}, {"operation", "id", "extra"},
	} {
		out, diag := invoke(t, 2, append(args, flags...)...)
		if out != "" || diag == "" || strings.Contains(diag, "secret") {
			t.Fatal(out, diag)
		}
	}
	for _, args := range [][]string{{"start", "--base", base, "--dir", t.TempDir()}, {"stop", uuid.NewString(), "--dir", t.TempDir()}, {"operation", "id", "--dir", t.TempDir()}} {
		invoke(t, 2, args...)
	}
	for _, name := range []string{"start", "stop", "operation"} {
		out, diag := invoke(t, 0, name, "--help")
		if !strings.Contains(out, "--project ID --group ID --world ID") || diag != "" {
			t.Fatal(out, diag)
		}
	}
}

func TestMatchCommandsUnavailable(t *testing.T) {
	dir := t.TempDir()
	server, err := ipc.Listen(filepath.Join(dir, "run"), 8)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if err = server.Events.Publish(supervisor.Degraded); err != nil {
		t.Fatal(err)
	}
	flags := []string{"--dir", dir, "--project", "demo", "--group", "first", "--world", uuid.Must(uuid.NewV7()).String()}
	request := uuid.NewString()
	out, diag := invoke(t, 1, append([]string{"start", "--base", uuid.Must(uuid.NewV7()).String(), "--request-id", request}, flags...)...)
	if !strings.Contains(out, "Solicitação "+request) || !strings.Contains(diag, "NOT_READY") || !strings.Contains(out, "antes de repetir") {
		t.Fatal(out, diag)
	}
	out, diag = invoke(t, 1, append([]string{"operation", request, "--request"}, flags...)...)
	if out != "" || !strings.Contains(diag, "NOT_READY") {
		t.Fatal(out, diag)
	}
}
