package integration_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

func published(t *testing.T, x *scenario, object string) {
	t.Helper()
	r, found, err := x.c.Memory.Lookup(key, x.pub.Lease.WorldID, x.pub.Revision.ID)
	want := x.pub.Revision
	want.ObjectID = object
	if err != nil || !found || r != want {
		t.Fatal(r, found, err)
	}
}

func TestCA232ReplaceIncompleteObject(t *testing.T) {
	x := scenarioA(t)
	x.f.partial = true
	check(t, expect(x.resume(false), session.ErrOffline))
	x.startB(t, session.ErrBusy)

	// A troca é registrada antes do reenvio, que falha sem criar o objeto novo.
	x.restart(t)
	x.f.failure = session.ErrOffline
	x.now = x.now.Add(5 * time.Second)
	check(t, expect(x.resume(false), session.ErrOffline))
	x.restart(t)
	o, err := x.a.Get("pub")
	check(t, err)
	if len(x.ids) != 1 || o.ObjectID != x.ids[0] || !slices.Equal(o.Discarded, []string{firstObject}) || o.Intent != x.pub {
		t.Fatalf("%+v", o)
	}

	// Objeto ausente mantém o ID já registrado. Só um incompleto exige outro.
	x.f.failure, x.f.partial = nil, false
	x.now = x.now.Add(15 * time.Second)
	check(t, x.resume(false))
	check(t, x.resume(false))
	if len(x.ids) != 1 || x.f.uploads != 2 || x.c.publishes != 1 {
		t.Fatal("efeito repetido", x.ids, x.f.uploads, x.c.publishes)
	}
	published(t, x, x.ids[0])
	// O objeto abandonado permanece intacto para a limpeza posterior.
	half, err := os.Stat(filepath.Join(x.f.remote, firstObject))
	if err != nil || half.Size() != x.pub.Size/2 {
		t.Fatal(half, err)
	}
}

func TestReplacedObjectSurvivesLostConfirmation(t *testing.T) {
	x := scenarioA(t)
	x.f.partial = true
	check(t, expect(x.resume(false), session.ErrOffline))
	x.f.partial, x.c.lose = false, true
	x.now = x.now.Add(5 * time.Second)
	check(t, expect(x.resume(false), session.ErrUncertain))
	x.restart(t)
	x.now = x.now.Add(time.Minute)
	check(t, x.resume(false))
	if x.c.publishes != 1 || len(x.ids) != 1 {
		t.Fatal(x.c.publishes, x.ids)
	}
	published(t, x, x.ids[0])
}

func TestPublishStepNeverReplacesObject(t *testing.T) {
	x := scenarioA(t)
	check(t, x.f.Upload(x.pub))
	o, err := x.a.Get("pub")
	check(t, err)
	// Queda depois de registrar a etapa de publicação, com o objeto adulterado.
	o.Status, o.Step = session.Executing, "PUBLISH"
	save(t, x.a, o)
	check(t, os.WriteFile(filepath.Join(x.f.remote, firstObject), []byte("x"), 0600))
	x.restart(t)
	check(t, expect(x.resume(false), session.ErrInvalid))
	if o, err = x.a.Get("pub"); err != nil || o.Status != session.Blocked || len(x.ids) != 0 || x.c.publishes != 0 {
		t.Fatal(o, err, x.ids)
	}
}

// objects liga o contrato da publicação ao adaptador de objetos locais.
type objects struct {
	store *filesystem.Store
	data  []byte
}

func (b objects) ref(i session.Intent) storage.ObjectReference {
	return storage.ObjectReference{ObjectID: i.Revision.ObjectID, Path: i.Revision.ObjectID + ".zip",
		Size: i.Size, UncompressedSize: i.Size, SHA256: i.Digest}
}

func (b objects) Inspect(i session.Intent) (session.ObjectState, storage.ObjectReference, error) {
	_, err := b.store.Complete(context.Background(), b.ref(i))
	switch {
	case err == nil:
		return session.ObjectVerified, storage.ObjectReference{}, nil
	case errors.Is(err, storage.ErrMissing):
		return session.ObjectMissing, storage.ObjectReference{}, nil
	case errors.Is(err, storage.ErrChanged):
		return session.ObjectIncomplete, storage.ObjectReference{}, nil
	}
	return "", storage.ObjectReference{}, err
}

func (b objects) Upload(i session.Intent) error {
	_, err := b.store.Upload(context.Background(), i.Revision.ObjectID, bytes.NewReader(b.data), i.Size)
	return err
}

func (b objects) Isolate(session.Intent) error { return nil }

func TestPublishThroughObjectStore(t *testing.T) {
	x := scenarioA(t)
	root := t.TempDir()
	store, err := filesystem.New(root)
	check(t, err)
	data, err := os.ReadFile(filepath.Join(x.f.local, "pub"))
	check(t, err)
	check(t, os.WriteFile(filepath.Join(root, firstObject+".zip"), data[:3], 0600))
	b := objects{store, data}
	p := session.Publisher{Journal: x.a, Remote: x.c, Storage: b, Now: func() time.Time { return x.now }, NewObjectID: x.newID}
	check(t, p.Resume("pub", false))
	if len(x.ids) != 1 {
		t.Fatal(x.ids)
	}
	published(t, x, x.ids[0])
	i := x.pub
	i.Revision.ObjectID = x.ids[0]
	if state, _, err := b.Inspect(i); err != nil || state != session.ObjectVerified {
		t.Fatal(state, err)
	}
}

func expect(err, want error) error {
	if errors.Is(err, want) {
		return nil
	}
	return errors.Join(errors.New("erro inesperado"), err, want)
}
