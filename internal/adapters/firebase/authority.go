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
	info, err := a.registry.World(ctx, a.account, w)
	if err != nil {
		return supervisor.Principal{}, err
	}
	return supervisor.Principal{UID: a.account.UID, InstallationID: a.installation, Role: info.Role}, nil
}

// World confere a associação atual mesmo quando a sessão Firebase já está autenticada.
func (r *Registry) World(ctx context.Context, account auth.Account, w supervisor.World) (supervisor.WorldInfo, error) {
	var empty supervisor.WorldInfo
	if !w.Valid() || !group.ValidID(account.UID) || w.Key.ProjectID != account.ProjectID || r.project != account.ProjectID {
		return empty, session.ErrInvalid
	}
	base := "groups/" + w.Key.GroupID + "/"
	var head string
	if err := r.exchangeAccount(ctx, account, http.MethodGet, base+"state/worlds/"+w.WorldID+"/head", nil, nil, &head, nil); err != nil {
		return empty, err
	}
	if head == "" {
		return empty, session.ErrMissing
	}
	role, err := r.Role(ctx, account, w.Key)
	if err != nil {
		return empty, err
	}
	info := supervisor.WorldInfo{Role: role, Head: head}
	if !info.Valid() {
		return empty, session.ErrBase
	}
	return info, nil
}

// Prepare verifica a base publicada ou a reserva ativa da mesma instalação.
func (a *Authority) Prepare(ctx context.Context, p supervisor.Principal, cmd supervisor.Command) (session.Lease, error) {
	var empty session.Lease
	if p.UID != a.account.UID || p.InstallationID != a.installation || cmd.Key.ProjectID != a.account.ProjectID || (p.Role != session.Owner && p.Role != session.Admin && p.Role != session.Operator) {
		return empty, session.ErrDenied
	}
	c := group.Command{Key: cmd.Key, UID: p.UID, InstallationID: p.InstallationID, OperationID: cmd.RequestID}
	data, _, err := a.registry.readCatalog(ctx, c)
	if err != nil {
		return empty, err
	}
	if cmd.SessionID != "" {
		s, err := data.snapshot(cmd.Key, cmd.WorldID)
		if err != nil {
			return empty, err
		}
		l := s.Active
		if l.UID != p.UID || l.InstallationID != p.InstallationID {
			return empty, session.ErrDenied
		}
		if cmd.BaseRevisionID != "" || l.SessionID != cmd.SessionID || l.Phase != session.Running {
			return empty, session.ErrStale
		}
		return l, nil
	}
	if data.Phase != session.Free || data.Session != nil {
		return empty, session.ErrBusy
	}
	if data.Generation < 3 || data.Generation >= 1<<53-1 {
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

func (r *Registry) Role(ctx context.Context, account auth.Account, key session.Key) (session.Role, error) {
	if !group.ValidID(account.UID) || !group.ValidID(key.GroupID) || account.ProjectID != key.ProjectID || r.project != key.ProjectID {
		return "", session.ErrInvalid
	}
	base := "groups/" + key.GroupID + "/"
	read := func(path string, out any) error {
		return r.exchangeAccount(ctx, account, http.MethodGet, path, nil, nil, out, nil)
	}
	// A leitura do grupo inteiro é restrita ao proprietário nas regras M2A.
	var role session.Role
	if err := read(base+"members/"+account.UID+"/role", &role); err != nil {
		return "", err
	}
	if role == "" {
		var owner string
		if err := read(base+"ownerUid", &owner); err != nil {
			return "", err
		}
		if owner != account.UID {
			return "", session.ErrDenied
		}
		role = session.Owner
	} else if role != session.Admin && role != session.Operator {
		return "", session.ErrDenied
	}
	return role, nil
}
