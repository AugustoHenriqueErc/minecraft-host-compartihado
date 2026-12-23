package session

import (
	"errors"
	"time"
)

// History consulta o histórico remoto mesmo quando o head já avançou.
type History interface {
	Read(Key, string) (Snapshot, error)
	Lookup(Key, string, string) (Revision, bool, error)
	Publish(Lease, Revision) error
}

// Objects verifica tamanho e hash antes de reaproveitar uma captura.
type Objects interface {
	Verified(Intent) (bool, error)
	Upload(Intent) error
	Isolate(Intent) error
}

// Publisher reconcilia uma publicação por vez sob o controle da instalação.
type Publisher struct {
	Journal Journal
	Remote  History
	Storage Objects
	Now     func() time.Time
}

// Resume consulta os efeitos confirmados antes de qualquer repetição.
// A reserva e a autenticação são revalidadas pelo coordenador ao publicar.
func (p Publisher) Resume(id string, manual bool) error {
	o, err := p.Journal.Get(id)
	if err != nil {
		return err
	}
	if !o.Intent.ValidPublication() {
		return ErrInvalid
	}
	if o.Status == Completed {
		return nil
	}
	if err = o.Resume(p.Now(), manual); err != nil {
		return err
	}
	if o, err = p.Journal.Save(o); err != nil {
		return err
	}
	l, r := o.Lease, o.Revision
	known, found, err := p.Remote.Lookup(l.Key, l.WorldID, r.ID)
	if err != nil {
		return p.interrupt(o, err)
	}
	if found {
		if known.SessionID != r.SessionID || known.Parent != r.Parent {
			return p.isolate(o)
		}
		return p.complete(o)
	}
	s, err := p.Remote.Read(l.Key, l.WorldID)
	if err != nil {
		return p.interrupt(o, err)
	}
	// O horário pode mudar de representação ao passar pelo SQLite.
	current := s.Active
	current.StartedAt = current.StartedAt.UTC()
	l.StartedAt = l.StartedAt.UTC()
	if current != l || s.Head.ID != l.Base {
		// Outra escrita pode ter ocorrido entre a consulta de histórico e a leitura.
		known, found, err = p.Remote.Lookup(l.Key, l.WorldID, r.ID)
		if err != nil {
			return p.interrupt(o, err)
		}
		if found && known.SessionID == r.SessionID && known.Parent == r.Parent {
			return p.complete(o)
		}
		return p.isolate(o)
	}
	ok, err := p.Storage.Verified(o.Intent)
	if err != nil {
		return p.interrupt(o, err)
	}
	if !ok {
		if o.Step == "PUBLISH" {
			return p.interrupt(o, ErrInvalid)
		}
		o.Status = Executing
		o.Step = "UPLOAD"
		if o, err = p.Journal.Save(o); err != nil {
			return err
		}
		if err = p.Storage.Upload(o.Intent); err != nil {
			return p.interrupt(o, err)
		}
		ok, err = p.Storage.Verified(o.Intent)
		if err != nil {
			return p.interrupt(o, err)
		}
		if !ok {
			return p.interrupt(o, ErrInvalid)
		}
	}
	if o.Step != "PUBLISH" {
		o.Retries = 0
	}
	o.Status = Executing
	o.Step = "PUBLISH"
	o.Result = "VERIFIED"
	if o, err = p.Journal.Save(o); err != nil {
		return err
	}
	if err = p.Remote.Publish(s.Active, r); err != nil {
		return p.interrupt(o, err)
	}
	return p.complete(o)
}

func (p Publisher) complete(o Operation) error {
	o.Status = Completed
	o.Result = "PUBLISHED"
	o.Step = "PUBLISH"
	_, err := p.Journal.Save(o)
	return err
}
func (p Publisher) isolate(o Operation) error {
	o.Step = "ISOLATE"
	updated, err := p.Journal.Save(o)
	if err != nil {
		return err
	}
	if err = p.Storage.Isolate(o.Intent); err != nil {
		return p.interrupt(updated, err)
	}
	updated.Status = Blocked
	updated.Reason = "DIVERGENT"
	_, err = p.Journal.Save(updated)
	if err != nil {
		return err
	}
	return ErrStale
}

func (p Publisher) interrupt(o Operation, cause error) error {
	switch {
	case errors.Is(cause, ErrOffline), errors.Is(cause, ErrUncertain):
		o.Retry(p.Now())
	case errors.Is(cause, ErrDenied):
		o.Status = Blocked
		o.Reason = "AUTHORIZATION"
	default:
		o.Status = Blocked
		o.Reason = "CHECK_REQUIRED"
	}
	if _, err := p.Journal.Save(o); err != nil {
		return err
	}
	return cause
}
