package filesystem

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

func newID() string { return uuid.Must(uuid.NewV7()).String() }

func TestUploadCompleteAndRead(t *testing.T) {
	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat([]byte("minehost-world-"), 4096)
	ref, err := s.Upload(context.Background(), newID(), bytes.NewReader(data), int64(len(data)*2))
	if err != nil {
		t.Fatal(err)
	}
	if !ref.Valid() || ref.Size != int64(len(data)) || ref.UncompressedSize != int64(len(data)*2) {
		t.Fatal(ref)
	}
	got, err := s.Complete(context.Background(), ref)
	if err != nil || got != ref {
		t.Fatal(got, err)
	}
	reader, err := s.Read(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(reader)
	reader.Close()
	if err != nil || !bytes.Equal(content, data) {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, ref.ObjectID+".zip")); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != ref.ObjectID+".zip" {
		t.Fatal(entries)
	}
}

func TestUploadInterruptedAndCancelled(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.Upload(ctx, newID(), bytes.NewReader(bytes.Repeat([]byte("x"), 1<<20)), 2<<20)
	if err == nil {
		t.Fatal("upload cancelado aceito")
	}
	entries, err := os.ReadDir(s.root)
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}

func TestCompleteDetectsTamperAndDeleteRechecks(t *testing.T) {
	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("verified world bytes")
	ref, err := s.Upload(context.Background(), newID(), bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, ref.ObjectID+".zip"), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Complete(context.Background(), ref); !errors.Is(err, storage.ErrChanged) {
		t.Fatal(err)
	}
	if err = s.Delete(context.Background(), ref); !errors.Is(err, storage.ErrChanged) {
		t.Fatal(err)
	}
}

func TestObjectReferenceCannotEscapeRoot(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ref, err := s.Upload(context.Background(), newID(), strings.NewReader("data"), 8)
	if err != nil {
		t.Fatal(err)
	}
	tests := []storage.ObjectReference{ref}
	tests[0].ObjectID = "../escape"
	for _, bad := range tests {
		if _, err = s.Complete(context.Background(), bad); !errors.Is(err, storage.ErrChanged) {
			t.Fatal(err)
		}
	}
	if _, err = os.Stat(filepath.Join(filepath.Dir(s.root), "escape.zip")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestReferencesUseIndependentUUIDv7(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.Upload(context.Background(), newID(), bytes.NewReader([]byte("first")), 5)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Upload(context.Background(), newID(), bytes.NewReader([]byte("second")), 6)
	if err != nil {
		t.Fatal(err)
	}
	if first.ObjectID == second.ObjectID || first.SHA256 == second.SHA256 {
		t.Fatal(first, second)
	}
	h := sha256.Sum256([]byte("first"))
	if first.SHA256 != fmt.Sprintf("%x", h) {
		t.Fatal(first)
	}
}

func TestCapacityBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		capacity storage.Capacity
		ok       bool
	}{
		{"unknown", storage.Capacity{}, false},
		{"exact", storage.Capacity{Known: true, Available: 100, Reserved: 25, Required: 50, FinalReserve: 25}, true},
		{"deficit-one-byte", storage.Capacity{Known: true, Available: 99, Reserved: 25, Required: 50, FinalReserve: 25}, false},
		{"negative", storage.Capacity{Known: true, Available: -1}, false},
		{"pending", storage.Capacity{Known: true, Available: 150, Reserved: 100, Required: 25, FinalReserve: 25}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.capacity.Eligible()
			if (err == nil) != tc.ok {
				t.Fatal(err)
			}
		})
	}
}

func TestRetentionAuthorization(t *testing.T) {
	if (storage.Retention{Checkpoints: 0, Revisions: 2}).Validate() == nil {
		t.Fatal("retenção sem checkpoint aceita")
	}
	if err := (storage.Retention{Checkpoints: 1, Revisions: 2}).Validate(); err != nil {
		t.Fatal(err)
	}
	cp := storage.Checkpoint{ID: "checkpoint", ObjectID: "object", OwnerUID: "owner", Eligible: true}
	if err := cp.Deletable(false); err != storage.ErrPermission {
		t.Fatal(err)
	}
	cp.Protected = true
	if err := cp.Deletable(true); err != storage.ErrProtected {
		t.Fatal(err)
	}
	cp.Protected = false
	if err := cp.Deletable(true); err != nil {
		t.Fatal(err)
	}
}

func TestUploadKeepsChosenID(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// O segundo é o exemplo de objectId da especificação.
	for _, id := range []string{newID(), "cb473024-54ec-4912-a117-a31ae9a1c709"} {
		ref, err := s.Upload(context.Background(), id, strings.NewReader("primeiro"), 8)
		if err != nil || ref.ObjectID != id {
			t.Fatal(ref, err)
		}
		if _, err = s.Upload(context.Background(), id, strings.NewReader("segundo"), 7); err != storage.ErrObjectExists {
			t.Fatal(err)
		}
		if _, err = s.Complete(context.Background(), ref); err != nil {
			t.Fatal("objeto original alterado", err)
		}
	}
	for _, id := range []string{"", "../escape", strings.ToUpper(newID()), uuid.NewSHA1(uuid.Nil, nil).String()} {
		if _, err = s.Upload(context.Background(), id, strings.NewReader("x"), 1); !errors.Is(err, storage.ErrChanged) {
			t.Fatal(id, err)
		}
	}
}

// Dados já comprimidos geram um ZIP maior que o original.
func TestUploadAcceptsIncompressibleZIP(t *testing.T) {
	data := make([]byte, 1<<20)
	rand.NewChaCha8([32]byte{}).Read(data)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create("region/r.0.0.mca")
	if err == nil {
		_, err = w.Write(data)
	}
	if err = errors.Join(err, z.Close()); err != nil {
		t.Fatal(err)
	}
	if b.Len() <= len(data) {
		t.Fatal("o cenário exige um ZIP maior que o conteúdo")
	}
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ref, err := s.Upload(context.Background(), newID(), &b, int64(len(data)))
	if err != nil || ref.Size <= ref.UncompressedSize {
		t.Fatal(ref, err)
	}
	ref.UncompressedSize = 0
	if ref.Valid() {
		t.Fatal("tamanho extraído ausente aceito")
	}
}
