package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/firebase"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/googleoauth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/config"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

type loginOptions struct {
	web, desktop string
	interactive  bool
	required     auth.Account
	selections   interface {
		supervisor.SelectionStore
		supervisor.InvitationJournal
	}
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

var errDatabase = errors.New("confira a URL HTTPS do banco padrão do projeto Firebase")

func (o loginOptions) connect(ctx context.Context, dir string, store auth.SecretStore, open func(string) error) (*supervisor.Catalog, error) {
	var web struct {
		Project  string `json:"projectId"`
		Key      string `json:"apiKey"`
		Database string `json:"databaseURL"`
	}
	if err := googleoauth.Read(o.web, &web); err != nil {
		return nil, err
	}
	id, secret, err := googleoauth.Desktop(o.desktop, web.Project)
	if err != nil {
		return nil, err
	}
	client, err := firebase.NewClient(web.Project, web.Key, id, secret)
	if err != nil {
		return nil, err
	}
	if o.required.ProjectID != "" && o.required.ProjectID != web.Project {
		return nil, errPendingAccount
	}
	m := auth.NewManager(store, client, time.Now)
	var registry *firebase.Registry
	if web.Database != "" {
		host, ok := strings.CutPrefix(strings.TrimSuffix(web.Database, "/"), "https://")
		db, _, _ := strings.Cut(host, ".")
		if !ok || (db != web.Project+"-default-rtdb" && host != web.Project+".firebaseio.com") {
			return nil, errDatabase
		}
		registry, err = firebase.NewRegistry(web.Project, host, m)
		if err != nil {
			return nil, errDatabase
		}
	}
	var account auth.Account
	if o.interactive {
		identity, err := client.Login(ctx, m, o.required, open)
		if errors.Is(err, auth.ErrAccount) {
			return nil, errPendingAccount
		}
		if err != nil {
			return nil, err
		}
		account = identity.Account
		if err = saveAccount(dir, account); err != nil {
			return nil, err
		}
	} else {
		if googleoauth.Read(filepath.Join(dir, "firebase-account.json"), &account) != nil || account.ProjectID != web.Project || account.UID == "" {
			return nil, auth.ErrSignedOut
		}
		if o.required.UID != "" && o.required != account {
			return nil, errPendingAccount
		}
		if _, err = m.IDToken(ctx, account, ""); err != nil {
			return nil, err
		}
	}
	if registry == nil {
		return nil, nil
	}
	installation, err := config.InstallationID(filepath.Join(dir, "installation.id"))
	if err != nil {
		return nil, err
	}
	catalog := supervisor.NewCatalog(account, o.selections, registry)
	catalog.Invites = supervisor.NewInvites(account, installation, func(ctx context.Context) (string, error) { return client.VerifiedEmail(ctx, m, account) }, registry, o.selections)
	return catalog, nil
}
