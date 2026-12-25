package supervisor

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/google/uuid"
)

type InvitationRemote interface {
	group.InvitationStore
	InvitationsFor(context.Context, group.Command, string) (map[string]group.Invitation, error)
}

type InvitationJournal interface {
	session.Journal
	LookupOperation(string, string) (session.Operation, error)
}

type Invites struct {
	journal      InvitationJournal
	mu           sync.Mutex
	account      auth.Account
	installation string
	email        func(context.Context) (string, error)
	remote       InvitationRemote
	decisions    *group.Invitations
}

func NewInvites(a auth.Account, installation string, email func(context.Context) (string, error), r InvitationRemote, j InvitationJournal) *Invites {
	return &Invites{journal: j, account: a, installation: installation, email: email, remote: r, decisions: group.NewInvitations(r, j)}
}

// Offer não expõe o e-mail, o UID nem a credencial de acesso.
type Offer struct {
	Reference string
	ExpiresMS int64
}

func (o Offer) RequestID(action string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(o.Reference+"\x00"+action)))
}

func (s *Invites) lookup(ctx context.Context, k session.Key) (group.Command, map[string]group.Invitation, error) {
	c := group.Command{Key: k, UID: s.account.UID, InstallationID: s.installation, OperationID: uuid.NewString()}
	if !c.Valid() || k.ProjectID != s.account.ProjectID {
		return c, nil, session.ErrInvalid
	}
	email, err := s.email(ctx)
	if err != nil {
		return c, nil, err
	}
	if email == "" {
		return c, nil, session.ErrDenied
	}
	records, err := s.remote.InvitationsFor(ctx, c, email)
	if err != nil {
		return c, nil, err
	}
	for id, i := range records {
		if !group.ValidID(id) || i.Email != email || i.IssuedAt <= 0 || i.IssuedAt > 253402300799999-604800000 {
			return c, nil, session.ErrDenied
		}
	}
	return c, records, nil
}

func offer(c group.Command, id string, i group.Invitation) Offer {
	ref := sha256.Sum256([]byte(fmt.Sprintf("%q", []string{c.Key.ProjectID, c.Key.GroupID, c.UID, c.InstallationID, id, i.ExpiresAt().String()})))
	return Offer{Reference: fmt.Sprintf("%x", ref), ExpiresMS: i.ExpiresAt().UnixMilli()}
}

func (s *Invites) Preview(ctx context.Context, k session.Key) (Offer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, records, err := s.lookup(ctx, k)
	if err != nil {
		return Offer{}, err
	}
	var latest string
	for id, i := range records {
		if i.Decision != nil {
			if err := s.reconcile(c, offer(c, id, i), *i.Decision); err != nil {
				return Offer{}, err
			}
			continue
		}
		if latest == "" || i.IssuedAt > records[latest].IssuedAt || i.IssuedAt == records[latest].IssuedAt && id > latest {
			latest = id
		}
	}
	if latest == "" {
		return Offer{}, session.ErrMissing
	}
	return offer(c, latest, records[latest]), nil
}

func (s *Invites) Decide(ctx context.Context, k session.Key, o Offer, action, requestID string) error {
	if (action != "ACCEPT" && action != "DECLINE") || requestID != o.RequestID(action) {
		return session.ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, records, err := s.lookup(ctx, k)
	if err != nil {
		return err
	}
	for id, i := range records {
		if offer(c, id, i) != o {
			continue
		}
		c.RequestID = requestID
		if action == "ACCEPT" {
			return s.decisions.Accept(ctx, c, id)
		}
		return s.decisions.Decline(ctx, c, id)
	}
	return session.ErrDenied
}

// Uma decisão já consumida pode ter perdido tanto a resposta quanto a
// primeira releitura. A consulta seguinte só conclui o diário local.
func (s *Invites) reconcile(c group.Command, o Offer, d group.Decision) error {
	for _, action := range []string{"ACCEPT", "DECLINE"} {
		op, err := s.journal.LookupOperation(o.RequestID(action), "")
		if errors.Is(err, session.ErrMissing) {
			continue
		}
		if err != nil {
			return err
		}
		if op.Status.Terminal() {
			continue
		}
		kind := session.AcceptInvitation
		if action == "DECLINE" {
			kind = session.DeclineInvitation
		}
		if op.Kind != kind || op.Lease.Key != c.Key || op.Lease.UID != c.UID || op.Lease.InstallationID != c.InstallationID {
			return session.ErrInvalid
		}
		op.Status, op.Step = session.Completed, kind
		if d.UID != c.UID || d.OperationID != op.ID || d.Action != action {
			op.Status, op.Reason = session.Failed, "INVITATION_CONFLICT"
		}
		if _, err = s.journal.Save(op); err != nil {
			return err
		}
	}
	return nil
}
