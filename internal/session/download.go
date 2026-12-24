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
	if !hashPattern.MatchString(d.ProfileHash) || !d.AllowedFiles[d.LevelPath] {
		return ErrInvalid
	}
	if d.Objects == nil || d.Disks == nil || d.Extract == nil || !filepath.IsAbs(d.Target) || d.MaxFiles <= 0 || !fs.ValidPath(d.LevelPath) || path.Base(d.LevelPath) != "level.dat" {
		return ErrInvalid
	}
	op, err := h.journal.Get(id)
	if err != nil {
		return err
	}
	if !ValidHostWorld(op.Intent) || op.Status != Executing || (op.Step != "RESERVED" && op.Step != "DOWNLOAD" && op.Step != "EXTRACT") {
		return ErrTransition
	}
	state, w, err := h.remote.InspectHost(ctx, op.Intent)
	if err != nil {
		return err
	}
	r := op.Lease.Request
	expected := r
	expected.Generation++
	if state.OperationID != id || state.Lease.Request != expected || state.Lease.Phase != Preparing || op.ReservedAtMS <= 0 || state.Lease.StartedAt.UnixMilli() != op.ReservedAtMS {
		return ErrStale
	}
	if !w.matches(r) || w.ProfileHash != d.ProfileHash {
		return ErrBase
	}
	if op.Step != "RESERVED" && (op.Download == nil || *op.Download != w || op.Result != d.Target) {
		return ErrStale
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
		op.Step, op.Download, op.Result = "DOWNLOAD", &w, d.Target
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
	check := storage.ArchiveCheck{Size: ref.Size, UncompressedSize: ref.UncompressedSize, SHA256: ref.SHA256, MaxBytes: ref.UncompressedSize, MaxFiles: d.MaxFiles, Required: []string{d.LevelPath}, AllowedFiles: d.AllowedFiles}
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
