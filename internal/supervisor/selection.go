package supervisor

import (
	"context"
	"errors"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

var ErrNoSelection = errors.New("grupo ainda não selecionado")

type SelectionStore interface {
	Selection(context.Context, auth.Account) (World, error)
	Select(context.Context, auth.Account, World, string) error
}

type Catalog struct {
	account     auth.Account
	store       SelectionStore
	groupAccess func(context.Context, session.Key) error
	Read        WorldReader
}

func NewCatalog(a auth.Account, s SelectionStore, access func(context.Context, session.Key) error, read WorldReader) *Catalog {
	return &Catalog{account: a, store: s, groupAccess: access, Read: read}
}

func (c *Catalog) authorize(ctx context.Context, w World) error {
	if !w.ValidSelection() || w.Key.ProjectID != c.account.ProjectID {
		return session.ErrInvalid
	}
	if w.WorldID == "" {
		return c.groupAccess(ctx, w.Key)
	}
	_, err := c.Read(ctx, w)
	return err
}

func (c *Catalog) Select(ctx context.Context, w World, id string) (World, error) {
	if c.store == nil || !group.ValidID(id) {
		return World{}, session.ErrInvalid
	}
	if w.Key.ProjectID == "" && w.WorldID == "" {
		w.Key.ProjectID = c.account.ProjectID
	}
	if err := c.authorize(ctx, w); err != nil {
		return World{}, err
	}
	if err := c.store.Select(ctx, c.account, w, id); err != nil {
		return World{}, err
	}
	return w, nil
}

func (c *Catalog) Selection(ctx context.Context, groupOnly bool) (World, error) {
	if c.store == nil {
		return World{}, ErrNoSelection
	}
	w, err := c.store.Selection(ctx, c.account)
	if errors.Is(err, session.ErrMissing) {
		return World{}, ErrNoSelection
	}
	if err != nil {
		return World{}, err
	}
	if groupOnly {
		w.WorldID = ""
	}
	if err = c.authorize(ctx, w); err != nil {
		return World{}, err
	}
	return w, nil
}
