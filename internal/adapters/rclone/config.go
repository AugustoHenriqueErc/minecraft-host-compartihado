package rclone

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"golang.org/x/crypto/nacl/secretbox"
)

var (
	// ErrPasswordMissing indica configuração existente sem a senha no cofre.
	// Preservar o arquivo e orientar o desbloqueio ou uma nova autorização.
	ErrPasswordMissing = errors.New("senha da configuração do rclone ausente no cofre")
	// ErrConfigUnreadable indica senha incorreta ou configuração corrompida.
	ErrConfigUnreadable = errors.New("configuração do rclone não pôde ser aberta")
	// ErrPlaintext bloqueia uma configuração sem criptografia. O rclone ignora
	// a senha nesse caso e gravaria as autorizações em texto puro.
	ErrPlaintext = errors.New("configuração do rclone sem criptografia")
	// ErrConfigMissing exige preparar a configuração antes do uso.
	ErrConfigMissing = errors.New("configuração do rclone ainda não preparada")
)

const (
	encryptedHeader = "RCLONE_ENCRYPT_V0:"
	maxConfigSize   = 1 << 20
	nonceSize       = 24
)

// PasswordStore guarda no cofre do sistema a senha de cada instalação.
// found falso exige ausência confirmada. Cofre bloqueado deve devolver erro.
type PasswordStore interface {
	Load(ctx context.Context, installationID string) (secret string, found bool, err error)
	Save(ctx context.Context, installationID, secret string) error
}

// Config controla o arquivo criptografado exclusivo do Minehost.
type Config struct {
	mu                   sync.Mutex
	path, installationID string
	store                PasswordStore
}

// NewConfig usa o UUID persistente da instalação para localizar a senha.
func NewConfig(path, installationID string, store PasswordStore) (*Config, error) {
	if installationID == "" || store == nil {
		return nil, errors.New("instalação ou cofre ausente")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	return &Config{path: abs, installationID: installationID, store: store}, nil
}

// Prepare cria a senha e o arquivo criptografado na primeira configuração.
// Nunca substitui um arquivo existente nem troca uma senha já guardada.
func (c *Config) Prepare(ctx context.Context) error {
	return c.prepare(ctx, nil)
}

func (c *Config) prepare(ctx context.Context, initial []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := c.password(ctx)
	if !errors.Is(err, ErrConfigMissing) {
		if err == nil && initial != nil {
			return fs.ErrExist
		}
		return err
	}
	secret, found, err := c.store.Load(ctx, c.installationID)
	if err != nil {
		return err
	}
	if !found {
		// Guardar antes de criar o arquivo permite retomar após uma queda.
		if secret, err = newPassword(); err != nil {
			return err
		}
		if err = c.store.Save(ctx, c.installationID, secret); err != nil {
			return err
		}
		saved, found, err := c.store.Load(ctx, c.installationID)
		if err != nil {
			return err
		}
		if !found || saved != secret {
			return ErrPasswordMissing
		}
	}
	return c.create(secret, initial)
}

// password devolve a senha somente se ela abrir o arquivo atual.
func (c *Config) password(ctx context.Context) (string, error) {
	data, err := c.read()
	if err != nil {
		return "", err
	}
	box, err := parse(data)
	if err != nil {
		return "", err
	}
	secret, found, err := c.store.Load(ctx, c.installationID)
	if err != nil {
		return "", err
	}
	if !found {
		return "", ErrPasswordMissing
	}
	var nonce [nonceSize]byte
	copy(nonce[:], box)
	key := configKey(secret)
	if _, ok := secretbox.Open(nil, box[nonceSize:], &nonce, &key); !ok {
		return "", ErrConfigUnreadable
	}
	return secret, nil
}

func (c *Config) read() ([]byte, error) {
	f, err := os.Open(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrConfigMissing
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxConfigSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxConfigSize {
		return nil, ErrConfigUnreadable
	}
	return data, nil
}

func (c *Config) create(secret string, initial []byte) (err error) {
	var nonce [nonceSize]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return err
	}
	key := configKey(secret)
	box := secretbox.Seal(nonce[:], initial, &nonce, &key)
	content := "# Encrypted rclone configuration File\n\n" + encryptedHeader + "\n" + base64.StdEncoding.EncodeToString(box)

	dir := filepath.Dir(c.path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// CreateTemp usa permissão 0600. No Windows vale a ACL do perfil do usuário.
	f, err := os.CreateTemp(dir, ".rclone-*.conf")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(content)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if _, err = os.Lstat(c.path); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(ErrConfigUnreadable, err)
	}
	if err = os.Rename(f.Name(), c.path); err != nil {
		return err
	}
	return filesystem.SyncDir(dir)
}

// parse separa o conteúdo cifrado conforme o formato V0 do rclone.
func parse(data []byte) ([]byte, error) {
	r := bufio.NewReader(bytes.NewReader(data))
	for {
		line, err := r.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == encryptedHeader {
			break
		}
		if strings.HasPrefix(line, "RCLONE_ENCRYPT_V") {
			return nil, ErrConfigUnreadable
		}
		if err != nil || (line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, ";")) {
			return nil, ErrPlaintext
		}
	}
	box, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, r))
	if err != nil || len(box) < nonceSize+secretbox.Overhead {
		return nil, ErrConfigUnreadable
	}
	return box, nil
}

// configKey repete a derivação do rclone. A senha gerada é ASCII e dispensa a
// normalização Unicode que ele aplica a senhas digitadas.
func configKey(secret string) [32]byte {
	return sha256.Sum256([]byte("[" + secret + "][rclone-config]"))
}

func newPassword() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("gerar senha da configuração: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
