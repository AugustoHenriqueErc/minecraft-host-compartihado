package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

var observed = time.Unix(1000, 0)

func reading(free int64) storage.DriveReading {
	return storage.DriveReading{Known: true, Free: free, ObservedAt: observed}
}

func object(id string, bytes int64) storage.Reservation {
	return storage.Reservation{AccountID: "drive", ProjectID: "project", GroupID: "group", WorldID: "world",
		ObjectID: id, OperationID: "start", Bytes: bytes}
}

func quotas(t *testing.T, dir string) *Store {
	t.Helper()
	s := openTest(t, dir)
	i := intent()
	if _, err := s.Begin(i); err != nil {
		t.Fatal(err)
	}
	if err := s.SetQuota("drive", 1000, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetGroupQuota("drive", i.Lease.Key, 100); err != nil {
		t.Fatal(err)
	}
	return s
}

func available(t *testing.T, s *Store, d storage.DriveReading, want int64) {
	t.Helper()
	b, err := s.Balance("drive", intent().Lease.Key, d)
	if err != nil || b.Available != want {
		t.Fatalf("saldo %+v, esperado %d, erro %v", b, want, err)
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fails(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("erro %v, esperado %v", err, want)
	}
}

func TestCA31ConcurrentReservations(t *testing.T) {
	dir := t.TempDir()
	// Dois Stores simulam processos distintos sobre o mesmo diário.
	stores := []*Store{quotas(t, dir), openTest(t, dir)}
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan error, 20)
	for n := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- stores[n%2].ReserveBytes(object(fmt.Sprint(n), 20), 20, reading(1000))
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	accepted := 0
	for err := range results {
		if err == nil {
			accepted++
		} else {
			fails(t, err, storage.ErrInsufficientSpace)
		}
	}
	// Quatro envios de 20 cabem em 100 mantendo 20 para a revisão final.
	if accepted != 4 {
		t.Fatalf("%d reservas aceitas", accepted)
	}
	available(t, stores[0], reading(1000), 20)
}

func TestCA32ReservationSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	s := quotas(t, dir)
	r := object("checkpoint", 60)
	ok(t, s.ReserveBytes(r, 40, reading(1000)))
	ok(t, s.Close())
	s = openTest(t, dir)
	pending, err := s.PendingReservations("drive")
	if err != nil || len(pending) != 1 || pending[0] != r {
		t.Fatal(pending, err)
	}
	// A repetição não depende de novo saldo nem desconta os bytes outra vez.
	ok(t, s.ReserveBytes(r, 40, storage.DriveReading{}))
	fails(t, s.ReserveBytes(r, 40, reading(99)), storage.ErrInsufficientSpace)
	ok(t, s.ReserveBytes(r, 40, reading(100)))
	available(t, s, reading(1000), 40)
	other := r
	other.Bytes++
	fails(t, s.ReserveBytes(other, 0, reading(1000)), storage.ErrReservation)

	fails(t, s.ConfirmBytes(other, observed), storage.ErrReservation)
	ok(t, s.ConfirmBytes(r, observed))
	ok(t, s.ConfirmBytes(r, observed.Add(time.Hour)))
	available(t, s, reading(1000), 40)
	fails(t, s.ReserveBytes(object("final", 41), 0, reading(1000)), storage.ErrInsufficientSpace)
	ok(t, s.ReserveBytes(object("final", 40), 0, reading(1000)))
	if pending, err = s.PendingReservations("drive"); err != nil || len(pending) != 1 || pending[0].ObjectID != "final" {
		t.Fatal(pending, err)
	}

	ok(t, s.ReleaseBytes("drive", "checkpoint"))
	ok(t, s.ReleaseBytes("drive", "checkpoint"))
	available(t, s, reading(1000), 60)
	fails(t, s.ConfirmBytes(r, observed), storage.ErrReservation)
	fails(t, s.ReserveBytes(r, 0, reading(1000)), storage.ErrReservation)
}

func TestDriveReadingDoesNotCountTwice(t *testing.T) {
	s := quotas(t, t.TempDir())
	ok(t, s.ReserveBytes(object("a", 30), 0, reading(50)))
	available(t, s, reading(50), 20)
	ok(t, s.ConfirmBytes(object("a", 30), observed.Add(time.Second)))
	// A leitura antiga ainda não inclui o objeto confirmado depois dela.
	available(t, s, reading(50), 20)
	fresh := storage.DriveReading{Known: true, Free: 20, ObservedAt: observed.Add(2 * time.Second)}
	available(t, s, fresh, 20)
}

func TestReservationIsolationAndRefusals(t *testing.T) {
	s := quotas(t, t.TempDir())
	i := intent()
	other := i
	other.ID, other.RequestID = "other", "other"
	other.Lease.Key.GroupID = "second"
	if _, err := s.Begin(other); err != nil {
		t.Fatal(err)
	}
	second := object("b", 10)
	second.GroupID, second.OperationID = "second", "other"
	fails(t, s.ReserveBytes(second, 0, reading(1000)), storage.ErrNoQuota)
	ok(t, s.SetGroupQuota("drive", other.Lease.Key, 500))
	ok(t, s.SetQuota("drive", 105, 0))
	ok(t, s.ReserveBytes(object("a", 90), 0, reading(1000)))
	// O consumo do primeiro grupo reduz a cota global, não a contribuição do segundo.
	b, err := s.Balance("drive", other.Lease.Key, reading(1000))
	if err != nil || b.Group != 500 || b.Available != 15 || b.Constraint != storage.PersonalQuota {
		t.Fatal(b, err)
	}

	noAccount := object("c", 1)
	noAccount.AccountID = "outra"
	fails(t, s.ReserveBytes(noAccount, 0, reading(1000)), storage.ErrNoQuota)
	fails(t, s.ReserveBytes(object("c", 1), 0, storage.DriveReading{}), storage.ErrUnknownCapacity)
	fails(t, s.ReserveBytes(object("c", 0), 0, reading(1000)), storage.ErrReservation)
	missing := object("c", 1)
	missing.OperationID = "ausente"
	fails(t, s.ReserveBytes(missing, 0, reading(1000)), storage.ErrReservation)
	crossed := object("c", 1)
	crossed.OperationID = "other"
	fails(t, s.ReserveBytes(crossed, 0, reading(1000)), storage.ErrReservation)
	fails(t, s.ReleaseBytes("drive", "c"), storage.ErrReservation)
	fails(t, s.SetQuota("drive", -1, 0), storage.ErrInvalidSize)

	o, err := s.Get("start")
	ok(t, err)
	o.Status = session.Completed
	_, err = s.Save(o)
	ok(t, err)
	fails(t, s.ReserveBytes(object("c", 1), 0, reading(1000)), storage.ErrReservation)
}

func TestMigrateV1PreservesJournal(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "minehost.db"))
	ok(t, err)
	_, err = db.Exec(schemaV1)
	ok(t, err)
	tx, err := db.Begin()
	ok(t, err)
	want, err := begin(tx, intent())
	ok(t, err)
	ok(t, tx.Commit())
	ok(t, db.Close())

	s := openTest(t, dir)
	if got, err := s.Get("start"); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	ok(t, s.SetQuota("drive", 1, 0))
	_, err = s.db.Exec("PRAGMA user_version=4")
	ok(t, err)
	ok(t, s.Close())
	if s, err = Open(dir); err == nil {
		s.Close()
		t.Fatal("aceitou versão futura do diário")
	}
}
