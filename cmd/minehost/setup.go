package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
)

var errLink = errors.New("Link inválido. Use minehost://group/PROJETO/GRUPO.")

func setupInvite(ctx context.Context, dir string, in io.Reader, out io.Writer) error {
	lines := bufio.NewScanner(in)
	prompt := func(message string) string {
		fmt.Fprintln(out, message)
		if !lines.Scan() {
			return ""
		}
		return strings.TrimSpace(lines.Text())
	}
	key, err := group.ParseLink(prompt("Cole o link permanente do grupo."))
	if err != nil {
		return errLink
	}
	fmt.Fprintf(out, "Projeto %s · Grupo %s\n", key.ProjectID, key.GroupID)
	if prompt("Digite consultar para verificar o convite com a conta do supervisor.") != "consultar" {
		fmt.Fprintln(out, "Consulta cancelada.")
		return nil
	}
	c, err := client.Open(filepath.Join(dir, "run"))
	if err != nil {
		return err
	}
	defer c.Close()
	read, cancel := context.WithTimeout(ctx, 20*time.Second)
	offer, err := c.PreviewInvitation(read, key)
	cancel()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Papel OPERATOR · Vencimento %s\n", time.UnixMilli(offer.ExpiresMS).UTC().Format(time.RFC3339))
	fmt.Fprintln(out, "O Firebase verifica a validade. O ingresso não concede acesso ao Drive.")
	var action string
	switch prompt("Digite aceitar ou recusar. Enter cancela sem consumir o convite.") {
	case "aceitar":
		action = "ACCEPT"
	case "recusar":
		action = "DECLINE"
	default:
		fmt.Fprintln(out, "Decisão cancelada.")
		return nil
	}
	decision, stop := context.WithTimeout(ctx, time.Minute)
	defer stop()
	if err = c.DecideInvitation(decision, key, offer, action); err != nil {
		return err
	}
	if action == "ACCEPT" {
		fmt.Fprintf(out, "Aceite confirmado. Para selecionar, use minehost group select %s --dir DIRETÓRIO.\n", key.GroupID)
	} else {
		fmt.Fprintln(out, "Recusa confirmada. Um novo ingresso exige outro convite.")
	}
	return nil
}
