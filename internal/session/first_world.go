package session

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

const FirstWorldKind = "FIRST_WORLD"

type FirstWorldStore interface {
	InspectFirst(context.Context, Intent) (ReservationState, error)
	ClaimFirst(context.Context, Intent, string) error
}

type CreationEligibility interface {
	CheckCreation(context.Context, Request) error
}

type FirstWorlds struct {
	eligibility CreationEligibility
	journal     Journal
	store       FirstWorldStore
}

func NewFirstWorlds(j Journal, store FirstWorldStore, eligibility CreationEligibility) *FirstWorlds {
	return &FirstWorlds{eligibility, j, store}
}

var operationKey = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

func ValidFirstWorld(i Intent) bool {
	r := i.Lease.Request
	return i.Kind == FirstWorldKind && validClaim(i) && r.Purpose == Create && r.Generation == 0 && r.Base == ""
}

func validClaim(i Intent) bool {
	r := i.Lease.Request
	world, err := uuid.Parse(r.WorldID)
	machine, merr := uuid.Parse(r.InstallationID)
	sid, serr := uuid.Parse(r.SessionID)
	return operationKey.MatchString(i.ID) && r.Key.ProjectID != "" && operationKey.MatchString(r.Key.GroupID) && r.UID != "" &&
		err == nil && world.Version() == 7 && world.Variant() == uuid.RFC4122 && world.String() == r.WorldID &&
		merr == nil && machine != uuid.Nil && machine.String() == r.InstallationID &&
		serr == nil && sid.Version() == 4 && sid.Variant() == uuid.RFC4122 && sid.String() == r.SessionID &&
		strings.TrimSpace(r.Name) != "" && i.Lease.Phase == "" && i.Lease.StartedAt.IsZero()
}

// Reserve confirma somente a preparação. O diário mantém a instalação
// ocupada até uma etapa posterior confirmar o encerramento da sessão.
func (f *FirstWorlds) Reserve(ctx context.Context, id string, r Request) (Lease, error) {
	intent := Intent{ID: id, Kind: FirstWorldKind, Lease: Lease{Request: r}}
	if !ValidFirstWorld(intent) || f.eligibility == nil {
		return Lease{}, ErrInvalid
	}
	inspect := func(ctx context.Context, i Intent) (ReservationState, error) {
		state, err := f.store.InspectFirst(ctx, i)
		// Uma resposta perdida exige reconciliar a reserva mesmo sem saldo atual.
		if err == nil && state.Lease.Phase == Free {
			err = f.eligibility.CheckCreation(ctx, r)
		}
		return state, err
	}
	return reserve(ctx, f.journal, intent, "RESERVE_FIRST", inspect, f.store.ClaimFirst)
}
