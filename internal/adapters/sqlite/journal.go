package sqlite

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

var _ session.Journal = (*Store)(nil)

type reader interface{ QueryRow(string, ...any) *sql.Row }

func get(db reader, id string) (session.Operation, error) {
	var o session.Operation
	var intent, progress []byte
	if err := db.QueryRow("SELECT intent,progress,version FROM operations WHERE id=?", id).Scan(&intent, &progress, &o.Version); err != nil {
		return o, err
	}
	if err := json.Unmarshal(intent, &o.Intent); err != nil {
		return o, err
	}
	if o.ID != id {
		return o, session.ErrInvalid
	}
	err := json.Unmarshal(progress, &o.Progress)
	return o, err
}

// Get recupera a intenção e o último resultado confirmado.
func (s *Store) Get(id string) (session.Operation, error) { return get(s.db, id) }

func event(tx *sql.Tx, o session.Operation) error {
	_, err := tx.Exec("INSERT INTO session_events(operation_id,status,step) VALUES(?,?,?)", o.ID, o.Status, o.Step)
	return err
}

// Begin associa a solicitação à operação antes do primeiro efeito.
// A autorização do solicitante deve ser renovada pelo chamador a cada acesso.
func (s *Store) Begin(i session.Intent) (session.Operation, error) {
	if i.Kind == "SELECT_GROUP" || i.Kind == "SELECT_WORLD" || i.Kind == "PUBLISH" || i.Kind == session.FirstPublishKind {
		return session.Operation{}, session.ErrInvalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return session.Operation{}, err
	}
	defer tx.Rollback()
	o, err := begin(tx, i)
	if err != nil {
		return session.Operation{}, err
	}
	return o, tx.Commit()
}

// BeginCommand reserva o aceite de início ou parada na mesma transação do pedido.
func (s *Store) BeginCommand(i session.Intent) (session.Operation, error) {
	if (i.Kind != "START" && i.Kind != "STOP") || i.RequestID == "" {
		return session.Operation{}, session.ErrInvalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return session.Operation{}, err
	}
	defer tx.Rollback()
	if err = checkIdle(tx, i.Lease.InstallationID, "START", "STOP", "PUBLISH"); err != nil {
		return session.Operation{}, err
	}
	o, err := begin(tx, i)
	if err != nil {
		return session.Operation{}, err
	}
	return o, tx.Commit()
}

func checkIdle(tx *sql.Tx, installation, first, second, third string) error {
	var busy bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM operations
 WHERE json_extract(CAST(intent AS TEXT),'$.Kind') IN (?,?,?)
 AND json_extract(CAST(intent AS TEXT),'$.Lease.InstallationID')=?
 AND json_extract(CAST(progress AS TEXT),'$.Status') NOT IN (?,?,?))`,
		first, second, third, installation, session.Completed, session.Cancelled, session.Failed).Scan(&busy)

	if err != nil {
		return err
	}
	if busy {
		return session.ErrBusy
	}
	return nil
}

func begin(tx *sql.Tx, i session.Intent) (session.Operation, error) {
	var empty session.Operation
	l := i.Lease
	if i.ID == "" || i.Kind == "" || l.Key.ProjectID == "" || l.Key.GroupID == "" || l.UID == "" || (l.InstallationID == "" && i.Kind != "SELECT_GROUP" && i.Kind != "SELECT_WORLD") {
		return empty, session.ErrInvalid
	}
	// Operações administrativas independem de mundo e sessão.
	switch i.Kind {
	case "SELECT_GROUP", "SELECT_WORLD":
		if i.RequestID == "" || l.SessionID != "" || (l.WorldID == "") != (i.Kind == "SELECT_GROUP") {
			return empty, session.ErrInvalid
		}
	case session.CreateGroup, session.IssueInvitation, session.AcceptInvitation, session.DeclineInvitation,
		session.RegisterPlayer, session.RenamePlayer, session.RemovePlayer:
		if l.WorldID != "" || l.SessionID != "" {
			return empty, session.ErrInvalid
		}
	default:
		if l.WorldID == "" || l.SessionID == "" {
			return empty, session.ErrInvalid
		}
	}
	if i.RequestID != "" {
		var existing string
		err := tx.QueryRow("SELECT operation_id FROM requests WHERE id=?", i.RequestID).Scan(&existing)
		if err == nil {
			i.ID = existing
		} else if !errors.Is(err, sql.ErrNoRows) {
			return empty, err
		}
	}
	data, err := json.Marshal(i)
	if err != nil {
		return empty, err
	}
	existing, err := get(tx, i.ID)
	if err == nil {
		old, err := json.Marshal(existing.Intent)
		if err != nil {
			return empty, err
		}
		if !bytes.Equal(old, data) {
			return empty, session.ErrInvalid
		}
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, err
	}
	if i.Kind == session.FirstWorldKind || i.Kind == session.HostWorldKind {
		if !session.ValidFirstWorld(i) && !session.ValidHostWorld(i) {
			return empty, session.ErrInvalid
		}
		if err = checkIdle(tx, l.InstallationID, session.FirstWorldKind, session.HostWorldKind, "PUBLISH"); err != nil {
			return empty, err
		}
	}
	o := session.Operation{Intent: i, Version: 1, Progress: session.Progress{Status: session.Pending, Step: "INTENT"}}
	progress, err := json.Marshal(o.Progress)
	if err != nil {
		return empty, err
	}
	if _, err = tx.Exec("INSERT INTO operations VALUES(?,?,?,1)", i.ID, data, progress); err != nil {
		return empty, err
	}
	if i.RequestID != "" {
		if _, err = tx.Exec("INSERT INTO requests VALUES(?,?)", i.RequestID, i.ID); err != nil {
			return empty, err
		}
	}
	return o, event(tx, o)
}

// Save recusa resultados obsoletos e alterações de uma intenção já aceita.
func (s *Store) Save(o session.Operation) (session.Operation, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return session.Operation{}, err
	}
	defer tx.Rollback()
	updated, err := save(tx, o)
	if err != nil {
		return session.Operation{}, err
	}
	return updated, tx.Commit()
}

func save(tx *sql.Tx, o session.Operation) (session.Operation, error) {
	old, err := get(tx, o.ID)
	if err != nil {
		return old, err
	}
	if old.Version != o.Version {
		return old, session.ErrStale
	}
	if old.Status.Terminal() || (old.Status == session.Cancelling && o.Status != session.Cancelled && o.Status != session.Cancelling) || (old.Step == "FINAL_SAVE" && o.Status == session.Cancelling) {
		return old, session.ErrTransition
	}
	a, err := json.Marshal(o.Intent)
	if err != nil {
		return old, err
	}
	b, err := json.Marshal(old.Intent)
	if err != nil {
		return old, err
	}
	if !bytes.Equal(a, b) {
		return old, session.ErrInvalid
	}
	data, err := json.Marshal(o.Progress)
	if err != nil {
		return old, err
	}
	result, err := tx.Exec("UPDATE operations SET progress=?,version=version+1 WHERE id=? AND version=?", data, o.ID, o.Version)
	if err != nil {
		return old, err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return old, session.ErrStale
	}
	o.Version++
	return o, event(tx, o)
}

// ConfirmStop grava parada segura e intenção de publicação na mesma transação.
func (s *Store) ConfirmStop(stop session.Operation, pub session.Intent) (session.Operation, error) {
	l, r := stop.Lease, pub.Lease
	if (stop.PublicationID != "" && stop.PublicationID != pub.ID) || stop.Kind != "STOP" || !pub.ValidPublication() || !l.SameSession(r) || r.Generation < l.Generation {
		return session.Operation{}, session.ErrInvalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return session.Operation{}, err
	}
	defer tx.Rollback()
	current, err := get(tx, stop.ID)
	if err != nil {
		return session.Operation{}, err
	}
	if current.Version != stop.Version || current.Step != "FINAL_SAVE" || current.Status != session.Executing {
		return session.Operation{}, session.ErrTransition
	}
	stop.Status = session.Completed
	stop.Result = "STOPPED"
	stop.PublicationID = pub.ID
	if _, err = save(tx, stop); err != nil {
		return session.Operation{}, err
	}
	o, err := begin(tx, pub)
	if err != nil {
		return session.Operation{}, err
	}
	return o, tx.Commit()
}

// PendingIDs descobre pendências após reinício sem depender da memória do processo.
func (s *Store) PendingIDs() ([]string, error) {
	rows, err := s.db.Query("SELECT id,progress FROM operations ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		var raw []byte
		if err = rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var p session.Progress
		if err = json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if !p.Status.Terminal() {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

// BindRetry vincula uma nova solicitação à publicação original após reautorização.
func (s *Store) BindRetry(requestID, operationID string, l session.Lease) (session.Operation, error) {
	var empty session.Operation
	if requestID == "" {
		return empty, session.ErrInvalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	o, err := get(tx, operationID)
	if err != nil {
		return empty, err
	}
	if o.Kind != "PUBLISH" || !o.Lease.SameSession(l) {
		return empty, session.ErrDenied
	}
	var id string
	err = tx.QueryRow("SELECT operation_id FROM requests WHERE id=?", requestID).Scan(&id)
	if err == nil {
		if id != operationID {
			return empty, session.ErrInvalid
		}
		return o, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, err
	}
	if o.Status != session.Blocked {
		return empty, session.ErrTransition
	}
	if _, err = tx.Exec("INSERT INTO requests VALUES(?,?)", requestID, operationID); err != nil {
		return empty, err
	}
	return o, tx.Commit()
}

// LookupOperation resolve um único identificador sem depender da memória da instância.
// O supervisor confere o solicitante e o contexto antes de expor o resultado.
func (s *Store) LookupOperation(requestID, operationID string) (session.Operation, error) {
	if (requestID == "") == (operationID == "") {
		return session.Operation{}, session.ErrInvalid
	}
	if requestID != "" {
		err := s.db.QueryRow("SELECT operation_id FROM requests WHERE id=?", requestID).Scan(&operationID)
		if errors.Is(err, sql.ErrNoRows) {
			return session.Operation{}, session.ErrMissing
		}
		if err != nil {
			return session.Operation{}, err
		}
	}
	op, err := s.Get(operationID)
	if errors.Is(err, sql.ErrNoRows) && requestID == "" {
		return session.Operation{}, session.ErrMissing
	}
	return op, err
}

// ConfirmedStop exige a evidência local da parada antes de retomar uma publicação.
func (s *Store) ConfirmedStop(id string) (session.Operation, error) {
	var stop string
	err := s.db.QueryRow(`SELECT id FROM operations WHERE json_extract(CAST(progress AS TEXT),'$.PublicationID')=? AND json_extract(CAST(intent AS TEXT),'$.Kind')='STOP'`, id).Scan(&stop)
	if errors.Is(err, sql.ErrNoRows) {
		return session.Operation{}, session.ErrMissing
	}
	if err != nil {
		return session.Operation{}, err
	}
	return s.Get(stop)
}
