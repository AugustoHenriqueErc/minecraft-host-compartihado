package session

import (
	"context"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

const HostWorldKind = "HOST_WORLD"

// PublishedWorld descreve a revisão selecionada pela leitura remota.
type PublishedWorld struct {
	Name, Head, ProfileHash string
	Object                  storage.ObjectReference
}

type HostingStore interface {
	InspectHost(context.Context, Intent) (ReservationState, PublishedWorld, error)
	ClaimHost(context.Context, Intent, string) error
}

// Eligibility verifica o ambiente do host antes de disputar a reserva.
type Eligibility interface {
	CheckHosting(context.Context, Request, PublishedWorld) error
}

type HostWorlds struct {
	journal     Journal
	remote      HostingStore
	eligibility Eligibility
}

func NewHostWorlds(j Journal, r HostingStore, e Eligibility) *HostWorlds { return &HostWorlds{j, r, e} }

func ValidHostWorld(i Intent) bool {
	r := i.Lease.Request
	base, err := uuid.Parse(r.Base)
	return i.Kind == HostWorldKind && validClaim(i) && r.Purpose == Host && r.Generation >= 3 && r.Generation < 1<<53-1 &&
		err == nil && base.Version() == 7 && base.Variant() == uuid.RFC4122 && base.String() == r.Base
}

func (h *HostWorlds) Reserve(ctx context.Context, id string, r Request) (Lease, error) {
	intent := Intent{ID: id, Kind: HostWorldKind, Lease: Lease{Request: r}}
	if !ValidHostWorld(intent) || h.eligibility == nil {
		return Lease{}, ErrInvalid
	}
	inspect := func(ctx context.Context, i Intent) (ReservationState, error) {
		state, world, err := h.remote.InspectHost(ctx, i)
		if err != nil {
			return state, err
		}
		if state.Lease.Phase != Free && state.OperationID != id {
			return state, nil
		}
		if !world.Matches(r) {
			return state, ErrBase
		}
		if state.Lease.Phase == Free {
			if state.Lease.Generation != r.Generation {
				return state, ErrStale
			}
			if err = h.eligibility.CheckHosting(ctx, r, world); err != nil {
				return state, err
			}
		}
		return state, nil
	}
	return reserve(ctx, h.journal, intent, "RESERVE_HOST", inspect, h.remote.ClaimHost)
}

func (w PublishedWorld) Matches(r Request) bool {
	ref := w.Object
	return w.Head == r.Base && w.Name == r.Name && ref.Valid() && ref.FileID != "" && hashPattern.MatchString(w.ProfileHash) &&
		storage.ValidObjectID(ref.ObjectID) && ref.Path == "worlds/"+r.WorldID+"/snapshots/"+ref.ObjectID+".zip"
}
