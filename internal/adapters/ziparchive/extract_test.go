package ziparchive

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type entry struct {
	name, data string
	mode       fs.FileMode
}

func build(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(e.data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func check(data []byte, uncompressed int, entries ...entry) storage.ArchiveCheck {
	allowed := map[string]bool{"level.dat": true}
	for _, e := range entries {
		allowed[e.name] = true
	}
	return storage.ArchiveCheck{Size: int64(len(data)), UncompressedSize: int64(uncompressed),
		SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), MaxBytes: 1 << 20, MaxFiles: 100, AllowedFiles: allowed, Required: []string{"level.dat"}}
}

func size(entries []entry) (n int) {
	for _, e := range entries {
		n += len(e.data)
	}
	return n
}

// run extrai em uma pasta com caminho acentuado e devolve o diretório pai.
func run(t *testing.T, ctx context.Context, data []byte, c storage.ArchiveCheck) (string, error) {
	t.Helper()
	source := filepath.Join(t.TempDir(), "cópia.zip")
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(t.TempDir(), "mundos de amigos ção")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	return parent, Extract(ctx, source, filepath.Join(parent, "novo"), c)
}

func refused(t *testing.T, parent string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("erro %v, esperado %v", err, want)
	}
	left, err := os.ReadDir(parent)
	if err != nil || len(left) != 0 {
		t.Fatalf("restaram %v, erro %v", left, err)
	}
}

var level = entry{name: "level.dat", data: "dados do nível"}

func TestExtractWorld(t *testing.T) {
	entries := []entry{level, {name: "region/", mode: fs.ModeDir | 0755},
		{name: "region/r.0.0.mca", data: strings.Repeat("terreno", 5000)},
		{name: "playerdata/jogador.dat", data: "três diamantes"}, {name: "data/vazio.dat"},
		{name: "level.dat_old", data: "anterior", mode: 0755}}
	data := build(t, entries...)
	parent, err := run(t, context.Background(), data, check(data, size(entries), entries...))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		p := filepath.Join(parent, "novo", filepath.FromSlash(e.name))
		if e.mode.IsDir() {
			continue
		}
		got, err := os.ReadFile(p)
		if err != nil || string(got) != e.data {
			t.Fatal(e.name, err)
		}
		if info, err := os.Stat(p); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
			t.Fatal(e.name, info, err)
		}
	}
	if left, err := os.ReadDir(parent); err != nil || len(left) != 1 {
		t.Fatal(left, err)
	}
}

func TestArchiveRequiresLocalPermission(t *testing.T) {
	for _, name := range []string{"start.sh", "server.properties", "mods/mod.jar", "LEVEL.DAT_OLD", "extra/"} {
		t.Run(name, func(t *testing.T) {
			entries := []entry{level, {name: name}}
			data := build(t, entries...)
			c := check(data, size(entries))
			c.AllowedFiles["level.dat_old"] = true
			parent, err := run(t, t.Context(), data, c)
			refused(t, parent, err, storage.ErrUnsafeArchive)
			c.VerifyOnly = true
			parent, err = run(t, t.Context(), data, c)
			refused(t, parent, err, storage.ErrUnsafeArchive)
		})
	}
}

func TestCA03TamperedCopy(t *testing.T) {
	data := build(t, level)
	c := check(data, len(level.data))
	for i := range data {
		bad := bytes.Clone(data)
		bad[i] ^= 1
		parent, err := run(t, context.Background(), bad, c)
		refused(t, parent, err, storage.ErrChanged)
	}
	parent, err := run(t, context.Background(), data[:len(data)-1], c)
	refused(t, parent, err, storage.ErrChanged)
}

func TestCA03ExistingTargetPreserved(t *testing.T) {
	data := build(t, level)
	dir := t.TempDir()
	source, target := filepath.Join(dir, "a.zip"), filepath.Join(dir, "mundo")
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := Extract(context.Background(), source, target, check(data, len(level.data))); !errors.Is(err, storage.ErrTargetExists) {
		t.Fatal(err)
	}
	if left, err := os.ReadDir(target); err != nil || len(left) != 0 {
		t.Fatal(left, err)
	}
}

func TestCA11UnsafeEntries(t *testing.T) {
	for name, extra := range map[string][]entry{
		"travessia":           {{name: "../fora.txt", data: "x"}},
		"travessia interna":   {{name: "region/../../fora.txt", data: "x"}},
		"absoluto":            {{name: "/etc/fora", data: "x"}},
		"unidade":             {{name: "C:/fora", data: "x"}},
		"barra invertida":     {{name: `..\fora`, data: "x"}},
		"fluxo alternativo":   {{name: "level.dat:oculto", data: "x"}},
		"componente vazio":    {{name: "a//b", data: "x"}},
		"controle":            {{name: "a\x00b", data: "x"}},
		"UTF-8 inválido":      {{name: "a\xff", data: "x"}},
		"ponto final":         {{name: "a.", data: "x"}},
		"espaço final":        {{name: "a /b", data: "x"}},
		"dispositivo":         {{name: "data/nul.txt", data: "x"}},
		"porta":               {{name: "COM¹", data: "x"}},
		"nome longo":          {{name: strings.Repeat("a", 256), data: "x"}},
		"link":                {{name: "link", data: "/etc/passwd", mode: fs.ModeSymlink | 0777}},
		"especial":            {{name: "pipe", mode: fs.ModeNamedPipe | 0600}},
		"duplicado":           {{name: "level.dat", data: "x"}},
		"maiúsculas":          {{name: "LEVEL.dat", data: "x"}},
		"maiúsculas na pasta": {{name: "Region/a", data: "x"}, {name: "region/b", data: "x"}},
		"acentos":             {{name: "É", data: "x"}, {name: "é", data: "x"}},
		"arquivo como pasta":  {{name: "level.dat/x", data: "x"}},
		"pasta como arquivo":  {{name: "a/b", data: "x"}, {name: "a", data: "x"}},
	} {
		t.Run(name, func(t *testing.T) {
			entries := append([]entry{level}, extra...)
			data := build(t, entries...)
			parent, err := run(t, context.Background(), data, check(data, size(entries), entries...))
			refused(t, parent, err, storage.ErrUnsafeArchive)
		})
	}
}

func TestAcceptedNames(t *testing.T) {
	for _, name := range []string{"COM10", "console.txt", "computador", "dimensions/minecraft/the_nether/region/r.-1.0.mca", "ação é.dat", ".oculto"} {
		if err := checkName(name); err != nil {
			t.Error(err)
		}
	}
}

func TestExpansionLimits(t *testing.T) {
	entries := []entry{level, {name: "grande", data: strings.Repeat("0", 100000)}}
	data := build(t, entries...)
	base := check(data, size(entries), entries...)
	for name, tc := range map[string]struct {
		change func(*storage.ArchiveCheck)
		want   error
	}{
		"bytes":           {func(c *storage.ArchiveCheck) { c.MaxBytes = c.UncompressedSize - 1 }, storage.ErrUnsafeArchive},
		"entradas":        {func(c *storage.ArchiveCheck) { c.MaxFiles = 1 }, storage.ErrUnsafeArchive},
		"extraído":        {func(c *storage.ArchiveCheck) { c.UncompressedSize++ }, storage.ErrInvalidArchive},
		"sem obrigatório": {func(c *storage.ArchiveCheck) { c.Required = []string{"outro.dat"} }, storage.ErrInvalidArchive},
		"sem limite":      {func(c *storage.ArchiveCheck) { c.MaxBytes = 0 }, storage.ErrInvalidArchive},
	} {
		t.Run(name, func(t *testing.T) {
			c := base
			tc.change(&c)
			parent, err := run(t, context.Background(), data, c)
			refused(t, parent, err, tc.want)
		})
	}
	c := base
	c.MaxBytes = c.UncompressedSize
	c.MaxFiles = 2
	if _, err := run(t, context.Background(), data, c); err != nil {
		t.Fatal(err)
	}
}

// Um hash correto não garante conteúdo íntegro se a cópia já nasceu defeituosa.
func TestInconsistentContentLeavesNothing(t *testing.T) {
	raw := func(declared uint64, sum uint32) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		w, err := z.Create("level.dat")
		if err == nil {
			_, err = w.Write([]byte("nível"))
		}
		if err == nil {
			w, err = z.CreateRaw(&zip.FileHeader{Name: "a", CRC32: sum, CompressedSize64: 5, UncompressedSize64: declared})
		}
		if err == nil {
			_, err = w.Write([]byte("12345"))
		}
		if err = errors.Join(err, z.Close()); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	sum := crc32.ChecksumIEEE([]byte("12345"))
	for name, tc := range map[string]struct {
		declared uint64
		sum      uint32
	}{"CRC": {5, sum + 1}, "menor que o real": {3, sum}, "maior que o real": {9, sum}} {
		t.Run(name, func(t *testing.T) {
			data := raw(tc.declared, tc.sum)
			parent, err := run(t, context.Background(), data, check(data, len("nível")+int(tc.declared), entry{name: "a"}))
			refused(t, parent, err, storage.ErrInvalidArchive)
		})
	}
	garbage := []byte("isto não é um ZIP")
	parent, err := run(t, context.Background(), garbage, check(garbage, 1))
	refused(t, parent, err, storage.ErrInvalidArchive)
}

func TestCancelled(t *testing.T) {
	data := build(t, level)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	parent, err := run(t, ctx, data, check(data, len(level.data)))
	refused(t, parent, err, context.Canceled)

	// Interromper depois da conferência, já com a pasta temporária criada.
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if err = write(ctx, t.TempDir(), z.File); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestZIP64Entries(t *testing.T) {
	const count = 1<<16 + 1
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i := range count {
		h := &zip.FileHeader{Name: fmt.Sprintf("region/%d", i), Method: zip.Store}
		if i == 0 {
			h.Name = level.name
		}
		// Sem compressão, pois só a quantidade de entradas importa aqui.
		f, err := w.CreateHeader(h)
		if err == nil && i == 0 {
			_, err = f.Write([]byte(level.data))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data := b.Bytes()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	c := check(data, len(level.data))
	c.MaxFiles = count
	for i := 1; i < count; i++ {
		c.AllowedFiles[fmt.Sprintf("region/%d", i)] = true
	}
	if err = plan(z.File, c); err != nil || len(z.File) != count {
		t.Fatal(len(z.File), err)
	}
}

func TestReconcileExtraction(t *testing.T) {
	data := build(t, level)
	c := check(data, len(level.data))
	source, target := filepath.Join(t.TempDir(), "world.zip"), filepath.Join(t.TempDir(), "world")
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	run := func(want error) {
		t.Helper()
		if err := Extract(t.Context(), source, target, c); !errors.Is(err, want) {
			t.Fatalf("obtido %v, esperado %v", err, want)
		}
	}
	c.BeforeRename = func() error { return context.Canceled }
	run(context.Canceled)
	c.BeforeRename = nil
	c.VerifyOnly = true
	run(storage.ErrMissing)
	c.VerifyOnly = false
	run(nil)
	c.VerifyOnly = true
	run(nil)
	file := filepath.Join(target, level.name)
	changed := strings.Repeat("x", len(level.data))
	if err := os.WriteFile(file, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	run(storage.ErrChanged)
	if got, err := os.ReadFile(file); err != nil || string(got) != changed {
		t.Fatal("progresso alterado", err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	run(storage.ErrChanged)
	if err := os.WriteFile(file, []byte(level.data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(target, "extra"), 0700); err != nil {
		t.Fatal(err)
	}
	run(storage.ErrChanged)
}
