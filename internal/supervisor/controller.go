package supervisor

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/google/uuid"
)

type MatchJournal interface {
	CommandJournal
	session.Journal
	PendingIDs() ([]string, error)
	ConfirmedStop(string) (session.Operation, error)
	ConfirmStop(session.Operation, session.Intent) (session.Operation, error)
}

// Worker confirma início somente após RF07 e parada somente após salvamento
// final e saída segura do processo correto. O ID de Stop é o da operação STOP.
type Worker interface {
	Start(session.Request) error
	Stop(session.Lease, string) error
}

// FinalCaptures produz e verifica o ZIP após a parada segura. Perfil e conta
// Drive pertencem à composição local; o ZIP permanece pelo ID da publicação.
type FinalCaptures interface {
	Capture(session.Lease, string) (session.Capture, error)
}

type MatchCoordinator interface {
	session.History
	session.Coordinator
}

type Controller struct {
	installation *session.Installation
	mu           sync.Mutex
	commands     *Commands
	journal      MatchJournal
	coordinator  session.Coordinator
	worker       Worker
	captures     FinalCaptures
	publisher    session.Publisher
	wake         chan struct{}
}

func NewController(installationID string, j MatchJournal, a CommandAuthority, remote MatchCoordinator, w Worker, captures FinalCaptures, objects session.Objects, now func() time.Time) *Controller {
	p := session.Publisher{Journal: j, Remote: remote, Storage: objects, Now: now, NewObjectID: uuid.NewString}
	commands := NewCommands(j, a)
	commands.installationID = installationID
	return &Controller{
		installation: session.NewInstallation(installationID, remote),
		commands:     commands, journal: j, coordinator: remote, worker: w, captures: captures, publisher: p, wake: make(chan struct{}, 1),
	}
}

func (c *Controller) Lookup(ctx context.Context, w World, requestID, operationID string) (session.Operation, error) {
	return c.commands.Lookup(ctx, w, requestID, operationID)
}

// Submit serializa os efeitos por instalação. Depois do aceite a conexão do
// cliente não controla mais a execução, mesmo se a resposta se perder.
func (c *Controller) Submit(ctx context.Context, cmd Command) (session.Operation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	op, fresh, err := c.commands.Accept(ctx, cmd)
	if err != nil || !fresh {
		return op, err
	}

	op.Status = session.Executing
	op.Step = "RESERVE"
	if op.Kind == "STOP" {
		op.Step = "FINAL_SAVE"
		op.PublicationID = uuid.NewString()
	}
	op, err = c.journal.Save(op)
	if err != nil {
		return session.Operation{}, session.ErrUncertain
	}
	if op.Kind == "START" {
		err = c.start(op)
	} else {
		err = c.stop(op)
	}
	if err != nil {
		return session.Operation{}, session.ErrUncertain
	}
	return c.commands.Lookup(ctx, cmd.World, cmd.RequestID, "")
}

func (c *Controller) start(op session.Operation) error {
	lease, err := c.installation.Start(op.Lease.Request, func() error {
		snapshot, err := c.coordinator.Read(op.Lease.Key, op.Lease.WorldID)
		if err != nil {
			return err
		}
		lease := snapshot.Active
		expected := op.Lease.Request
		expected.Generation++
		if lease.Request != expected || lease.Phase != session.Preparing || lease.StartedAt.IsZero() || snapshot.Head.ID != expected.Base {
			return session.ErrStale
		}
		op.Step = "START_WORKER"
		op.ReservedAtMS = lease.StartedAt.UnixMilli()
		updated, err := c.journal.Save(op)
		if err != nil {
			return err
		}
		op = updated
		return c.worker.Start(lease.Request)
	})
	if err != nil {
		// Uma recusa definitiva antes da reserva não deixa uma partida pendente.
		if lease.SessionID == "" && (errors.Is(err, session.ErrBusy) || errors.Is(err, session.ErrBase) || errors.Is(err, session.ErrStale) || errors.Is(err, session.ErrDenied)) {
			op.Status, op.Reason = session.Failed, "RESERVATION_REJECTED"
			_, err = c.journal.Save(op)
		}
		return err
	}
	op.Status, op.Result = session.Completed, "STARTED"
	_, err = c.journal.Save(op)
	return err
}

func (c *Controller) stop(op session.Operation) error {
	lease, err := c.coordinator.Advance(op.Lease, session.Countdown)
	if err != nil {
		return err
	}
	lease, err = c.coordinator.Advance(lease, session.Stopping)
	if err != nil {
		return err
	}
	id := op.PublicationID
	if err = c.worker.Stop(lease, op.ID); err != nil {
		return err
	}
	capture, err := c.captures.Capture(lease, id)
	if err != nil {
		return err
	}
	if !capture.Valid() {
		return session.ErrInvalid
	}
	lease, err = c.coordinator.Advance(lease, session.Uploading)
	if err != nil {
		return err
	}
	pub := session.Intent{ID: id, Kind: "PUBLISH", Lease: lease, Size: capture.Size, Digest: capture.Digest,
		UncompressedSize: capture.UncompressedSize, ProfileHash: capture.ProfileHash, DriveAccount: capture.DriveAccount,
		Revision: session.Revision{ID: uuid.Must(uuid.NewV7()).String(), ObjectID: uuid.NewString(), Parent: lease.Base, SessionID: lease.SessionID}}
	if _, err = c.journal.ConfirmStop(op, pub); err != nil {
		return err
	}
	if err = c.publisher.Resume(id, false); err != nil {
		select {
		case c.wake <- struct{}{}:
		default:
		}
		return err
	}
	return c.installation.Reconcile()
}
