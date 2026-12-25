package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/config"
)

func TestInstallation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "installation.id")
	id, err := config.InstallationID(path)
	if err != nil {
		t.Fatal(err)
	}
	if next, err := config.InstallationID(path); err != nil || next != id {
		t.Fatal("UUID não persistiu")
	}
	if err = os.WriteFile(path, []byte("incompleto"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = config.InstallationID(path); err == nil {
		t.Fatal("UUID inválido substituído")
	}
}
