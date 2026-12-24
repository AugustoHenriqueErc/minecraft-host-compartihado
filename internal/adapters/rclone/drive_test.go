package rclone

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// A referência local sobrevive à perda da resposta. O segundo host só lê.
func transferBetweenHosts(t *testing.T, owner, guest *Objects) {
	t.Helper()
	ctx := t.Context()
	data := bytes.Repeat([]byte("minehost - teste descartável\n"), 4096)
	objectID := id()
	ref := storage.ObjectReference{ObjectID: objectID, Path: owner.dir + "/" + objectID + ".zip", Size: int64(len(data)), UncompressedSize: int64(len(data)), SHA256: digest(data)}
	if _, err := owner.Upload(ctx, objectID, bytes.NewReader(data), ref.UncompressedSize); err != nil {
		t.Fatal("envio da amostra não confirmado", err)
	}
	// Descartar a resposta de Upload e reconciliar pelo UUID, tamanho e SHA-256.
	verified, err := owner.Complete(ctx, ref)
	if err != nil || verified.FileID == "" {
		t.Fatal("referência física não confirmada", err)
	}
	defer func() {
		if err := owner.Delete(ctx, verified); err != nil {
			t.Error("limpeza da amostra não confirmada", err)
		}
	}()
	file, err := guest.Read(ctx, verified)
	if err != nil {
		t.Fatal("segundo host não conseguiu ler a amostra", err)
	}
	got, err := io.ReadAll(file)
	if err = errors.Join(err, file.Close()); err != nil || !bytes.Equal(got, data) {
		t.Fatal("conteúdo divergente", err)
	}
}

func TestTransferBetweenHosts(t *testing.T) {
	a, first := newFake(t)
	b, second := newFake(t)
	second.files = first.files
	transferBetweenHosts(t, a, b)
	transferBetweenHosts(t, b, a)
	for _, host := range []*fake{first, second} {
		writes, deletes := 0, 0
		for _, cmd := range host.calls {
			switch cmd {
			case "rcat":
				writes++
			case "deletefile":
				deletes++
			}
		}
		if writes != 1 || deletes != 1 || len(host.files) != 0 {
			t.Fatal(host.calls)
		}
	}
}
