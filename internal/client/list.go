package client

import (
	"context"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func (c *Client) ListGroups(ctx context.Context) ([]supervisor.GroupSummary, error) {
	r, err := c.remote.ListGroups(ctx, &v1.ListGroupsRequest{})
	if err != nil {
		return nil, commandError(ctx, err)
	}
	groups := make([]supervisor.GroupSummary, 0, len(r.Groups))
	for _, g := range r.Groups {
		role := session.Role(g.GetRole())
		if !group.ValidID(g.GetProjectId()) || !group.ValidID(g.GetGroupId()) || (role != session.Owner && role != session.Admin && role != session.Operator) {
			return nil, ErrInvalidStatus
		}
		groups = append(groups, supervisor.GroupSummary{Key: session.Key{ProjectID: g.ProjectId, GroupID: g.GroupId}, Role: role})
	}
	return groups, nil
}

func (c *Client) ListWorlds(ctx context.Context) (session.Key, []supervisor.WorldSummary, error) {
	r, err := c.remote.ListWorlds(ctx, &v1.ListWorldsRequest{})
	if err != nil {
		return session.Key{}, nil, commandError(ctx, err)
	}
	if !group.ValidID(r.ProjectId) || !group.ValidID(r.GroupId) {
		return session.Key{}, nil, ErrInvalidStatus
	}
	worlds := make([]supervisor.WorldSummary, 0, len(r.Worlds))
	for _, record := range r.Worlds {
		w := supervisor.WorldSummary{ID: record.GetWorldId(), Name: record.GetName(), Head: record.GetHeadRevisionId()}
		if !w.Valid() {
			return session.Key{}, nil, ErrInvalidStatus
		}
		worlds = append(worlds, w)
	}
	return session.Key{ProjectID: r.ProjectId, GroupID: r.GroupId}, worlds, nil
}
