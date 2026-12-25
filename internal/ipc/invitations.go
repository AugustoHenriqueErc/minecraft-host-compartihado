package ipc

import (
	"context"
	"errors"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"google.golang.org/grpc/codes"
)

func invitationError(err error) error {
	switch {
	case errors.Is(err, session.ErrMissing), errors.Is(err, session.ErrDenied), errors.Is(err, session.ErrExists):
		return failure(codes.PermissionDenied, "PERMISSION", "INVITATION_UNAVAILABLE", "Convite indisponível para esta conta.", "Confira a conta, a validade e o acesso ao grupo.", false)
	case errors.Is(err, session.ErrInvalid):
		return failure(codes.InvalidArgument, "VALIDATION", "INVALID_INVITATION", "Convite ou decisão inválidos.", "Confira o destino.", false)
	case errors.Is(err, session.ErrOffline), errors.Is(err, session.ErrUncertain):
		return failure(codes.Unavailable, "NETWORK", "INVITATION_UNCERTAIN", "Não foi possível confirmar o resultado.", "Consulte novamente o convite e os grupos.", true)
	}
	return catalogError(err)
}

func (s *service) invitations() (*supervisor.Invites, error) {
	c := s.catalog.Load()
	if c == nil || c.Invites == nil {
		return nil, failure(codes.FailedPrecondition, "PROCESS", "NOT_READY", "Convites indisponíveis.", "Confira o login e o banco Firebase.", false)
	}
	return c.Invites, nil
}

func (s *service) PreviewInvitation(ctx context.Context, r *v1.PreviewInvitationRequest) (*v1.PreviewInvitationResponse, error) {
	svc, err := s.invitations()
	if err != nil {
		return nil, err
	}
	o, err := svc.Preview(ctx, session.Key{ProjectID: r.ProjectId, GroupID: r.GroupId})
	if err != nil {
		return nil, invitationError(err)
	}
	return &v1.PreviewInvitationResponse{Reference: o.Reference, ExpiresMs: o.ExpiresMS}, nil
}

func (s *service) DecideInvitation(ctx context.Context, r *v1.DecideInvitationRequest) (*v1.DecideInvitationResponse, error) {
	svc, err := s.invitations()
	if err != nil {
		return nil, err
	}
	err = svc.Decide(ctx, session.Key{ProjectID: r.ProjectId, GroupID: r.GroupId}, supervisor.Offer{Reference: r.Reference, ExpiresMS: r.ExpiresMs}, r.Action, r.RequestId)
	if err != nil {
		return nil, invitationError(err)
	}
	return &v1.DecideInvitationResponse{}, nil
}
