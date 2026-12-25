//go:build firebase && bootstrap

package firebase_test

import (
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/firebase"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	identity "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

func TestBootstrapCLI(t *testing.T) {
	requireEmulators(t)
	operator := emulatorOwner{login(t, "cli-operator")}
	fixture := account{token: "owner"}
	owner := login(t, "cli-owner")
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	world, head := uuid.Must(uuid.NewV7()).String(), uuid.Must(uuid.NewV7()).String()
	fixture.call("PUT", "groups/cli", fields{
		"ownerUid": owner.uid,
		"members":  fields{operator.uid: fields{"role": "OPERATOR"}},
		"state":    fields{"schema": 1, "phase": "FREE", "worlds": fields{world: fields{"name": "Casa", "head": head}}},
	}, "").expect(t, 200)

	dir := t.TempDir()
	bin := filepath.Join(dir, "minehost.exe")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/minehost").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	original := http.DefaultTransport
	http.DefaultTransport = &cutResponse{}
	defer func() { http.DefaultTransport = original }()
	reg, err := firebase.NewRegistry("demo-minehost", "demo-minehost.firebaseio.com", operator)
	if err != nil {
		t.Fatal(err)
	}
	run := func(code int, want string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), bin, append([]string{"--dir", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState.ExitCode() != code || !strings.Contains(string(out), want) {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	serve := func(first bool) {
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
		catalog := supervisor.NewCatalog(identity.Account{ProjectID: "demo-minehost", UID: operator.uid}, db, reg)
		server.SetCatalog(catalog)
		if first {
			run(0, "Grupo cli", "group", "select", "cli")
			run(0, "OPERATOR", "group", "list")
			run(0, "Casa", "world", "list")
			run(0, world, "world", "select", world)
			return
		}
		for _, other := range []identity.Account{
			{ProjectID: "demo-other", UID: operator.uid},
			{ProjectID: "demo-minehost", UID: owner.uid},
		} {
			server.SetCatalog(supervisor.NewCatalog(other, db, reg))
			run(1, "NO_SELECTION", "status")
			run(0, "Nenhum grupo conhecido", "group", "list")
		}
		server.SetCatalog(catalog)
		run(0, head, "status")
		fixture.call("DELETE", "groups/cli/members/"+operator.uid, nil, "").expect(t, 200)
		run(1, "OPERATION_DENIED", "status")
	}
	serve(true)
	serve(false)
}
