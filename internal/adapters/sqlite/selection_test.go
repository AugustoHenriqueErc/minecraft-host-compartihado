package sqlite

import (
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

func TestSelection(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	s := openTest(t, dir)
	a := auth.Account{ProjectID: "project", UID: "user"}
	first := supervisor.World{Key: session.Key{ProjectID: a.ProjectID, GroupID: "a"}}
	second := first
	second.Key.GroupID = "b"
	check := func(w supervisor.World) {
		t.Helper()
		if got, err := s.Selection(ctx, a); err != nil || got != w {
			t.Fatal(got, err)
		}
	}
	ok(t, s.Select(ctx, a, first, "one"))
	world := first
	world.WorldID = "019b5123-4567-7abc-8def-123456789abc"
	ok(t, s.Select(ctx, a, world, "two"))
	ok(t, s.Close())
	s = openTest(t, dir)
	check(world)
	for _, other := range []auth.Account{{ProjectID: "other", UID: a.UID}, {ProjectID: a.ProjectID, UID: "other"}} {
		if _, err := s.Selection(ctx, other); err != session.ErrMissing {
			t.Fatal(err)
		}
	}
	ok(t, s.Select(ctx, a, first, "three"))
	check(world)
	ok(t, s.Select(ctx, a, second, "four"))
	ok(t, s.Select(ctx, a, world, "two"))
	check(second)
	if ids, err := s.KnownGroups(ctx, a); err != nil || len(ids) != 2 || ids[0] != "a" || ids[1] != "b" {
		t.Fatal(ids, err)
	}
	if ids, err := s.KnownGroups(ctx, auth.Account{ProjectID: a.ProjectID, UID: "other"}); err != nil || len(ids) != 0 {
		t.Fatal(ids, err)
	}
	if err := s.Select(ctx, a, world, "stale"); err != session.ErrStale {
		t.Fatal(err)
	}
	if err := s.Select(ctx, a, first, "four"); err != session.ErrInvalid {
		t.Fatal(err)
	}
	start, err := s.Begin(intent())
	ok(t, err)
	if err = s.Select(ctx, a, first, "busy"); err != session.ErrBusy {
		t.Fatal(err)
	}
	start.Status = session.Completed
	_, err = s.Save(start)
	ok(t, err)
	if err = s.Select(ctx, a, first, "busy"); err != session.ErrBusy {
		t.Fatal(err)
	}
	check(second)
	stop, err := s.Begin(session.Intent{ID: "stop", Kind: "STOP", Lease: start.Lease})
	ok(t, err)
	stop.Status, stop.Step = session.Executing, "FINAL_SAVE"
	stop, err = s.Save(stop)
	ok(t, err)
	l := start.Lease
	l.Phase = session.Uploading
	pub, err := s.ConfirmStop(stop, session.Intent{ID: "publication", Kind: "PUBLISH", Lease: l, Size: 10, Digest: "digest", Revision: session.Revision{ID: "rev", ObjectID: "obj", SessionID: l.SessionID}})
	ok(t, err)
	if err = s.Select(ctx, a, first, "busy"); err != session.ErrBusy {
		t.Fatal(err)
	}
	pub.Status, pub.Result = session.Completed, "PUBLISHED"
	_, err = s.Save(pub)
	ok(t, err)
	ok(t, s.Select(ctx, a, first, "busy"))
	check(first)
}
