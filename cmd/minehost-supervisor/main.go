// Composição do supervisor local em primeiro plano para a integração da M3A.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func main() {
	dir := flag.String("dir", "", "diretório absoluto e privado de desenvolvimento")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: minehost-supervisor -dir DIRETÓRIO")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *dir == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, *dir, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Falha no supervisor local.", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir string, out io.Writer) (err error) {
	if err = ipc.EnsurePrivateDir(dir); err != nil {
		return err
	}
	server, err := ipc.Listen(filepath.Join(dir, "run"), 128)
	if err != nil {
		return fmt.Errorf("confira se já há uma instância ou uma recuperação pendente: %w", err)
	}
	defer func() {
		if err != nil {
			server.Events.Publish(supervisor.Failed)
		} else {
			server.Events.Publish(supervisor.Stopped)
		}
		err = errors.Join(err, server.Close())
	}()
	db, err := sqlite.Open(dir)
	if err != nil {
		return errors.New("não foi possível abrir o diário local")
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	pending, err := db.PendingIDs()
	if err != nil {
		return errors.New("não foi possível conferir as operações pendentes")
	}
	// Rede e Partida permanecem indisponíveis enquanto os serviços não estão integrados.
	state := supervisor.Degraded
	if len(pending) > 0 {
		state = supervisor.Recovering
	}
	if err = server.Events.Publish(state); err != nil {
		return err
	}
	fmt.Fprintf(out, "Supervisor %s · pendências: %d · somente consulta local\n", state, len(pending))
	select {
	case <-ctx.Done():
		return server.Events.Publish(supervisor.Stopping)
	case <-server.Done():
		return errors.New("canal local encerrado inesperadamente")
	}
}
