package session

import (
	"context"
	"errors"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// PublicationJournal conserva a intenção e a reserva de bytes do titular.
type PublicationJournal interface {
	Get(string) (Operation, error)
	PendingIDs() ([]string, error)
	ReserveBytes(storage.Reservation, int64, storage.DriveReading) error
	ConfirmBytes(storage.Reservation, time.Time) error
}

type PublicationRemote interface {
	InitialObjects
	WorldReader
}

// CaptureFiles valida o ZIP pelo perfil local, sem ativar ou alterar o mundo.
type CaptureFiles interface {
	Open(context.Context, Intent) (storage.Download, error)
	Verify(context.Context, storage.Download, Intent) error
	Isolate(Intent) error
}

// PublicationStorage liga o publicador ao armazenamento verificado. Não apaga
// objetos incompletos ou anteriores: todos continuam vinculados ao diário.
type PublicationStorage struct {
	ctx      context.Context
	account  string
	journal  PublicationJournal
	remote   PublicationRemote
	captures CaptureFiles
	now      func() time.Time
}

func NewPublicationStorage(ctx context.Context, account string, j PublicationJournal, r PublicationRemote, c CaptureFiles, now func() time.Time) (*PublicationStorage, error) {
	if ctx == nil || account == "" || j == nil || r == nil || c == nil || now == nil {
		return nil, ErrInvalid
	}
	return &PublicationStorage{ctx, account, j, r, c, now}, nil
}

func (p *PublicationStorage) operation(i Intent) (Operation, error) {
	if !i.ValidPublication() || !(Capture{Size: i.Size, UncompressedSize: i.UncompressedSize, Digest: i.Digest, ProfileHash: i.ProfileHash, DriveAccount: i.DriveAccount}).Valid() {
		return Operation{}, ErrInvalid
	}
	if i.DriveAccount != p.account {
		return Operation{}, ErrDenied
	}
	op, err := p.journal.Get(i.ID)
	if err != nil {
		return op, err
	}
	if op.Publication() != i || op.Status.Terminal() {
		return Operation{}, ErrStale
	}
	return op, nil
}

func publicationReference(i Intent, file string) storage.ObjectReference {
	return storage.ObjectReference{ObjectID: i.Revision.ObjectID, FileID: file, Path: i.InitialPath(), Size: i.Size, UncompressedSize: i.UncompressedSize, SHA256: i.Digest}
}
func publicationBytes(i Intent) storage.Reservation {
	return storage.Reservation{AccountID: i.DriveAccount, ProjectID: i.Lease.Key.ProjectID, GroupID: i.Lease.Key.GroupID, WorldID: i.Lease.WorldID, ObjectID: i.Revision.ObjectID, OperationID: i.ID, Bytes: i.Size}
}
func storageFailure(err error) error {
	if errors.Is(err, storage.ErrUnconfirmed) {
		return errors.Join(ErrUncertain, err)
	}
	if errors.Is(err, storage.ErrPermission) {
		return errors.Join(ErrDenied, err)
	}
	return err
}

func (p *PublicationStorage) Inspect(i Intent) (ObjectState, storage.ObjectReference, error) {
	op, err := p.operation(i)
	if err != nil {
		return "", storage.ObjectReference{}, err
	}
	ref := publicationReference(i, op.FileID)
	actual, err := p.remote.Complete(p.ctx, ref)
	switch {
	case errors.Is(err, storage.ErrMissing):
		return ObjectMissing, ref, nil
	case errors.Is(err, storage.ErrContentMismatch):
		return ObjectIncomplete, ref, nil
	case err != nil:
		return "", ref, storageFailure(err)
	}
	if ref.FileID == "" {
		ref.FileID = actual.FileID
	}
	if actual != ref || actual.FileID == "" {
		return "", ref, storage.ErrChanged
	}
	file, err := p.remote.Read(p.ctx, ref)
	if err != nil {
		return "", ref, storageFailure(err)
	}
	if err = errors.Join(p.captures.Verify(p.ctx, file, i), file.Close()); err != nil {
		return "", ref, err
	}
	if err = p.journal.ConfirmBytes(publicationBytes(i), p.now()); err != nil {
		return "", ref, err
	}
	return ObjectVerified, ref, nil
}

func (p *PublicationStorage) Upload(i Intent) (err error) {
	op, err := p.operation(i)
	if err != nil {
		return err
	}
	if op.Step != "UPLOAD" || op.Status != Executing {
		return ErrTransition
	}
	file, err := p.captures.Open(p.ctx, i)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	reading, err := p.remote.DriveSpace(p.ctx)
	if err != nil {
		return storageFailure(err)
	}
	if !reading.Known || reading.ObservedAt.IsZero() {
		return storage.ErrUnknownCapacity
	}
	if err = p.journal.ReserveBytes(publicationBytes(i), 0, reading); err != nil {
		return err
	}
	actual, err := p.remote.Upload(p.ctx, i.Revision.ObjectID, file, i.UncompressedSize)
	if err != nil {
		return storageFailure(err)
	}
	if actual != publicationReference(i, actual.FileID) || actual.FileID == "" {
		return storage.ErrChanged
	}
	return nil
}

func (p *PublicationStorage) Isolate(i Intent) error {
	if _, err := p.operation(i); err != nil {
		return err
	}
	return p.captures.Isolate(i)
}

// VerifiedWorld relê a operação pendente e o objeto, sem depender de cache de
// metadados em memória. A serialização do controlador preserva essa associação.
func (p *PublicationStorage) VerifiedWorld(ctx context.Context, l Lease, r Revision) (PublishedWorld, error) {
	if err := ctx.Err(); err != nil {
		return PublishedWorld{}, err
	}
	ids, err := p.journal.PendingIDs()
	if err != nil {
		return PublishedWorld{}, err
	}
	for _, id := range ids {
		op, err := p.journal.Get(id)
		if err != nil {
			return PublishedWorld{}, err
		}
		i := op.Publication()
		if i.Kind != "PUBLISH" || i.Lease != l || i.Revision != r {
			continue
		}
		if op.Step != "PUBLISH" || op.Result != "VERIFIED" || op.FileID == "" {
			return PublishedWorld{}, ErrTransition
		}
		state, ref, err := p.Inspect(i)
		if err != nil {
			return PublishedWorld{}, err
		}
		if state != ObjectVerified {
			return PublishedWorld{}, storage.ErrChanged
		}
		return PublishedWorld{Name: l.Name, Head: r.ID, ProfileHash: i.ProfileHash, Object: ref}, nil
	}
	return PublishedWorld{}, ErrMissing
}
