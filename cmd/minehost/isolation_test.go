package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type isolationAuthority struct{ supervisor.CommandAuthority }

func (isolationAuthority) Authorize(context.Context, supervisor.World) (supervisor.Principal, error) {
	return supervisor.Principal{UID: "user", InstallationID: "pc", Role: session.Operator}, nil
}

func TestIsolationConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		status            session.Status
	}{
		{"confirmar", "reconhecer\n", "Pendência local encerrada", session.Failed},
		{"cancelar", "\n", "Reconhecimento cancelado", session.Blocked},
		{"fim da entrada", "", "Reconhecimento cancelado", session.Blocked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			j, err := sqlite.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer j.Close()
			const world = "019b5123-4567-7abc-8def-123456789abc"
			l := session.Lease{Request: session.Request{Key: session.Key{ProjectID: "demo", GroupID: "group"}, WorldID: world, UID: "user", InstallationID: "pc", SessionID: "session", Base: "base"}, Phase: session.Uploading}
			stop, err := j.Begin(session.Intent{ID: "stop", Kind: "STOP", Lease: l})
			if err != nil {
				t.Fatal(err)
			}
			stop.Step, stop.Status = "FINAL_SAVE", session.Executing
			stop, err = j.Save(stop)
			if err != nil {
				t.Fatal(err)
			}
			op, err := j.ConfirmStop(stop, session.Intent{ID: "pub", Kind: "PUBLISH", Lease: l, Digest: "hash", Size: 1,
				Revision: session.Revision{ID: "revision", ObjectID: "object", Parent: l.Base, SessionID: l.SessionID}})
			if err != nil {
				t.Fatal(err)
			}
			op.Status, op.Step, op.Reason = session.Blocked, "ISOLATE", "DIVERGENT"
			if _, err = j.Save(op); err != nil {
				t.Fatal(err)
			}
			controller := supervisor.NewController("pc", j, isolationAuthority{}, nil, nil, nil, nil, time.Now)
			server, err := ipc.ListenWithController(filepath.Join(dir, "run"), 8, controller)
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			var output bytes.Buffer
			code := execute(t.Context(), []string{"acknowledge-isolation", "pub", "--dir", dir, "--project", "demo", "--group", "group", "--world", world}, strings.NewReader(tc.input), &output, &output)
			saved, err := j.Get("pub")
			if err != nil || code != 0 || saved.Status != tc.status || !strings.Contains(output.String(), tc.want) {
				t.Fatal(code, output.String(), saved, err)
			}
		})
	}
}
