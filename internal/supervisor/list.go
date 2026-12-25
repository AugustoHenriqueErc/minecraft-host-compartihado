package supervisor

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

type GroupSummary struct {
	Key  session.Key
	Role session.Role
}

type WorldSummary struct {
	ID, Name, Head string
}

func (w WorldSummary) Valid() bool {
	return ValidWorldID(w.ID) && validUUID(w.Head, 7) && strings.TrimSpace(w.Name) != "" && strings.IndexFunc(w.Name, unicode.IsControl) < 0
}

func (c *Catalog) Groups(ctx context.Context) ([]GroupSummary, error) {
	if c.store == nil {
		return nil, ErrNoSelection
	}
	ids, err := c.store.KnownGroups(ctx, c.account)
	if err != nil {
		return nil, err
	}
	var groups []GroupSummary
	for _, id := range ids {
		key := session.Key{ProjectID: c.account.ProjectID, GroupID: id}
		role, err := c.remote.Role(ctx, c.account, key)
		if errors.Is(err, session.ErrDenied) || errors.Is(err, session.ErrMissing) {
			continue
		}
		if err != nil {
			return nil, err
		}
		groups = append(groups, GroupSummary{key, role})
	}
	return groups, nil
}

func (c *Catalog) Worlds(ctx context.Context) (session.Key, []WorldSummary, error) {
	selected, err := c.Selection(ctx, true)
	if err != nil {
		return session.Key{}, nil, err
	}
	worlds, err := c.remote.Worlds(ctx, c.account, selected.Key)
	if err != nil {
		return session.Key{}, nil, err
	}
	return selected.Key, worlds, nil
}
