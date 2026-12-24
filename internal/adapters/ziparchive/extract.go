// Package ziparchive extrai cópias de mundos sem confiar no conteúdo do ZIP.
package ziparchive

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// TempPrefix identifica extrações incompletas deixadas por uma queda.
const TempPrefix = ".extract-"

// Extract confere a cópia inteira antes de gravar e só cria target no final.
// target não pode existir. A troca com o mundo ativo cabe ao chamador, com
// registro no diário. Nenhum arquivo extraído recebe permissão de execução.
func Extract(ctx context.Context, source, target string, c storage.ArchiveCheck) (err error) {
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	return ExtractOpen(ctx, f, target, c)
}

// ExtractOpen mantém a posse do arquivo com o chamador.
func ExtractOpen(ctx context.Context, f storage.Download, target string, c storage.ArchiveCheck) (err error) {
	if !c.Valid() {
		return fmt.Errorf("%w: verificação incompleta", storage.ErrInvalidArchive)
	}
	if target, err = filepath.Abs(target); err != nil {
		return err
	}
	if !c.VerifyOnly {
		if err = absent(target); err != nil {
			return err
		}
	}
	if err = verify(ctx, f, c); err != nil {
		return err
	}
	// Manter o mesmo arquivo aberto impede trocar o conteúdo já conferido.
	z, err := zip.NewReader(f, c.Size)
	if err != nil {
		return fmt.Errorf("%w: %w", storage.ErrInvalidArchive, err)
	}
	if err = plan(z.File, c); err != nil {
		return err
	}

	if c.VerifyOnly {
		return verifyTree(ctx, target, z.File)
	}
	// A pasta irmã fica no mesmo volume e permite ativar por renomeação.
	temp, err := os.MkdirTemp(filepath.Dir(target), TempPrefix)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(temp))
		}
	}()
	if err = write(ctx, temp, z.File); err != nil {
		return err
	}
	if err = absent(target); err != nil {
		return err
	}
	if c.BeforeRename != nil {
		if err = c.BeforeRename(); err != nil {
			return err
		}
	}
	if err = os.Rename(temp, target); err != nil {
		return err
	}
	// O conteúdo já está ativo. Uma falha aqui não pode removê-lo.
	return filesystem.SyncDir(filepath.Dir(target))
}

func absent(target string) error {
	_, err := os.Lstat(target)
	if err == nil {
		return storage.ErrTargetExists
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func verify(ctx context.Context, f storage.Download, c storage.ArchiveCheck) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != c.Size {
		return storage.ErrChanged
	}
	h := sha256.New()
	if _, err = io.Copy(h, reader{ctx, io.NewSectionReader(f, 0, c.Size)}); err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != c.SHA256 {
		return storage.ErrChanged
	}
	return nil
}

// plan valida todas as entradas sem gravar.
func plan(files []*zip.File, c storage.ArchiveCheck) error {
	if len(files) > c.MaxFiles {
		return fmt.Errorf("%w: %d entradas excedem o limite", storage.ErrUnsafeArchive, len(files))
	}
	names := make(tree, len(files))
	sizes := make(map[string]uint64, len(files))
	dirs := make(map[string]bool)
	for name, allowed := range c.AllowedFiles {
		if !allowed || !fs.ValidPath(name) {
			continue
		}
		for parent := path.Dir(name); parent != "." && !dirs[parent]; parent = path.Dir(parent) {
			dirs[parent] = true
		}
	}
	limit, total := uint64(c.MaxBytes), uint64(0)
	for _, f := range files {
		dir := f.Mode().IsDir()
		name := f.Name
		if dir {
			name = strings.TrimSuffix(name, "/")
		}
		if err := checkName(name); err != nil {
			return err
		}
		if !dir && !f.Mode().IsRegular() {
			return unsafe("link ou arquivo especial", f.Name)
		}
		if dir && f.UncompressedSize64 != 0 {
			return unsafe("pasta com conteúdo", f.Name)
		}
		if f.Flags&1 != 0 || (f.Method != zip.Store && f.Method != zip.Deflate) {
			return unsafe("compressão ou criptografia sem suporte", f.Name)
		}
		if err := names.add(name, dir); err != nil {
			return err
		}
		if (dir && !dirs[name]) || (!dir && !c.AllowedFiles[name]) {
			return unsafe("entrada fora do perfil local", name)
		}
		if f.UncompressedSize64 > limit-total {
			return unsafe("conteúdo acima do limite", f.Name)
		}
		total += f.UncompressedSize64
		if !dir {
			sizes[name] = f.UncompressedSize64
		}
	}
	if total != uint64(c.UncompressedSize) {
		return fmt.Errorf("%w: tamanho extraído divergente", storage.ErrInvalidArchive)
	}
	for _, name := range c.Required {
		if sizes[name] == 0 {
			return fmt.Errorf("%w: falta %q", storage.ErrInvalidArchive, name)
		}
	}
	return nil
}

// write usa os.Root como segunda barreira contra gravação fora do destino.
func write(ctx context.Context, temp string, files []*zip.File) error {
	root, err := os.OpenRoot(temp)
	if err != nil {
		return err
	}
	// O Windows não renomeia uma pasta com o handle aberto.
	defer root.Close()
	for _, f := range files {
		if err = ctx.Err(); err != nil {
			return err
		}
		if f.Mode().IsDir() {
			if err = root.MkdirAll(strings.TrimSuffix(f.Name, "/"), 0700); err != nil {
				return err
			}
			continue
		}
		if err = root.MkdirAll(path.Dir(f.Name), 0700); err != nil {
			return err
		}
		if err = writeFile(ctx, root, f); err != nil {
			return err
		}
	}
	return filepath.WalkDir(temp, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		return filesystem.SyncDir(p)
	})
}

func writeFile(ctx context.Context, root *os.Root, f *zip.File) (err error) {
	in, err := f.Open()
	if err != nil {
		return fmt.Errorf("%w: %w", storage.ErrInvalidArchive, err)
	}
	defer in.Close()
	out, err := root.OpenFile(f.Name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	// Um byte além do declarado revela excesso. Ler até EOF confere o CRC.
	size := int64(f.UncompressedSize64)
	source := &tracked{r: reader{ctx, in}}
	n, err := io.Copy(out, io.LimitReader(source, size+1))
	if source.err != nil && ctx.Err() == nil {
		return fmt.Errorf("%w: %w em %q", storage.ErrInvalidArchive, source.err, f.Name)
	}
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("%w: tamanho divergente em %q", storage.ErrInvalidArchive, f.Name)
	}
	return out.Sync()
}

type reader struct {
	ctx context.Context
	r   io.Reader
}

func (r reader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}

// tracked separa conteúdo corrompido de falha de gravação, como disco cheio.
type tracked struct {
	r   io.Reader
	err error
}

func (t *tracked) Read(b []byte) (int, error) {
	n, err := t.r.Read(b)
	if err != nil && err != io.EOF {
		t.err = err
	}
	return n, err
}
