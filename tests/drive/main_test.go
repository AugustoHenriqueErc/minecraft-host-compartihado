package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "installation.id")
	id, err := installation(path)
	if err != nil {
		t.Fatal(err)
	}
	if next, err := installation(path); err != nil || next != id {
		t.Fatal("UUID não persistiu")
	}
	if err = os.WriteFile(path, []byte("incompleto"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = installation(path); err == nil {
		t.Fatal("UUID inválido substituído")
	}
}
