package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

var _ session.FirstWorldStore = (*Registry)(nil)

type firstClaim struct {
	WorldID        string          `json:"worldId"`
	Name           string          `json:"name"`
	UID            string          `json:"uid"`
	InstallationID string          `json:"installationId"`
	SessionID      string          `json:"sessionId"`
	OperationID    string          `json:"operationId"`
	Purpose        session.Purpose `json:"purpose"`
	StartedAt      json.RawMessage `json:"startedAt"`
}

type firstState struct {
	Schema     int           `json:"schema"`
	Generation *uint64       `json:"generation"`
	Phase      session.Phase `json:"phase"`
	Session    *firstClaim   `json:"session,omitempty"`
}

func firstCommand(i session.Intent) group.Command {
	return group.Command{Key: i.Lease.Key, UID: i.Lease.UID, InstallationID: i.Lease.InstallationID, OperationID: i.ID}
}

func (r *Registry) InspectFirst(ctx context.Context, i session.Intent) (session.ReservationState, error) {
	var result session.ReservationState
	if !session.ValidFirstWorld(i) {
		return result, session.ErrInvalid
	}
	var raw json.RawMessage
	err := r.exchange(ctx, firstCommand(i), http.MethodGet, "groups/"+i.Lease.Key.GroupID+"/state", nil, nil, &raw, &result.Version)
	if err != nil {
		return result, err
	}
	// Este fluxo só admite o estado inicial e sua primeira reserva.
	// Nunca substituir um catálogo existente ou um esquema desconhecido.
	var state *firstState
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&state) != nil {
		return result, session.ErrInvalid
	}
	if state == nil {
		return result, session.ErrMissing
	}
	if state.Schema != 1 || state.Generation == nil {
		return result, session.ErrInvalid
	}
	if state.Phase == session.Free && *state.Generation == 0 && state.Session == nil {
		result.Lease.Phase = session.Free
		return result, nil
	}
	s := state.Session
	preparing := state.Phase == session.Preparing && *state.Generation == 1
	uploading := state.Phase == session.Uploading && *state.Generation == 2
	if (!preparing && !uploading) || s == nil {
		return result, session.ErrInvalid
	}
	var ms int64
	if json.Unmarshal(s.StartedAt, &ms) != nil || ms <= 0 {
		return result, session.ErrInvalid
	}
	request := session.Request{Key: i.Lease.Key, UID: s.UID, WorldID: s.WorldID, Name: s.Name, InstallationID: s.InstallationID, SessionID: s.SessionID, Purpose: s.Purpose}
	if !session.ValidFirstWorld(session.Intent{ID: s.OperationID, Kind: session.FirstWorldKind, Lease: session.Lease{Request: request}}) {
		return result, session.ErrInvalid
	}
	request.Generation = *state.Generation
	result.OperationID = s.OperationID
	result.Lease = session.Lease{Request: request, Phase: state.Phase, StartedAt: time.UnixMilli(ms).UTC()}
	return result, nil
}

func (r *Registry) ClaimFirst(ctx context.Context, i session.Intent, version string) error {
	if !session.ValidFirstWorld(i) || version == "null_etag" {
		return session.ErrInvalid
	}
	l := i.Lease
	generation := l.Generation + 1
	state := firstState{Schema: 1, Generation: &generation, Phase: session.Preparing, Session: &firstClaim{
		UID: l.UID, Name: l.Name, WorldID: l.WorldID, InstallationID: l.InstallationID, SessionID: l.SessionID,
		OperationID: i.ID, Purpose: l.Purpose, StartedAt: json.RawMessage(`{".sv":"timestamp"}`),
	}}
	body, err := json.Marshal(state)
	if err != nil {
		return session.ErrInvalid
	}
	return r.exchange(ctx, firstCommand(i), http.MethodPut, "groups/"+l.Key.GroupID+"/state", nil, body, nil, &version)
}
