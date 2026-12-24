//go:build rclone

package rclone

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestOfficialDownload baixa cerca de 32 MB da fonte oficial, sem conta Google.
func TestOfficialDownload(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	i, err := NewInstaller(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path, err := i.Ensure(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = probe(ctx, path); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err = i.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s instalado e reconferido em %v", Version, time.Since(start))
}

// TestOfficialEncryptedConfig comprova com o rclone real que uma credencial
// fictícia gravada por ele continua criptografada.
func TestOfficialEncryptedConfig(t *testing.T) {
	// Opções herdadas não podem desviar a configuração do Minehost.
	outside := filepath.Join(t.TempDir(), "fora.conf")
	t.Setenv("RCLONE_CONFIG", outside)
	t.Setenv("RCLONE_CONFIG_PASS", "senha errada")
	i, err := NewInstaller(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = i.Ensure(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	c, v := newConfig(t)
	if err = c.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	client := NewClient(i, c)
	const marker = "MARCADOR-FICTICIO"
	if _, err = client.Run(t.Context(), nil, "config", "create", "teste", "s3", "secret_access_key", marker); err != nil {
		t.Fatal(err)
	}
	content := mustRead(t, c.path)
	if !strings.Contains(content, encryptedHeader) || strings.Contains(content, marker) || strings.Contains(content, "teste") {
		t.Fatal("configuração exposta")
	}
	out, err := client.Run(t.Context(), nil, "listremotes")
	if err != nil || strings.TrimSpace(string(out)) != "teste:" {
		t.Fatal(string(out), err)
	}
	if out, err = client.Run(t.Context(), nil, "config", "show", "teste"); err != nil || !strings.Contains(string(out), marker) {
		t.Fatal("credencial não recuperada", err)
	}
	var failure *CommandError
	if _, err = client.Run(t.Context(), nil, "lsf", "inexistente:"+marker); !errors.As(err, &failure) || strings.Contains(err.Error(), marker) {
		t.Fatal(err)
	}
	if _, err = os.Stat(outside); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("usou configuração externa", err)
	}
	v.data["pc"] = "outra"
	if _, err = client.Run(t.Context(), nil, "listremotes"); !errors.Is(err, ErrConfigUnreadable) {
		t.Fatal(err)
	}
}
