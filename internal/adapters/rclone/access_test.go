package rclone

import (
	"errors"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

const driveConfig = "[drive]\ntype = drive\nroot_folder_id = pasta\ntoken = segredo\n"

var folder = storage.Folder{ProjectID: "project", GroupID: "group", AccountID: "account", FolderID: "pasta"}

func probeDB(t *testing.T, dir string) *sqlite.Store {
	t.Helper()
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestProbeFolder(t *testing.T) {
	o, f := newFake(t)
	f.config = driveConfig
	db := probeDB(t, t.TempDir())
	f.files["outro.zip"] = []byte("preservar")
	if err := o.ProbeFolder(t.Context(), folder, db); err != nil {
		t.Fatal(err)
	}
	if len(f.files) != 1 || string(f.files["outro.zip"]) != "preservar" {
		t.Fatal(f.files)
	}
	p, _, err := db.BeginProbe(folder)
	if err != nil {
		t.Fatal(err)
	}
	f.files[p.ObjectID+".zip"] = []byte(id())
	isErr(t, o.ProbeFolder(t.Context(), folder, db), storage.ErrChanged)
	if len(f.files) != 2 {
		t.Fatal("apagou arquivo divergente")
	}
}

func TestResumeProbe(t *testing.T) {
	for _, command := range []string{"lsjson", "rcat", "cat", "deletefile"} {
		o, f := newFake(t)
		f.config = driveConfig
		dir := t.TempDir()
		db := probeDB(t, dir)
		f.fail[command] = &CommandError{1}
		isErr(t, o.ProbeFolder(t.Context(), folder, db), storage.ErrUnconfirmed)
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		db = probeDB(t, dir)
		delete(f.fail, command)
		f.fail["rcat"] = errors.New("envio repetido")
		isErr(t, o.ProbeFolder(t.Context(), folder, db), storage.ErrUnconfirmed)
		if len(f.files) != 0 {
			t.Fatal(command, f.files)
		}
		delete(f.fail, "rcat")
		if err := o.ProbeFolder(t.Context(), folder, db); err != nil {
			t.Fatal(command, err)
		}
	}
}

func TestProbeFolderRejectsWrongDestination(t *testing.T) {
	for _, config := range []string{"", "type = drive\nroot_folder_id = outra", "type = local\nroot_folder_id = pasta", driveConfig + "team_drive = empresa", driveConfig + "service_account_file = conta"} {
		o, f := newFake(t)
		f.config = config
		isErr(t, o.ProbeFolder(t.Context(), folder, probeDB(t, t.TempDir())), ErrDriveFolder)
		if len(f.calls) != 1 {
			t.Fatal(f.calls)
		}
	}
}

func TestProbeFolderUncertain(t *testing.T) {
	for _, command := range []string{"config", "lsjson", "rcat", "cat", "deletefile"} {
		o, f := newFake(t)
		f.config = driveConfig
		f.offlineAll = command == "config"
		f.fail[command] = &CommandError{1}
		err := o.ProbeFolder(t.Context(), folder, probeDB(t, t.TempDir()))
		if !errors.Is(err, storage.ErrUnconfirmed) {
			t.Fatal(command, err)
		}
		if command == "cat" && len(f.files) != 1 {
			t.Fatal("apagou sem confirmar a leitura")
		}
	}
}

func TestProbeIsolation(t *testing.T) {
	db := probeDB(t, t.TempDir())
	p, fresh, err := db.BeginProbe(folder)
	if err != nil || !fresh {
		t.Fatal(err)
	}
	other := folder
	other.AccountID = "second"
	q, fresh, err := db.BeginProbe(other)
	if err != nil || !fresh || p == q {
		t.Fatal(err)
	}
	isErr(t, db.FinishProbe(other, p), storage.ErrChanged)
	if got, fresh, err := db.BeginProbe(other); err != nil || fresh || got != q {
		t.Fatal(got, err)
	}
}
