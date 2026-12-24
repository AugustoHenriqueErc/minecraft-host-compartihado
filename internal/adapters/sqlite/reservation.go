package sqlite

import (
	"database/sql"
	"errors"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// SetQuota define o limite global e a reserva pessoal da conta do Drive.
// O chamador deve confirmar que a solicitação partiu do titular.
func (s *Store) SetQuota(accountID string, limit, personalReserve int64) error {
	if accountID == "" || limit < 0 || personalReserve < 0 {
		return storage.ErrInvalidSize
	}
	_, err := s.db.Exec(`INSERT INTO account_quotas VALUES(?,?,?)
		ON CONFLICT(account) DO UPDATE SET quota=excluded.quota,personal_reserve=excluded.personal_reserve`,
		accountID, limit, personalReserve)
	return err
}

// SetGroupQuota define a contribuição da conta para um grupo.
func (s *Store) SetGroupQuota(accountID string, k session.Key, limit int64) error {
	if accountID == "" || k.ProjectID == "" || k.GroupID == "" || limit < 0 {
		return storage.ErrInvalidSize
	}
	_, err := s.db.Exec(`INSERT INTO group_quotas VALUES(?,?,?,?)
		ON CONFLICT(account,project,group_id) DO UPDATE SET quota=excluded.quota`,
		accountID, k.ProjectID, k.GroupID, limit)
	return err
}

// Balance consulta o saldo do titular sem reservar bytes.
func (s *Store) Balance(accountID string, k session.Key, d storage.DriveReading) (storage.Balance, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return storage.Balance{}, err
	}
	defer tx.Rollback()
	return balance(tx, accountID, k, d, "")
}

func balance(tx *sql.Tx, accountID string, k session.Key, d storage.DriveReading, exclude string) (storage.Balance, error) {
	if !d.Known || d.ObservedAt.IsZero() {
		return storage.Balance{}, storage.ErrUnknownCapacity
	}
	a := storage.Account{DriveKnown: true, DriveFree: d.Free}
	err := tx.QueryRow(`SELECT a.quota,a.personal_reserve,g.quota FROM account_quotas a
		JOIN group_quotas g ON g.account=a.account WHERE a.account=? AND g.project=? AND g.group_id=?`,
		accountID, k.ProjectID, k.GroupID).Scan(&a.Personal.Limit, &a.PersonalReserve, &a.Group.Limit)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.Balance{}, storage.ErrNoQuota
	}
	if err != nil {
		return storage.Balance{}, err
	}
	err = tx.QueryRow(`SELECT
		coalesce(sum(CASE WHEN status='STORED' THEN bytes END),0),
		coalesce(sum(CASE WHEN status='RESERVED' THEN bytes END),0),
		coalesce(sum(CASE WHEN status='STORED' AND project=?2 AND group_id=?3 THEN bytes END),0),
		coalesce(sum(CASE WHEN status='RESERVED' AND project=?2 AND group_id=?3 THEN bytes END),0),
		coalesce(sum(CASE WHEN status='RESERVED' OR (status='STORED' AND stored_at>=?4) THEN bytes END),0)
		FROM storage_objects WHERE account=?1 AND object_id<>?5`,
		accountID, k.ProjectID, k.GroupID, d.ObservedAt.UnixMilli(), exclude).
		Scan(&a.Personal.Used, &a.Personal.Reserved, &a.Group.Used, &a.Group.Reserved, &a.PendingUploads)
	if err != nil {
		return storage.Balance{}, err
	}
	return a.Balance()
}

// ReserveBytes confere o saldo e compromete os bytes na mesma transação,
// antes do envio. final preserva o orçamento da próxima revisão oficial.
// Repetir a mesma reserva não desconta os bytes outra vez.
func (s *Store) ReserveBytes(r storage.Reservation, final int64, d storage.DriveReading) error {
	if !r.Valid() {
		return storage.ErrReservation
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// A escrita obtém a trava antes da leitura do saldo, inclusive se outro
	// processo abrir o mesmo diário.
	if err = changed(tx.Exec("UPDATE account_quotas SET quota=quota WHERE account=?", r.AccountID)); err != nil {
		if errors.Is(err, storage.ErrReservation) {
			return storage.ErrNoQuota
		}
		return err
	}
	old, status, err := reservation(tx, r.AccountID, r.ObjectID)
	retry := err == nil
	if retry {
		if old != r || status == storage.Released {
			return storage.ErrReservation
		}
		// Sem nova medição, apenas reconhecer a intenção já registrada.
		if !d.Known {
			return nil
		}
		if status != storage.Reserved {
			return storage.ErrReservation
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	o, err := get(tx, r.OperationID)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.ErrReservation
	}
	if err != nil {
		return err
	}
	k := session.Key{ProjectID: r.ProjectID, GroupID: r.GroupID}
	if o.Lease.Key != k || o.Lease.WorldID != r.WorldID || o.Status.Terminal() {
		return storage.ErrReservation
	}
	b, err := balance(tx, r.AccountID, k, d, r.ObjectID)
	if err != nil {
		return err
	}
	if err = b.Check(r.Bytes, final); err != nil {
		return err
	}
	if retry {
		return nil
	}
	if _, err = tx.Exec("INSERT INTO storage_objects VALUES(?,?,?,?,?,?,?,?,NULL)",
		r.AccountID, r.ObjectID, r.ProjectID, r.GroupID, r.WorldID, r.OperationID, r.Bytes, storage.Reserved); err != nil {
		return err
	}
	return tx.Commit()
}

// ConfirmBytes converte a reserva em consumo depois da verificação remota.
func (s *Store) ConfirmBytes(r storage.Reservation, at time.Time) error {
	if !r.Valid() || at.IsZero() {
		return storage.ErrReservation
	}
	return s.move(r, storage.Stored, func(tx *sql.Tx, from storage.ReservationStatus) error {
		if from != storage.Reserved {
			return storage.ErrReservation
		}
		return changed(tx.Exec("UPDATE storage_objects SET status=?,stored_at=? WHERE account=? AND object_id=?",
			storage.Stored, at.UnixMilli(), r.AccountID, r.ObjectID))
	})
}

// ReleaseBytes devolve o saldo somente após confirmar que o objeto não ocupa
// espaço. Falha de rede, acesso negado ou envio incerto não são confirmação.
func (s *Store) ReleaseBytes(accountID, objectID string) error {
	return s.move(storage.Reservation{AccountID: accountID, ObjectID: objectID}, storage.Released, func(tx *sql.Tx, _ storage.ReservationStatus) error {
		return changed(tx.Exec("UPDATE storage_objects SET status=? WHERE account=? AND object_id=?",
			storage.Released, accountID, objectID))
	})
}

func (s *Store) move(r storage.Reservation, to storage.ReservationStatus, apply func(*sql.Tx, storage.ReservationStatus) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	old, from, err := reservation(tx, r.AccountID, r.ObjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.ErrReservation
	}
	if err == nil && to == storage.Stored && old != r {
		return storage.ErrReservation
	}
	if err != nil || from == to {
		return err
	}
	if err = apply(tx, from); err != nil {
		return err
	}
	return tx.Commit()
}

// PendingReservations lista os envios a reconciliar depois de um reinício.
func (s *Store) PendingReservations(accountID string) ([]storage.Reservation, error) {
	rows, err := s.db.Query(`SELECT account,project,group_id,world,object_id,operation_id,bytes
		FROM storage_objects WHERE account=? AND status='RESERVED' ORDER BY rowid`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pending []storage.Reservation
	for rows.Next() {
		var r storage.Reservation
		if err = rows.Scan(&r.AccountID, &r.ProjectID, &r.GroupID, &r.WorldID, &r.ObjectID, &r.OperationID, &r.Bytes); err != nil {
			return nil, err
		}
		pending = append(pending, r)
	}
	return pending, rows.Err()
}

func reservation(db reader, accountID, objectID string) (storage.Reservation, storage.ReservationStatus, error) {
	var r storage.Reservation
	var status storage.ReservationStatus
	err := db.QueryRow(`SELECT account,project,group_id,world,object_id,operation_id,bytes,status
		FROM storage_objects WHERE account=? AND object_id=?`, accountID, objectID).
		Scan(&r.AccountID, &r.ProjectID, &r.GroupID, &r.WorldID, &r.ObjectID, &r.OperationID, &r.Bytes, &status)
	return r, status, err
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return storage.ErrReservation
	}
	return nil
}
