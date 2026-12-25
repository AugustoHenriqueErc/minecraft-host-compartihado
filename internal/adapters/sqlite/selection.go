package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

func (s *Store) Selection(ctx context.Context, a auth.Account) (supervisor.World, error) {
	var w supervisor.World
	w.Key.ProjectID = a.ProjectID
	err := s.db.QueryRowContext(ctx, "SELECT group_id,world FROM selections WHERE project=? AND uid=?", a.ProjectID, a.UID).Scan(&w.Key.GroupID, &w.WorldID)
	if errors.Is(err, sql.ErrNoRows) {
		return supervisor.World{}, session.ErrMissing
	}
	return w, err
}

// Select registra o pedido e a mudança local na mesma transação.
// Um pedido repetido não desfaz uma seleção posterior.
func (s *Store) Select(ctx context.Context, a auth.Account, w supervisor.World, requestID string) error {
	if w.Key.ProjectID != a.ProjectID || !w.ValidSelection() {
		return session.ErrInvalid
	}
	kind := "SELECT_GROUP"
	if w.WorldID != "" {
		kind = "SELECT_WORLD"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	op, err := begin(tx, session.Intent{ID: uuid.NewString(), RequestID: requestID, Kind: kind, Lease: session.Lease{Request: session.Request{Key: w.Key, WorldID: w.WorldID, UID: a.UID}}})
	if err != nil {
		return err
	}
	if op.Status == session.Completed {
		return nil
	}
	// START concluído mantém a instalação ocupada até publicar a mesma sessão.
	var busy bool
	err = tx.QueryRow(`WITH journal AS (
 SELECT id,json_extract(CAST(intent AS TEXT),'$.Kind') kind,
 json_extract(CAST(intent AS TEXT),'$.Lease') lease,
 json_extract(CAST(progress AS TEXT),'$.Status') status
 FROM operations WHERE id<>?
 )
 SELECT EXISTS(SELECT 1 FROM journal j WHERE status NOT IN (?,?,?) OR
 (kind='START' AND status=? AND NOT EXISTS(
 SELECT 1 FROM journal p WHERE p.kind='PUBLISH' AND p.status=?
 AND json_extract(p.lease,'$.Key')=json_extract(j.lease,'$.Key')
 AND json_extract(p.lease,'$.WorldID')=json_extract(j.lease,'$.WorldID')
 AND json_extract(p.lease,'$.InstallationID')=json_extract(j.lease,'$.InstallationID')
 AND json_extract(p.lease,'$.UID')=json_extract(j.lease,'$.UID')
 AND json_extract(p.lease,'$.SessionID')=json_extract(j.lease,'$.SessionID'))))`,
		op.ID, session.Completed, session.Cancelled, session.Failed, session.Completed, session.Completed).Scan(&busy)
	if err != nil {
		return err
	}
	if busy {
		return session.ErrBusy
	}
	if w.WorldID == "" {
		_, err = tx.Exec(`INSERT INTO selections VALUES(?,?,?,'') ON CONFLICT(project,uid) DO UPDATE SET group_id=excluded.group_id,world='' WHERE group_id<>excluded.group_id`, a.ProjectID, a.UID, w.Key.GroupID)
	} else {
		var result sql.Result
		result, err = tx.Exec("UPDATE selections SET world=? WHERE project=? AND uid=? AND group_id=?", w.WorldID, a.ProjectID, a.UID, w.Key.GroupID)
		if err == nil {
			n, e := result.RowsAffected()
			if e != nil {
				return e
			}
			if n != 1 {
				return session.ErrStale
			}
		}
	}
	if err != nil {
		return err
	}
	op.Status, op.Result = session.Completed, "SELECTED"
	if _, err = save(tx, op); err != nil {
		return err
	}
	return tx.Commit()
}

// KnownGroups fornece candidatos locais. O supervisor revalida cada associação.
func (s *Store) KnownGroups(ctx context.Context, a auth.Account) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `WITH records AS (
 SELECT CAST(intent AS TEXT) AS i FROM operations
 WHERE json_extract(CAST(progress AS TEXT),'$.Status')=?
 )
 SELECT DISTINCT json_extract(i,'$.Lease.Key.GroupID') AS group_id FROM records
 WHERE json_extract(i,'$.Lease.Key.ProjectID')=? AND json_extract(i,'$.Lease.UID')=?
 AND json_extract(i,'$.Kind') IN (?,?,?) ORDER BY group_id`, session.Completed, a.ProjectID, a.UID, session.CreateGroup, session.AcceptInvitation, "SELECT_GROUP")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
