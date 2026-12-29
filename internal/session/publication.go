package session

import (
	"errors"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// History consulta evidências de publicação; ausência não prova que nunca ocorreu.
type History interface {
	Read(Key, string) (Snapshot, error)
	Lookup(Key, string, string) (Revision, bool, error)
	Publish(Lease, Revision) error
}

// ObjectState distingue o que a leitura remota comprovou sobre um objeto.
type ObjectState string

const (
	// ObjectMissing exige ausência confirmada. Falha de rede ou de acesso é erro.
	ObjectMissing ObjectState = "MISSING"
	// ObjectIncomplete indica objeto legível com tamanho ou hash divergente.
	ObjectIncomplete ObjectState = "INCOMPLETE"
	ObjectVerified   ObjectState = "VERIFIED"
)

// Objects verifica tamanho e hash antes de reaproveitar uma captura.
// Upload nunca sobrescreve o objeto indicado na intenção.
type Objects interface {
	Inspect(Intent) (ObjectState, storage.ObjectReference, error)
	Upload(Intent) error
	Isolate(Intent) error
}

// Publisher reconcilia uma publicação por vez sob o controle da instalação.
type Publisher struct {
	Journal Journal
	Remote  History
	Storage Objects
	Now     func() time.Time
	// NewObjectID gera o identificador que substitui um objeto incompleto.
	NewObjectID func() string
}

// Resume consulta os efeitos confirmados antes de qualquer repetição.
// A reserva e a autenticação são revalidadas pelo coordenador ao publicar.
func (p Publisher) Resume(id string, manual bool) error {
	o, err := p.Journal.Get(id)
	if err != nil {
		return err
	}
	if !o.Intent.ValidPublication() || p.NewObjectID == nil {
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
		if known != o.Publication().Revision {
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
		if found && known == o.Publication().Revision {
			return p.complete(o)
		}
		return p.isolate(o)
	}
	r = o.Publication().Revision
	state, ref, err := p.Storage.Inspect(o.Publication())
	if err != nil {
		return p.interrupt(o, err)
	}
	if state != ObjectVerified {
		if o.Step == "PUBLISH" {
			return p.interrupt(o, ErrInvalid)
		}
		if state == ObjectIncomplete {
			if err = o.ReplaceObject(p.NewObjectID()); err != nil {
				return p.interrupt(o, err)
			}
			r = o.Publication().Revision
		}
		o.Status = Executing
		o.Step = "UPLOAD"
		if o, err = p.Journal.Save(o); err != nil {
			return err
		}
		if err = p.Storage.Upload(o.Publication()); err != nil {
			return p.interrupt(o, err)
		}
		state, ref, err = p.Storage.Inspect(o.Publication())
		if err != nil {
			return p.interrupt(o, err)
		}
		if state != ObjectVerified {
			return p.interrupt(o, ErrInvalid)
		}
	}
	if o.Step != "PUBLISH" {
		o.Retries = 0
	}
	o.Status = Executing
	o.Step = "PUBLISH"
	o.Result = "VERIFIED"
	if o.FileID != "" && o.FileID != ref.FileID {
		return p.interrupt(o, ErrStale)
	}
	o.FileID = ref.FileID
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
	if err = p.Storage.Isolate(o.Publication()); err != nil {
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
