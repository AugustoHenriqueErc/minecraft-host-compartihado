package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type invitations struct {
	group.InvitationStore
	decisions atomic.Int32
	reads     atomic.Int32
}

func (i *invitations) InvitationsFor(context.Context, group.Command, string) (map[string]group.Invitation, error) {
	i.reads.Add(1)
	return map[string]group.Invitation{"id": {Email: "guest@example.invalid", IssuedAt: 1000}}, nil
}
func (i *invitations) FindInvitation(context.Context, group.Command, string) (*group.Invitation, error) {
	return &group.Invitation{Email: "guest@example.invalid", IssuedAt: 1000}, nil
}
func (i *invitations) Decide(_ context.Context, _ group.Command, _ string, d group.Decision) error {
	if d.Action == "ACCEPT" {
		i.decisions.Add(1)
	} else if d.Action == "DECLINE" {
		i.decisions.Add(-1)
	}
	return nil
}

func TestSetup(t *testing.T) {
	for _, tc := range []struct {
		input, expected string
		code            int
		writes          int32
	}{
		{"minehost://group/demo/abc?token=privado\n", "Link inválido", 2, 0},
		{"minehost://group/demo/abc\n\n", "Consulta cancelada", 0, 0},
		{"minehost://group/demo/abc\nconsultar\n", "Decisão cancelada", 0, 0},
		{"minehost://group/demo/abc\nconsultar\naceitar\n", "Aceite confirmado", 0, 1},
		{"minehost://group/demo/abc\nconsultar\nrecusar\n", "Recusa confirmada", 0, -1},
	} {
		t.Run(tc.expected, func(t *testing.T) {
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
			remote := &invitations{}
			svc := supervisor.NewInvites(auth.Account{ProjectID: "demo", UID: "guest"}, "pc", func(context.Context) (string, error) { return "guest@example.invalid", nil }, remote, db)
			server.SetCatalog(&supervisor.Catalog{Invites: svc})
			var output bytes.Buffer
			code := execute(t.Context(), []string{"setup", "--dir", dir}, strings.NewReader(tc.input), &output, &output)
			text := output.String()
			if code != tc.code || remote.decisions.Load() != tc.writes || !strings.Contains(text, tc.expected) || strings.Contains(text, "privado") || strings.Contains(text, "guest@") {
				t.Fatal(code, text)
			}
			if !strings.Contains(tc.input, "consultar") && remote.reads.Load() != 0 {
				t.Fatal("consulta antecipada")
			}
			if tc.writes != 0 && (!strings.Contains(text, "OPERATOR") || !strings.Contains(text, "1970-01-08T00:00:01Z")) {
				t.Fatal(text)
			}
		})
	}
}
