package sqlite

import (
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

// BeginProbe devolve a intenção pendente ou registra uma nova antes do envio.
func (s *Store) BeginProbe(f storage.Folder) (storage.Probe, bool, error) {
	var p storage.Probe
	if f.ProjectID == "" || f.GroupID == "" || f.AccountID == "" || f.FolderID == "" {
		return p, false, storage.ErrChanged
	}
	id := uuid.NewString()
	err := s.db.QueryRow(`INSERT INTO folder_probes VALUES(?,?,?,?,?,?)
 ON CONFLICT(project,group_id,account,folder) DO UPDATE SET object_id=object_id
 RETURNING object_id,marker`, f.ProjectID, f.GroupID, f.AccountID, f.FolderID, id, uuid.NewString()).Scan(&p.ObjectID, &p.Marker)
	return p, p.ObjectID == id, err
}

// FinishProbe impede que uma resposta antiga encerre a próxima prova.
func (s *Store) FinishProbe(f storage.Folder, p storage.Probe) error {
	result, err := s.db.Exec(`DELETE FROM folder_probes WHERE project=? AND group_id=? AND account=? AND folder=? AND object_id=? AND marker=?`, f.ProjectID, f.GroupID, f.AccountID, f.FolderID, p.ObjectID, p.Marker)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return storage.ErrChanged
	}
	return err
}
