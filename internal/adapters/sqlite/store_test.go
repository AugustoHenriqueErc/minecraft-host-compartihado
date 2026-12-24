package sqlite

import (
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

func openTest(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func intent() session.Intent {
	return session.Intent{ID: "start", RequestID: "request", Kind: "START", Lease: session.Lease{Request: session.Request{
		Key: session.Key{ProjectID: "project", GroupID: "group"}, WorldID: "world", UID: "user", SessionID: "session", InstallationID: "pc",
	}}}
}

func TestCA48RequestReplay(t *testing.T) {
	dir := t.TempDir()
	s := openTest(t, dir)
	i := intent()
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, err := s.Begin(i)
			if err != nil || o.Version != 1 {
				t.Errorf("%+v %v", o, err)
			}
		}()
	}
	wg.Wait()
	o, err := s.Get(i.ID)
	if err != nil {
		t.Fatal(err)
	}
	o.Status = session.Completed
	o.Result = "STARTED"
	saved, err := s.Save(o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Save(o); !errors.Is(err, session.ErrStale) {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s = openTest(t, dir)
	i.ID = "other"
	replay, err := s.Begin(i)
	if err != nil || !reflect.DeepEqual(replay, saved) {
		t.Fatal(replay, err)
	}
	replay.Status = session.Executing
	if _, err = s.Save(replay); err != session.ErrTransition {
		t.Fatal(err)
	}
	i.Lease.UID = "other"
	if _, err = s.Begin(i); err != session.ErrInvalid {
		t.Fatal(err)
	}
}

func TestCA22CatalogAndEvents(t *testing.T) {
	dir := t.TempDir()
	s := openTest(t, dir)
	i := intent()
	if _, err := s.Begin(i); err != nil {
		t.Fatal(err)
	}
	k := Scope{i.Lease.Key, i.Lease.UID, i.Lease.WorldID}
	if err := s.NetworkEvent(k, "OFFLINE"); err != nil {
		t.Fatal(err)
	}
	c := Catalog{Observed: time.Unix(100, 0), Partial: true, Revisions: []session.Revision{{ID: "r1"}}}
	if err := s.Cache(k, c); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = openTest(t, dir)
	for _, table := range []string{"session_events", "network_events"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
	got, err := s.Cached(k)
	if err != nil || !got.Partial || !got.Observed.Equal(c.Observed) || len(got.Revisions) != 1 {
		t.Fatal(got, err)
	}
	other := k
	other.UID = "other"
	if _, err = s.Cached(other); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	c.Partial = false
	c.Revisions = []session.Revision{}
	if err = s.Cache(k, c); err != nil {
		t.Fatal(err)
	}
	if got, err = s.Cached(k); err != nil || got.Partial || len(got.Revisions) != 0 {
		t.Fatal(got, err)
	}
	if o, err := s.Get(i.ID); err != nil || o.Status != session.Pending {
		t.Fatal(o, err)
	}
}

func TestCA22CorruptAndReadOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "minehost.db")
	if err := os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(dir); err == nil {
		s.Close()
		t.Fatal("aceitou banco corrompido")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "corrupt" {
		t.Fatal(err)
	}
	s := openTest(t, t.TempDir())
	if _, err := s.db.Exec("PRAGMA query_only=ON"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Begin(intent()); err == nil {
		t.Fatal("escrita não confirmada")
	}
	if _, err := s.Get("start"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}

func TestCrashRecovery(t *testing.T) {
	if dir := os.Getenv("MINEHOST_TEST_CRASH_DIR"); dir != "" {
		s := openTest(t, dir)
		if _, err := s.Begin(intent()); err != nil {
			t.Fatal(err)
		}
		tx, err := s.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec("UPDATE operations SET version=99"); err != nil {
			t.Fatal(err)
		}
		// Encerra sem Close nem rollback para exercitar a recuperação do WAL.
		os.Exit(19)
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashRecovery$")
	cmd.Env = append(os.Environ(), "MINEHOST_TEST_CRASH_DIR="+dir)
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 19 {
		t.Fatal(err)
	}
	s := openTest(t, dir)
	ids, err := s.PendingIDs()
	if err != nil || len(ids) != 1 {
		t.Fatal(ids, err)
	}
	o, err := s.Get(ids[0])
	if err != nil || o.Version != 1 {
		t.Fatal(o, err)
	}
}

func TestCA483Cancellation(t *testing.T) {
	for _, cancelFirst := range []bool{true, false} {
		dir := t.TempDir()
		s := openTest(t, dir)
		i := intent()
		i.Kind = "STOP"
		o, err := s.Begin(i)
		if err != nil {
			t.Fatal(err)
		}
		o.Status = session.Executing
		o.Step = "COUNTDOWN"
		o, err = s.Save(o)
		if err != nil {
			t.Fatal(err)
		}
		cancel, final := o, o
		cancel.Status = session.Cancelling
		final.Step = "FINAL_SAVE"
		winner, loser := cancel, final
		if !cancelFirst {
			winner, loser = loser, winner
		}
		if _, err = s.Save(winner); err != nil {
			t.Fatal(err)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
		s = openTest(t, dir)
		if _, err = s.Save(loser); err != session.ErrStale {
			t.Fatal(err)
		}
		got, err := s.Get(o.ID)
		if err != nil || !reflect.DeepEqual(got.Progress, winner.Progress) {
			t.Fatal(got, err)
		}
		loser.Version = got.Version
		if _, err = s.Save(loser); err != session.ErrTransition {
			t.Fatal(err)
		}
	}
}

func TestCA14DirectorySwap(t *testing.T) {
	dir := t.TempDir()
	s := openTest(t, dir)
	i := intent()
	i.Lease.Base = "verified"
	o, err := s.Begin(i)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"previous", "verified"} {
		path := filepath.Join(dir, name)
		if err = os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(path, "revision"), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	o.Status = session.Executing
	o.Step = "ACTIVATE_COPY"
	o.Result = "VERIFIED"
	if _, err = s.Save(o); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(filepath.Join(dir, "verified"), filepath.Join(dir, "active")); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s = openTest(t, dir)
	o, err = s.Get(i.ID)
	if err != nil || o.Step != "ACTIVATE_COPY" || o.Result != "VERIFIED" {
		t.Fatal(o, err)
	}
	for name, want := range map[string]string{"active": o.Lease.Base, "previous": "previous"} {
		data, err := os.ReadFile(filepath.Join(dir, name, "revision"))
		if err != nil || string(data) != want {
			t.Fatal(name, err)
		}
	}
}

func TestCA484UnsafeStop(t *testing.T) {
	s := openTest(t, t.TempDir())
	i := intent()
	i.Kind = "STOP"
	o, err := s.Begin(i)
	if err != nil {
		t.Fatal(err)
	}
	o.Status = session.Blocked
	o.Step = "FINAL_SAVE"
	o.Reason = "UNSAFE_SAVE"
	o, err = s.Save(o)
	if err != nil {
		t.Fatal(err)
	}
	if err = o.Resume(time.Now(), true); err != session.ErrTransition {
		t.Fatal(err)
	}
	pub := i
	pub.ID = "pub"
	pub.RequestID = ""
	pub.Kind = "PUBLISH"
	pub.Lease.Phase = session.Uploading
	pub.Revision = session.Revision{ID: "r2", ObjectID: "object", SessionID: i.Lease.SessionID}
	pub.Digest = "digest"
	pub.Size = 1
	if _, err = s.ConfirmStop(o, pub); err != session.ErrTransition {
		t.Fatal(err)
	}
	if _, err = s.Get(pub.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}
