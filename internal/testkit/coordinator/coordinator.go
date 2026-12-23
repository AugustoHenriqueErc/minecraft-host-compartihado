// Package coordinator simula as escritas condicionais do coordenador em memória.
package coordinator

import (
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"sync"
	"time"
)

type group struct {
	state *session.Group
	roles map[string]session.Role
}

// Memory compartilha um coordenador entre as instalações de um teste.
type Memory struct {
	mu     sync.Mutex
	groups map[session.Key]group
	now    func() time.Time
}

var _ session.Coordinator = (*Memory)(nil)

// New recebe o relógio do cenário.
func New(now func() time.Time) *Memory { return &Memory{groups: make(map[session.Key]group), now: now} }

// Init cria uma única vez, inclusive sob disputa.
func (m *Memory) Init(k session.Key, owner string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if k.ProjectID == "" || k.GroupID == "" || owner == "" {
		return session.ErrInvalid
	}
	if _, ok := m.groups[k]; ok {
		return session.ErrExists
	}
	m.groups[k] = group{session.NewGroup(), map[string]session.Role{owner: session.Owner}}
	return nil
}

// AddMember prepara os papéis fictícios do cenário antes da disputa.
func (m *Memory) AddMember(k session.Key, uid string, role session.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[k]
	if !ok {
		return session.ErrMissing
	}
	if uid == "" || g.roles[uid] != "" || (role != session.Admin && role != session.Operator) {
		return session.ErrInvalid
	}
	g.roles[uid] = role
	return nil
}

// Read captura a revisão e a reserva na mesma leitura.
func (m *Memory) Read(k session.Key, id string) (session.Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[k]
	if !ok {
		return session.Snapshot{}, session.ErrMissing
	}
	return g.state.Read(id), nil
}

// Reserve valida o papel dentro da seção crítica.
func (m *Memory) Reserve(r session.Request) (session.Lease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[r.Key]
	if !ok {
		return session.Lease{}, session.ErrMissing
	}
	return g.state.Reserve(r, g.roles[r.UID], m.now())
}

// Advance compara a reserva completa antes de alterar a fase.
func (m *Memory) Advance(l session.Lease, next session.Phase) (session.Lease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[l.Key]
	if !ok {
		return session.Lease{}, session.ErrMissing
	}
	return g.state.Advance(l, next)
}

// Publish mantém a atualização indivisível para os leitores.
func (m *Memory) Publish(l session.Lease, r session.Revision) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[l.Key]
	if !ok {
		return session.ErrMissing
	}
	return g.state.Publish(l, r)
}

// Invalidate injeta uma recuperação autorizada no cenário de CA07.
func (m *Memory) Invalidate(l session.Lease) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[l.Key]
	if !ok {
		return session.ErrMissing
	}
	return g.state.Invalidate(l)
}

// Lookup retorna uma revisão já publicada no grupo de teste.
func (m *Memory) Lookup(k session.Key, worldID, revisionID string) (session.Revision, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[k]
	if !ok {
		return session.Revision{}, false, session.ErrMissing
	}
	r, found := g.state.Lookup(worldID, revisionID)
	return r, found, nil
}
