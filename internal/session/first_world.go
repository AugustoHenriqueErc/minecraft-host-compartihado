package session

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

const FirstWorldKind = "FIRST_WORLD"

type FirstWorldState struct {
	Lease       Lease
	OperationID string
	Version     string
}

type FirstWorldStore interface {
	InspectFirst(context.Context, Intent) (FirstWorldState, error)
	ClaimFirst(context.Context, Intent, string) error
}

type FirstWorlds struct {
	journal Journal
	store   FirstWorldStore
}

func NewFirstWorlds(j Journal, store FirstWorldStore) *FirstWorlds { return &FirstWorlds{j, store} }

var operationKey = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

func ValidFirstWorld(i Intent) bool {
	r := i.Lease.Request
	world, err := uuid.Parse(r.WorldID)
	machine, merr := uuid.Parse(r.InstallationID)
	sid, serr := uuid.Parse(r.SessionID)
	return i.Kind == FirstWorldKind && operationKey.MatchString(i.ID) && r.Key.ProjectID != "" && operationKey.MatchString(r.Key.GroupID) && r.UID != "" &&
		err == nil && world.Version() == 7 && world.Variant() == uuid.RFC4122 && world.String() == r.WorldID &&
		merr == nil && machine != uuid.Nil && machine.String() == r.InstallationID &&
		serr == nil && sid.Version() == 4 && sid.Variant() == uuid.RFC4122 && sid.String() == r.SessionID &&
		r.Purpose == Create && r.Generation == 0 && r.Base == "" && strings.TrimSpace(r.Name) != "" && i.Lease.Phase == "" && i.Lease.StartedAt.IsZero()
}

// Reserve confirma somente a preparação. O diário mantém a instalação
// ocupada até uma etapa posterior confirmar o encerramento da sessão.
func (f *FirstWorlds) Reserve(ctx context.Context, id string, r Request) (Lease, error) {
	intent := Intent{ID: id, Kind: FirstWorldKind, Lease: Lease{Request: r}}
	if !ValidFirstWorld(intent) {
		return Lease{}, ErrInvalid
	}
	state, err := f.store.InspectFirst(ctx, intent)
	if err != nil {
		return Lease{}, err
	}
	// Uma reserva já existente não pode criar sua própria evidência local.
	if state.Lease.Phase != Free && state.OperationID == id {
		saved, getErr := f.journal.Get(id)
		if getErr != nil {
			return Lease{}, errors.Join(ErrStale, getErr)
		}
		if saved.Intent != intent {
			return Lease{}, ErrInvalid
		}
		if saved.Status == Pending {
			return Lease{}, ErrStale
		}
	}
	op, err := f.journal.Begin(intent)
	if err != nil {
		return Lease{}, err
	}
	switch op.Status {
	case Failed:
		if op.Reason == "ACCESS_DENIED" {
			return Lease{}, ErrDenied
		}
		return Lease{}, ErrBusy
	case Executing:
		if op.Step != "RESERVED" {
			return Lease{}, ErrTransition
		}
	case Pending, Reconciling:
	default:
		return Lease{}, ErrTransition
	}
	if state.Lease.Phase == Free {
		if op.Status == Executing {
			return Lease{}, ErrStale
		}
		op.Status, op.Step = Reconciling, "RESERVE_FIRST"
		op, err = f.journal.Save(op)
		if err != nil {
			return Lease{}, err
		}
		writeErr := f.store.ClaimFirst(ctx, intent, state.Version)
		if errors.Is(writeErr, ErrDenied) {
			return f.reject(op, ErrDenied)
		}
		// Mesmo após HTTP 200, ler o horário atribuído pelo servidor.
		state, err = f.store.InspectFirst(ctx, intent)
		if err != nil || state.Lease.Phase == Free {
			return Lease{}, ErrUncertain
		}
	}
	expected := r
	expected.Generation++
	if state.OperationID != id || state.Lease.Request != expected || state.Lease.Phase != Preparing || state.Lease.StartedAt.IsZero() {
		if op.Status == Executing || state.Lease.InstallationID == r.InstallationID && state.Lease.SessionID == r.SessionID {
			return Lease{}, ErrStale
		}
		return f.reject(op, ErrBusy)
	}
	if op.Status == Pending {
		return Lease{}, ErrStale
	}
	if op.Status == Reconciling {
		op.Status, op.Step = Executing, "RESERVED"
		op.ReservedAtMS = state.Lease.StartedAt.UnixMilli()
		if _, err = f.journal.Save(op); err != nil {
			return Lease{}, err
		}
	}
	return state.Lease, nil
}

func (f *FirstWorlds) reject(op Operation, cause error) (Lease, error) {
	op.Status, op.Reason = Failed, "GROUP_BUSY"
	if errors.Is(cause, ErrDenied) {
		op.Reason = "ACCESS_DENIED"
	}
	if _, err := f.journal.Save(op); err != nil {
		return Lease{}, err
	}
	return Lease{}, cause
}
