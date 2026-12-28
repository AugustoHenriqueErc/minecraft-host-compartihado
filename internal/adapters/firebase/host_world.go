package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

var _ session.HostingStore = (*Registry)(nil)

type hostedWorld struct {
	Name    string                     `json:"name"`
	Head    string                     `json:"head"`
	History map[string]initialRevision `json:"history"`
}

type hostClaim struct {
	firstClaim
	Base string `json:"baseRevisionId"`
}

type hostState struct {
	Schema     int                    `json:"schema"`
	Phase      session.Phase          `json:"phase"`
	Generation uint64                 `json:"generation"`
	Session    *hostClaim             `json:"session,omitempty"`
	Worlds     map[string]hostedWorld `json:"worlds"`
}

// O adaptador ainda limita a preparação a um mundo; as regras preservam os demais.
func (r *Registry) readHost(ctx context.Context, i session.Intent) (hostState, string, error) {
	var data hostState
	if !session.ValidHostWorld(i) {
		return data, "", session.ErrInvalid
	}
	return r.readCatalog(ctx, firstCommand(i))
}

func (r *Registry) readCatalog(ctx context.Context, c group.Command) (hostState, string, error) {
	var data hostState
	var raw json.RawMessage
	var tag string
	if err := r.exchange(ctx, c, http.MethodGet, "groups/"+c.Key.GroupID+"/state", nil, nil, &raw, &tag); err != nil {
		return data, "", err
	}
	if string(raw) == "null" {
		return data, "", session.ErrMissing
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&data) != nil || data.Schema != 1 {
		return data, "", session.ErrInvalid
	}
	if len(data.Worlds) == 0 {
		return data, "", session.ErrMissing
	}
	if len(data.Worlds) != 1 {
		return data, "", session.ErrInvalid
	}
	return data, tag, nil
}

func (s hostState) published(i session.Intent) (session.PublishedWorld, error) {
	var w session.PublishedWorld
	l := i.Lease
	record, ok := s.Worlds[l.WorldID]
	if !ok {
		return w, session.ErrMissing
	}
	rev, ok := record.History[record.Head]
	if !ok || record.Head != l.Base || record.Name != l.Name || len(record.History) != 1 || rev.Author == "" || rev.SessionID == "" || rev.SessionID == l.SessionID {
		return w, session.ErrBase
	}
	if rev.Parent != "" {
		parent, err := uuid.Parse(rev.Parent)
		if err != nil || parent.Version() != 7 || parent.Variant() != uuid.RFC4122 || parent.String() != rev.Parent || rev.Parent == record.Head {
			return w, session.ErrBase
		}
	}
	obj := rev.Object
	id, err := uuid.Parse(obj.ID)
	if err != nil || id.String() != obj.ID || (id.Version() != 4 && id.Version() != 7) || obj.Path != "worlds/"+l.WorldID+"/snapshots/"+obj.ID+".zip" {
		return w, session.ErrBase
	}
	if _, err = time.Parse(time.RFC3339, rev.Published); err != nil {
		return w, session.ErrBase
	}
	w = session.PublishedWorld{Name: record.Name, Head: record.Head, ProfileHash: rev.Profile, Object: storage.ObjectReference{
		ObjectID: obj.ID, FileID: obj.FileID, Path: obj.Path, Size: rev.Size, UncompressedSize: rev.Uncompressed, SHA256: rev.Digest}}
	if !w.Object.Valid() || obj.FileID == "" {
		return w, session.ErrBase
	}
	return w, nil
}

func (r *Registry) InspectHost(ctx context.Context, i session.Intent) (session.ReservationState, session.PublishedWorld, error) {
	var state session.ReservationState
	data, tag, err := r.readHost(ctx, i)
	if err != nil {
		return state, session.PublishedWorld{}, err
	}
	world, err := data.published(i)
	if err != nil {
		return state, world, err
	}
	state.Version = tag
	if data.Phase == session.Free && data.Generation >= 3 && data.Generation < 1<<53-1 && data.Session == nil {
		state.Lease.Phase = session.Free
		state.Lease.Generation = data.Generation
		return state, world, nil
	}
	c := data.Session
	var ms int64
	if data.Phase != session.Preparing || data.Generation < 4 || data.Generation >= 1<<53 || c == nil || c.WorldID != i.Lease.WorldID || c.Base != world.Head || c.Name != world.Name || json.Unmarshal(c.StartedAt, &ms) != nil || ms <= 0 {
		return state, world, session.ErrInvalid
	}
	req := session.Request{Key: i.Lease.Key, Generation: data.Generation - 1, WorldID: c.WorldID, Name: c.Name, UID: c.UID, SessionID: c.SessionID, InstallationID: c.InstallationID, Purpose: c.Purpose, Base: c.Base}
	if !session.ValidHostWorld(session.Intent{Kind: session.HostWorldKind, ID: c.OperationID, Lease: session.Lease{Request: req}}) {
		return state, world, session.ErrInvalid
	}
	req.Generation++
	state.Lease = session.Lease{Request: req, Phase: data.Phase, StartedAt: time.UnixMilli(ms).UTC()}
	state.OperationID = c.OperationID
	return state, world, nil
}

func (r *Registry) ClaimHost(ctx context.Context, i session.Intent, version string) error {
	// Relê o catálogo depois da elegibilidade e preserva a versão selecionada.
	data, tag, err := r.readHost(ctx, i)
	if err != nil {
		return err
	}
	l := i.Lease
	if tag != version || data.Generation != l.Generation || data.Phase != session.Free || data.Session != nil {
		return session.ErrStale
	}
	if _, err = data.published(i); err != nil {
		return err
	}
	data.Generation++
	data.Phase = session.Preparing
	data.Session = &hostClaim{Base: l.Base, firstClaim: firstClaim{WorldID: l.WorldID, Name: l.Name, UID: l.UID, InstallationID: l.InstallationID, SessionID: l.SessionID, OperationID: i.ID, Purpose: session.Host, StartedAt: json.RawMessage(`{".sv":"timestamp"}`)}}
	// A geração é a condição atômica nas regras; PATCH não aceita If-Match.
	body, err := json.Marshal(map[string]any{"generation": data.Generation, "phase": data.Phase, "session": data.Session})
	if err != nil {
		return session.ErrInvalid
	}
	err = r.exchange(ctx, firstCommand(i), http.MethodPatch, "groups/"+l.Key.GroupID+"/state", nil, body, nil, nil)
	if errors.Is(err, session.ErrOffline) {
		return session.ErrUncertain
	}
	if errors.Is(err, session.ErrDenied) {
		current, _, readErr := r.readHost(ctx, i)
		if readErr == nil && current.Generation != l.Generation {
			return session.ErrStale
		}
	}
	return err
}
