package rclone

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func pack(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
	if err == nil {
		_, err = w.Write(content)
	}
	if err = errors.Join(err, z.Close()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// setup serve o pacote por handler e devolve um instalador com hashes fictícios.
func setup(t *testing.T, handlers ...http.HandlerFunc) (*Installer, []byte) {
	t.Helper()
	binary := bytes.Repeat([]byte("executável fictício "), 20000)
	data := pack(t, "rclone-teste/rclone.exe", binary)
	p := Package{Name: "rclone-teste", Binary: "rclone.exe", ArchiveSHA256: digest(data), ArchiveSize: int64(len(data)),
		BinarySHA256: digest(binary), BinarySize: int64(len(binary))}
	for _, h := range handlers {
		s := httptest.NewServer(h)
		t.Cleanup(s.Close)
		p.URLs = append(p.URLs, s.URL)
	}
	return &Installer{root: filepath.Join(t.TempDir(), "pasta com acentuação"), pkg: p, client: http.DefaultClient,
		probe: func(context.Context, string) error { return nil }, stall: time.Minute}, data
}

func serve(data *[]byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(*data))
	}
}

func installed(t *testing.T, i *Installer) {
	t.Helper()
	if err := i.Verify(context.Background()); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(i.root)
	if err != nil || len(entries) != 1 {
		t.Fatal("sobras na instalação", entries, err)
	}
	entries, err = os.ReadDir(filepath.Dir(i.Path()))
	if err != nil || len(entries) != 1 {
		t.Fatal("sobras na versão", entries, err)
	}
}

func TestCA371PrivateInstall(t *testing.T) {
	// Outro rclone no PATH não pode ser consultado nem alterado.
	global := filepath.Join(t.TempDir(), "rclone.exe")
	if err := os.WriteFile(global, []byte("outra versão"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(global))
	var data []byte
	requests := 0
	i, data := setup(t, func(w http.ResponseWriter, r *http.Request) { requests++; serve(&data)(w, r) })
	if err := i.Verify(context.Background()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	var last, total int64
	path, err := i.Ensure(context.Background(), func(d, n int64) { last, total = d, n })
	if err != nil || path != i.Path() || !filepath.IsAbs(path) || !strings.HasPrefix(path, i.root) {
		t.Fatal(path, err)
	}
	if last != total || total != int64(len(data)) {
		t.Fatal(last, total)
	}
	installed(t, i)
	// Já instalado, funciona sem rede.
	if _, err = i.Ensure(context.Background(), nil); err != nil || requests != 1 {
		t.Fatal(requests, err)
	}
	if got, err := os.ReadFile(global); err != nil || string(got) != "outra versão" || os.Getenv("PATH") != filepath.Dir(global) {
		t.Fatal(string(got), err)
	}
}

func TestCA371ResumeInterruptedDownload(t *testing.T) {
	var data []byte
	var ranges []string
	i, data := setup(t, func(w http.ResponseWriter, r *http.Request) {
		ranges = append(ranges, r.Header.Get("Range"))
		if len(ranges) == 1 {
			w.Header().Set("Content-Length", fmt.Sprint(len(data)))
			w.Write(data[:100000])
			panic(http.ErrAbortHandler)
		}
		serve(&data)(w, r)
	})
	if _, err := i.Ensure(context.Background(), nil); !errors.Is(err, ErrDownload) {
		t.Fatal(err)
	}
	if err := i.Verify(context.Background()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("ativou download parcial", err)
	}
	part, err := os.Stat(filepath.Join(i.root, "rclone-teste.zip.part"))
	if err != nil || part.Size() == 0 {
		t.Fatal(part, err)
	}
	if _, err = i.Ensure(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("bytes=%d-", part.Size()); len(ranges) != 2 || ranges[1] != want {
		t.Fatal(ranges, want)
	}
	installed(t, i)
}

func TestCA371InvalidPackage(t *testing.T) {
	var data []byte
	i, data := setup(t, serve(&data))
	good := data
	data = bytes.Clone(good)
	data[len(data)/2] ^= 1
	if _, err := i.Ensure(context.Background(), nil); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(i.root, "rclone-teste.zip.part")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("pacote adulterado mantido", err)
	}
	data = append(bytes.Clone(good), 0)
	if _, err := i.Ensure(context.Background(), nil); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	data = good
	if _, err := i.Ensure(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	installed(t, i)
}

func TestCA371PreservePreviousVersion(t *testing.T) {
	i, _ := setup(t, http.NotFound)
	previous := filepath.Join(i.root, "rclone-anterior", "rclone.exe")
	if err := errors.Join(os.MkdirAll(filepath.Dir(previous), 0700), os.WriteFile(previous, []byte("válida"), 0700)); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Ensure(context.Background(), nil); !errors.Is(err, ErrDownload) {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(previous); err != nil || string(got) != "válida" {
		t.Fatal(string(got), err)
	}
}

func TestRepairAndFallback(t *testing.T) {
	var data []byte
	i, data := setup(t, http.NotFound, serve(&data))
	if _, err := i.Ensure(context.Background(), nil); err != nil {
		t.Fatal("segunda fonte ignorada", err)
	}
	if err := os.WriteFile(i.Path(), []byte("adulterado"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := i.Verify(context.Background()); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	if _, err := i.Ensure(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	installed(t, i)
}

func TestFailedProbeKeepsNameFree(t *testing.T) {
	var data []byte
	i, data := setup(t, serve(&data))
	blocked := errors.New("bloqueado pelo sistema")
	i.probe = func(context.Context, string) error { return blocked }
	if _, err := i.Ensure(context.Background(), nil); !errors.Is(err, blocked) {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Dir(i.Path()))
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}

func TestStalledAndCancelled(t *testing.T) {
	release := make(chan struct{})
	i, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("PK"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	defer close(release)
	i.stall = 50 * time.Millisecond
	if _, err := i.Ensure(context.Background(), nil); !errors.Is(err, ErrDownload) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := i.Ensure(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConcurrentEnsure(t *testing.T) {
	var data []byte
	requests := 0
	i, data := setup(t, func(w http.ResponseWriter, r *http.Request) { requests++; serve(&data)(w, r) })
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := i.Ensure(context.Background(), nil); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if requests != 1 {
		t.Fatal(requests)
	}
	installed(t, i)
}

func TestOfficialPackages(t *testing.T) {
	hash := regexp.MustCompile(`^[a-f0-9]{64}$`)
	for platform := range packages {
		goos, goarch, _ := strings.Cut(platform, "/")
		p, err := official(goos, goarch)
		if err != nil || !hash.MatchString(p.ArchiveSHA256) || !hash.MatchString(p.BinarySHA256) || p.ArchiveSize <= 0 || p.BinarySize <= 0 {
			t.Fatal(platform, err)
		}
		if strings.HasSuffix(p.Binary, ".exe") != (goos == "windows") {
			t.Fatal(p.Binary)
		}
		for _, u := range p.URLs {
			if !strings.HasPrefix(u, "https://") || !strings.HasSuffix(u, "/"+Version+"/"+p.Name+".zip") {
				t.Fatal(u)
			}
		}
	}
	if _, err := official("plan9", "386"); !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
}
