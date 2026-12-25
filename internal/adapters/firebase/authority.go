package firebase

import (
	"context"
	"net/http"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

// Authority recebe a conta selecionada localmente. O cliente IPC não escolhe o UID.
type Authority struct {
	eligibility  session.Eligibility
	registry     *Registry
	account      auth.Account
	installation string
}

func NewAuthority(r *Registry, account auth.Account, installation string, prep session.Eligibility) (*Authority, error) {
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

// Prepare usa o catálogo limitado de M2A. Ainda não existe uma transição
// remota para RUNNING nesse esquema, portanto ele não autoriza paradas.
func (a *Authority) Prepare(ctx context.Context, p supervisor.Principal, cmd supervisor.Command) (session.Lease, error) {
	var empty session.Lease
	if p.UID != a.account.UID || p.InstallationID != a.installation || cmd.Key.ProjectID != a.account.ProjectID || (p.Role != session.Owner && p.Role != session.Admin && p.Role != session.Operator) {
		return empty, session.ErrDenied
	}
	if cmd.SessionID != "" {
		return empty, session.ErrTransition
	}
	c := group.Command{Key: cmd.Key, UID: p.UID, InstallationID: p.InstallationID, OperationID: cmd.RequestID}
	data, _, err := a.registry.readCatalog(ctx, c)
	if err != nil {
		return empty, err
	}
	if data.Phase != session.Free || data.Session != nil {
		return empty, session.ErrBusy
	}
	if data.Generation != 3 {
		return empty, session.ErrStale
	}
	record, ok := data.Worlds[cmd.WorldID]
	if !ok {
		return empty, session.ErrMissing
	}
	l := session.Lease{Request: session.Request{Key: cmd.Key, WorldID: cmd.WorldID, UID: p.UID, InstallationID: p.InstallationID, Name: record.Name, Base: cmd.BaseRevisionID, Generation: data.Generation, Purpose: session.Host, SessionID: uuid.NewString()}}
	i := session.Intent{Kind: session.HostWorldKind, ID: cmd.RequestID, Lease: l}
	if !session.ValidHostWorld(i) {
		return empty, session.ErrInvalid
	}
	world, err := data.published(i)
	if err != nil {
		return empty, err
	}
	if !world.Matches(l.Request) {
		return empty, session.ErrBase
	}
	if err = a.eligibility.CheckHosting(ctx, l.Request, world); err != nil {
		return empty, err
	}
	return l, nil
}
