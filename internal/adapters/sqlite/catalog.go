package sqlite

import (
	"encoding/json"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"time"
)

// Scope isola contas e mundos até quando os identificadores se repetem.
type Scope struct {
	session.Key
	UID, WorldID string
}

// Catalog é uma leitura histórica. A ausência de linha é diferente de uma lista vazia.
type Catalog struct {
	Observed  time.Time
	Partial   bool
	Revisions []session.Revision
}

// Cache substitui apenas o resultado consultado, preservando o diário.
func (s *Store) Cache(k Scope, c Catalog) error {
	data, err := json.Marshal(c.Revisions)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT OR REPLACE INTO catalog VALUES(?,?,?,?,?,?,?)", k.ProjectID, k.UID, k.GroupID, k.WorldID, c.Observed.UnixMilli(), c.Partial, data)
	return err
}

// Cached retorna sql.ErrNoRows quando não há consulta anterior.
func (s *Store) Cached(k Scope) (Catalog, error) {
	var c Catalog
	var stamp int64
	var data []byte
	err := s.db.QueryRow("SELECT observed,partial,revisions FROM catalog WHERE project=? AND uid=? AND group_id=? AND world=?", k.ProjectID, k.UID, k.GroupID, k.WorldID).Scan(&stamp, &c.Partial, &data)
	if err != nil {
		return c, err
	}
	c.Observed = time.UnixMilli(stamp).UTC()
	err = json.Unmarshal(data, &c.Revisions)
	return c, err
}

// NetworkEvent registra a disponibilidade observada para a conta no grupo.
func (s *Store) NetworkEvent(k Scope, state string) error {
	_, err := s.db.Exec("INSERT INTO network_events(project,uid,group_id,state) VALUES(?,?,?,?)", k.ProjectID, k.UID, k.GroupID, state)
	return err
}
