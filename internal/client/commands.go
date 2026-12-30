package client

import (
	"context"
	"errors"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Operation struct {
	Failure                                          *CommandError
	RequestID, OperationID, SessionID, PublicationID string
	Status                                           session.Status
}

type CommandError struct {
	Category, Code, Message, Action string
	Retryable                       bool
}

func (e *CommandError) Error() string { return e.Message }

func commandError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s := status.Convert(err)
	for _, detail := range s.Details() {
		if f, ok := detail.(*v1.Failure); ok {
			return &CommandError{f.Category, f.Code, f.Message, f.Action, f.Retryable}
		}
	}
	if s.Code() == codes.Unimplemented {
		return &CommandError{Category: "PROCESS", Code: "NOT_READY", Message: "Controle de partida indisponível.", Action: "Confira o supervisor."}
	}
	return callError(ctx, err)
}

func target(w supervisor.World) *v1.World {
	return &v1.World{ProjectId: w.Key.ProjectID, GroupId: w.Key.GroupID, WorldId: w.WorldID}
}

func receipt(op *v1.Operation, requestID, operationID string) (Operation, error) {
	if op.GetOperationId() == "" || op.Status == "" || requestID != "" && op.RequestId != requestID || operationID != "" && op.OperationId != operationID {
		return Operation{}, ErrInvalidStatus
	}
	switch session.Status(op.Status) {
	case session.Pending, session.Executing, session.Waiting, session.Reconciling, session.Blocked, session.Cancelling, session.Cancelled, session.Completed, session.Failed:
	default:
		return Operation{}, ErrInvalidStatus
	}
	result := Operation{RequestID: op.RequestId, OperationID: op.OperationId, SessionID: op.SessionId, PublicationID: op.PublicationId, Status: session.Status(op.Status)}
	if f := op.Failure; f != nil {
		result.Failure = &CommandError{f.Category, f.Code, f.Message, f.Action, f.Retryable}
	}
	return result, nil
}

func (c *Client) Lookup(ctx context.Context, w supervisor.World, requestID, operationID string) (Operation, error) {
	if (requestID == "") == (operationID == "") {
		return Operation{}, session.ErrInvalid
	}
	req := &v1.GetOperationRequest{World: target(w)}
	if requestID != "" {
		req.Lookup = &v1.GetOperationRequest_RequestId{RequestId: requestID}
	} else {
		req.Lookup = &v1.GetOperationRequest_OperationId{OperationId: operationID}
	}
	r, err := c.remote.GetOperation(ctx, req)
	if err != nil {
		return Operation{}, commandError(ctx, err)
	}
	return receipt(r.Operation, requestID, operationID)
}

// AcknowledgeIsolation pode ser repetido pelo mesmo ID após resposta perdida.
func (c *Client) AcknowledgeIsolation(ctx context.Context, w supervisor.World, id string, confirmed bool) (Operation, error) {
	if !w.Valid() || !group.ValidID(id) || !confirmed {
		return Operation{}, session.ErrInvalid
	}
	r, err := c.remote.AcknowledgeIsolation(ctx, &v1.AcknowledgeIsolationRequest{World: target(w), OperationId: id, Confirmed: confirmed})
	if err != nil {
		return Operation{}, commandError(ctx, err)
	}
	return receipt(r.Operation, "", id)
}

// Submit devolve o ID gerado mesmo quando o prazo termina. Se a resposta se
// perder, consulta o pedido sem repetir o comando com efeitos.
func (c *Client) Submit(ctx context.Context, cmd supervisor.Command) (Operation, error) {
	if (cmd.BaseRevisionID == "") == (cmd.SessionID == "") {
		return Operation{}, session.ErrInvalid
	}
	if cmd.RequestID == "" {
		cmd.RequestID = uuid.NewString()
	}
	pending := Operation{RequestID: cmd.RequestID}
	current, err := c.Status(ctx)
	if err != nil {
		return pending, err
	}
	if current.State != supervisor.Running {
		return pending, &CommandError{Category: "CONFLICT", Code: "NOT_READY", Message: "Supervisor indisponível para alterações.", Action: "Aguarde a sincronização."}
	}
	var op *v1.Operation
	if cmd.SessionID == "" {
		var r *v1.StartResponse
		r, err = c.remote.Start(ctx, &v1.StartRequest{World: target(cmd.World), RequestId: cmd.RequestID, BaseRevisionId: cmd.BaseRevisionID})
		op = r.GetOperation()
	} else {
		var r *v1.StopResponse
		r, err = c.remote.Stop(ctx, &v1.StopRequest{World: target(cmd.World), RequestId: cmd.RequestID, SessionId: cmd.SessionID})
		op = r.GetOperation()
	}
	if err == nil {
		result, receiptErr := receipt(op, cmd.RequestID, "")
		if receiptErr != nil {
			return pending, receiptErr
		}
		return result, nil
	}
	err = commandError(ctx, err)
	var failure *CommandError
	if errors.Is(err, ErrUnavailable) || errors.As(err, &failure) && failure.Code == "RESULT_UNCERTAIN" {
		if found, lookupErr := c.Lookup(ctx, cmd.World, cmd.RequestID, ""); lookupErr == nil {
			return found, nil
		}
	}
	return pending, err
}

// GetWorld consulta a revisão atual sem alterar a seleção das demais interfaces.
func (c *Client) GetWorld(ctx context.Context, w supervisor.World) (supervisor.WorldInfo, error) {
	if !w.Valid() {
		return supervisor.WorldInfo{}, session.ErrInvalid
	}
	r, err := c.remote.GetWorld(ctx, &v1.GetWorldRequest{World: target(w)})
	if err != nil {
		return supervisor.WorldInfo{}, commandError(ctx, err)
	}
	info := supervisor.WorldInfo{Head: r.GetHeadRevisionId(), Role: session.Role(r.GetRole())}
	if !info.Valid() {
		return supervisor.WorldInfo{}, ErrInvalidStatus
	}
	return info, nil
}
