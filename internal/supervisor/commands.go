package supervisor

import (
	"context"
	"errors"
	"sync"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/google/uuid"
)

var ErrRequestMismatch = errors.New("solicitação já vinculada a outros parâmetros")

type World struct {
	Key     session.Key
	WorldID string
}

func ValidWorldID(id string) bool { return validUUID(id, 7) }

func (w World) ValidSelection() bool {
	return group.ValidID(w.Key.ProjectID) && group.ValidID(w.Key.GroupID) && (w.WorldID == "" || ValidWorldID(w.WorldID))
}

func (w World) Valid() bool {
	return w.WorldID != "" && w.ValidSelection()
}

type WorldInfo struct {
	Head string
	Role session.Role
}

func (i WorldInfo) Valid() bool {
	return validUUID(i.Head, 7) && (i.Role == session.Owner || i.Role == session.Admin || i.Role == session.Operator)
}

type WorldReader func(context.Context, World) (WorldInfo, error)

// Command identifica uma partida pela revisão de início ou pela sessão de parada.
type Command struct {
	World
	RequestID, BaseRevisionID, SessionID string
}

type Principal struct {
	UID, InstallationID string
	Role                session.Role
}

type CommandJournal interface {
	BeginCommand(session.Intent) (session.Operation, error)
	LookupOperation(requestID, operationID string) (session.Operation, error)
}

type CommandAuthority interface {
	// Authorize revalida identidade e acesso ao mundo inclusive para consultas.
	Authorize(context.Context, World) (Principal, error)
	// Prepare verifica a base ou a reserva atual sem executar o comando.
	Prepare(context.Context, Principal, Command) (session.Lease, error)
}

type Commands struct {
	installationID string
	mu             sync.Mutex
	journal        CommandJournal
	authority      CommandAuthority
}

func NewCommands(j CommandJournal, a CommandAuthority) *Commands {
	return &Commands{journal: j, authority: a}
}

func validUUID(id string, version uuid.Version) bool {
	u, err := uuid.Parse(id)
	return err == nil && u.String() == id && u.Version() == version && u.Variant() == uuid.RFC4122
}

func (c *Commands) authorize(ctx context.Context, w World) (Principal, error) {
	if !w.Valid() {
		return Principal{}, session.ErrInvalid
	}
	p, err := c.authority.Authorize(ctx, w)
	if err != nil {
		return Principal{}, err
	}
	if (c.installationID != "" && p.InstallationID != c.installationID) || p.UID == "" || p.InstallationID == "" || (p.Role != session.Owner && p.Role != session.Admin && p.Role != session.Operator) {
		return Principal{}, session.ErrDenied
	}
	return p, nil
}

func (c *Commands) lookup(w World, p Principal, requestID, operationID string) (session.Operation, error) {
	op, err := c.journal.LookupOperation(requestID, operationID)
	if err != nil {
		return session.Operation{}, err
	}
	l := op.Lease
	if l.Key != w.Key || l.WorldID != w.WorldID || l.UID != p.UID || l.InstallationID != p.InstallationID {
		return session.Operation{}, session.ErrDenied
	}
	return op, nil
}

func (c *Commands) Lookup(ctx context.Context, w World, requestID, operationID string) (session.Operation, error) {
	if (requestID == "") == (operationID == "") || !group.ValidID(requestID+operationID) {
		return session.Operation{}, session.ErrInvalid
	}
	p, err := c.authorize(ctx, w)
	if err != nil {
		return session.Operation{}, err
	}
	return c.lookup(w, p, requestID, operationID)
}

// Accept registra a intenção. Apenas o primeiro aceite permite despachar o efeito.
// Uma operação pendente reencontrada exige reconciliação pelo diário.
func (c *Commands) Accept(ctx context.Context, cmd Command) (session.Operation, bool, error) {
	var empty session.Operation
	if !group.ValidID(cmd.RequestID) {
		return empty, false, session.ErrInvalid
	}
	var kind string
	switch {
	case cmd.SessionID == "" && validUUID(cmd.BaseRevisionID, 7):
		kind = "START"
	case cmd.BaseRevisionID == "" && validUUID(cmd.SessionID, 4):
		kind = "STOP"
	default:
		return empty, false, session.ErrInvalid
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return empty, false, err
	}
	p, err := c.authorize(ctx, cmd.World)
	if err != nil {
		return empty, false, err
	}
	op, err := c.lookup(cmd.World, p, cmd.RequestID, "")
	if err == nil {
		if op.Kind != kind || op.RequestID != cmd.RequestID || kind == "START" && op.Lease.Base != cmd.BaseRevisionID || kind == "STOP" && op.Lease.SessionID != cmd.SessionID {
			return empty, false, ErrRequestMismatch
		}
		return op, false, nil
	}
	if !errors.Is(err, session.ErrMissing) {
		return empty, false, err
	}
	lease, err := c.authority.Prepare(ctx, p, cmd)
	if err != nil {
		return empty, false, err
	}
	if lease.UID != p.UID || lease.InstallationID != p.InstallationID || lease.Key != cmd.Key || lease.WorldID != cmd.WorldID {
		return empty, false, session.ErrDenied
	}
	if kind == "START" {
		if lease.Base != cmd.BaseRevisionID || !session.ValidHostWorld(session.Intent{ID: cmd.RequestID, Kind: session.HostWorldKind, Lease: lease}) {
			return empty, false, session.ErrBase
		}
	} else if lease.SessionID != cmd.SessionID || lease.Phase != session.Running || lease.StartedAt.IsZero() {
		return empty, false, session.ErrStale
	}
	if err = ctx.Err(); err != nil {
		return empty, false, err
	}
	id := uuid.NewString()
	op, err = c.journal.BeginCommand(session.Intent{ID: id, RequestID: cmd.RequestID, Kind: kind, Lease: lease})
	if err != nil {
		return empty, false, err
	}
	return op, op.ID == id, nil
}
