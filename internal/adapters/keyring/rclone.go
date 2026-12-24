package keyring

import (
	"context"
	"errors"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/zalando/go-keyring"
)

const rcloneService = "minehost.rclone.config.v1"

// RcloneStore guarda a senha da configuração do rclone por instalação.
// As autorizações do Google ficam no arquivo criptografado, fora do cofre.
type RcloneStore struct {
	get func(string, string) (string, error)
	set func(string, string, string) error
}

func NewRcloneStore() *RcloneStore {
	return &RcloneStore{get: keyring.Get, set: keyring.Set}
}

// Load distingue senha ausente de cofre indisponível, para nunca gerar outra
// senha enquanto a original puder estar apenas bloqueada.
func (s *RcloneStore) Load(ctx context.Context, installationID string) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	if installationID == "" {
		return "", false, auth.ErrVault
	}
	secret, err := s.get(rcloneService, installationID)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", false, nil
	}
	if err != nil || secret == "" {
		return "", false, auth.ErrVault
	}
	return secret, true, nil
}

func (s *RcloneStore) Save(ctx context.Context, installationID, secret string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if installationID == "" || secret == "" || s.set(rcloneService, installationID, secret) != nil {
		return auth.ErrVault
	}
	return nil
}
