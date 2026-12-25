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

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/keyring"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func main() {
	dir := flag.String("dir", "", "diretório absoluto e privado de desenvolvimento")
	var login loginOptions
	flag.StringVar(&login.web, "firebase", "", "arquivo JSON da configuração Web do Firebase")
	flag.StringVar(&login.desktop, "oauth", "", "arquivo JSON do cliente OAuth Desktop")
	flag.BoolVar(&login.interactive, "login", false, "abrir o navegador para selecionar a conta Firebase")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: minehost-supervisor -dir DIRETÓRIO [-firebase JSON -oauth JSON [-login]]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *dir == "" || flag.NArg() != 0 || (login.web == "") != (login.desktop == "") || login.interactive && login.web == "" {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, *dir, os.Stdout, login)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Falha no supervisor local.", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir string, out io.Writer, login loginOptions) (err error) {
	if err = ipc.EnsurePrivateDir(dir); err != nil {
		return err
	}
	server, err := ipc.Listen(filepath.Join(dir, "run"), 128)
	if err != nil {
		return fmt.Errorf("confira se já há uma instância ou uma recuperação pendente: %w", err)
	}
	var db *sqlite.Store
	defer func() {
		if err != nil {
			server.Events.Publish(supervisor.Failed)
		} else {
			server.Events.Publish(supervisor.Stopped)
		}
		err = errors.Join(err, server.Close())
		if db != nil {
			err = errors.Join(err, db.Close())
		}
	}()
	db, err = sqlite.Open(dir)
	if err != nil {
		return errors.New("não foi possível abrir o diário local")
	}

	pending, err := db.PendingIDs()
	if err != nil {
		return errors.New("não foi possível conferir as operações pendentes")
	}
	if login.web != "" {
		for _, id := range pending {
			op, readErr := db.Get(id)
			if readErr != nil {
				return errors.New("não foi possível verificar a conta pendente")
			}
			if login.required.UID != "" && (login.required.UID != op.Lease.UID || login.required.ProjectID != op.Lease.Key.ProjectID) {
				return errPendingAccount
			}
			login.required.UID = op.Lease.UID
			login.required.ProjectID = op.Lease.Key.ProjectID
		}
		login.selections = db
		catalog, loginErr := login.connect(ctx, dir, keyring.NewFirebaseStore(), openBrowser)
		if loginErr != nil {
			return loginErr
		}
		if catalog != nil {
			server.SetCatalog(catalog)
			fmt.Fprintln(out, "Consulta e seleção local por ID disponíveis.")
		}
		fmt.Fprintln(out, "Sessão Firebase confirmada. O acesso ao grupo exige verificação separada.")
	}
	// Rede e Partida permanecem indisponíveis enquanto os serviços não estão integrados.
	state := supervisor.Degraded
	if len(pending) > 0 {
		state = supervisor.Recovering
	}
	if err = server.Events.Publish(state); err != nil {
		return err
	}
	fmt.Fprintf(out, "Supervisor %s · pendências: %d · hospedagem indisponível\n", state, len(pending))
	select {
	case <-ctx.Done():
		return server.Events.Publish(supervisor.Stopping)
	case <-server.Done():
		return errors.New("canal local encerrado inesperadamente")
	}
}
