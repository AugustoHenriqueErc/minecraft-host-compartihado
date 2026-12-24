// Package filesystem implementa objetos físicos locais para testes de publicação.
package filesystem

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

var _ storage.ObjectStore = (*Store)(nil)

// Store limita todos os caminhos à raiz do armazenamento de teste.
type Store struct{ root string }

// New cria a raiz privada e exclusiva do adaptador.
func New(root string) (*Store, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(abs, 0700); err != nil {
		return nil, err
	}
	return &Store{root: abs}, nil
}

func (s *Store) path(objectID string) (string, error) {
	id, err := uuid.Parse(objectID)
	// Exigir a forma canônica impede dois nomes para o mesmo objeto.
	if err != nil || id.String() != objectID || (id.Version() != 4 && id.Version() != 7) {
		return "", storage.ErrChanged
	}
	p := filepath.Join(s.root, id.String()+".zip")
	rel, err := filepath.Rel(s.root, p)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", storage.ErrChanged
	}
	return p, nil
}

// Upload escreve com nome temporário e deixa o objeto incompleto invisível.
// O chamador escolhe e registra objectID antes de iniciar o envio.
func (s *Store) Upload(ctx context.Context, objectID string, src io.Reader, uncompressed int64) (storage.ObjectReference, error) {
	if uncompressed <= 0 {
		return storage.ObjectReference{}, storage.ErrChanged
	}
	target, err := s.path(objectID)
	if err != nil {
		return storage.ObjectReference{}, err
	}
	if err = absent(target); err != nil {
		return storage.ObjectReference{}, err
	}
	tmp, err := os.CreateTemp(s.root, ".upload-*.part")
	if err != nil {
		return storage.ObjectReference{}, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err != nil {
		tmp.Close()
		return storage.ObjectReference{}, err
	}
	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, h), readerWithContext{ctx, src})
	if err != nil {
		tmp.Close()
		return storage.ObjectReference{}, err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return storage.ObjectReference{}, err
	}
	if err = tmp.Close(); err != nil {
		return storage.ObjectReference{}, err
	}
	ref := storage.ObjectReference{ObjectID: objectID, Path: filepath.Base(target), Size: written, UncompressedSize: uncompressed, SHA256: fmt.Sprintf("%x", h.Sum(nil))}
	if !ref.Valid() {
		return storage.ObjectReference{}, storage.ErrChanged
	}
	// O diário reserva o ID para uma operação por vez. Esta conferência detecta
	// uma repetição indevida antes que a renomeação substitua o objeto.
	if err = absent(target); err != nil {
		return storage.ObjectReference{}, err
	}
	if err = os.Rename(name, target); err != nil {
		return storage.ObjectReference{}, err
	}
	if err = SyncDir(s.root); err != nil {
		return storage.ObjectReference{}, err
	}
	return s.Complete(ctx, ref)
}

func absent(target string) error {
	_, err := os.Lstat(target)
	if err == nil {
		return storage.ErrObjectExists
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

type readerWithContext struct {
	ctx context.Context
	r   io.Reader
}

func (r readerWithContext) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}

// Complete confere o conteúdo no destino antes de devolver a referência.
func (s *Store) Complete(ctx context.Context, ref storage.ObjectReference) (storage.ObjectReference, error) {
	p, err := s.path(ref.ObjectID)
	if err != nil {
		return ref, err
	}
	if filepath.Base(ref.Path) != filepath.Base(p) {
		return ref, storage.ErrChanged
	}
	f, err := os.Open(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ref, storage.ErrMissing
		}
		return ref, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, readerWithContext{ctx, f})
	if err != nil {
		return ref, err
	}
	if n != ref.Size || fmt.Sprintf("%x", h.Sum(nil)) != ref.SHA256 {
		return ref, storage.ErrChanged
	}
	return ref, nil
}

// Read verifica a referência antes de liberar bytes ao chamador.
func (s *Store) Read(ctx context.Context, ref storage.ObjectReference) (io.ReadCloser, error) {
	verified, err := s.Complete(ctx, ref)
	if err != nil {
		return nil, err
	}
	p, err := s.path(verified.ObjectID)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// Delete remove somente a identidade indicada. A retenção autoriza a ação acima do adaptador.
func (s *Store) Delete(ctx context.Context, ref storage.ObjectReference) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	verified, err := s.Complete(ctx, ref)
	if err != nil {
		return err
	}
	p, err := s.path(verified.ObjectID)
	if err != nil {
		return err
	}
	return os.Remove(p)
}
