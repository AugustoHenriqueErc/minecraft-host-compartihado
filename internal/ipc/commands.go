package ipc

import (
	"context"
	"errors"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func failure(code codes.Code, category, reason, message, action string, retry bool) error {
	s := status.New(code, message)
	detailed, err := s.WithDetails(&v1.Failure{Category: category, Code: reason, Message: message, Action: action, Retryable: retry})
	if err != nil {
		return s.Err()
	}
	return detailed.Err()
}

func commandError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, auth.ErrReauth), errors.Is(err, auth.ErrSignedOut):
		return failure(codes.Unauthenticated, "AUTHENTICATION", "LOGIN_REQUIRED", "Sessão Firebase inválida.", "Entre novamente na mesma conta e consulte o pedido antes de repetir.", false)
	case errors.Is(err, auth.ErrVault):
		return failure(codes.FailedPrecondition, "AUTHENTICATION", "VAULT_UNAVAILABLE", "Cofre indisponível.", "Desbloqueie o cofre e consulte o pedido antes de repetir.", true)
	case errors.Is(err, auth.ErrRefresh):
		return failure(codes.Unavailable, "NETWORK", "AUTH_UNAVAILABLE", "Renovação da sessão indisponível.", "Confira a conexão e consulte o pedido antes de repetir.", true)
	case errors.Is(err, session.ErrInvalid):
		return failure(codes.InvalidArgument, "VALIDATION", "INVALID_WORLD", "Pedido ou mundo inválido.", "Confira os identificadores.", false)
	case errors.Is(err, session.ErrDenied):
		return failure(codes.PermissionDenied, "PERMISSION", "OPERATION_DENIED", "Acesso recusado.", "Confira o papel no grupo.", false)
	case errors.Is(err, session.ErrBusy):
		return failure(codes.FailedPrecondition, "CONFLICT", "SESSION_ALREADY_ACTIVE", "Há uma operação ou partida ativa.", "Consulte a partida atual.", false)
	case errors.Is(err, session.ErrTransition):
		return failure(codes.FailedPrecondition, "CONFLICT", "INVALID_TRANSITION", "Operação incompatível com esta ação.", "Consulte o estado da operação.", false)
	case errors.Is(err, supervisor.ErrRequestMismatch):
		return failure(codes.AlreadyExists, "CONFLICT", "REQUEST_MISMATCH", "Pedido reutilizado com outros parâmetros.", "Confira o pedido original.", false)
	case errors.Is(err, session.ErrMissing):
		return failure(codes.NotFound, "VALIDATION", "OPERATION_NOT_FOUND", "Operação não encontrada.", "Confira o identificador.", false)
	case errors.Is(err, session.ErrBase), errors.Is(err, session.ErrStale):
		return failure(codes.FailedPrecondition, "CONFLICT", "STALE_SESSION", "Revisão ou sessão desatualizada.", "Sincronize o estado.", false)
	case errors.Is(err, session.ErrUncertain), errors.Is(err, session.ErrOffline):
		return failure(codes.Unavailable, "NETWORK", "RESULT_UNCERTAIN", "Resultado não confirmado.", "Consulte pelo identificador do pedido.", true)
	default:
		return failure(codes.Internal, "INTERNAL", "INTERNAL_ERROR", "Falha no supervisor.", "Consulte o diagnóstico local.", false)
	}
}

func world(w *v1.World) supervisor.World {
	return supervisor.World{Key: session.Key{ProjectID: w.GetProjectId(), GroupID: w.GetGroupId()}, WorldID: w.GetWorldId()}
}

func operation(op session.Operation) *v1.Operation {
	result := &v1.Operation{RequestId: op.RequestID, OperationId: op.ID, Status: string(op.Status), SessionId: op.Lease.SessionID, PublicationId: op.PublicationID}
	if op.Status == session.Failed && op.Reason == "RESERVATION_REJECTED" {
		result.Failure = &v1.Failure{Category: "CONFLICT", Code: op.Reason, Message: "Reserva recusada.", Action: "Confira o acesso e a partida atual."}
	}
	if op.Reason == "DIVERGENT" {
		result.Failure = &v1.Failure{Category: "CONFLICT", Code: "DIVERGENT", Message: "Publicação não confirmada; dados locais isolados.", Action: "Confira a pendência antes de reconhecer o isolamento."}
		if op.Status == session.Failed && op.Result == "ISOLATION_ACKNOWLEDGED" {
			result.Failure.Code = op.Result
			result.Failure.Message = "Pendência local encerrada; publicação não confirmada e dados isolados preservados."
			result.Failure.Action = "Consulte a partida atual antes de hospedar novamente."
		}
	}
	return result
}

func (s *service) AcknowledgeIsolation(ctx context.Context, r *v1.AcknowledgeIsolationRequest) (*v1.AcknowledgeIsolationResponse, error) {
	if s.controller == nil {
		return nil, status.Error(codes.Unimplemented, "controle de partida indisponível")
	}
	o, err := s.controller.AcknowledgeIsolation(ctx, world(r.World), r.OperationId, r.Confirmed)
	if err != nil {
		return nil, commandError(err)
	}
	return &v1.AcknowledgeIsolationResponse{Operation: operation(o)}, nil
}

func (s *service) submit(ctx context.Context, cmd supervisor.Command) (*v1.Operation, error) {
	if s.controller == nil {
		return nil, status.Error(codes.Unimplemented, "controle de partida indisponível")
	}
	if s.events.Status().State != supervisor.Running {
		return nil, failure(codes.FailedPrecondition, "CONFLICT", "NOT_READY", "Supervisor indisponível para alterações.", "Aguarde a sincronização.", false)
	}
	op, err := s.controller.Submit(ctx, cmd)
	if err != nil {
		return nil, commandError(err)
	}
	return operation(op), nil
}

func (s *service) Start(ctx context.Context, r *v1.StartRequest) (*v1.StartResponse, error) {
	op, err := s.submit(ctx, supervisor.Command{World: world(r.World), RequestID: r.RequestId, BaseRevisionID: r.BaseRevisionId})
	if err != nil {
		return nil, err
	}
	return &v1.StartResponse{Operation: op}, nil
}

func (s *service) Stop(ctx context.Context, r *v1.StopRequest) (*v1.StopResponse, error) {
	op, err := s.submit(ctx, supervisor.Command{World: world(r.World), RequestID: r.RequestId, SessionID: r.SessionId})
	if err != nil {
		return nil, err
	}
	return &v1.StopResponse{Operation: op}, nil
}

func (s *service) GetOperation(ctx context.Context, r *v1.GetOperationRequest) (*v1.GetOperationResponse, error) {
	if s.controller == nil {
		return nil, status.Error(codes.Unimplemented, "controle de partida indisponível")
	}
	op, err := s.controller.Lookup(ctx, world(r.World), r.GetRequestId(), r.GetOperationId())
	if err != nil {
		return nil, commandError(err)
	}
	return &v1.GetOperationResponse{Operation: operation(op)}, nil
}

// SetCatalog habilita consultas e seleção depois do login, mantendo o canal exclusivo durante a inicialização.
func (s *Server) SetCatalog(c *supervisor.Catalog) {
	s.api.catalog.Store(c)
}

func (s *service) GetWorld(ctx context.Context, req *v1.GetWorldRequest) (*v1.GetWorldResponse, error) {
	w := world(req.World)
	if !w.Valid() {
		return nil, commandError(session.ErrInvalid)
	}
	catalog := s.catalog.Load()
	if catalog == nil {
		return nil, failure(codes.FailedPrecondition, "PROCESS", "NOT_READY", "Consulta de mundo indisponível.", "Confira o login e o banco Firebase.", false)
	}
	info, err := catalog.Read(ctx, w)
	if err != nil {
		return nil, catalogError(err)
	}
	if !info.Valid() {
		return nil, commandError(session.ErrBase)
	}
	return &v1.GetWorldResponse{HeadRevisionId: info.Head, Role: string(info.Role)}, nil
}

func catalogError(err error) error {
	if errors.Is(err, supervisor.ErrNoSelection) {
		return failure(codes.FailedPrecondition, "VALIDATION", "NO_SELECTION", "Grupo não selecionado.", "Use minehost group select ID.", false)
	}
	if errors.Is(err, session.ErrMissing) {
		return failure(codes.NotFound, "VALIDATION", "WORLD_NOT_FOUND", "Mundo ausente.", "Confira os identificadores.", false)
	}
	if errors.Is(err, session.ErrOffline) || errors.Is(err, auth.ErrRefresh) {
		return failure(codes.Unavailable, "NETWORK", "WORLD_UNAVAILABLE", "Consulta indisponível.", "Confira a conexão.", true)
	}
	return commandError(err)
}

func selected(w supervisor.World) *v1.World {
	return &v1.World{ProjectId: w.Key.ProjectID, GroupId: w.Key.GroupID, WorldId: w.WorldID}
}

func (s *service) Select(ctx context.Context, r *v1.SelectRequest) (*v1.SelectResponse, error) {
	c := s.catalog.Load()
	if c == nil {
		return nil, status.Error(codes.Unimplemented, "seleção indisponível")
	}
	w, err := c.Select(ctx, world(r.Target), r.RequestId)
	if err != nil {
		return nil, catalogError(err)
	}
	return &v1.SelectResponse{Target: selected(w)}, nil
}

func (s *service) GetSelection(ctx context.Context, r *v1.GetSelectionRequest) (*v1.GetSelectionResponse, error) {
	c := s.catalog.Load()
	if c == nil {
		return nil, status.Error(codes.Unimplemented, "seleção indisponível")
	}
	w, err := c.Selection(ctx, r.GroupOnly)
	if err != nil {
		return nil, catalogError(err)
	}
	return &v1.GetSelectionResponse{Target: selected(w)}, nil
}
