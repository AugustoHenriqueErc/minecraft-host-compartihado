//go:build firebase && bootstrap && drive

package firebase_test

import (
	"os"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/rclone"
	"github.com/google/uuid"
)

func TestL08Drive(t *testing.T) {
	requireEmulators(t)
	if os.Getenv("MINEHOST_TEST_L08") != "CONFIRMO_CORTE_E_LIMPEZA" {
		t.Fatal("autorize o corte e a limpeza da amostra conforme o roteiro L08")
	}
	world := uuid.Must(uuid.NewV7()).String()
	sender, reader := rclone.AuthorizedDrive(t, world)
	runL08(t, world, sender, reader)
}
