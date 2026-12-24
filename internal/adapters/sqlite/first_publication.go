package sqlite

import (
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

// BeginInitial vincula uma única publicação à reserva, mantendo o bloqueio local.
func (s *Store) BeginInitial(i session.Intent) (session.Operation, error) {
	var empty session.Operation
	if !i.ValidInitialPublication() {
		return empty, session.ErrInvalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	first, err := get(tx, i.FirstID)
	if err != nil {
		return empty, err
	}
	expected := first.Lease.Request
	expected.Generation++
	if first.Kind != session.FirstWorldKind || first.Status != session.Executing || i.Lease.Request != expected || first.ReservedAtMS != i.Lease.StartedAt.UnixMilli() {
		return empty, session.ErrStale
	}
	switch first.Step {
	case "RESERVED":
		first.Step, first.Result = session.FirstPublishKind, i.ID
		if _, err = save(tx, first); err != nil {
			return empty, err
		}
	case session.FirstPublishKind:
		if first.Result != i.ID {
			return empty, session.ErrExists
		}
	default:
		return empty, session.ErrTransition
	}
	op, err := begin(tx, i)
	if err != nil {
		return empty, err
	}
	return op, tx.Commit()
}

// CompleteInitial encerra as duas operações juntas após a confirmação remota.
func (s *Store) CompleteInitial(op session.Operation) error {
	if !op.ValidInitialPublication() || op.Step != "PUBLISH" || op.Result != "VERIFIED" || op.FileID == "" {
		return session.ErrInvalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	first, err := get(tx, op.FirstID)
	if err != nil {
		return err
	}
	if first.Kind != session.FirstWorldKind || first.Step != session.FirstPublishKind || first.Result != op.ID {
		return session.ErrStale
	}
	op.Status, op.Result = session.Completed, "PUBLISHED"
	first.Status = session.Completed
	if _, err = save(tx, op); err != nil {
		return err
	}
	if _, err = save(tx, first); err != nil {
		return err
	}
	return tx.Commit()
}
