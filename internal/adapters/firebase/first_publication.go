package firebase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

var _ session.InitialRemote = (*Registry)(nil)

func (r *Registry) putInitial(ctx context.Context, i session.Intent, version string, value any) error {
	if version == "null_etag" {
		return session.ErrInvalid
	}
	body, err := json.Marshal(value)
	if err != nil {
		return session.ErrInvalid
	}
	err = r.exchange(ctx, firstCommand(i), http.MethodPut, "groups/"+i.Lease.Key.GroupID+"/state", nil, body, nil, &version)
	switch {
	case errors.Is(err, session.ErrExists):
		return session.ErrStale
	case errors.Is(err, session.ErrOffline):
		return session.ErrUncertain
	default:
		return err
	}
}

func (r *Registry) BeginUpload(ctx context.Context, i session.Intent, s session.ReservationState) error {
	l := s.Lease
	expected := i.Lease.Request
	expected.Generation++
	if !session.ValidFirstWorld(i) || s.OperationID != i.ID || l.Request != expected || l.Phase != session.Preparing || l.StartedAt.IsZero() {
		return session.ErrStale
	}
	generation := l.Generation + 1
	return r.putInitial(ctx, i, s.Version, firstState{Schema: 1, Generation: &generation, Phase: session.Uploading, Session: &firstClaim{
		UID: l.UID, Name: l.Name, WorldID: l.WorldID, InstallationID: l.InstallationID, SessionID: l.SessionID,
		OperationID: i.ID, Purpose: l.Purpose, StartedAt: json.RawMessage(fmt.Sprint(l.StartedAt.UnixMilli())),
	}})
}

type initialObject struct {
	ID     string `json:"objectId"`
	FileID string `json:"fileId"`
	Path   string `json:"path"`
}
type initialRevision struct {
	SessionID    string        `json:"sessionId"`
	Author       string        `json:"authorUid"`
	Object       initialObject `json:"object"`
	Digest       string        `json:"sha256"`
	Size         int64         `json:"bytes"`
	Uncompressed int64         `json:"uncompressedBytes"`
	Profile      string        `json:"profileHash"`
	Published    string        `json:"publishedAt"`
	Parent       string        `json:"parent,omitempty"`
}

func verifiedEntry(op session.Operation) (initialRevision, error) {
	current := op.Publication()
	if !op.ValidInitialPublication() || !current.ValidInitialPublication() || op.Step != "PUBLISH" || op.Result != "VERIFIED" || op.FileID == "" || op.PublishedAt == "" {
		return initialRevision{}, session.ErrInvalid
	}
	return initialRevision{SessionID: op.Lease.SessionID, Author: op.Lease.UID,
		Object: initialObject{ID: current.Revision.ObjectID, FileID: op.FileID, Path: current.InitialPath()},
		Digest: op.Digest, Size: op.Size, Uncompressed: op.UncompressedSize, Profile: op.ProfileHash, Published: op.PublishedAt}, nil
}

// InitialPublished confere a referência atual. Ausência após avanço do mundo
// mantém a pendência original; nunca autoriza repetir a primeira publicação.
func (r *Registry) InitialPublished(ctx context.Context, op session.Operation) (bool, error) {
	entry, err := verifiedEntry(op)
	if err != nil {
		return false, err
	}
	path := "groups/" + op.Lease.Key.GroupID + "/state/worlds/" + op.Lease.WorldID + "/history/" + op.Revision.ID
	var found *initialRevision
	if err = r.request(ctx, firstCommand(op.Intent), http.MethodGet, path, nil, nil, &found); err != nil {
		return false, err
	}
	if found == nil {
		return false, nil
	}
	if *found != entry {
		return false, session.ErrStale
	}
	return true, nil
}

func (r *Registry) PublishInitial(ctx context.Context, op session.Operation, version string) error {
	entry, err := verifiedEntry(op)
	if err != nil {
		return err
	}
	world := map[string]any{"name": op.Lease.Name, "head": op.Revision.ID, "history": map[string]initialRevision{op.Revision.ID: entry}}
	return r.putInitial(ctx, op.Intent, version, map[string]any{"schema": 1, "generation": op.Lease.Generation + 2, "phase": session.Free, "worlds": map[string]any{op.Lease.WorldID: world}})
}
