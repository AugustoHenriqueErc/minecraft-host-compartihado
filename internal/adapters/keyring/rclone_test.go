package keyring

import (
	"context"
	"errors"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/zalando/go-keyring"
)

func TestRcloneStore(t *testing.T) {
	data := map[string]string{}
	failure := error(nil)
	s := &RcloneStore{
		get: func(service, id string) (string, error) {
			if failure != nil {
				return "privado", failure
			}
			v, ok := data[service+"/"+id]
			if !ok {
				return "", keyring.ErrNotFound
			}
			return v, nil
		},
		set: func(service, id, v string) error { data[service+"/"+id] = v; return failure },
	}
	if _, found, err := s.Load(t.Context(), "pc"); found || err != nil {
		t.Fatal(found, err)
	}
	if err := s.Save(t.Context(), "pc", "senha"); err != nil {
		t.Fatal(err)
	}
	if v, found, err := s.Load(t.Context(), "pc"); v != "senha" || !found || err != nil {
		t.Fatal(found, err)
	}
	if _, found, err := s.Load(t.Context(), "outro"); found || err != nil {
		t.Fatal(found, err)
	}
	failure = errors.New("privado")
	if v, found, err := s.Load(t.Context(), "pc"); v != "" || found || err != auth.ErrVault {
		t.Fatal("cofre bloqueado confundido com ausência", found, err)
	}
	if err := s.Save(t.Context(), "pc", "x"); err != auth.ErrVault {
		t.Fatal(err)
	}
	failure = nil
	if err := errors.Join(s.Save(t.Context(), "", "x"), s.Save(t.Context(), "pc", "")); !errors.Is(err, auth.ErrVault) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := s.Load(ctx, "pc"); err != context.Canceled {
		t.Fatal(err)
	}
}
