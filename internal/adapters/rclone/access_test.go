package rclone

import (
	"errors"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

const driveConfig = "[drive]\ntype = drive\nroot_folder_id = pasta\ntoken = segredo\n"

func TestProbeFolder(t *testing.T) {
	o, f := newFake(t)
	f.config = driveConfig
	probe := id()
	f.files["outro.zip"] = []byte("preservar")
	if err := o.ProbeFolder(t.Context(), "pasta", probe); err != nil {
		t.Fatal(err)
	}
	if len(f.files) != 1 || string(f.files["outro.zip"]) != "preservar" {
		t.Fatal(f.files)
	}
	f.files[probe+".zip"] = []byte("anterior")
	isErr(t, o.ProbeFolder(t.Context(), "pasta", probe), storage.ErrObjectExists)
	if string(f.files[probe+".zip"]) != "anterior" {
		t.Fatal("sobrescreveu a prova anterior")
	}
}

func TestProbeFolderRejectsWrongDestination(t *testing.T) {
	for _, config := range []string{"", "type = drive\nroot_folder_id = outra", "type = local\nroot_folder_id = pasta", driveConfig + "team_drive = empresa", driveConfig + "service_account_file = conta"} {
		o, f := newFake(t)
		f.config = config
		isErr(t, o.ProbeFolder(t.Context(), "pasta", id()), ErrDriveFolder)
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
		err := o.ProbeFolder(t.Context(), "pasta", id())
		if !errors.Is(err, storage.ErrUnconfirmed) {
			t.Fatal(command, err)
		}
		if command == "cat" && len(f.files) != 1 {
			t.Fatal("apagou sem confirmar a leitura")
		}
	}
}
