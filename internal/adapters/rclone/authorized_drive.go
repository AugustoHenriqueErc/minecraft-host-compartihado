//go:build drive

package rclone

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/keyring"
)

// AuthorizedDrive abre os dois remotos somente nos ensaios autorizados.
func AuthorizedDrive(t *testing.T, world string) (*Objects, *Objects) {
	t.Helper()
	if os.Getenv("MINEHOST_TEST_DRIVE") != "CONFIRMO_PASTA_DESCARTAVEL" {
		t.Fatal("autorize apenas uma pasta descartável conforme docs/testes/m2-publicacao-remota.md")
	}
	required := func(name string) string {
		t.Helper()
		v := os.Getenv("MINEHOST_TEST_" + name)
		if strings.TrimSpace(v) == "" {
			t.Fatalf("defina MINEHOST_TEST_%s", name)
		}
		return v
	}
	folderID := required("FOLDER_ID")
	clientID := required("CLIENT_ID")
	a, b := required("REMOTE_A"), required("REMOTE_B")
	if strings.EqualFold(a, b) || folderID == "root" || folderID == "appDataFolder" {
		t.Fatal("use dois remotos diferentes e uma pasta descartável do Meu Drive")
	}
	installer, err := NewInstaller(required("RCLONE_ROOT"))
	if err != nil {
		t.Fatal(err)
	}
	config, err := NewConfig(required("RCLONE_CONFIG"), required("INSTALLATION_ID"), keyring.NewRcloneStore())
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient(installer, config)
	open := func(remote string) *Objects {
		t.Helper()
		o, err := Snapshots(client, DriveRemote{Name: remote, FolderID: folderID, ClientID: clientID}, world, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if _, err = o.DriveSpace(t.Context()); err != nil {
			t.Fatal(err)
		}
		return o
	}
	first, second := open(a), open(b)
	if err = checkPair(t.Context(), client, a, b, folderID, http.DefaultTransport); err != nil {
		t.Fatal(err)
	}
	t.Log("mundo descartável", world)
	return first, second
}
