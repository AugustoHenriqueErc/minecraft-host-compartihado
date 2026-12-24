// Package keyring acessa o cofre nativo da conta do sistema.
package keyring

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/zalando/go-keyring"
)

const service = "minehost.firebase.refresh.v1"

type FirebaseStore struct {
	get func(string, string) (string, error)
	set func(string, string, string) error
}

var _ auth.SecretStore = (*FirebaseStore)(nil)

func NewFirebaseStore() *FirebaseStore {
	return &FirebaseStore{get: keyring.Get, set: keyring.Set}
}

// O comprimento separa os campos sem reservar caracteres no UID.
// Hexadecimal mantém a distinção de caixa mesmo em cofres insensíveis a ela.
func accountKey(a auth.Account) (string, error) {
	if a.ProjectID == "" || a.UID == "" {
		return "", auth.ErrAccount
	}
	identity := fmt.Sprintf("%d:%s%s", len(a.ProjectID), a.ProjectID, a.UID)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(identity))), nil
}

func (s *FirebaseStore) Load(ctx context.Context, a auth.Account) (string, error) {
	key, err := accountKey(a)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	secret, err := s.get(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", auth.ErrSignedOut
	}
	if err != nil || secret == "" {
		return "", auth.ErrVault
	}
	return secret, nil
}

func (s *FirebaseStore) Save(ctx context.Context, a auth.Account, secret string) error {
	key, err := accountKey(a)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if secret == "" || s.set(service, key, secret) != nil {
		return auth.ErrVault
	}
	return nil
}
