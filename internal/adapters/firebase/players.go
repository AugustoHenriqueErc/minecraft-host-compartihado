package firebase

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/google/uuid"
)

var _ group.PlayerStore = (*Registry)(nil)

func playersPath(c group.Command) string { return "groups/" + c.Key.GroupID + "/players" }

func (r *Registry) ListPlayers(ctx context.Context, c group.Command) (map[uuid.UUID]group.Player, error) {
	var records map[string]group.Player
	if err := r.request(ctx, c, http.MethodGet, playersPath(c), nil, nil, &records); err != nil {
		return nil, err
	}
	players := make(map[uuid.UUID]group.Player, len(records))
	for key, player := range records {
		id, err := uuid.Parse(key)
		if err != nil || id == uuid.Nil || id.String() != key || !player.Valid() {
			return nil, session.ErrInvalid
		}
		players[id] = player
	}
	return players, nil
}

func (r *Registry) ReadPlayer(ctx context.Context, c group.Command, id uuid.UUID) (*group.Player, string, error) {
	if id == uuid.Nil {
		return nil, "", session.ErrInvalid
	}
	var player *group.Player
	var tag string
	if err := r.exchange(ctx, c, http.MethodGet, playersPath(c)+"/"+id.String(), nil, nil, &player, &tag); err != nil {
		return nil, "", err
	}
	if player != nil && !player.Valid() {
		return nil, "", session.ErrInvalid
	}
	return player, tag, nil
}

func (r *Registry) WritePlayer(ctx context.Context, c group.Command, id uuid.UUID, player *group.Player, tag string) error {
	if id == uuid.Nil || player != nil && (!player.Valid() || player.OperationID != c.OperationID) {
		return session.ErrInvalid
	}
	// PUT de null remove somente o UUID indicado, sob a mesma condição de versão.
	body, err := json.Marshal(player)
	if err != nil {
		return session.ErrInvalid
	}
	return r.exchange(ctx, c, http.MethodPut, playersPath(c)+"/"+id.String(), nil, body, nil, &tag)
}
