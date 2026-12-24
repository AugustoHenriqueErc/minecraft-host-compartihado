package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type vault struct {
	secrets map[Account]string
	blocked bool
}

func (v *vault) Load(_ context.Context, a Account) (string, error) {
	if v.blocked {
		return "", errors.New("detalhes privados")
	}
	if v.secrets[a] == "" {
		return "", ErrSignedOut
	}
	return v.secrets[a], nil
}
func (v *vault) Save(_ context.Context, a Account, secret string) error {
	if v.blocked {
		return errors.New(secret)
	}
	v.secrets[a] = secret
	return nil
}

type refreshFunc func(Account, string) (Tokens, error)

func (f refreshFunc) Refresh(_ context.Context, a Account, s string) (Tokens, error) { return f(a, s) }

func TestRenewal(t *testing.T) {
	now := time.Unix(100, 0)
	clock := func() time.Time { return now }
	a := Account{"p", "u"}
	v := &vault{secrets: map[Account]string{a: "r0"}}
	calls := 0
	provider := refreshFunc(func(account Account, secret string) (Tokens, error) {
		if account != a || secret != fmt.Sprintf("r%d", calls) {
			t.Error("credencial desatualizada")
		}
		calls++
		return Tokens{a, fmt.Sprintf("id%d", calls), fmt.Sprintf("r%d", calls), now.Add(time.Hour)}, nil
	})
	m := NewManager(v, provider, clock)
	check := func(rejected string, want int) {
		t.Helper()
		var wg sync.WaitGroup
		for range 32 {
			wg.Go(func() {
				id, err := m.IDToken(t.Context(), a, rejected)
				if err != nil || id != fmt.Sprintf("id%d", want) {
					t.Errorf("sessão incorreta, erro %v", err)
				}
			})
		}
		wg.Wait()
		if calls != want {
			t.Fatalf("renovações %d, esperado %d", calls, want)
		}
	}
	check("", 1)
	check("id1", 2)
	now = now.Add(59 * time.Minute)
	check("", 3)
	m = NewManager(v, provider, clock)
	check("", 4)
}

func TestRotationWhileVaultLocks(t *testing.T) {
	a := Account{"p", "u"}
	v := &vault{secrets: map[Account]string{a: "antiga"}}
	calls := 0
	m := NewManager(v, refreshFunc(func(Account, string) (Tokens, error) {
		calls++
		v.blocked = true
		return Tokens{a, "id", "nova", time.Now().Add(time.Hour)}, nil
	}), time.Now)
	if id, err := m.IDToken(t.Context(), a, ""); err != ErrVault || id != "" {
		t.Fatal("falha de gravação não protegida")
	}
	v.blocked = false
	if id, err := m.IDToken(t.Context(), a, ""); err != nil || id != "id" || calls != 1 || v.secrets[a] != "nova" {
		t.Fatal("rotação não recuperada")
	}
}

func TestAccountIsolation(t *testing.T) {
	a, b, c := Account{"p", "u"}, Account{"q", "u"}, Account{"p", "v"}
	v := &vault{secrets: map[Account]string{a: "a", b: "b", c: "c"}}
	calls := 0
	m := NewManager(v, refreshFunc(func(account Account, secret string) (Tokens, error) {
		calls++
		switch calls {
		case 1:
			return Tokens{}, errors.New(secret)
		case 2:
			return Tokens{b, "id", "outra", time.Now().Add(time.Hour)}, nil
		case 3:
			return Tokens{}, ErrReauth
		}
		return Tokens{account, "id" + secret, "", time.Now().Add(time.Hour)}, nil
	}), time.Now)
	for _, tc := range []struct {
		account Account
		id      string
		err     error
	}{
		{Account{}, "", ErrAccount}, {Account{"q", "v"}, "", ErrSignedOut},
		{a, "", ErrRefresh}, {a, "", ErrRefresh}, {a, "", ErrReauth}, {a, "", ErrReauth},
		{b, "idb", nil}, {c, "idc", nil},
	} {
		id, err := m.IDToken(t.Context(), tc.account, "")
		if err != tc.err || id != tc.id {
			t.Fatalf("resultado inesperado na chamada %d", calls)
		}
	}
	if calls != 5 || v.secrets[a] != "a" {
		t.Fatal("contas misturadas ou repetição após invalidação")
	}
}

func TestLoginAfterRevocation(t *testing.T) {
	a := Account{"p", "u"}
	v := &vault{secrets: map[Account]string{a: "antiga"}}
	now := time.Unix(100, 0)
	m := NewManager(v, refreshFunc(func(Account, string) (Tokens, error) { return Tokens{}, ErrReauth }), func() time.Time { return now })
	ctx := t.Context()
	if _, err := m.IDToken(ctx, a, ""); err != ErrReauth {
		t.Fatal(err)
	}
	next := Tokens{a, "id", "nova", now}
	if err := m.AcceptLogin(ctx, next); err != ErrReauth {
		t.Fatal("login vencido")
	}
	next.ExpiresAt = now.Add(time.Hour)
	v.blocked = true
	if err := m.AcceptLogin(ctx, next); err != ErrVault {
		t.Fatal(err)
	}
	if _, err := m.IDToken(ctx, a, ""); err != ErrReauth {
		t.Fatal("login ativado sem persistência")
	}
	v.blocked = false
	if err := m.AcceptLogin(ctx, next); err != nil {
		t.Fatal(err)
	}
	if id, err := m.IDToken(ctx, a, ""); err != nil || id != "id" || v.secrets[a] != "nova" {
		t.Fatal("falha ao reautenticar")
	}
}
