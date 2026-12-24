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
	"time"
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

// Run devolve a saída de comandos curtos. Usar stream para conteúdo de objetos.
func (c *Client) Run(ctx context.Context, stdin io.Reader, args ...string) ([]byte, error) {
	var out bytes.Buffer
	if err := c.stream(ctx, stdin, &out, args...); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// stream exige executável íntegro e configuração criptografada a cada comando.
// args não pode conter segredos, pois outros processos podem consultá-los.
func (c *Client) stream(ctx context.Context, stdin io.Reader, stdout io.Writer, args ...string) error {
	if err := c.installer.Verify(ctx); err != nil {
		return err
	}
	// Liberar a trava antes do comando, pois um envio pode durar muitos minutos.
	c.config.mu.Lock()
	secret, err := c.config.password(ctx)
	c.config.mu.Unlock()
	if err != nil {
		return err
	}
	// O diário controla as novas tentativas. O rclone repete só chamadas internas.
	base := []string{"--config", c.config.path, "--ask-password=false", "--retries=1"}
	cmd := exec.CommandContext(ctx, c.installer.Path(), append(base, args...)...)
	// O ambiente do processo filho só é legível pela mesma conta do sistema.
	cmd.Env = append(cleanEnv(os.Environ()), "RCLONE_CONFIG_PASS="+secret)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	// Encerrar a espera se a origem continuar bloqueada após o cancelamento.
	cmd.WaitDelay = 5 * time.Second
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return &CommandError{exit.ExitCode()}
		}
		return err
	}
	return nil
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
