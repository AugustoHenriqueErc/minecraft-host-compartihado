// Package sqlite implementa o diário local de uma instalação.
package sqlite

import (
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Store usa uma conexão serializada por instalação.
type Store struct{ db *sql.DB }

// Open valida o banco existente antes de aplicar as migrações.
func Open(dir string) (*Store, error) {
	path, err := filepath.Abs(filepath.Join(dir, "minehost.db"))
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	if f, err := os.Stat(path); err == nil && f.Size() == 0 {
		return nil, errors.New("diário existente vazio")
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	name := filepath.ToSlash(path)
	if name[0] != '/' {
		name = "/" + name
	}
	uri := url.URL{Scheme: "file", Path: name}
	dsn := uri.String() + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(FULL)&_pragma=journal_mode(WAL)"
	g, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	db, err := g.DB()
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db}
	if err = s.prepare(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close encerra a conexão sem remover arquivos auxiliares.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) prepare() error {
	for name, want := range map[string]string{"journal_mode": "wal", "synchronous": "2", "foreign_keys": "1", "integrity_check": "ok"} {
		var got string
		if err := s.db.QueryRow("PRAGMA " + name).Scan(&got); err != nil {
			return err
		}
		if got != want {
			return errors.New("diário inválido: " + name)
		}
	}
	var count, version int
	if err := s.db.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("referências inválidas no diário")
	}
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > len(migrations) {
		return errors.New("versão do diário não suportada")
	}
	// Cada versão é confirmada separadamente. Uma falha preserva a anterior.
	for _, migration := range migrations[version:] {
		if err := s.migrate(migration); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrate(schema string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(schema); err != nil {
		return err
	}
	return tx.Commit()
}

// migrations aplica o índice N para passar da versão N para N+1.
// Não alterar uma migração já publicada.
var migrations = []string{schemaV1, schemaV2, schemaV3, schemaV4}

const schemaV1 = `
CREATE TABLE operations(id TEXT PRIMARY KEY, intent BLOB NOT NULL, progress BLOB NOT NULL, version INTEGER NOT NULL);
CREATE TABLE requests(id TEXT PRIMARY KEY, operation_id TEXT NOT NULL REFERENCES operations(id));
CREATE TABLE session_events(id INTEGER PRIMARY KEY, operation_id TEXT NOT NULL REFERENCES operations(id), source TEXT DEFAULT 'session', status TEXT NOT NULL, step TEXT NOT NULL, at TEXT DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE network_events(id INTEGER PRIMARY KEY, project TEXT, uid TEXT, group_id TEXT, source TEXT DEFAULT 'network', state TEXT NOT NULL, at TEXT DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE catalog(project TEXT, uid TEXT, group_id TEXT, world TEXT, observed INTEGER NOT NULL, partial INTEGER NOT NULL, revisions BLOB NOT NULL, PRIMARY KEY(project,uid,group_id,world));
PRAGMA user_version=1;`

const schemaV2 = `
CREATE TABLE account_quotas(account TEXT PRIMARY KEY, quota INTEGER NOT NULL CHECK(quota>=0), personal_reserve INTEGER NOT NULL CHECK(personal_reserve>=0));
CREATE TABLE group_quotas(account TEXT NOT NULL REFERENCES account_quotas(account), project TEXT NOT NULL, group_id TEXT NOT NULL, quota INTEGER NOT NULL CHECK(quota>=0), PRIMARY KEY(account,project,group_id));
CREATE TABLE storage_objects(account TEXT NOT NULL REFERENCES account_quotas(account), object_id TEXT NOT NULL, project TEXT NOT NULL, group_id TEXT NOT NULL, world TEXT NOT NULL, operation_id TEXT NOT NULL REFERENCES operations(id), bytes INTEGER NOT NULL CHECK(bytes>0), status TEXT NOT NULL CHECK(status IN ('RESERVED','STORED','RELEASED')), stored_at INTEGER, PRIMARY KEY(account,object_id));
PRAGMA user_version=2;`

const schemaV3 = `
CREATE TABLE folder_probes(
 project TEXT NOT NULL, group_id TEXT NOT NULL, account TEXT NOT NULL, folder TEXT NOT NULL,
 object_id TEXT NOT NULL UNIQUE, marker TEXT NOT NULL,
 PRIMARY KEY(project,group_id,account,folder)
);
PRAGMA user_version=3;`

const schemaV4 = `
CREATE TABLE selections(project TEXT NOT NULL, uid TEXT NOT NULL, group_id TEXT NOT NULL, world TEXT NOT NULL, PRIMARY KEY(project,uid));
PRAGMA user_version=4;`
