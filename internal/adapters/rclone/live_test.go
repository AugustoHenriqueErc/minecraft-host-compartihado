//go:build rclone

package rclone

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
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

// TestOfficialObjects usa uma pasta local como destino. Exercita os comandos e
// códigos reais, sem substituir o ensaio L08 no Google Drive.
func TestOfficialObjects(t *testing.T) {
	i, err := NewInstaller(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = i.Ensure(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	c, _ := newConfig(t)
	if err = c.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	client, target := NewClient(i, c), filepath.Join(t.TempDir(), "pasta do grupo ção")
	if err = os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = client.Run(t.Context(), nil, "config", "create", "grupo", "alias", "remote", target); err != nil {
		t.Fatal(err)
	}
	o, err := newObjects(client, "grupo", t.TempDir(), testWorld, "snapshots")
	if err != nil {
		t.Fatal(err)
	}
	ref := roundTrip(t, o)

	// Interromper o processo real durante o envio.
	ctx, cancel := context.WithCancel(t.Context())
	reader, writer := io.Pipe()
	go func() {
		writer.Write(make([]byte, 4<<20))
		cancel()
		writer.Close()
	}()
	if _, err = o.Upload(ctx, id(), reader, 1); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = o.Complete(t.Context(), ref); err != nil {
		t.Fatal("cópia anterior afetada", err)
	}
	if err = os.WriteFile(filepath.Join(target, filepath.FromSlash(ref.Path)), []byte("adulterado"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = o.Read(t.Context(), ref); !errors.Is(err, storage.ErrChanged) {
		t.Fatal(err)
	}
	ref.Size = int64(len("adulterado"))
	if err = o.Delete(t.Context(), ref); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(target, target+" ausente"); err != nil {
		t.Fatal(err)
	}
	if _, err = o.Complete(t.Context(), ref); !errors.Is(err, storage.ErrUnconfirmed) {
		t.Fatal("raiz inacessível confundida com ausência", err)
	}
}

func TestOfficialDesktop(t *testing.T) {
	i, err := NewInstaller(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = i.Ensure(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	_, ini, err := desktop(fakeDesktop(t), "demo", "pasta")
	if err != nil {
		t.Fatal(err)
	}
	c, _ := newConfig(t)
	if err = c.prepare(t.Context(), ini); err != nil {
		t.Fatal(err)
	}
	client := NewClient(i, c)
	for _, name := range []string{"m2ba:", "m2bb:"} {
		out, err := client.Run(t.Context(), nil, "config", "show", name)
		if err != nil || !strings.Contains(string(out), "client_secret = segredo-ficticio") || !strings.Contains(string(out), "root_folder_id = pasta") {
			t.Fatal("remoto não recuperado", err)
		}
	}
}
