package group

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

type Decision struct {
	UID         string `json:"uid"`
	Action      string `json:"action"`
	OperationID string `json:"operationId"`
}

type Invitation struct {
	IssuerUID string    `json:"issuerUid"`
	Email     string    `json:"email"`
	IssuedAt  int64     `json:"issuedAt"`
	Decision  *Decision `json:"decision,omitempty"`
}

// ExpiresAt informa o prazo à interface. O Firebase decide se ainda é válido.
func (i Invitation) ExpiresAt() time.Time {
	return time.UnixMilli(i.IssuedAt).UTC().Add(7 * 24 * time.Hour)
}

type InvitationStore interface {
	FindInvitation(context.Context, Command, string) (*Invitation, error)
	SendInvitation(context.Context, Command, string) error
	Decide(context.Context, Command, string, Decision) error
}

type Invitations struct {
	remote  InvitationStore
	journal session.Journal
}

func NewInvitations(remote InvitationStore, journal session.Journal) *Invitations {
	return &Invitations{remote, journal}
}

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)

func (s *Invitations) Issue(ctx context.Context, c Command, email string) error {
	if len(email) > 254 || !emailPattern.MatchString(email) {
		return session.ErrInvalid
	}
	return s.apply(ctx, c, session.IssueInvitation, c.OperationID, email)
}

func (s *Invitations) Accept(ctx context.Context, c Command, id string) error {
	return s.apply(ctx, c, session.AcceptInvitation, id, "")
}

func (s *Invitations) Decline(ctx context.Context, c Command, id string) error {
	return s.apply(ctx, c, session.DeclineInvitation, id, "")
}

func (s *Invitations) apply(ctx context.Context, c Command, kind, id, email string) error {
	if !c.Valid() || !identifier.MatchString(id) || c.RequestID != "" && !ValidID(c.RequestID) {
		return session.ErrInvalid
	}
	// A impressão vincula a solicitação ao destino sem registrar o e-mail.
	op, err := s.journal.Begin(session.Intent{ID: c.OperationID, RequestID: c.RequestID, Kind: kind, Digest: fmt.Sprintf("%x", sha256.Sum256([]byte(id+"\x00"+email))), Lease: session.Lease{Request: session.Request{Key: c.Key, UID: c.UID, InstallationID: c.InstallationID}}})
	if err != nil {
		return err
	}
	c.OperationID = op.ID
	if op.Status == session.Completed {
		return nil
	}
	if op.Status == session.Failed {
		return session.ErrExists
	}
	if op.Status != session.Pending && op.Status != session.Reconciling {
		return session.ErrTransition
	}
	d := Decision{UID: c.UID, OperationID: c.OperationID, Action: "ACCEPT"}
	if kind == session.DeclineInvitation {
		d.Action = "DECLINE"
	}
	issuing := kind == session.IssueInvitation
	current, err := s.remote.FindInvitation(ctx, c, id)
	if err != nil {
		return err
	}
	if !issuing && current == nil {
		return s.reject(op)
	}
	if current == nil || (!issuing && current.Decision == nil) {
		op.Status, op.Step = session.Reconciling, kind
		op, err = s.journal.Save(op)
		if err != nil {
			return err
		}
		if issuing {
			err = s.remote.SendInvitation(ctx, c, email)
		} else {
			err = s.remote.Decide(ctx, c, id, d)
		}
		// Uma resposta perdida não autoriza repetir a escrita.
		if err != nil {
			observed, readErr := s.remote.FindInvitation(ctx, c, id)
			if !issuing && errors.Is(err, session.ErrDenied) && readErr == nil && (observed == nil || observed.Decision == nil) {
				return s.reject(op)
			}
			if readErr != nil || observed == nil || (!issuing && observed.Decision == nil) {
				return err
			}
			current = observed
		} else {
			return s.finish(op, true)
		}
	}
	if issuing {
		return s.finish(op, current.IssuerUID == c.UID && current.Email == email)
	}
	return s.finish(op, current.Decision != nil && *current.Decision == d)
}

func (s *Invitations) finish(op session.Operation, matched bool) error {
	op.Status, op.Step = session.Completed, op.Kind
	if !matched {
		op.Status, op.Reason = session.Failed, "INVITATION_CONFLICT"
	}
	if _, err := s.journal.Save(op); err != nil {
		return err
	}
	if !matched {
		return session.ErrExists
	}
	return nil
}

func (s *Invitations) reject(op session.Operation) error {
	op.Status, op.Reason = session.Failed, "INVITATION_DENIED"
	if _, err := s.journal.Save(op); err != nil {
		return err
	}
	return session.ErrDenied
}
