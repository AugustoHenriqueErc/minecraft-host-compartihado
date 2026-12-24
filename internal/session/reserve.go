package session

import (
	"context"
	"errors"
)

type ReservationState struct {
	Lease       Lease
	OperationID string
	Version     string
}

// reserve coordena a intenção local e a releitura da reserva antes de
// autorizar a abertura de um mundo novo ou existente.
func reserve(ctx context.Context, journal Journal, intent Intent, step string,
	inspect func(context.Context, Intent) (ReservationState, error),
	claim func(context.Context, Intent, string) error) (Lease, error) {
	id, r := intent.ID, intent.Lease.Request
	state, err := inspect(ctx, intent)
	if err != nil {
		return Lease{}, err
	}
	// Uma reserva já existente não pode criar sua própria evidência local.
	if state.Lease.Phase != Free && state.OperationID == id {
		saved, getErr := journal.Get(id)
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
	op, err := journal.Begin(intent)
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
		op.Status, op.Step = Reconciling, step
		op, err = journal.Save(op)
		if err != nil {
			return Lease{}, err
		}
		writeErr := claim(ctx, intent, state.Version)
		if errors.Is(writeErr, ErrDenied) {
			return rejectReservation(journal, op, ErrDenied)
		}
		// Mesmo após HTTP 200, ler o horário atribuído pelo servidor.
		state, err = inspect(ctx, intent)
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
		return rejectReservation(journal, op, ErrBusy)
	}
	if op.Status == Pending {
		return Lease{}, ErrStale
	}
	if op.Status == Reconciling {
		op.Status, op.Step = Executing, "RESERVED"
		op.ReservedAtMS = state.Lease.StartedAt.UnixMilli()
		if _, err = journal.Save(op); err != nil {
			return Lease{}, err
		}
	}
	return state.Lease, nil
}

func rejectReservation(journal Journal, op Operation, cause error) (Lease, error) {
	op.Status, op.Reason = Failed, "GROUP_BUSY"
	if errors.Is(cause, ErrDenied) {
		op.Reason = "ACCESS_DENIED"
	}
	if _, err := journal.Save(op); err != nil {
		return Lease{}, err
	}
	return Lease{}, cause
}
