package rclone

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

var ErrDriveFolder = errors.New("configure a pasta do grupo no Meu Drive, sem Drive compartilhado institucional")

// ProbeFolder testa a raiz do remoto da conta. O chamador registra antes um
// UUID exclusivo para a prova. Uma falha não comprova acesso somente de leitura.
func (o *Objects) ProbeFolder(ctx context.Context, folderID, probeID string) error {
	if !storage.ValidObjectID(probeID) {
		return storage.ErrChanged
	}
	if folderID == "" || folderID == "root" || folderID == "appDataFolder" {
		return ErrDriveFolder
	}
	if err := o.checkFolder(ctx, folderID); err != nil {
		return err
	}

	root := Objects{client: o.client, remote: o.remote}
	marker := uuid.NewString()
	ref, err := root.Upload(ctx, probeID, strings.NewReader(marker), int64(len(marker)))
	if err != nil {
		return err
	}
	if ref.FileID == "" {
		return storage.ErrUnconfirmed
	}
	return root.Delete(ctx, ref)
}

// A saída contém credenciais. Ler só o remoto escolhido e descartar os bytes
// antes de iniciar a prova. O modo redigido também oculta o ID da pasta.
func (o *Objects) checkFolder(ctx context.Context, folderID string) error {
	var out bytes.Buffer
	defer func() { clear(out.Bytes()) }()
	if err := o.client.stream(ctx, nil, &out, "config", "show", o.remote); err != nil {
		return unconfirmed(err)
	}
	var drive, match bool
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
			match = string(value) == folderID
		case "team_drive", "service_account_file", "service_account_credentials":
			if len(value) > 0 {
				return ErrDriveFolder
			}
		}
	}
	if !drive || !match {
		return ErrDriveFolder
	}
	return nil
}
