package client

import (
	"context"
	"errors"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

func selection(r *v1.World) (supervisor.World, error) {
	w := supervisor.World{Key: session.Key{ProjectID: r.GetProjectId(), GroupID: r.GetGroupId()}, WorldID: r.GetWorldId()}
	if !w.ValidSelection() {
		return supervisor.World{}, ErrInvalidStatus
	}
	return w, nil
}

func (c *Client) Selection(ctx context.Context, groupOnly bool) (supervisor.World, error) {
	r, err := c.remote.GetSelection(ctx, &v1.GetSelectionRequest{GroupOnly: groupOnly})
	if err != nil {
		return supervisor.World{}, commandError(ctx, err)
	}
	return selection(r.Target)
}

// Select confirma a seleção atual após perda de resposta sem repetir a escrita.
func (c *Client) Select(ctx context.Context, w supervisor.World) (supervisor.World, error) {
	if !w.ValidSelection() && !(w.Key.ProjectID == "" && w.WorldID == "" && group.ValidID(w.Key.GroupID)) {
		return supervisor.World{}, session.ErrInvalid
	}
	r, err := c.remote.Select(ctx, &v1.SelectRequest{RequestId: uuid.NewString(), Target: target(w)})
	matches := func(current supervisor.World) bool {
		if w.Key.ProjectID == "" {
			current.Key.ProjectID = ""
		}
		return current == w
	}
	if err != nil {
		err = commandError(ctx, err)
		if errors.Is(err, ErrUnavailable) {
			if current, e := c.Selection(ctx, w.WorldID == ""); e == nil && matches(current) {
				return current, nil
			}
		}
		return supervisor.World{}, err
	}
	got, err := selection(r.Target)
	if err != nil || !matches(got) {
		return supervisor.World{}, ErrInvalidStatus
	}
	return got, nil
}
