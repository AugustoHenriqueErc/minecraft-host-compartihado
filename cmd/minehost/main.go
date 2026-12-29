// CLI independente do Minehost para consulta e controle pelo supervisor.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/spf13/cobra"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := execute(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func execute(ctx context.Context, args []string, in io.Reader, out, diagnostic io.Writer) int {
	var dir string
	var w supervisor.World
	root := &cobra.Command{Use: "minehost", Short: "Consulte o supervisor e controle a hospedagem local.", SilenceErrors: true, SilenceUsage: true}
	root.SetOut(out)
	root.SetErr(diagnostic)
	root.SetArgs(args)
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringVar(&dir, "dir", "", "`Diretório` absoluto do supervisor")
	root.PersistentFlags().BoolP("help", "h", false, "Mostrar ajuda")
	root.SetHelpFunc(help)
	root.SetHelpCommand(&cobra.Command{Use: "help", Short: "Mostrar ajuda de um comando", RunE: func(cmd *cobra.Command, args []string) error {
		target, rest, err := root.Find(args)
		if err != nil || len(rest) > 0 {
			return errors.New("comando inválido")
		}
		return target.Help()
	}})
	local := &cobra.Command{Use: "supervisor", Short: "Consulte a instância local."}
	state := &cobra.Command{Use: "status", Short: "Mostre o estado observado do supervisor.", Args: cobra.NoArgs}
	world := &cobra.Command{Use: "status", Short: "Consulte a revisão publicada e seu papel no grupo.", Args: cobra.NoArgs}
	world.Flags().StringVar(&w.Key.ProjectID, "project", "", "`ID` do projeto Firebase")
	world.Flags().StringVar(&w.Key.GroupID, "group", "", "`ID` do grupo")
	world.Flags().StringVar(&w.WorldID, "world", "", "`ID` do mundo (UUIDv7)")
	local.Args = cobra.NoArgs
	local.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
	local.AddCommand(state)
	setup := &cobra.Command{Use: "setup", Short: "Cole um link de grupo e confirme a decisão sobre o convite.", Args: cobra.NoArgs}
	root.AddCommand(local, world, setup)
	var isolationWorld supervisor.World
	isolation := &cobra.Command{Use: "acknowledge-isolation ID", Short: "Reconheça uma pendência isolada, preservando seus arquivos.", Args: cobra.ExactArgs(1)}
	isolation.Flags().StringVar(&isolationWorld.Key.ProjectID, "project", "", "`ID` do projeto Firebase")
	isolation.Flags().StringVar(&isolationWorld.Key.GroupID, "group", "", "`ID` do grupo")
	isolation.Flags().StringVar(&isolationWorld.WorldID, "world", "", "`ID` do mundo (UUIDv7)")
	root.AddCommand(isolation)
	addSelection := func(name, description, listHelp string) (*cobra.Command, *cobra.Command) {
		parent := &cobra.Command{Use: name, Short: listHelp + " " + description, Args: cobra.NoArgs, RunE: local.RunE}
		choose := &cobra.Command{Use: "select ID", Short: description, Args: cobra.ExactArgs(1)}
		list := &cobra.Command{Use: "list", Short: listHelp, Args: cobra.NoArgs}
		parent.AddCommand(choose, list)
		root.AddCommand(parent)
		return choose, list
	}
	selectGroup, listGroups := addSelection("group", "Selecione o grupo do projeto autenticado.", "Liste os grupos conhecidos com acesso confirmado.")
	selectWorld, listWorlds := addSelection("world", "Selecione um mundo do grupo atual.", "Liste os mundos do grupo atual.")
	var attempted bool
	addMatchCommands(root, &dir, &attempted, out)
	isolation.RunE = func(cmd *cobra.Command, args []string) error {
		if !filepath.IsAbs(dir) || !isolationWorld.Valid() || !group.ValidID(args[0]) {
			return errors.New("argumentos inválidos")
		}
		attempted = true
		return acknowledgeIsolation(cmd.Context(), dir, isolationWorld, args[0], in, out)
	}
	query := func(cmd *cobra.Command, args []string) error {
		explicit := cmd.Flags().Changed("project") || cmd.Flags().Changed("group") || cmd.Flags().Changed("world")
		if !filepath.IsAbs(dir) || cmd == world && explicit && !w.Valid() || cmd == selectGroup && !group.ValidID(args[0]) || cmd == selectWorld && !supervisor.ValidWorldID(args[0]) {
			return errors.New("argumentos inválidos")
		}
		attempted = true
		if cmd == setup {
			return setupInvite(cmd.Context(), dir, in, out)
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Second)
		defer cancel()
		c, err := client.Open(filepath.Join(dir, "run"))
		if err != nil {
			return err
		}
		defer c.Close()
		if cmd == listGroups {
			return showGroups(ctx, c, out)
		}
		if cmd == listWorlds {
			return showWorlds(ctx, c, out)
		}
		if cmd == state {
			u, err := c.Status(ctx)
			if err != nil {
				return err
			}
			fmt.Fprintln(out, "Supervisor", u.State)
			return nil
		}
		if cmd == selectGroup || cmd == selectWorld {
			if cmd == selectGroup {
				w.Key.GroupID = args[0]
			} else {
				w, err = c.Selection(ctx, true)
				if err != nil {
					return err
				}
				w.WorldID = args[0]
			}
			selected, err := c.Select(ctx, w)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Projeto %s · Grupo %s\n", selected.Key.ProjectID, selected.Key.GroupID)
			if selected.WorldID != "" {
				fmt.Fprintln(out, "Mundo", selected.WorldID)
			}
			return nil
		}
		if !explicit {
			w, err = c.Selection(ctx, false)
			if err != nil {
				return err
			}
			if w.WorldID == "" {
				return &client.CommandError{Code: "NO_WORLD", Message: "Mundo não selecionado.", Action: "Use minehost world select ID."}
			}
		}
		info, err := c.GetWorld(ctx, w)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Projeto %s · Grupo %s\nMundo %s\nRevisão publicada %s\nPapel %s\nPartida UNKNOWN (estado indisponível)\n", w.Key.ProjectID, w.Key.GroupID, w.WorldID, info.Head, info.Role)
		return nil
	}
	setup.RunE = query
	state.RunE = query
	world.RunE = query
	selectGroup.RunE = query
	selectWorld.RunE = query
	listGroups.RunE = query
	listWorlds.RunE = query
	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		return 0
	}
	if !attempted {
		fmt.Fprintln(diagnostic, "Comando ou argumentos inválidos. Consulte minehost --help.")
		return 2
	}
	if cmd == state {
		fmt.Fprintln(out, "Supervisor UNKNOWN")
	}
	var failure *client.CommandError
	switch {
	case errors.As(err, &failure):
		fmt.Fprintln(diagnostic, failure.Code, failure.Message, failure.Action)
	case errors.Is(err, errLink):
		fmt.Fprintln(diagnostic, err)
		return 2
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(diagnostic, "Consulta cancelada.")
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintln(diagnostic, "Tempo de consulta esgotado.")
	case errors.Is(err, client.ErrUnauthorized), errors.Is(err, client.ErrInvalidStatus):
		fmt.Fprintln(diagnostic, err)
	default:
		fmt.Fprintln(diagnostic, "Não foi possível consultar o supervisor. Confira --dir e o acesso ao canal local.")
	}
	return 1
}

func help(cmd *cobra.Command, _ []string) {
	cmd.InheritedFlags()
	out := cmd.OutOrStdout()
	fmt.Fprintln(out, cmd.Short)
	fmt.Fprint(out, "\nUso\n  ", cmd.CommandPath())
	if cmd.HasAvailableSubCommands() {
		fmt.Fprintln(out, " COMANDO\n\nComandos")
		for _, sub := range cmd.Commands() {
			if sub.IsAvailableCommand() {
				fmt.Fprintf(out, "  %-14s %s\n", sub.Name(), sub.Short)
			}
		}
	} else {
		if cmd.Name() == "select" || cmd.Name() == "acknowledge-isolation" || cmd.Name() == "operation" {
			fmt.Fprint(out, " ID")
		}
		if cmd.Name() == "stop" {
			fmt.Fprint(out, " SESSÃO")
		}
		if cmd.Name() == "start" {
			fmt.Fprint(out, " --base ID")
		}
		fmt.Fprint(out, " --dir DIRETÓRIO")
		if cmd.Flags().Lookup("world") != nil {
			if cmd.Name() == "acknowledge-isolation" || cmd.Name() == "start" || cmd.Name() == "stop" || cmd.Name() == "operation" {
				fmt.Fprint(out, " --project ID --group ID --world ID")
			} else {
				fmt.Fprint(out, " [--project ID --group ID --world ID]")
			}
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintln(out, "\nOpções")
	fmt.Fprint(out, cmd.Flags().FlagUsages())
}
