package ziparchive

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

func TestCaptures(t *testing.T) {
	scope := session.Request{Key: session.Key{ProjectID: "demo", GroupID: "group"}, WorldID: uuid.Must(uuid.NewV7()).String(), UID: "host", InstallationID: uuid.NewString(), SessionID: uuid.NewString(), Base: uuid.Must(uuid.NewV7()).String(), Purpose: session.Host}
	profile := strings.Repeat("a", 64)
	for _, kind := range []string{"valid", "hash", "crc", "path", "profile", "scope", "symlink", "size"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			content := build(t, entry{"level.dat", "mundo", 0})
			i := session.Intent{ID: uuid.NewString(), Kind: "PUBLISH", Lease: session.Lease{Request: scope, Phase: session.Uploading}, Revision: session.Revision{ID: uuid.Must(uuid.NewV7()).String(), ObjectID: uuid.NewString(), SessionID: scope.SessionID, Parent: scope.Base}, Size: int64(len(content)), UncompressedSize: 5, ProfileHash: profile}
			switch kind {
			case "crc":
				idx := bytes.Index(content, []byte("PK\x01\x02"))
				content[idx+16] ^= 0xff
			case "path":
				content = build(t, entry{"../level.dat", "mundo", 0})
				i.Size = int64(len(content))
			case "profile":
				i.ProfileHash = strings.Repeat("b", 64)
			case "scope":
				i.Lease.Key.GroupID = "other"
			case "size":
				i.UncompressedSize++
			}
			i.Digest = fmt.Sprintf("%x", sha256.Sum256(content))
			if kind == "hash" {
				i.Digest = strings.Repeat("c", 64)
			}
			name := filepath.Join(dir, i.ID+".zip")
			if err := os.WriteFile(name, content, 0600); err != nil {
				t.Fatal(err)
			}
			if kind == "symlink" {
				if err := os.Rename(name, name+".source"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(name+".source", name); err != nil {
					t.Skip("sistema não permite symlink", err)
				}
			}
			c, err := NewCaptures(dir, scope, profile, storage.ArchiveCheck{MaxBytes: 100, MaxFiles: 4, Required: []string{"level.dat"}, AllowedFiles: map[string]bool{"level.dat": true}})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			file, err := c.Open(t.Context(), i)
			if kind != "valid" {
				if err == nil {
					file.Close()
					t.Fatal("captura inválida aceita")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			file.Close()
			target := filepath.Join(dir, i.ID+".isolated.zip")
			if err = os.WriteFile(target, []byte("preservar"), 0600); err != nil {
				t.Fatal(err)
			}
			if err = c.Isolate(i); !errors.Is(err, storage.ErrObjectExists) {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(target); err != nil || string(b) != "preservar" {
				t.Fatal("destino sobrescrito", err)
			}
			if err = os.Remove(target); err != nil {
				t.Fatal(err)
			}
			// Reproduz queda após criar o link, antes de remover o nome original.
			if err = os.Link(name, target); err != nil {
				t.Fatal(err)
			}
			if err = c.Isolate(i); err != nil {
				t.Fatal(err)
			}
			if err = c.Isolate(i); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(target)
			if err != nil || !bytes.Equal(b, content) {
				t.Fatal("captura perdida", err)
			}
			if _, err = os.Stat(name); !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
		})
	}
}
