package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func acknowledgeIsolation(ctx context.Context, dir string, w supervisor.World, id string, in io.Reader, out io.Writer) error {
	c, err := client.Open(filepath.Join(dir, "run"))
	if err != nil {
		return err
	}
	defer c.Close()
	read, cancel := context.WithTimeout(ctx, 15*time.Second)
	op, err := c.Lookup(read, w, "", id)
	cancel()
	if err != nil {
		return err
	}
	if op.Failure == nil || (op.Failure.Code != "DIVERGENT" && op.Failure.Code != "ISOLATION_ACKNOWLEDGED") {
		return &client.CommandError{Code: "INVALID_TRANSITION", Message: "A operação não está isolada."}
	}
	fmt.Fprintf(out, "Projeto %s · Grupo %s\nMundo %s\nOperação %s · Sessão %s\n", w.Key.ProjectID, w.Key.GroupID, w.WorldID, id, op.SessionID)
	fmt.Fprintln(out, "O encerramento é apenas local: não confirma a publicação, não altera a partida atual e preserva os arquivos isolados.")
	fmt.Fprintln(out, "Digite reconhecer para encerrar a pendência. Enter cancela.")
	lines := bufio.NewScanner(in)
	if !lines.Scan() || strings.TrimSpace(lines.Text()) != "reconhecer" {
		if err = lines.Err(); err != nil {
			return err
		}
		fmt.Fprintln(out, "Reconhecimento cancelado.")
		return nil
	}
	write, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	if _, err = c.AcknowledgeIsolation(write, w, id, true); err != nil {
		return err
	}
	fmt.Fprintln(out, "Pendência local encerrada. Publicação não confirmada; arquivos isolados preservados.")
	return nil
}
