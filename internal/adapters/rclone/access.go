package rclone

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

var ErrDriveAuthorization = errors.New("autorize a conta individual no rclone")

var ErrOAuthClient = errors.New("configure o cliente OAuth de computador do proprietário no rclone")

var ErrDriveFolder = errors.New("configure a pasta do grupo no Meu Drive, sem Drive compartilhado institucional")

// ProbeFolder exige uma execução por vez na instalação. Recuperar uma prova
// anterior só confirma a limpeza, nunca a permissão atual de escrita.
func (o *Objects) ProbeFolder(ctx context.Context, f storage.Folder, journal storage.ProbeJournal) error {
	if o.drive == nil || f.FolderID != o.drive.FolderID {
		return ErrDriveFolder
	}
	if err := o.checkRemote(ctx); err != nil {
		return err
	}
	p, fresh, err := journal.BeginProbe(f)
	if err != nil {
		return err
	}
	if !storage.ValidObjectID(p.ObjectID) || !storage.ValidObjectID(p.Marker) || p.Marker == p.ObjectID {
		return storage.ErrChanged
	}
	root := *o
	root.dir = ""
	size := int64(len(p.Marker))
	var ref storage.ObjectReference
	if fresh {
		ref, err = root.Upload(ctx, p.ObjectID, strings.NewReader(p.Marker), size)
	} else {
		path, _ := root.path(p.ObjectID)
		ref, err = root.Complete(ctx, storage.ObjectReference{ObjectID: p.ObjectID, Path: path, Size: size, UncompressedSize: size, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(p.Marker)))})
		if errors.Is(err, storage.ErrMissing) {
			return errors.Join(storage.ErrUnconfirmed, journal.FinishProbe(f, p))
		}
	}
	if err != nil {
		return err
	}
	if ref.FileID == "" {
		return storage.ErrUnconfirmed
	}
	if err = root.Delete(ctx, ref); err != nil {
		return err
	}
	if err = journal.FinishProbe(f, p); err != nil {
		return err
	}
	if !fresh {
		return storage.ErrUnconfirmed
	}
	return nil
}

// A saída contém credenciais. Ler só o remoto escolhido e descartar os bytes
// antes de iniciar a prova. O modo redigido também oculta o ID da pasta.
func (o *Objects) checkRemote(ctx context.Context) error {
	// O simulador e o ensaio local usam o adaptador interno sem conta Google.
	if o.drive == nil {
		return nil
	}
	var out bytes.Buffer
	defer func() { clear(out.Bytes()) }()
	if err := o.client.stream(ctx, nil, &out, "config", "show", o.remote); err != nil {
		return unconfirmed(err)
	}
	var drive, match, client, secret, token bool
	for line := range bytes.Lines(out.Bytes()) {
		key, value, ok := bytes.Cut(line, []byte("="))
		if !ok {
			continue
		}
		value = bytes.TrimSpace(value)
		switch string(bytes.TrimSpace(key)) {
		case "type":
			drive = string(value) == "drive"
		case "root_folder_id":
			match = string(value) == o.drive.FolderID
		case "client_id":
			client = string(value) == o.drive.ClientID
		case "client_secret":
			secret = len(value) > 0
		case "token":
			token = len(value) > 0
		case "env_auth":
			if len(value) > 0 && !bytes.EqualFold(value, []byte("false")) {
				return ErrDriveAuthorization
			}
		case "team_drive", "impersonate", "service_account_file", "service_account_credentials":
			if len(value) > 0 {
				return ErrDriveFolder
			}
		}
	}
	if !drive || !match {
		return ErrDriveFolder
	}
	if !client || !secret {
		return ErrOAuthClient
	}
	if !token {
		return ErrDriveAuthorization
	}
	return nil
}
