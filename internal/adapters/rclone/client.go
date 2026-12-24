package rclone

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// CommandError informa a falha sem repetir a saída do rclone, que pode conter
// URLs autenticadas ou dados da conta.
type CommandError struct{ ExitCode int }

func (e *CommandError) Error() string {
	return fmt.Sprintf("rclone encerrou com código %d", e.ExitCode)
}

// Client executa somente o rclone verificado com a configuração do Minehost.
type Client struct {
	installer *Installer
	config    *Config
}

// NewClient recebe as dependências já resolvidas para a instalação.
func NewClient(i *Installer, c *Config) *Client { return &Client{installer: i, config: c} }

// Run exige executável íntegro e configuração criptografada a cada comando.
// args não pode conter segredos, pois outros processos podem consultá-los.
func (c *Client) Run(ctx context.Context, stdin io.Reader, args ...string) ([]byte, error) {
	if err := c.installer.Verify(ctx); err != nil {
		return nil, err
	}
	// Liberar a trava antes do comando, pois um envio pode durar muitos minutos.
	c.config.mu.Lock()
	secret, err := c.config.password(ctx)
	c.config.mu.Unlock()
	if err != nil {
		return nil, err
	}
	base := []string{"--config", c.config.path, "--ask-password=false"}
	cmd := exec.CommandContext(ctx, c.installer.Path(), append(base, args...)...)
	// O ambiente do processo filho só é legível pela mesma conta do sistema.
	cmd.Env = append(cleanEnv(os.Environ()), "RCLONE_CONFIG_PASS="+secret)
	cmd.Stdin = stdin
	var out bytes.Buffer
	cmd.Stdout = &out
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, &CommandError{exit.ExitCode()}
		}
		return nil, err
	}
	return out.Bytes(), nil
}

// cleanEnv remove opções herdadas que mudariam o destino, a configuração ou o
// registro de logs. O Windows não diferencia maiúsculas nesses nomes.
func cleanEnv(env []string) []string {
	var clean []string
	for _, v := range env {
		name := strings.ToUpper(v)
		if !strings.HasPrefix(name, "RCLONE_") && !strings.HasPrefix(name, "_RCLONE_") {
			clean = append(clean, v)
		}
	}
	return clean
}
