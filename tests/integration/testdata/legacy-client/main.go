// Compilado pelo ensaio com os pacotes originais de 7316fa9, fora da árvore atual.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 3 {
		return errors.New("modo e diretório obrigatórios")
	}
	mode, dir := os.Args[1], os.Args[2]
	if mode == "server" {
		s, err := ipc.Listen(dir, 8)
		if err != nil {
			return err
		}
		defer s.Close()
		if err = s.Events.Publish(supervisor.Running); err != nil {
			return err
		}
		fmt.Println("ready")
		var done [1]byte
		_, err = io.ReadFull(os.Stdin, done[:])
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		return s.Close()
	}
	if mode != "client" || len(os.Args) != 8 {
		return errors.New("argumentos do cliente inválidos")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c, err := client.Open(dir)
	if err != nil {
		return err
	}
	defer c.Close()
	state, err := c.Status(ctx)
	if err != nil {
		return err
	}
	if state.State != supervisor.Running {
		return errors.New("estado incompatível")
	}
	end := errors.New("snapshot recebido")
	err = c.Watch(ctx, supervisor.Cursor{}, func(snapshot supervisor.Update) error {
		if snapshot != state {
			return errors.New("snapshot divergente")
		}
		return end
	})
	if !errors.Is(err, end) {
		return fmt.Errorf("assinatura incompatível: %v", err)
	}
	conn, err := ipc.Dial(dir)
	if err != nil {
		return err
	}
	defer conn.Close()
	r, err := v1.NewSupervisorServiceClient(conn).GetOperation(ctx, &v1.GetOperationRequest{
		World:  &v1.World{ProjectId: os.Args[3], GroupId: os.Args[4], WorldId: os.Args[5]},
		Lookup: &v1.GetOperationRequest_RequestId{RequestId: os.Args[6]},
	})
	if err != nil {
		return err
	}
	op := r.GetOperation()
	if op.GetOperationId() != os.Args[7] || op.GetRequestId() != os.Args[6] || op.GetStatus() != "COMPLETED" || op.GetFailure() != nil {
		return errors.New("operação incompatível")
	}
	if len(op.ProtoReflect().GetUnknown()) == 0 {
		return errors.New("campos aditivos não exercitados")
	}
	return nil
}
