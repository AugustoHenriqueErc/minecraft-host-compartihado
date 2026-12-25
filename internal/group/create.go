// Package group coordena o cadastro de grupos do Minehost.
package group

import (
	"context"
	"errors"
	"regexp"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

var ErrBootstrap = errors.New("confira o UID do proprietário e as regras no console Firebase")
var identifier = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

func ValidID(id string) bool { return identifier.MatchString(id) }

type Creation = Command

type Command struct {
	Key                                         session.Key
	UID, InstallationID, OperationID, RequestID string
}

func (c Command) Valid() bool {
	return c.Key.ProjectID != "" && c.UID != "" && c.InstallationID != "" && identifier.MatchString(c.Key.GroupID) && identifier.MatchString(c.OperationID)
}

type Registry interface {
	CheckOwner(context.Context, Creation) error
	// Lookup retorna o identificador da criação ou vazio se o grupo não existir.
	Lookup(context.Context, Creation) (string, error)
	Insert(context.Context, Creation) error
}

type Creator struct {
	registry Registry
	journal  session.Journal
}

func NewCreator(registry Registry, journal session.Journal) *Creator {
	return &Creator{registry, journal}
}

func (c *Creator) Create(ctx context.Context, r Creation) error {
	if !r.Valid() {
		return session.ErrInvalid
	}
	if err := c.registry.CheckOwner(ctx, r); err != nil {
		return err
	}
	op, err := c.journal.Begin(session.Intent{ID: r.OperationID, Kind: session.CreateGroup, Lease: session.Lease{Request: session.Request{Key: r.Key, UID: r.UID, InstallationID: r.InstallationID}}})
	if err != nil {
		return err
	}
	if op.Status == session.Completed {
		return nil
	}
	if op.Status == session.Failed {
		return session.ErrExists
	}
	if op.Status != session.Pending && op.Status != session.Reconciling {
		return session.ErrTransition
	}
	id, err := c.registry.Lookup(ctx, r)
	if err != nil {
		return err
	}
	if id == "" {
		op.Status, op.Step = session.Reconciling, "CREATE_GROUP"
		op, err = c.journal.Save(op)
		if err != nil {
			return err
		}
		err = c.registry.Insert(ctx, r)
		if err != nil {
			// A resposta pode ter se perdido depois da gravação. Nunca repetir
			// o PUT sem uma nova leitura, inclusive depois de reiniciar.
			observed, readErr := c.registry.Lookup(ctx, r)
			if readErr != nil || observed == "" {
				return err
			}
			id = observed
		} else {
			id = r.OperationID
		}
	}
	if id != r.OperationID {
		op.Status, op.Reason = session.Failed, "GROUP_EXISTS"
		if _, err = c.journal.Save(op); err != nil {
			return err
		}
		return session.ErrExists
	}
	op.Status, op.Step = session.Completed, "GROUP_CREATED"
	_, err = c.journal.Save(op)
	return err
}
