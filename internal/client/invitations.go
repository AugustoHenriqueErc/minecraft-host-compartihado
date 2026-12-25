package client

import (
	"context"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func (c *Client) PreviewInvitation(ctx context.Context, k session.Key) (supervisor.Offer, error) {
	if !group.ValidID(k.ProjectID) || !group.ValidID(k.GroupID) {
		return supervisor.Offer{}, session.ErrInvalid
	}
	r, err := c.remote.PreviewInvitation(ctx, &v1.PreviewInvitationRequest{ProjectId: k.ProjectID, GroupId: k.GroupID})
	if err != nil {
		return supervisor.Offer{}, commandError(ctx, err)
	}
	if len(r.Reference) != 64 || r.ExpiresMs <= 0 {
		return supervisor.Offer{}, ErrInvalidStatus
	}
	return supervisor.Offer{Reference: r.Reference, ExpiresMS: r.ExpiresMs}, nil
}

func (c *Client) DecideInvitation(ctx context.Context, k session.Key, o supervisor.Offer, action string) error {
	if !group.ValidID(k.ProjectID) || !group.ValidID(k.GroupID) || len(o.Reference) != 64 || o.ExpiresMS <= 0 || (action != "ACCEPT" && action != "DECLINE") {
		return session.ErrInvalid
	}
	_, err := c.remote.DecideInvitation(ctx, &v1.DecideInvitationRequest{ProjectId: k.ProjectID, GroupId: k.GroupID, Reference: o.Reference, ExpiresMs: o.ExpiresMS, Action: action, RequestId: o.RequestID(action)})
	if err != nil {
		return commandError(ctx, err)
	}
	return nil
}
