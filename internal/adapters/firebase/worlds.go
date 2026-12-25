package firebase

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func (r *Registry) Worlds(ctx context.Context, a auth.Account, k session.Key) ([]supervisor.WorldSummary, error) {
	if !group.ValidID(a.UID) || !group.ValidID(k.GroupID) || a.ProjectID != k.ProjectID || r.project != k.ProjectID {
		return nil, session.ErrInvalid
	}
	var records map[string]struct{ Name, Head string }
	if err := r.exchangeAccount(ctx, a, http.MethodGet, "groups/"+k.GroupID+"/state/worlds", nil, nil, &records, nil); err != nil {
		return nil, err
	}
	worlds := make([]supervisor.WorldSummary, 0, len(records))
	for id, v := range records {
		w := supervisor.WorldSummary{ID: id, Name: v.Name, Head: v.Head}
		if !w.Valid() {
			return nil, session.ErrInvalid
		}
		worlds = append(worlds, w)
	}
	slices.SortFunc(worlds, func(a, b supervisor.WorldSummary) int { return strings.Compare(a.ID, b.ID) })
	return worlds, nil
}
