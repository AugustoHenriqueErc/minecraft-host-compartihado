package rclone

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

type about struct {
	response string
	started  time.Time
}

func (a *about) stream(ctx context.Context, _ io.Reader, w io.Writer, args ...string) error {
	a.started = time.Now()
	if !slices.Equal(args, []string{"about", "--json", "host:"}) {
		return errors.New("consulta inesperada")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	_, err := io.WriteString(w, a.response)
	return err
}

func TestDriveSpace(t *testing.T) {
	a := &about{response: `{"free":80,"total":500}`}
	o, err := newObjects(a, "host", t.TempDir(), testWorld, "snapshots")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key := session.Key{ProjectID: "project", GroupID: "group"}
	if err = db.SetQuota("account", 200, 10); err != nil {
		t.Fatal(err)
	}
	if err = db.SetGroupQuota("account", key, 100); err != nil {
		t.Fatal(err)
	}
	d, err := o.DriveSpace(t.Context())
	if err != nil || d.ObservedAt.After(a.started) {
		t.Fatal(d, err)
	}
	b, err := db.Balance("account", key, d)
	if err != nil || b.Available != 70 || b.Constraint != storage.DriveSpace {
		t.Fatal(b, err)
	}
	a.response = `{"free":0}`
	if d, err = o.DriveSpace(t.Context()); err != nil || !d.Known || d.Free != 0 {
		t.Fatal(d, err)
	}
	for _, a.response = range []string{`{}`, `{"free":null}`, `{"free":-1}`, `{"free":9223372036854775808}`, `{"free":1.5}`, `{"free":2`} {
		d, err = o.DriveSpace(t.Context())
		if !errors.Is(err, storage.ErrUnknownCapacity) || d.Known {
			t.Fatal(a.response, d, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if d, err = o.DriveSpace(ctx); d.Known || !errors.Is(err, context.Canceled) || !errors.Is(err, storage.ErrUnknownCapacity) {
		t.Fatal(d, err)
	}
}
