package supervisor_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type inbox struct {
	group.InvitationStore
	current group.Invitation
	writes  int
}

func (i *inbox) InvitationsFor(context.Context, group.Command, string) (map[string]group.Invitation, error) {
	return map[string]group.Invitation{"invite": i.current}, nil
}
func (i *inbox) FindInvitation(context.Context, group.Command, string) (*group.Invitation, error) {
	if i.writes == 1 {
		return nil, session.ErrOffline
	}
	return &i.current, nil
}
func (i *inbox) Decide(_ context.Context, _ group.Command, _ string, d group.Decision) error {
	i.writes++
	i.current.Decision = &d
	return session.ErrUncertain
}

func TestInvites(t *testing.T) {
	ctx := t.Context()
	db, err := sqlite.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key := session.Key{ProjectID: "demo", GroupID: "first"}
	const email = "test@example.invalid"
	remote := &inbox{current: group.Invitation{Email: email, IssuedAt: 1000}}
	service := supervisor.NewInvites(auth.Account{ProjectID: "demo", UID: "user"}, "pc", func(context.Context) (string, error) { return email, nil }, remote, db)
	o, err := service.Preview(ctx, key)
	if err != nil || o.ExpiresMS != time.Unix(1, 0).Add(7*24*time.Hour).UnixMilli() || remote.writes != 0 {
		t.Fatal(err)
	}
	req := o.RequestID("ACCEPT")
	remote.current.IssuedAt++
	if err = service.Decide(ctx, key, o, "ACCEPT", req); !errors.Is(err, session.ErrDenied) {
		t.Fatal(err)
	}
	remote.current.IssuedAt--
	if err = service.Decide(ctx, key, o, "DECLINE", req); !errors.Is(err, session.ErrInvalid) {
		t.Fatal(err)
	}
	if err = service.Decide(ctx, key, o, "ACCEPT", req); !errors.Is(err, session.ErrUncertain) {
		t.Fatal(err)
	}
	if _, err = service.Preview(ctx, key); !errors.Is(err, session.ErrMissing) {
		t.Fatal(err)
	}
	for range 2 {
		if err = service.Decide(ctx, key, o, "ACCEPT", req); err != nil {
			t.Fatal(err)
		}
	}
	op, err := db.LookupOperation(req, "")
	if err != nil || op.Status != session.Completed || remote.writes != 1 || remote.current.Decision.OperationID != op.ID {
		t.Fatal("decisão não reconciliada", err)
	}
	if _, err = service.Preview(ctx, key); !errors.Is(err, session.ErrMissing) {
		t.Fatal(err)
	}
	remote.current.Email = "other@example.invalid"
	if _, err = service.Preview(ctx, key); !errors.Is(err, session.ErrDenied) {
		t.Fatal(err)
	}
}
