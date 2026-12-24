// Package supervisor coordena os serviços locais do Minehost.
package supervisor

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
)

// State descreve o supervisor. A perda de contato é uma observação do cliente.
type State string

const (
	Starting   State = "STARTING"
	Recovering State = "RECOVERING"
	Running    State = "RUNNING"
	Degraded   State = "DEGRADED"
	Stopping   State = "STOPPING"
	Stopped    State = "STOPPED"
	Failed     State = "FAILED"
)

type Cursor struct {
	InstanceID string
	Sequence   uint64
}

type Update struct {
	Cursor   Cursor
	State    State
	Snapshot bool
	Latest   uint64
}

// StatusStream mantém apenas as mudanças de estado da instância local.
type StatusStream struct {
	mu      sync.Mutex
	current Cursor
	states  []State
	changed chan struct{}
}

func NewStatusStream(capacity int) (*StatusStream, error) {
	if capacity < 1 {
		return nil, errors.New("capacidade de eventos inválida")
	}
	s := &StatusStream{current: Cursor{InstanceID: uuid.NewString()}, states: make([]State, capacity), changed: make(chan struct{})}
	s.states[0] = Starting
	return s, nil
}

func (s *StatusStream) Publish(state State) error {
	switch state {
	case Starting, Recovering, Running, Degraded, Stopping, Stopped, Failed:
	default:
		return errors.New("estado do supervisor inválido")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.at(s.current.Sequence) == state {
		return nil
	}
	s.current.Sequence++
	s.states[s.current.Sequence%uint64(len(s.states))] = state
	close(s.changed)
	s.changed = make(chan struct{})
	return nil
}

func (s *StatusStream) at(sequence uint64) State {
	return s.states[sequence%uint64(len(s.states))]
}

func (s *StatusStream) Status() Update {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Update{Cursor: s.current, State: s.at(s.current.Sequence), Snapshot: true, Latest: s.current.Sequence}
}

// Watch entrega o estado inicial e as mudanças na mesma assinatura.
// Um consumidor lento recebe o estado completo quando perde a cobertura.
func (s *StatusStream) Watch(ctx context.Context, after Cursor, send func(Update) error) error {
	first := true
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.mu.Lock()
		latest := s.current
		changed := s.changed
		if !first && after == latest {
			s.mu.Unlock()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-changed:
				continue
			}
		}
		next := latest
		replay := after.InstanceID == latest.InstanceID && after.Sequence < latest.Sequence && latest.Sequence-after.Sequence <= uint64(len(s.states))
		if replay {
			next.Sequence = after.Sequence + 1
		}
		update := Update{Cursor: next, State: s.at(next.Sequence), Snapshot: !replay, Latest: latest.Sequence}
		s.mu.Unlock()
		if err := send(update); err != nil {
			return err
		}
		first = false
		after = next
	}
}
