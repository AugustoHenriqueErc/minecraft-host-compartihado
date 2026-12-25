package main

import (
	"context"
	"fmt"
	"io"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
)

func showGroups(ctx context.Context, c *client.Client, out io.Writer) error {
	groups, err := c.ListGroups(ctx)
	if err != nil {
		return err
	}
	if len(groups) == 0 {
		fmt.Fprintln(out, "Nenhum grupo conhecido com acesso confirmado. Se souber o ID, use minehost group select ID.")
		return nil
	}
	fmt.Fprintln(out, "Grupos conhecidos nesta instalação com acesso confirmado")
	for _, g := range groups {
		fmt.Fprintf(out, "Projeto %s · Grupo %s · Papel %s\n", g.Key.ProjectID, g.Key.GroupID, g.Role)
	}
	return nil
}

func showWorlds(ctx context.Context, c *client.Client, out io.Writer) error {
	key, worlds, err := c.ListWorlds(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Projeto %s · Grupo %s\n", key.ProjectID, key.GroupID)
	if len(worlds) == 0 {
		fmt.Fprintln(out, "Nenhum mundo publicado.")
		return nil
	}
	for _, w := range worlds {
		fmt.Fprintf(out, "%q · ID %s · Revisão %s\n", w.Name, w.ID, w.Head)
	}
	fmt.Fprintln(out, "Modo e versão indisponíveis no catálogo atual.")
	return nil
}
