package ziparchive

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// Só a ausência da raiz autoriza repetir a extração.
func verifyTree(ctx context.Context, target string, files []*zip.File) error {
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return storage.ErrMissing
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return storage.ErrChanged
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer root.Close()
	expected := make(map[string]*zip.File, len(files))
	for _, f := range files {
		name := strings.TrimSuffix(f.Name, "/")
		expected[name] = f
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if _, ok := expected[parent]; ok {
				break
			}
			expected[parent] = nil
		}
	}
	err = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		f, ok := expected[name]
		if !ok || d.IsDir() != (f == nil || f.Mode().IsDir()) {
			return storage.ErrChanged
		}
		delete(expected, name)
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return storage.ErrChanged
		}
		return verifyFile(ctx, root, f)
	})
	if err != nil {
		return err
	}
	if len(expected) != 0 {
		return storage.ErrChanged
	}
	return filesystem.SyncDir(filepath.Dir(target))
}

func verifyFile(ctx context.Context, root *os.Root, f *zip.File) error {
	local, err := root.Open(f.Name)
	if err != nil {
		return err
	}
	defer local.Close()
	archived, err := f.Open()
	if err != nil {
		return err
	}
	defer archived.Close()
	size := int64(f.UncompressedSize64)
	want, got := sha256.New(), sha256.New()
	for _, item := range []struct {
		src io.Reader
		dst io.Writer
	}{{archived, want}, {local, got}} {
		n, err := io.Copy(item.dst, io.LimitReader(reader{ctx, item.src}, size+1))
		if err != nil {
			return err
		}
		if n != size {
			return storage.ErrChanged
		}
	}
	if !bytes.Equal(want.Sum(nil), got.Sum(nil)) {
		return storage.ErrChanged
	}
	return nil
}
