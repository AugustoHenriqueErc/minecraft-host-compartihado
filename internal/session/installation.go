package session

import (
	"errors"
	"sync"
)

// Installation serializa as partidas locais de uma instalação, inclusive entre grupos.
type Installation struct {
	mu          sync.Mutex
	id          string
	coordinator Coordinator
	pending     *Request
	starting    bool
}

// NewInstallation cria o controlador compartilhado pelos grupos deste PC.
func NewInstallation(id string, c Coordinator) *Installation {
	return &Installation{id: id, coordinator: c}
}

// Start só inicia o servidor após a confirmação da reserva.
// Uma resposta incerta ou falha após a reserva preserva o vínculo local.
func (i *Installation) Start(r Request, start func() error) (Lease, error) {
	if r.Purpose != Host || start == nil {
		return Lease{}, ErrInvalid
	}
	r.InstallationID = i.id
	i.mu.Lock()
	if i.pending != nil {
		i.mu.Unlock()
		return Lease{}, ErrBusy
	}
	i.pending = &r
	i.starting = true
	i.mu.Unlock()

	// Não manter o mutex durante chamadas ao coordenador ou ao servidor.
	var rejected bool
	defer func() {
		i.mu.Lock()
		defer i.mu.Unlock()
		i.starting = false
		if rejected {
			i.pending = nil
		}
	}()
	l, err := i.coordinator.Reserve(r)
	if err != nil {
		rejected = !errors.Is(err, ErrUncertain)
		return Lease{}, err
	}
	if err = start(); err != nil {
		return l, err
	}
	running, err := i.coordinator.Advance(l, Running)
	if err != nil {
		return l, err
	}
	return running, nil
}

// Reconcile mantém o bloqueio até confirmar a publicação da sessão local.
// O chamador deve confirmar a parada local antes de reconciliar a liberação.
func (i *Installation) Reconcile() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.starting {
		return ErrBusy
	}
	r := i.pending
	if r == nil {
		return nil
	}
	s, err := i.coordinator.Read(r.Key, r.WorldID)
	if err != nil {
		return err
	}
	if s.Active.SessionID == r.SessionID {
		return ErrBusy
	}
	if s.Head.SessionID != r.SessionID {
		return ErrStale
	}
	i.pending = nil
	return nil
}

// AcknowledgeIsolation esquece somente o vínculo da sessão isolada e encerrada.
// O chamador deve verificar a parada segura e persistir o reconhecimento antes.
func (i *Installation) AcknowledgeIsolation(o Operation) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if o.Lease.InstallationID != i.id || o.Status != Failed || o.Result != "ISOLATION_ACKNOWLEDGED" {
		return ErrTransition
	}
	if err := o.AcknowledgeIsolation(); err != nil {
		return err
	}
	if i.starting {
		return ErrBusy
	}
	if i.pending != nil && o.Lease.SameSession(Lease{Request: *i.pending}) {
		i.pending = nil
	}
	return nil
}
