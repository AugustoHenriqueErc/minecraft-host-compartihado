package config

import (
	"errors"
	"os"

	"github.com/google/uuid"
)

func InstallationID(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		id := uuid.NewString()
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(id)
		return id, errors.Join(err, f.Close())
	}
	if err != nil {
		return "", err
	}
	id, err := uuid.ParseBytes(data)
	if err != nil || id == uuid.Nil || id.String() != string(data) {
		return "", errors.New("UUID da instalação inválido")
	}
	return id.String(), nil
}
