package ziparchive

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

// Captures acessa ZIPs finais por ID de publicação dentro de uma raiz privada.
// O produtor deve fechar e sincronizar ID.zip antes de confirmar a parada.
type Captures struct {
	root    *os.Root
	scope   session.Request
	profile string
	limits  storage.ArchiveCheck
}

func NewCaptures(dir string, scope session.Request, profile string, limits storage.ArchiveCheck) (*Captures, error) {
	if scope.Key.ProjectID == "" || scope.Key.GroupID == "" || scope.WorldID == "" || scope.UID == "" || scope.InstallationID == "" || profile == "" || limits.MaxBytes <= 0 || limits.MaxFiles <= 0 || len(limits.Required) == 0 || len(limits.AllowedFiles) == 0 {
		return nil, session.ErrInvalid
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	limits.AllowedFiles = maps.Clone(limits.AllowedFiles)
	limits.Required = slices.Clone(limits.Required)
	return &Captures{root, scope, profile, limits}, nil
}
func (c *Captures) Close() error { return c.root.Close() }

func (c *Captures) check(i session.Intent) (storage.ArchiveCheck, error) {
	l := i.Lease
	id, err := uuid.Parse(i.ID)
	if err != nil || id.String() != i.ID || id.Version() != 4 || id.Variant() != uuid.RFC4122 || !i.ValidPublication() {
		return storage.ArchiveCheck{}, session.ErrInvalid
	}
	if l.Key != c.scope.Key || l.WorldID != c.scope.WorldID || l.UID != c.scope.UID || l.InstallationID != c.scope.InstallationID || i.ProfileHash != c.profile {
		return storage.ArchiveCheck{}, session.ErrDenied
	}
	check := c.limits
	check.Size, check.UncompressedSize, check.SHA256 = i.Size, i.UncompressedSize, i.Digest
	if !check.Valid() || check.Size >= 1<<53 || check.UncompressedSize >= 1<<53 {
		return storage.ArchiveCheck{}, storage.ErrInvalidArchive
	}
	return check, nil
}

func (c *Captures) Open(ctx context.Context, i session.Intent) (storage.Download, error) {
	if _, err := c.check(i); err != nil {
		return nil, err
	}
	name := i.ID + ".zip"
	info, err := c.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, storage.ErrUnsafeArchive
	}
	f, err := c.root.Open(name)
	if err != nil {
		return nil, err
	}
	if err = c.Verify(ctx, f, i); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil
}

// Verify lê todos os conteúdos e confere CRC sem extrair ou alterar arquivos.
func (c *Captures) Verify(ctx context.Context, f storage.Download, i session.Intent) error {
	check, err := c.check(i)
	if err != nil {
		return err
	}
	if err = verify(ctx, f, check); err != nil {
		return err
	}
	z, err := zip.NewReader(f, check.Size)
	if err != nil {
		return errors.Join(storage.ErrInvalidArchive, err)
	}
	if err = plan(z.File, check); err != nil {
		return err
	}
	for _, entry := range z.File {
		if entry.Mode().IsDir() {
			continue
		}
		in, err := entry.Open()
		if err != nil {
			return errors.Join(storage.ErrInvalidArchive, err)
		}
		size := int64(entry.UncompressedSize64)
		n, readErr := io.Copy(io.Discard, io.LimitReader(reader{ctx, in}, size+1))
		err = errors.Join(readErr, in.Close())
		if err != nil || n != size {
			return errors.Join(storage.ErrInvalidArchive, err)
		}
	}
	return nil
}

// Isolate cria primeiro o nome preservado, sem substituir um destino existente.
// Uma queda entre o link e a remoção deixa duas referências à mesma captura.
func (c *Captures) Isolate(i session.Intent) error {
	if _, err := c.check(i); err != nil {
		return err
	}
	source, target := i.ID+".zip", i.ID+".isolated.zip"
	src, srcErr := c.root.Lstat(source)
	dst, dstErr := c.root.Lstat(target)
	if srcErr == nil && !src.Mode().IsRegular() || dstErr == nil && !dst.Mode().IsRegular() {
		return storage.ErrUnsafeArchive
	}
	if srcErr != nil {
		if errors.Is(srcErr, os.ErrNotExist) && dstErr == nil {
			return nil
		}
		return srcErr
	}
	if dstErr == nil {
		if !os.SameFile(src, dst) {
			return storage.ErrObjectExists
		}
	} else if errors.Is(dstErr, os.ErrNotExist) {
		if err := c.root.Link(source, target); err != nil {
			return err
		}
	} else {
		return dstErr
	}
	if err := filesystem.SyncDir(c.root.Name()); err != nil {
		return err
	}
	if err := c.root.Remove(source); err != nil {
		return err
	}
	return filesystem.SyncDir(c.root.Name())
}
