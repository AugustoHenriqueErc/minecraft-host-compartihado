package session

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"path/filepath"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type WorldReader interface {
	Read(context.Context, storage.ObjectReference) (storage.Download, error)
}

// WorldDownload prepara uma pasta nova, sem ativá-la ou iniciar o servidor.
// Disks mede, nessa ordem, os volumes da extração e do ZIP temporário.
type WorldDownload struct {
	Objects           WorldReader
	Disks             func() (storage.DiskReading, storage.DiskReading, error)
	Extract           func(context.Context, storage.Download, string, storage.ArchiveCheck) error
	Target, LevelPath string
	MaxFiles          int
	// O supervisor fornece o perfil local e os caminhos permitidos para a revisão.
	ProfileHash  string
	AllowedFiles map[string]bool
}

// Stage revalida a reserva local e remota a cada tentativa. Uma pasta deixada
// após queda precisa ser reconciliada antes de qualquer substituição.
func (h *HostWorlds) Stage(ctx context.Context, id string, d WorldDownload) (err error) {
	op, err := h.journal.Get(id)
	if err != nil {
		return err
	}
	if op.Step != "RESERVED" && op.Step != "DOWNLOAD" && op.Step != "EXTRACT" {
		return ErrTransition
	}
	w, err := h.preparing(ctx, op, d)
	if err != nil {
		return err
	}
	world, zips, err := d.Disks()
	if err != nil {
		return err
	}
	ref := w.Object
	retry := op.Step == "EXTRACT"
	if retry {
		// A pasta já pode ocupar o disco. Reservar apenas o ZIP para a conferência.
		if err = zips.Check(storage.Stage{Name: "download", Additional: []int64{ref.Size}}); err != nil {
			return err
		}
	} else {
		if err = storage.CheckHostingDisk(world, zips, ref); err != nil {
			return err
		}
		op.Step, op.Download, op.Result, op.LevelPath = "DOWNLOAD", &w, d.Target, d.LevelPath
		op, err = h.journal.Save(op)
		if err != nil {
			return err
		}
	}
	file, err := d.Objects.Read(ctx, ref)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	check := d.check(ref)
	needsExtraction := !retry
	if retry {
		check.VerifyOnly = true
		err = d.Extract(ctx, file, d.Target, check)
		needsExtraction = errors.Is(err, storage.ErrMissing)
		if err != nil && !needsExtraction {
			return err
		}
	}
	if needsExtraction {
		world, _, err = d.Disks()
		if err != nil {
			return err
		}
		if err = world.Check(storage.Stage{Name: "extração", Additional: []int64{ref.UncompressedSize}}); err != nil {
			return err
		}
		if !retry {
			check.BeforeRename = func() error {
				op.Step = "EXTRACT"
				saved, saveErr := h.journal.Save(op)
				if saveErr == nil {
					op = saved
				}
				return saveErr
			}
		}
		check.VerifyOnly = false
		if err = d.Extract(ctx, file, d.Target, check); err != nil {
			return err
		}
	}
	op.Step = "STAGED"
	_, err = h.journal.Save(op)
	return err
}

func (d WorldDownload) check(ref storage.ObjectReference) storage.ArchiveCheck {
	return storage.ArchiveCheck{Size: ref.Size, UncompressedSize: ref.UncompressedSize, SHA256: ref.SHA256, MaxBytes: ref.UncompressedSize, MaxFiles: d.MaxFiles, Required: []string{d.LevelPath}, AllowedFiles: d.AllowedFiles}
}

func (h *HostWorlds) preparing(ctx context.Context, op Operation, d WorldDownload) (PublishedWorld, error) {
	if !hashPattern.MatchString(d.ProfileHash) || !d.AllowedFiles[d.LevelPath] {
		return PublishedWorld{}, ErrInvalid
	}
	if d.Objects == nil || d.Disks == nil || d.Extract == nil || !filepath.IsAbs(d.Target) || d.MaxFiles <= 0 || !fs.ValidPath(d.LevelPath) || path.Base(d.LevelPath) != "level.dat" {
		return PublishedWorld{}, ErrInvalid
	}
	if !ValidHostWorld(op.Intent) || op.Status != Executing {
		return PublishedWorld{}, ErrTransition
	}
	state, w, err := h.remote.InspectHost(ctx, op.Intent)
	if err != nil {
		return PublishedWorld{}, err
	}
	r := op.Lease.Request
	expected := r
	expected.Generation++
	if state.OperationID != op.ID || state.Lease.Request != expected || state.Lease.Phase != Preparing || op.ReservedAtMS <= 0 || state.Lease.StartedAt.UnixMilli() != op.ReservedAtMS {
		return PublishedWorld{}, ErrStale
	}
	if !w.Matches(r) || w.ProfileHash != d.ProfileHash {
		return PublishedWorld{}, ErrBase
	}
	if op.Step != "RESERVED" && (op.Download == nil || *op.Download != w || op.Result != d.Target || op.LevelPath != d.LevelPath) {
		return PublishedWorld{}, ErrStale
	}
	return w, nil
}

// Activate seleciona a pasta da sessão antes de iniciar o Java. A cópia
// anterior continua no lugar. O supervisor serializa a ativação e a partida.
func (h *HostWorlds) Activate(ctx context.Context, id string, d WorldDownload, verifyIdentity func(context.Context, Request, string) error) (string, error) {
	op, err := h.journal.Get(id)
	if err != nil {
		return "", err
	}
	if op.Step != "STAGED" && op.Step != "LOCAL_ACTIVE" {
		return "", ErrTransition
	}
	if verifyIdentity == nil {
		return "", ErrInvalid
	}
	w, err := h.preparing(ctx, op, d)
	if err != nil {
		return "", err
	}
	_, zips, err := d.Disks()
	if err != nil {
		return "", err
	}
	if err = zips.Check(storage.Stage{Name: "conferência", Additional: []int64{w.Object.Size}}); err != nil {
		return "", err
	}
	file, err := d.Objects.Read(ctx, w.Object)
	if err != nil {
		return "", err
	}
	check := d.check(w.Object)
	check.VerifyOnly = true
	if err = errors.Join(d.Extract(ctx, file, op.Result, check), file.Close()); err != nil {
		return "", err
	}
	if err = verifyIdentity(ctx, op.Lease.Request, op.Result); err != nil {
		return "", err
	}
	// A reserva pode ter mudado durante a leitura do ZIP.
	if _, err = h.preparing(ctx, op, d); err != nil {
		return "", err
	}
	if op.Step == "STAGED" {
		op.Step = "LOCAL_ACTIVE"
		if _, err = h.journal.Save(op); err != nil {
			return "", err
		}
	} else {
		current, err := h.journal.Get(id)
		if err != nil {
			return "", err
		}
		if current.Version != op.Version {
			return "", ErrStale
		}
	}
	return op.Result, nil
}
