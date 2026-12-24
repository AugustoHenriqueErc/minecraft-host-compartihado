package firebase

import (
	"context"
	"net/http"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type Preparation interface {
	Prepare(context.Context, supervisor.Principal, supervisor.Command) (session.Lease, error)
}

// Authority recebe a conta selecionada localmente. O cliente IPC não escolhe o UID.
type Authority struct {
	Preparation
	registry     *Registry
	account      auth.Account
	installation string
}

func NewAuthority(r *Registry, account auth.Account, installation string, prep Preparation) (*Authority, error) {
	if r == nil || account.ProjectID != r.project || !group.ValidID(account.UID) || installation == "" || prep == nil {
		return nil, session.ErrInvalid
	}
	return &Authority{prep, r, account, installation}, nil
}

func (a *Authority) Authorize(ctx context.Context, w supervisor.World) (supervisor.Principal, error) {
	var empty supervisor.Principal
	c := group.Command{Key: w.Key, UID: a.account.UID, InstallationID: a.installation, OperationID: w.WorldID}
	if !c.Valid() || w.Key.ProjectID != a.account.ProjectID {
		return empty, session.ErrInvalid
	}
	base := "groups/" + w.Key.GroupID + "/"
	var head string
	if err := a.registry.request(ctx, c, http.MethodGet, base+"state/worlds/"+w.WorldID+"/head", nil, nil, &head); err != nil {
		return empty, err
	}
	if head == "" {
		return empty, session.ErrMissing
	}
	// A leitura do grupo inteiro é restrita ao proprietário nas regras M2A.
	var role session.Role
	if err := a.registry.request(ctx, c, http.MethodGet, base+"members/"+c.UID+"/role", nil, nil, &role); err != nil {
		return empty, err
	}
	if role == "" {
		var owner string
		if err := a.registry.request(ctx, c, http.MethodGet, base+"ownerUid", nil, nil, &owner); err != nil {
			return empty, err
		}
		if owner != c.UID {
			return empty, session.ErrDenied
		}
		role = session.Owner
	} else if role != session.Admin && role != session.Operator {
		return empty, session.ErrDenied
	}
	return supervisor.Principal{UID: c.UID, InstallationID: c.InstallationID, Role: role}, nil
}
