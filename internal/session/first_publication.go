package session

import (
	"context"
	"errors"
	"io"
	"regexp"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

const FirstPublishKind = "PUBLISH_FIRST"

type InitialJournal interface {
	Get(string) (Operation, error)
	Save(Operation) (Operation, error)
	BeginInitial(Intent) (Operation, error)
	CompleteInitial(Operation) error
}

type InitialRemote interface {
	InspectFirst(context.Context, Intent) (ReservationState, error)
	BeginUpload(context.Context, Intent, ReservationState) error
	InitialPublished(context.Context, Operation) (bool, error)
	PublishInitial(context.Context, Operation, string) error
}

type InitialObjects interface {
	Complete(context.Context, storage.ObjectReference) (storage.ObjectReference, error)
	Upload(context.Context, string, io.Reader, int64) (storage.ObjectReference, error)
}

type InitialPublisher struct {
	journal InitialJournal
	remote  InitialRemote
	objects InitialObjects
	now     func() time.Time
}

func NewInitialPublisher(j InitialJournal, r InitialRemote, s InitialObjects, now func() time.Time) *InitialPublisher {
	return &InitialPublisher{j, r, s, now}
}

var hashPattern = regexp.MustCompile("^[a-f0-9]{64}$")

func (i Intent) ValidInitialPublication() bool {
	req := i.Lease.Request
	req.Generation = 0
	if !ValidFirstWorld(Intent{ID: i.FirstID, Kind: FirstWorldKind, Lease: Lease{Request: req}}) {
		return false
	}
	rev, err := uuid.Parse(i.Revision.ID)
	obj, other := uuid.Parse(i.Revision.ObjectID)
	return i.Kind == FirstPublishKind && operationKey.MatchString(i.ID) && operationKey.MatchString(i.FirstID) && i.ID != i.FirstID && i.RequestID == "" &&
		i.Lease.Purpose == Create && i.Lease.Phase == Preparing && i.Lease.Generation == 1 && i.Lease.StartedAt.UnixMilli() > 0 &&
		i.Revision.SessionID == i.Lease.SessionID && i.Revision.Parent == "" && i.Lease.Base == "" &&
		err == nil && rev.Version() == 7 && rev.Variant() == uuid.RFC4122 && rev.String() == i.Revision.ID &&
		other == nil && (obj.Version() == 4 || obj.Version() == 7) && obj.Variant() == uuid.RFC4122 && obj.String() == i.Revision.ObjectID && obj != rev &&
		i.UncompressedSize > 0 && i.Size > 0 && hashPattern.MatchString(i.Digest) && hashPattern.MatchString(i.ProfileHash)
}

func (i Intent) InitialPath() string {
	return "worlds/" + i.Lease.WorldID + "/snapshots/" + i.Revision.ObjectID + ".zip"
}

// ConfirmStopped registra a captura final após o supervisor confirmar a parada.
// A referência e o hash do perfil ficam vinculados à primeira reserva.
func (p *InitialPublisher) ConfirmStopped(i Intent) error {
	if !i.ValidInitialPublication() {
		return ErrInvalid
	}
	_, err := p.journal.BeginInitial(i)
	return err
}

// Resume aceita uma fonte nova a cada tentativa. Se o objeto já existe,
// a reconciliação não depende de reabrir a captura local.
func (p *InitialPublisher) Resume(ctx context.Context, id string, source io.Reader) error {
	op, err := p.journal.Get(id)
	if err != nil {
		return err
	}
	if !op.ValidInitialPublication() {
		return ErrInvalid
	}
	if op.Status == Completed {
		return nil
	}
	first, err := p.journal.Get(op.FirstID)
	if err != nil {
		return err
	}
	if first.Kind != FirstWorldKind || first.Status != Executing || first.Step != FirstPublishKind || first.Result != op.ID {
		return ErrStale
	}
	if op.Step == "PUBLISH" {
		found, err := p.remote.InitialPublished(ctx, op)
		if err != nil {
			return err
		}
		if found {
			return p.journal.CompleteInitial(op)
		}
	}
	state, err := p.remote.InspectFirst(ctx, first.Intent)
	if err != nil {
		return err
	}
	if !op.matchesFirst(state) {
		return ErrStale
	}
	if state.Lease.Phase == Preparing {
		if op.Step != "INTENT" {
			return ErrStale
		}
		if err = p.remote.BeginUpload(ctx, first.Intent, state); err != nil {
			return err
		}
		state, err = p.remote.InspectFirst(ctx, first.Intent)
		if err != nil {
			return err
		}
	}
	if !op.matchesFirst(state) || state.Lease.Phase != Uploading {
		return ErrStale
	}
	op, err = p.verify(ctx, op, source)
	if err != nil {
		return err
	}
	if err = p.remote.PublishInitial(ctx, op, state.Version); err != nil {
		return err
	}
	return p.journal.CompleteInitial(op)
}

func (o Operation) matchesFirst(s ReservationState) bool {
	expected := o.Lease
	expected.StartedAt = expected.StartedAt.UTC()
	if s.Lease.Phase == Uploading {
		expected.Phase = Uploading
		expected.Generation++
	}
	return s.OperationID == o.FirstID && s.Lease == expected
}

func (p *InitialPublisher) verify(ctx context.Context, op Operation, source io.Reader) (Operation, error) {
	ref := storage.ObjectReference{ObjectID: op.Revision.ObjectID, Path: op.InitialPath(), Size: op.Size, UncompressedSize: op.UncompressedSize, SHA256: op.Digest, FileID: op.FileID}
	actual, err := p.objects.Complete(ctx, ref)
	if errors.Is(err, storage.ErrMissing) && op.Step != "PUBLISH" && source != nil {
		op.Status, op.Step = Executing, "UPLOAD"
		op, err = p.journal.Save(op)
		if err != nil {
			return op, err
		}
		uploaded, err := p.objects.Upload(ctx, ref.ObjectID, source, ref.UncompressedSize)
		if err != nil {
			return op, err
		}
		if uploaded.ObjectID != ref.ObjectID || uploaded.SHA256 != ref.SHA256 || uploaded.Size != ref.Size {
			return op, storage.ErrChanged
		}
		ref.FileID = uploaded.FileID
		actual, err = p.objects.Complete(ctx, ref)
	}
	if err != nil {
		return op, err
	}
	if ref.FileID == "" {
		ref.FileID = actual.FileID
	}
	if actual != ref || actual.FileID == "" {
		return op, storage.ErrChanged
	}
	if op.Step == "PUBLISH" {
		return op, nil
	}
	op.Status, op.Step, op.Result = Executing, "PUBLISH", "VERIFIED"
	op.FileID = actual.FileID
	op.PublishedAt = p.now().UTC().Format(time.RFC3339)
	return p.journal.Save(op)
}
