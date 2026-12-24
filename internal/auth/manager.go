// Package auth coordena as credenciais Firebase usadas pelo supervisor.
package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrAccount   = errors.New("projeto ou UID inválido")
	ErrVault     = errors.New("cofre indisponível")
	ErrSignedOut = errors.New("conta sem login")
	ErrReauth    = errors.New("novo login necessário")
	ErrRefresh   = errors.New("não foi possível renovar a sessão")
)

type Account struct {
	ProjectID string
	UID       string
}

// SecretStore separa as credenciais Firebase por projeto e UID.
// Load retorna ErrSignedOut se não houver credencial.
type SecretStore interface {
	Load(context.Context, Account) (string, error)
	Save(context.Context, Account, string) error
}

// Refresher confirma a identidade da resposta. Somente a invalidação
// confirmada da credencial deve produzir ErrReauth.
type Refresher interface {
	Refresh(context.Context, Account, string) (Tokens, error)
}

type Tokens struct {
	Account      Account
	IDToken      string
	RefreshToken string
	ExpiresAt    time.Time
}

func (Tokens) String() string   { return "[credenciais omitidas]" }
func (Tokens) GoString() string { return "[credenciais omitidas]" }

type Manager struct {
	store    SecretStore
	provider Refresher
	now      func() time.Time
	sessions sync.Map
}

type session struct {
	lock    chan struct{}
	token   string
	expires time.Time
	pending string
	invalid bool
}

func NewManager(store SecretStore, provider Refresher, now func() time.Time) *Manager {
	return &Manager{store: store, provider: provider, now: now}
}

// IDToken retorna o token somente para adaptadores remotos do supervisor.
// Após expiração inesperada, informar o token recusado para compartilhar
// uma única renovação entre chamadas concorrentes. A operação remota
// continua dependendo de reconciliação pelo chamador.
func (m *Manager) IDToken(ctx context.Context, account Account, rejected string) (string, error) {
	if account.ProjectID == "" || account.UID == "" {
		return "", ErrAccount
	}
	value, _ := m.sessions.LoadOrStore(account, &session{lock: make(chan struct{}, 1)})
	s := value.(*session)
	select {
	case s.lock <- struct{}{}:
		defer func() { <-s.lock }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if s.invalid {
		return "", ErrReauth
	}
	if rejected != "" && rejected == s.token {
		s.token = ""
	}
	// Se a gravação falhar, preservar a rotação em memória e repetir
	// apenas a gravação antes de voltar a usar o cofre.
	if err := m.persist(ctx, account, s); err != nil {
		return "", err
	}
	if s.token != "" && m.now().Add(time.Minute).Before(s.expires) {
		return s.token, nil
	}
	secret, err := m.store.Load(ctx, account)
	if errors.Is(err, ErrSignedOut) {
		return "", ErrSignedOut
	}
	if err != nil || secret == "" {
		return "", safeError(ctx, ErrVault)
	}
	next, err := m.provider.Refresh(ctx, account, secret)
	if errors.Is(err, ErrReauth) {
		s.invalid = true
		s.token = ""
		return "", ErrReauth
	}
	if err != nil || next.Account != account || next.IDToken == "" || !next.ExpiresAt.After(m.now()) {
		return "", safeError(ctx, ErrRefresh)
	}
	s.token, s.expires = next.IDToken, next.ExpiresAt
	if next.RefreshToken != "" && next.RefreshToken != secret {
		s.pending = next.RefreshToken
		if err := m.persist(ctx, account, s); err != nil {
			return "", err
		}
	}
	return s.token, nil
}

func (m *Manager) persist(ctx context.Context, a Account, s *session) error {
	if s.pending == "" {
		return nil
	}
	if err := m.store.Save(ctx, a, s.pending); err != nil {
		return safeError(ctx, ErrVault)
	}
	s.pending = ""
	return nil
}

// Erros externos podem conter URLs autenticadas ou credenciais.
func safeError(ctx context.Context, fallback error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fallback
}
