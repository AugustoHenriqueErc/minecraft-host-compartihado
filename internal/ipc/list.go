package ipc

import (
	"context"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *service) ListGroups(ctx context.Context, _ *v1.ListGroupsRequest) (*v1.ListGroupsResponse, error) {
	catalog := s.catalog.Load()
	if catalog == nil {
		return nil, status.Error(codes.Unimplemented, "catálogo indisponível")
	}
	groups, err := catalog.Groups(ctx)
	if err != nil {
		return nil, catalogError(err)
	}
	r := &v1.ListGroupsResponse{}
	for _, g := range groups {
		r.Groups = append(r.Groups, &v1.GroupSummary{ProjectId: g.Key.ProjectID, GroupId: g.Key.GroupID, Role: string(g.Role)})
	}
	return r, nil
}

func (s *service) ListWorlds(ctx context.Context, _ *v1.ListWorldsRequest) (*v1.ListWorldsResponse, error) {
	catalog := s.catalog.Load()
	if catalog == nil {
		return nil, status.Error(codes.Unimplemented, "catálogo indisponível")
	}
	k, worlds, err := catalog.Worlds(ctx)
	if err != nil {
		return nil, catalogError(err)
	}
	r := &v1.ListWorldsResponse{ProjectId: k.ProjectID, GroupId: k.GroupID}
	for _, w := range worlds {
		r.Worlds = append(r.Worlds, &v1.WorldSummary{WorldId: w.ID, Name: w.Name, HeadRevisionId: w.Head})
	}
	return r, nil
}
