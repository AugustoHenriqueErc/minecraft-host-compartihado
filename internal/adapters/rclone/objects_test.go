package rclone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

const testWorld = "019b5123-4567-7abc-8def-123456789abc"

// fake reproduz os códigos de saída observados no rclone oficial.
type fake struct {
	files map[string][]byte
	// fail injeta um erro por comando. partial grava só metade do envio.
	fail       map[string]error
	partial    bool
	duplicated bool
	offlineAll bool
	calls      []string
	config     string
}

func (f *fake) stream(ctx context.Context, stdin io.Reader, stdout io.Writer, args ...string) error {
	f.calls = append(f.calls, args[0])
	target := strings.TrimPrefix(args[len(args)-1], "drive:")
	if f.offlineAll {
		return &CommandError{exitDirMissing}
	}
	switch args[0] {
	case "config":
		if !slices.Equal(args, []string{"config", "show", "drive:"}) {
			return errors.New("remoto inesperado")
		}
		_, err := io.WriteString(stdout, f.config)
		return err
	case "lsjson":
		if target == "" && !slices.Contains(args, "--include") {
			return f.fail["root"]
		}
		if err := f.fail["lsjson"]; err != nil {
			return err
		}
		found, dir := []entry{}, target == ""
		name := strings.TrimPrefix(args[slices.Index(args, "--include")+1], "/")
		for p, b := range f.files {
			dir = dir || strings.HasPrefix(p, target+"/")
			if p == path.Join(target, name) {
				found = append(found, entry{Name: name, ID: "id-" + name, Size: int64(len(b))})
			}
		}
		if !dir {
			return &CommandError{exitDirMissing}
		}
		if f.duplicated && len(found) > 0 {
			found = append(found, found[0])
		}
		return json.NewEncoder(stdout).Encode(found)
	case "rcat":
		b, err := io.ReadAll(stdin)
		if f.partial || err != nil {
			f.files[target] = b[:len(b)/2]
		} else {
			f.files[target] = b
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return f.fail["rcat"]
	case "cat":
		if err := f.fail["cat"]; err != nil {
			return err
		}
		_, err := stdout.Write(f.files[target])
		return err
	case "deletefile":
		if err := f.fail["deletefile"]; err != nil {
			return err
		}
		delete(f.files, target)
	}
	return nil
}

func newFake(t *testing.T) (*Objects, *fake) {
	t.Helper()
	f := &fake{files: map[string][]byte{}, fail: map[string]error{}}
	o, err := newObjects(f, "drive", t.TempDir(), testWorld, "snapshots")
	if err != nil {
		t.Fatal(err)
	}
	return o, f
}

func id() string { return uuid.Must(uuid.NewV7()).String() }

func isErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("erro %v, esperado %v", err, want)
	}
}

func empty(t *testing.T, dir string) {
	t.Helper()
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Fatal("arquivos temporários restantes", left, err)
	}
}

// roundTrip vale para o simulador e para o rclone oficial.
func roundTrip(t *testing.T, o *Objects) storage.ObjectReference {
	t.Helper()
	ctx, objectID := t.Context(), id()
	data := bytes.Repeat([]byte("mundo descartável "), 50000)
	missing := storage.ObjectReference{ObjectID: objectID, Path: o.dir + "/" + objectID + ".zip", Size: 1, UncompressedSize: 1, SHA256: strings.Repeat("0", 64)}
	_, err := o.Complete(ctx, missing)
	isErr(t, err, storage.ErrMissing)
	ref, err := o.Upload(ctx, objectID, bytes.NewReader(data), 2_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "worlds/"+testWorld+"/snapshots/"+objectID+".zip" || ref.Size != int64(len(data)) || ref.SHA256 != digest(data) || !ref.Valid() {
		t.Fatal(ref)
	}
	_, err = o.Upload(ctx, objectID, strings.NewReader("outro"), 5)
	isErr(t, err, storage.ErrObjectExists)
	r, err := o.Read(ctx, ref)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err = errors.Join(err, r.Close()); err != nil || !bytes.Equal(got, data) {
		t.Fatal("conteúdo divergente", err)
	}
	empty(t, o.temp)
	changed := ref
	changed.SHA256 = strings.Repeat("0", 64)
	_, err = o.Complete(ctx, changed)
	isErr(t, err, storage.ErrChanged)
	return ref
}

func TestObjectsRoundTrip(t *testing.T) {
	o, f := newFake(t)
	ref := roundTrip(t, o)
	if ref.FileID == "" {
		t.Fatal("ID físico ausente")
	}
	other := ref
	other.FileID = "outro"
	_, err := o.Complete(t.Context(), other)
	isErr(t, err, storage.ErrChanged)
	isErr(t, o.Delete(t.Context(), other), storage.ErrChanged)
	if err := o.Delete(t.Context(), ref); err != nil || len(f.files) != 0 {
		t.Fatal(err)
	}
	isErr(t, o.Delete(t.Context(), ref), storage.ErrMissing)
}

func TestCA04InterruptedUploadIsNotAbsence(t *testing.T) {
	o, f := newFake(t)
	objectID, data := id(), []byte("conteúdo da captura")
	f.partial, f.fail["rcat"] = true, &CommandError{1}
	_, err := o.Upload(t.Context(), objectID, bytes.NewReader(data), 100)
	isErr(t, err, storage.ErrUnconfirmed)
	p, _ := o.path(objectID)
	ref := storage.ObjectReference{ObjectID: objectID, Path: p, Size: int64(len(data)), UncompressedSize: 100, SHA256: digest(data)}
	_, err = o.Complete(t.Context(), ref)
	isErr(t, err, storage.ErrContentMismatch)

	// O comando falhou, mas o objeto ficou completo. A consulta o aproveita.
	f.files[p] = data
	if _, err = o.Complete(t.Context(), ref); err != nil {
		t.Fatal(err)
	}
}

func TestUncertainAccessNeverMeansMissing(t *testing.T) {
	o, f := newFake(t)
	ref, err := o.Upload(t.Context(), id(), strings.NewReader("dados"), 5)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(){
		"raiz inacessível":   func() { f.offlineAll = true },
		"falha na listagem":  func() { f.fail["lsjson"] = &CommandError{1} },
		"falha na raiz":      func() { f.fail["lsjson"], f.fail["root"] = &CommandError{exitDirMissing}, &CommandError{1} },
		"falha na releitura": func() { f.fail["cat"] = &CommandError{1} },
	} {
		t.Run(name, func(t *testing.T) {
			f.offlineAll, f.fail = false, map[string]error{}
			change()
			_, err := o.Complete(t.Context(), ref)
			isErr(t, err, storage.ErrUnconfirmed)
			if errors.Is(err, storage.ErrMissing) || errors.Is(err, storage.ErrChanged) {
				t.Fatal("falha de acesso interpretada como estado do objeto", err)
			}
			_, err = o.Read(t.Context(), ref)
			isErr(t, err, storage.ErrUnconfirmed)
			empty(t, o.temp)
		})
	}
	f.offlineAll, f.fail = true, map[string]error{}
	before := len(f.files)
	_, err = o.Upload(t.Context(), id(), strings.NewReader("dados"), 5)
	isErr(t, err, storage.ErrUnconfirmed)
	if len(f.files) != before || slices.Contains(f.calls[len(f.calls)-2:], "rcat") {
		t.Fatal("enviou sem confirmar o destino")
	}
}

func TestDuplicatedNamesAreDivergent(t *testing.T) {
	o, f := newFake(t)
	ref, err := o.Upload(t.Context(), id(), strings.NewReader("dados"), 5)
	if err != nil {
		t.Fatal(err)
	}
	f.duplicated = true
	_, err = o.Complete(t.Context(), ref)
	isErr(t, err, storage.ErrChanged)
	isErr(t, o.Delete(t.Context(), ref), storage.ErrChanged)
	_, err = o.Upload(t.Context(), ref.ObjectID, strings.NewReader("dados"), 5)
	isErr(t, err, storage.ErrObjectExists)
}

func TestLocalFailures(t *testing.T) {
	o, f := newFake(t)
	broken := errors.New("disco local com defeito")
	_, err := o.Upload(t.Context(), id(), io.MultiReader(strings.NewReader("início"), iotest.ErrReader(broken)), 5)
	isErr(t, err, broken)
	isErr(t, err, storage.ErrIncomplete)

	ref, err := o.Upload(t.Context(), id(), strings.NewReader("dados"), 5)
	if err != nil {
		t.Fatal(err)
	}
	f.fail["deletefile"] = &CommandError{1}
	isErr(t, o.Delete(t.Context(), ref), storage.ErrUnconfirmed)
	o.temp = filepath.Join(o.temp, "ausente")
	if _, err = o.Read(t.Context(), ref); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = o.Upload(ctx, id(), strings.NewReader("dados"), 5)
	isErr(t, err, context.Canceled)
}

func TestObjectPaths(t *testing.T) {
	session := uuid.NewString()
	o, err := Checkpoints(&Client{}, DriveRemote{"grupo_1", "pasta", "cliente"}, testWorld, session, "tmp")
	if err != nil || o.dir != "worlds/"+testWorld+"/checkpoints/"+session || o.remote != "grupo_1:" {
		t.Fatal(o, err)
	}
	for _, bad := range [][3]string{{"drive:", testWorld, session}, {"--config", testWorld, session}, {"", testWorld, session},
		{"drive", "../fora", session}, {"drive", testWorld, "*"}} {
		if _, err := Checkpoints(&Client{}, DriveRemote{bad[0], "pasta", "cliente"}, bad[1], bad[2], "tmp"); err == nil {
			t.Error("aceito", bad)
		}
	}
	s, f := newFake(t)
	for _, bad := range []string{"", "../fora", "*", strings.ToUpper(id())} {
		if _, err := s.Upload(t.Context(), bad, strings.NewReader("x"), 1); !errors.Is(err, storage.ErrChanged) || len(f.calls) != 0 {
			t.Fatal(bad, err)
		}
	}
}
