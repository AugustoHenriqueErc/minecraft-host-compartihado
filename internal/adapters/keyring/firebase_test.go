package keyring

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/zalando/go-keyring"
)

func TestFirebaseIsolation(t *testing.T) {
	data := map[string]string{}
	store := &FirebaseStore{
		get: func(service, key string) (string, error) {
			v, ok := data[service+"/"+key]
			if !ok {
				return "", keyring.ErrNotFound
			}
			return v, nil
		},
		set: func(service, key, value string) error {
			if service != "minehost.firebase.refresh.v1" || value == "temporário" {
				t.Fatal("credencial incorreta")
			}
			data[service+"/"+key] = value
			return nil
		},
	}
	now := time.Unix(100, 0)
	m := auth.NewManager(store, nil, func() time.Time { return now })
	accounts := map[auth.Account]string{
		{ProjectID: "abc", UID: "de"}: "primeira",
		{ProjectID: "abcd", UID: "e"}: "segunda",
		{ProjectID: "abc", UID: "De"}: "terceira",
		{ProjectID: "xyz", UID: "de"}: "quarta",
	}
	for a, value := range accounts {
		if _, err := store.Load(t.Context(), a); err != auth.ErrSignedOut {
			t.Fatal(err)
		}
		if err := m.AcceptLogin(t.Context(), auth.Tokens{Account: a, IDToken: "temporário", RefreshToken: value, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	for a, value := range accounts {
		if got, err := store.Load(t.Context(), a); err != nil || got != value {
			t.Fatal("credencial trocada")
		}
	}
}

func TestVaultFailures(t *testing.T) {
	calls := 0
	store := &FirebaseStore{
		get: func(string, string) (string, error) { calls++; return "privado", errors.New("privado") },
		set: func(string, string, string) error { calls++; return errors.New("privado") },
	}
	a := auth.Account{ProjectID: "abc", UID: "u"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := store.Save(ctx, a, "r"); err != context.Canceled {
		t.Fatal(err)
	}
	if _, err := store.Load(ctx, a); err != context.Canceled {
		t.Fatal(err)
	}
	if err := store.Save(t.Context(), a, ""); err != auth.ErrVault {
		t.Fatal(err)
	}
	if _, err := store.Load(t.Context(), auth.Account{}); err != auth.ErrAccount {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("acesso indevido ao cofre")
	}
	if err := store.Save(t.Context(), a, "r"); err != auth.ErrVault {
		t.Fatal(err)
	}
	if got, err := store.Load(t.Context(), a); err != auth.ErrVault || got != "" {
		t.Fatal("erro externo exposto")
	}
}
