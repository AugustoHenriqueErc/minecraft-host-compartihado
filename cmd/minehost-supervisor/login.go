package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/firebase"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/googleoauth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
)

type loginOptions struct {
	web, desktop string
	interactive  bool
	required     auth.Account
}

func (o loginOptions) client() (*firebase.Client, string, error) {
	var web struct {
		Project string `json:"projectId"`
		Key     string `json:"apiKey"`
	}
	if err := googleoauth.Read(o.web, &web); err != nil {
		return nil, "", err
	}
	id, secret, err := googleoauth.Desktop(o.desktop, web.Project)
	if err != nil {
		return nil, "", err
	}
	client, err := firebase.NewClient(web.Project, web.Key, id, secret)
	return client, web.Project, err
}

var errPendingAccount = errors.New("a pendência exige a conta original do projeto")
var errSelection = errors.New("não foi possível salvar a seleção da conta local")

// Somente a identidade fica no diretório privado. A renovação depende do cofre.
func saveAccount(dir string, account auth.Account) error {
	f, err := os.CreateTemp(dir, ".account-*")
	if err != nil {
		return errSelection
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(account)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errSelection
	}
	if os.Rename(f.Name(), filepath.Join(dir, "firebase-account.json")) != nil {
		return errSelection
	}
	return nil
}

func (o loginOptions) connect(ctx context.Context, dir string, store auth.SecretStore, open func(string) error) error {
	client, project, err := o.client()
	if err != nil {
		return err
	}
	if o.required.ProjectID != "" && o.required.ProjectID != project {
		return errPendingAccount
	}
	m := auth.NewManager(store, client, time.Now)
	if o.interactive {
		identity, err := client.Login(ctx, m, o.required, open)
		if errors.Is(err, auth.ErrAccount) {
			return errPendingAccount
		}
		if err != nil {
			return err
		}
		return saveAccount(dir, identity.Account)
	}
	var account auth.Account
	if googleoauth.Read(filepath.Join(dir, "firebase-account.json"), &account) != nil || account.ProjectID != project || account.UID == "" {
		return auth.ErrSignedOut
	}
	if o.required.UID != "" && o.required != account {
		return errPendingAccount
	}
	_, err = m.IDToken(ctx, account, "")
	return err
}
