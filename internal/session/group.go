package session

import (
	"strings"
	"time"
)

// Role representa o papel confirmado no grupo.
type Role string

const (
	Owner    Role = "OWNER"
	Admin    Role = "ADMIN"
	Operator Role = "OPERATOR"
)

type world struct {
	name, head string
	history    map[string]Revision
}

// Group concentra as regras de uma escrita condicional. O adaptador serializa o acesso.
type Group struct {
	generation uint64
	active     Lease
	worlds     map[string]*world
}

// NewGroup inicia um grupo vazio em geração zero.
func NewGroup() *Group { return &Group{worlds: make(map[string]*world)} }

// Read devolve uma cópia sem compartilhar os mapas do grupo.
func (g *Group) Read(id string) Snapshot {
	s := Snapshot{Generation: g.generation, Active: g.active, Phase: Free}
	if g.active.Phase != "" {
		s.Phase = g.active.Phase
	}
	if w := g.worlds[id]; w != nil {
		s.Head = w.history[w.head]
	}
	return s
}

// Reserve exige que a geração e a revisão da leitura ainda sejam atuais.
func (g *Group) Reserve(r Request, role Role, now time.Time) (Lease, error) {
	if r.WorldID == "" || r.UID == "" || r.InstallationID == "" || r.SessionID == "" || now.IsZero() {
		return Lease{}, ErrInvalid
	}
	if role != Owner && role != Admin && (role != Operator || r.Purpose != Host) {
		return Lease{}, ErrDenied
	}
	if g.active.Phase != "" {
		return Lease{}, ErrBusy
	}
	if r.Generation != g.generation {
		return Lease{}, ErrStale
	}
	switch r.Purpose {
	case Create:
		if r.Base != "" || strings.TrimSpace(r.Name) == "" {
			return Lease{}, ErrInvalid
		}
		if g.worlds[r.WorldID] != nil {
			return Lease{}, ErrExists
		}
		for _, w := range g.worlds {
			if w.name == r.Name {
				return Lease{}, ErrExists
			}
		}
	case Host, Restore:
		w := g.worlds[r.WorldID]
		if w == nil || w.head != r.Base {
			return Lease{}, ErrBase
		}
	default:
		return Lease{}, ErrInvalid
	}
	g.generation++
	r.Generation = g.generation
	g.active = Lease{Request: r, StartedAt: now, Phase: Preparing}
	return g.active, nil
}

func (g *Group) check(l Lease) error {
	if l.Phase == "" || g.active != l {
		return ErrStale
	}
	if g.Read(l.WorldID).Head.ID != l.Base {
		return ErrBase
	}
	return nil
}

// Advance exige a identidade completa e devolve a nova geração.
func (g *Group) Advance(l Lease, next Phase) (Lease, error) {
	if err := g.check(l); err != nil {
		return Lease{}, err
	}
	if !l.Allows(next) {
		return Lease{}, ErrTransition
	}
	g.generation++
	g.active.Generation = g.generation
	g.active.Phase = next
	return g.active, nil
}

// Publish registra histórico, altera head e libera o grupo no mesmo efeito.
func (g *Group) Publish(l Lease, r Revision) error {
	if err := g.check(l); err != nil {
		return err
	}
	if l.Phase != Uploading {
		return ErrTransition
	}
	if r.ID == "" || r.ObjectID == "" || r.SessionID != l.SessionID {
		return ErrInvalid
	}
	if r.Parent != l.Base {
		return ErrBase
	}
	w := g.worlds[l.WorldID]
	if w == nil {
		w = &world{name: l.Name, history: make(map[string]Revision)}
		g.worlds[l.WorldID] = w
	}
	if _, ok := w.history[r.ID]; ok {
		return ErrExists
	}
	w.history[r.ID] = r
	w.head = r.ID
	g.release()
	return nil
}

// Invalidate simula o efeito de recuperação já autorizada sem trocar a revisão.
func (g *Group) Invalidate(l Lease) error {
	if err := g.check(l); err != nil {
		return err
	}
	if l.Phase != Recovery {
		return ErrTransition
	}
	g.release()
	return nil
}

func (g *Group) release() { g.generation++; g.active = Lease{} }

// Lookup consulta o histórico imutável, inclusive depois de outra publicação.
func (g *Group) Lookup(worldID, revisionID string) (Revision, bool) {
	w := g.worlds[worldID]
	if w == nil {
		return Revision{}, false
	}
	r, ok := w.history[revisionID]
	return r, ok
}
