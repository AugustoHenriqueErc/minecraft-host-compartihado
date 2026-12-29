package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

func addMatchCommands(root *cobra.Command, dir *string, attempted *bool, out io.Writer) {
	for _, name := range []string{"start", "stop", "operation"} {
		var w supervisor.World
		var requestID, base string
		var byRequest bool
		cmd := &cobra.Command{Use: name, Args: cobra.NoArgs}
		switch name {
		case "start":
			cmd.Short = "Inicie a hospedagem da revisão indicada."
			cmd.Flags().StringVar(&base, "base", "", "`ID` da revisão publicada (UUIDv7)")
		case "stop":
			cmd.Use = "stop SESSÃO"
			cmd.Short = "Salve e encerre a sessão indicada."
			cmd.Args = cobra.ExactArgs(1)
		case "operation":
			cmd.Use = "operation ID"
			cmd.Short = "Consulte uma operação ou solicitação existente."
			cmd.Args = cobra.ExactArgs(1)
			cmd.Flags().BoolVar(&byRequest, "request", false, "Consultar pelo ID da solicitação")
		}
		if name != "operation" {
			cmd.Flags().StringVar(&requestID, "request-id", "", "`ID` estável para repetir ou consultar a mesma solicitação")
		}
		cmd.Flags().StringVar(&w.Key.ProjectID, "project", "", "`ID` do projeto Firebase")
		cmd.Flags().StringVar(&w.Key.GroupID, "group", "", "`ID` do grupo")
		cmd.Flags().StringVar(&w.WorldID, "world", "", "`ID` do mundo (UUIDv7)")
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			valid := filepath.IsAbs(*dir) && w.Valid()
			switch name {
			case "start":
				valid = valid && supervisor.ValidWorldID(base)
			case "stop":
				id, err := uuid.Parse(args[0])
				valid = valid && err == nil && id.Version() == 4 && id.Variant() == uuid.RFC4122 && id.String() == args[0]
			case "operation":
				valid = valid && group.ValidID(args[0])
			}
			if name != "operation" && (cmd.Flags().Changed("request-id") || requestID != "") {
				valid = valid && group.ValidID(requestID)
			}
			if !valid {
				return errors.New("argumentos inválidos")
			}
			*attempted = true
			ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Second)
			defer cancel()
			c, err := client.Open(filepath.Join(*dir, "run"))
			if err != nil {
				return err
			}
			defer c.Close()
			if name == "operation" {
				request, operation := "", args[0]
				if byRequest {
					request, operation = args[0], ""
				}
				op, err := c.Lookup(ctx, w, request, operation)
				if err != nil {
					return err
				}
				showOperation(out, op)
				return nil
			}
			if requestID == "" {
				requestID = uuid.NewString()
			}
			// Emitir o identificador antes do envio permite consultar uma resposta perdida.
			if _, err = fmt.Fprintln(out, "Solicitação", requestID); err != nil {
				return err
			}
			request := supervisor.Command{World: w, RequestID: requestID, BaseRevisionID: base}
			if name == "stop" {
				request.SessionID = args[0]
			}
			op, err := c.Submit(ctx, request)
			if err != nil {
				fmt.Fprintf(out, "Consulte com minehost operation %s --request e os mesmos --dir, --project, --group e --world antes de repetir.\n", requestID)
				return err
			}
			showOperation(out, op)
			if op.Failure != nil {
				return op.Failure
			}
			return nil
		}
		root.AddCommand(cmd)
	}
}

func showOperation(out io.Writer, op client.Operation) {
	fmt.Fprintf(out, "Operação %s · Estado %s\n", op.OperationID, op.Status)
	if op.RequestID != "" {
		fmt.Fprintln(out, "Solicitação", op.RequestID)
	}
	if op.SessionID != "" {
		fmt.Fprintln(out, "Sessão", op.SessionID)
	}
	if op.PublicationID != "" {
		fmt.Fprintf(out, "Publicação %s · consulte essa operação para confirmar a publicação.\n", op.PublicationID)
	}
	if op.Failure != nil {
		fmt.Fprintln(out, op.Failure.Code, op.Failure.Message, op.Failure.Action)
	}
}
