package group

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/google/uuid"
)

var ErrPlayerConflict = errors.New("cadastro de jogador alterado, atualize a lista")
var playerName = regexp.MustCompile("^[A-Za-z0-9_]{1,16}$")

// Player é indexado pelo UUID do perfil, independentemente do UID Firebase.
type Player struct {
	Name        string `json:"name"`
	OperationID string `json:"operationId"`
}

func (p Player) Valid() bool { return playerName.MatchString(p.Name) && ValidID(p.OperationID) }

type PlayerStore interface {
	ListPlayers(context.Context, Command) (map[uuid.UUID]Player, error)
	ReadPlayer(context.Context, Command, uuid.UUID) (*Player, string, error)
	WritePlayer(context.Context, Command, uuid.UUID, *Player, string) error
}

type Players struct {
	store   PlayerStore
	journal session.Journal
}

func NewPlayers(store PlayerStore, journal session.Journal) *Players { return &Players{store, journal} }

func (p *Players) List(ctx context.Context, c Command) (map[uuid.UUID]Player, error) {
	if !c.Valid() {
		return nil, session.ErrInvalid
	}
	return p.store.ListPlayers(ctx, c)
}

func (p *Players) Register(ctx context.Context, c Command, id uuid.UUID, name string) error {
	return p.change(ctx, c, id, session.RegisterPlayer, "", name)
}

func (p *Players) Rename(ctx context.Context, c Command, id uuid.UUID, previous, name string) error {
	return p.change(ctx, c, id, session.RenamePlayer, previous, name)
}

func (p *Players) Remove(ctx context.Context, c Command, id uuid.UUID, previous string) error {
	return p.change(ctx, c, id, session.RemovePlayer, previous, "")
}

func (p *Players) change(ctx context.Context, c Command, id uuid.UUID, kind, previous, name string) error {
	if !c.Valid() || id == uuid.Nil || previous == c.OperationID || kind != session.RegisterPlayer && !ValidID(previous) {
		return session.ErrInvalid
	}
	var desired *Player
	if kind != session.RemovePlayer {
		desired = &Player{Name: name, OperationID: c.OperationID}
		if !desired.Valid() {
			return session.ErrInvalid
		}
	}
	// Vincula a intenção à versão exibida sem persistir o nome no diário.
	digest := sha256.Sum256([]byte(id.String() + "\x00" + previous + "\x00" + name))
	op, err := p.journal.Begin(session.Intent{
		ID: c.OperationID, Kind: kind, Digest: fmt.Sprintf("%x", digest),
		Lease: session.Lease{Request: session.Request{Key: c.Key, UID: c.UID, InstallationID: c.InstallationID}},
	})
	if err != nil {
		return err
	}
	switch op.Status {
	case session.Completed:
		return nil
	case session.Failed:
		if op.Reason == "ACCESS_DENIED" {
			return session.ErrDenied
		}
		return ErrPlayerConflict
	case session.Pending, session.Reconciling:
	default:
		return session.ErrTransition
	}
	current, tag, err := p.store.ReadPlayer(ctx, c, id)
	if err != nil {
		return err
	}
	if op.Status == session.Reconciling && samePlayer(current, desired) {
		return p.finish(op, true)
	}
	// O identificador protege a seleção feita antes da chamada. A versão
	// da leitura protege contra uma alteração entre a leitura e a escrita.
	if (current == nil && previous != "") || (current != nil && current.OperationID != previous) {
		return p.finish(op, false)
	}
	op.Step, op.Status = kind, session.Reconciling
	op, err = p.journal.Save(op)
	if err != nil {
		return err
	}
	if err = p.store.WritePlayer(ctx, c, id, desired, tag); err != nil {
		if errors.Is(err, session.ErrDenied) {
			op.Status, op.Reason = session.Failed, "ACCESS_DENIED"
			if _, saveErr := p.journal.Save(op); saveErr != nil {
				return saveErr
			}
			return err
		}
		observed, _, readErr := p.store.ReadPlayer(ctx, c, id)
		if readErr != nil {
			return err
		}
		if !samePlayer(observed, desired) {
			if !samePlayer(observed, current) {
				return p.finish(op, false)
			}
			return err
		}
	}
	return p.finish(op, true)
}

func samePlayer(a, b *Player) bool { return a == b || a != nil && b != nil && *a == *b }

func (p *Players) finish(op session.Operation, confirmed bool) error {
	op.Status, op.Step = session.Completed, op.Kind
	if !confirmed {
		op.Status, op.Reason = session.Failed, "PLAYER_CONFLICT"
	}
	if _, err := p.journal.Save(op); err != nil {
		return err
	}
	if !confirmed {
		return ErrPlayerConflict
	}
	return nil
}
