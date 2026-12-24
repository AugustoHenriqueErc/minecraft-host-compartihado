package rclone

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
)

var (
	// ErrUnsupported indica plataforma sem pacote validado.
	ErrUnsupported = errors.New("rclone sem suporte nesta plataforma")
	// ErrIntegrity indica pacote ou executável diferente do oficial.
	ErrIntegrity = errors.New("rclone não corresponde à versão oficial")
	// ErrDownload preserva o que já foi baixado para uma nova tentativa.
	ErrDownload = errors.New("não foi possível baixar o rclone")
)

const stallTimeout = time.Minute

// Progress informa os bytes já disponíveis, inclusive de tentativa anterior.
type Progress func(done, total int64)

// Installer mantém o rclone em uma pasta do Minehost. Não consulta nem altera
// o rclone do sistema, o PATH ou as configurações existentes.
type Installer struct {
	mu     sync.Mutex
	root   string
	pkg    Package
	client *http.Client
	probe  func(context.Context, string) error
	stall  time.Duration
}

// NewInstaller usa root como pasta exclusiva dos executáveis gerenciados.
func NewInstaller(root string) (*Installer, error) {
	pkg, err := Official()
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	return &Installer{root: abs, pkg: pkg, client: &http.Client{Transport: transport}, probe: probe, stall: stallTimeout}, nil
}

// Path é o destino absoluto do executável, mesmo antes da instalação.
func (i *Installer) Path() string { return filepath.Join(i.root, i.pkg.Name, i.pkg.Binary) }

// Verify confere o executável instalado sem usar a rede.
// Devolve fs.ErrNotExist se ainda não houver instalação.
func (i *Installer) Verify(ctx context.Context) error {
	return verify(ctx, i.Path(), i.pkg.BinarySize, i.pkg.BinarySHA256)
}

// Ensure devolve o caminho do executável verificado e baixa o pacote apenas
// quando necessário. Versões anteriores ficam em outras pastas, intactas.
func (i *Installer) Ensure(ctx context.Context, progress Progress) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	err := i.Verify(ctx)
	if err == nil {
		return i.Path(), nil
	}
	if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, ErrIntegrity) {
		return "", err
	}
	if err = os.MkdirAll(filepath.Dir(i.Path()), 0700); err != nil {
		return "", err
	}
	archive, err := i.download(ctx, progress)
	if err != nil {
		return "", err
	}
	if err = i.activate(ctx, archive); err != nil {
		return "", err
	}
	// O pacote já cumpriu sua função. Uma sobra não invalida a instalação.
	_ = os.Remove(archive)
	return i.Path(), nil
}

func (i *Installer) download(ctx context.Context, progress Progress) (string, error) {
	part := filepath.Join(i.root, i.pkg.Name+".zip.part")
	var failures []error
	for _, url := range i.pkg.URLs {
		err := i.fetch(ctx, url, part, progress)
		if err == nil {
			err = verify(ctx, part, i.pkg.ArchiveSize, i.pkg.ArchiveSHA256)
		}
		if err == nil {
			return part, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if errors.Is(err, ErrIntegrity) {
			// Conteúdo divergente não serve de base para uma retomada.
			if removal := os.Remove(part); removal != nil {
				return "", errors.Join(err, removal)
			}
		} else if !errors.Is(err, ErrDownload) {
			return "", err
		}
		failures = append(failures, err)
	}
	return "", errors.Join(failures...)
}

// fetch continua do tamanho já gravado se o servidor aceitar Range.
func (i *Installer) fetch(parent context.Context, url, part string, progress Progress) (err error) {
	out, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	done, err := out.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if done == i.pkg.ArchiveSize {
		return nil
	}
	if done > i.pkg.ArchiveSize {
		return fmt.Errorf("%w: pacote maior que o oficial", ErrIntegrity)
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	// Uma conexão aberta sem dados não pode bloquear a preparação para sempre.
	watchdog := time.AfterFunc(i.stall, cancel)
	defer watchdog.Stop()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if done > 0 {
		request.Header.Set("Range", fmt.Sprintf("bytes=%d-", done))
	}
	response, err := i.client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: conexão com %s", ErrDownload, request.URL.Host)
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusPartialContent && done > 0 &&
		strings.HasPrefix(response.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", done)):
	case response.StatusCode == http.StatusOK:
		if err = out.Truncate(0); err != nil {
			return err
		}
		if done, err = out.Seek(0, io.SeekStart); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%w: resposta %d de %s", ErrDownload, response.StatusCode, request.URL.Host)
	}

	buffer := make([]byte, 64<<10)
	for {
		n, readErr := response.Body.Read(buffer)
		if n > 0 {
			watchdog.Reset(i.stall)
			if done+int64(n) > i.pkg.ArchiveSize {
				return fmt.Errorf("%w: pacote maior que o oficial", ErrIntegrity)
			}
			if _, err = out.Write(buffer[:n]); err != nil {
				return err
			}
			done += int64(n)
			if progress != nil {
				progress(done, i.pkg.ArchiveSize)
			}
		}
		if readErr != nil && readErr != io.EOF {
			return fmt.Errorf("%w: transferência interrompida", ErrDownload)
		}
		if readErr == io.EOF {
			break
		}
	}
	if done < i.pkg.ArchiveSize {
		return fmt.Errorf("%w: transferência incompleta", ErrDownload)
	}
	return out.Sync()
}

// activate extrai somente o executável, confere e testa antes de expor o nome final.
func (i *Installer) activate(ctx context.Context, archive string) (err error) {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return fmt.Errorf("%w: pacote ilegível", ErrIntegrity)
	}
	defer z.Close()
	in, err := z.Open(i.pkg.Name + "/" + i.pkg.Binary)
	if err != nil {
		return fmt.Errorf("%w: pacote sem executável", ErrIntegrity)
	}
	defer in.Close()
	// O sufixo mantém .exe, exigido pelo Windows para executar o teste.
	out, err := os.CreateTemp(filepath.Dir(i.Path()), ".new-*-"+i.pkg.Binary)
	if err != nil {
		return err
	}
	temp := out.Name()
	defer os.Remove(temp)
	_, err = io.Copy(out, io.LimitReader(in, i.pkg.BinarySize+1))
	if err == nil {
		err = out.Sync()
	}
	if err = errors.Join(err, out.Close()); err != nil {
		return err
	}
	if err = verify(ctx, temp, i.pkg.BinarySize, i.pkg.BinarySHA256); err != nil {
		return err
	}
	if err = os.Chmod(temp, 0700); err != nil {
		return err
	}
	if err = i.probe(ctx, temp); err != nil {
		return err
	}
	if err = os.Rename(temp, i.Path()); err != nil {
		return err
	}
	return filesystem.SyncDir(filepath.Dir(i.Path()))
}

// probe confirma que o sistema consegue executar o arquivo já conferido.
func probe(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "version").Output()
	if err != nil {
		return fmt.Errorf("rclone verificado não pôde ser executado: %w", err)
	}
	first, _, _ := strings.Cut(string(out), "\n")
	if strings.TrimSpace(first) != "rclone "+Version {
		return fmt.Errorf("%w: versão inesperada", ErrIntegrity)
	}
	return nil
}

func verify(ctx context.Context, path string, size int64, digest string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return ErrIntegrity
	}
	h := sha256.New()
	if _, err = io.Copy(h, contextReader{ctx, f}); err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != digest {
		return ErrIntegrity
	}
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}
