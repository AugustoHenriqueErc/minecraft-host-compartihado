package session

import (
	"context"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type HostingDrive interface {
	ProbeFolder(context.Context, storage.Folder, storage.ProbeJournal) error
	DriveSpace(context.Context) (storage.DriveReading, error)
}

type HostingQuotas interface {
	storage.ProbeJournal
	Balance(string, Key, storage.DriveReading) (storage.Balance, error)
}

type HostingCapacity struct {
	folder storage.Folder
	drive  HostingDrive
	quotas HostingQuotas
	disks  func() (storage.DiskReading, storage.DiskReading, error)
}

// NewHostingCapacity recebe a medição dos volumes do mundo e dos ZIPs.
// A captura isolada fica no volume do mundo. O Java já deve estar instalado.
func NewHostingCapacity(folder storage.Folder, drive HostingDrive, quotas HostingQuotas, disks func() (storage.DiskReading, storage.DiskReading, error)) *HostingCapacity {
	return &HostingCapacity{folder, drive, quotas, disks}
}

func (h *HostingCapacity) CheckCreation(ctx context.Context, r Request) error {
	return h.check(ctx, r, nil)
}

func (h *HostingCapacity) CheckHosting(ctx context.Context, r Request, w PublishedWorld) error {
	return h.check(ctx, r, &w)
}

func (h *HostingCapacity) check(ctx context.Context, r Request, w *PublishedWorld) error {
	if h == nil {
		return ErrInvalid
	}
	f := h.folder
	if f.ProjectID != r.Key.ProjectID || f.GroupID != r.Key.GroupID || f.AccountID == "" || f.FolderID == "" || h.drive == nil || h.quotas == nil || h.disks == nil {
		return ErrInvalid
	}
	world, zips, err := h.disks()
	if err != nil {
		return err
	}
	var need int64 = storage.CreateDriveFloor
	if w == nil {
		if err = world.CheckCreation(); err != nil {
			return err
		}
	} else {
		if err = storage.CheckHostingDisk(world, zips, w.Object); err != nil {
			return err
		}
		need, err = storage.HostingNeed(w.Object.Size)
		if err != nil {
			return err
		}
	}
	if err = h.drive.ProbeFolder(ctx, f, h.quotas); err != nil {
		return err
	}
	reading, err := h.drive.DriveSpace(ctx)
	if err != nil {
		return err
	}
	balance, err := h.quotas.Balance(f.AccountID, r.Key, reading)
	if err != nil {
		return err
	}
	return balance.Check(need, 0)
}
