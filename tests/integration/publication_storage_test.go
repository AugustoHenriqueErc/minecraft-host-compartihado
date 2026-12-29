package integration_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/rclone"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/ziparchive"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

var _ session.PublicationRemote = (*rclone.Objects)(nil)

type publicationDisk struct {
	*filesystem.Store
	world   string
	uploads int
	lose    bool
	fileID  string
}

func (d *publicationDisk) DriveSpace(context.Context) (storage.DriveReading, error) {
	return storage.DriveReading{Known: true, Free: 1 << 30, ObservedAt: time.Unix(1, 0)}, nil
}
func (d *publicationDisk) Complete(ctx context.Context, ref storage.ObjectReference) (storage.ObjectReference, error) {
	actual, err := d.Store.Complete(ctx, ref)
	actual.FileID = d.fileID
	return actual, err
}
func (d *publicationDisk) Upload(ctx context.Context, id string, r io.Reader, n int64) (storage.ObjectReference, error) {
	d.uploads++
	ref, err := d.Store.Upload(ctx, id, r, n)
	ref.Path = "worlds/" + d.world + "/snapshots/" + id + ".zip"
	ref.FileID = d.fileID
	if err == nil && d.lose {
		d.lose = false
		return ref, storage.ErrUnconfirmed
	}
	return ref, err
}

type publicationHead struct {
	s      session.Snapshot
	writes int
	lost   bool
	before bool
}

func (h *publicationHead) Read(session.Key, string) (session.Snapshot, error) { return h.s, nil }
func (h *publicationHead) Lookup(_ session.Key, _, id string) (session.Revision, bool, error) {
	return h.s.Head, h.s.Head.ID == id, nil
}
func (h *publicationHead) Publish(l session.Lease, r session.Revision) error {
	h.writes++
	if h.before {
		return session.ErrUncertain
	}
	if l != h.s.Active {
		return session.ErrStale
	}
	h.s = session.Snapshot{Head: r, Phase: session.Free, Generation: l.Generation + 1}
	if h.lost {
		h.lost = false
		return session.ErrUncertain
	}
	return nil
}

func TestPublicationStorage(t *testing.T) {
	for _, mode := range []string{"lost", "quota", "unsafe", "account", "file-id", "incomplete", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			dir, local, remoteDir := t.TempDir(), t.TempDir(), t.TempDir()
			j := db(t, dir)
			now := time.Unix(100, 0).UTC()
			req := request(key)
			req.WorldID = uuid.Must(uuid.NewV7()).String()
			req.Purpose = session.Host
			req.Generation = 8
			req.Base = uuid.Must(uuid.NewV7()).String()
			req.SessionID, req.InstallationID = uuid.NewString(), uuid.NewString()
			lease := session.Lease{Request: req, Phase: session.Uploading, StartedAt: now}
			var packed bytes.Buffer
			z := zip.NewWriter(&packed)
			name := "level.dat"
			if mode == "unsafe" {
				name = "../level.dat"
			}
			w, err := z.Create(name)
			check(t, err)
			_, err = w.Write([]byte("mundo"))
			check(t, err)
			check(t, z.Close())
			i := session.Intent{ID: uuid.NewString(), Kind: "PUBLISH", Lease: lease, Revision: session.Revision{ID: uuid.Must(uuid.NewV7()).String(), ObjectID: uuid.NewString(), Parent: req.Base, SessionID: req.SessionID}, Size: int64(packed.Len()), Digest: fmt.Sprintf("%x", sha256.Sum256(packed.Bytes())), UncompressedSize: 5, ProfileHash: strings.Repeat("a", 64), DriveAccount: "drive"}
			if mode == "legacy" {
				i.ProfileHash = ""
			}
			stop, err := j.Begin(session.Intent{ID: uuid.NewString(), Kind: "STOP", Lease: lease})
			check(t, err)
			stop.Step, stop.Status = "FINAL_SAVE", session.Executing
			stop = save(t, j, stop)
			_, err = j.ConfirmStop(stop, i)
			check(t, err)
			if mode != "quota" {
				check(t, j.SetQuota("drive", i.Size*3, 0))
				check(t, j.SetGroupQuota("drive", key, i.Size*3))
			}
			check(t, os.WriteFile(filepath.Join(local, i.ID+".zip"), packed.Bytes(), 0600))
			captures, err := ziparchive.NewCaptures(local, req, strings.Repeat("a", 64), storage.ArchiveCheck{MaxBytes: 100, MaxFiles: 4, Required: []string{"level.dat"}, AllowedFiles: map[string]bool{"level.dat": true}})
			check(t, err)
			defer captures.Close()
			store, err := filesystem.New(remoteDir)
			check(t, err)
			disk := &publicationDisk{Store: store, world: req.WorldID, fileID: "physical", lose: mode == "lost"}
			head := &publicationHead{s: session.Snapshot{Active: lease, Head: session.Revision{ID: req.Base}, Phase: session.Uploading, Generation: 8}, lost: mode == "lost", before: mode == "file-id"}
			if mode == "incomplete" {
				reading, _ := disk.DriveSpace(t.Context())
				check(t, j.ReserveBytes(storage.Reservation{AccountID: "drive", ProjectID: key.ProjectID, GroupID: key.GroupID, WorldID: req.WorldID, ObjectID: i.Revision.ObjectID, OperationID: i.ID, Bytes: i.Size}, 0, reading))
				check(t, os.WriteFile(filepath.Join(remoteDir, i.Revision.ObjectID+".zip"), []byte("parcial"), 0600))
			}
			var stored *session.PublicationStorage
			publisher := session.Publisher{Journal: j, Remote: head, Now: func() time.Time { return now }, NewObjectID: uuid.NewString}
			compose := func() {
				account := "drive"
				if mode == "account" {
					account = "other"
				}
				stored, err = session.NewPublicationStorage(t.Context(), account, j, disk, captures, func() time.Time { return now })
				check(t, err)
				publisher.Journal = j
				publisher.Storage = stored
			}
			compose()
			err = publisher.Resume(i.ID, false)
			switch mode {
			case "quota", "unsafe", "account", "legacy":
				want := storage.ErrNoQuota
				if mode == "legacy" {
					want = session.ErrInvalid
				}
				if mode == "unsafe" {
					want = storage.ErrUnsafeArchive
				}
				if mode == "account" {
					want = session.ErrDenied
				}
				if !errors.Is(err, want) || disk.uploads != 0 || head.writes != 0 || head.s.Active != lease {
					t.Fatal(err, disk.uploads, head.writes)
				}
				return
			case "incomplete":
				check(t, err)
				op, e := j.Get(i.ID)
				check(t, e)
				if op.Status != session.Completed || len(op.Discarded) != 1 || op.Discarded[0] != i.Revision.ObjectID || op.ObjectID == i.Revision.ObjectID {
					t.Fatal(op)
				}
				old, e := os.ReadFile(filepath.Join(remoteDir, i.Revision.ObjectID+".zip"))
				check(t, e)
				if string(old) != "parcial" {
					t.Fatal("objeto antigo alterado")
				}
				reservations, e := j.PendingReservations("drive")
				check(t, e)
				if len(reservations) != 1 || reservations[0].ObjectID != i.Revision.ObjectID {
					t.Fatal(reservations)
				}
				return
			}
			if !errors.Is(err, session.ErrUncertain) {
				t.Fatal(err)
			}
			pending, err := j.Get(i.ID)
			check(t, err)
			if pending.Status != session.Waiting || disk.uploads != 1 {
				t.Fatal(pending, disk.uploads)
			}
			check(t, j.Close())
			j = db(t, dir)
			now = pending.Next
			compose()
			if mode == "file-id" {
				disk.fileID = "replaced"
				if err = publisher.Resume(i.ID, false); !errors.Is(err, storage.ErrChanged) || head.writes != 1 {
					t.Fatal("identidade física trocada foi aceita", err)
				}
				return
			}
			if err = publisher.Resume(i.ID, false); !errors.Is(err, session.ErrUncertain) {
				t.Fatal(err)
			}
			pending, err = j.Get(i.ID)
			check(t, err)
			if pending.FileID != "physical" || pending.Step != "PUBLISH" || head.writes != 1 || disk.uploads != 1 {
				t.Fatal(pending, head.writes, disk.uploads)
			}
			check(t, j.Close())
			j = db(t, dir)
			now = pending.Next
			compose()
			check(t, os.Remove(filepath.Join(local, i.ID+".zip")))
			check(t, publisher.Resume(i.ID, false))
			done, err := j.Get(i.ID)
			check(t, err)
			if done.Status != session.Completed || disk.uploads != 1 || head.writes != 1 {
				t.Fatal(done, disk.uploads, head.writes)
			}
		})
	}
}
