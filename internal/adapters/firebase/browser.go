package firebase

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"golang.org/x/oauth2"
)

// Login usa um cliente OAuth de computador. O supervisor abre o navegador
// e só devolve a identidade após o cofre confirmar a gravação.
func (c *Client) Login(ctx context.Context, m *auth.Manager, required auth.Account, openBrowser func(string) error) (Identity, error) {
	if err := ctx.Err(); err != nil {
		return Identity{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return Identity{}, ErrLogin
	}
	host := listener.Addr().String()
	cfg := oauth2.Config{ClientID: c.clientID, ClientSecret: c.clientSecret, RedirectURL: "http://" + host + "/callback", Scopes: []string{"openid", "email"},
		Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}}
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	result := make(chan string, 1)
	var received atomic.Bool
	server := &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		q := r.URL.Query()
		if r.Method != "GET" || r.Host != host || r.URL.Path != "/callback" || q.Get("state") != state {
			http.Error(w, "Retorno inválido", 400)
			return
		}
		code := q.Get("code")
		if q.Has("error") {
			code = ""
		}
		if !received.CompareAndSwap(false, true) {
			http.Error(w, "Retorno já recebido", 409)
			return
		}
		io.WriteString(w, "Volte ao Minehost para conferir o resultado.")
		result <- code
	})
	done := make(chan struct{})
	go func() { defer close(done); _ = server.Serve(listener) }()
	defer server.Close()
	if err := openBrowser(cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))); err != nil {
		return Identity{}, ErrLogin
	}
	select {
	case <-done:
		return Identity{}, ErrLogin
	case <-ctx.Done():
		return Identity{}, ctx.Err()
	case code := <-result:
		if code == "" {
			return Identity{}, ErrLogin
		}
		token, err := cfg.Exchange(context.WithValue(ctx, oauth2.HTTPClient, c.http), code, oauth2.VerifierOption(verifier))
		if ctx.Err() != nil {
			return Identity{}, ctx.Err()
		}
		if err != nil {
			return Identity{}, ErrLogin
		}
		id, _ := token.Extra("id_token").(string)
		if id == "" {
			return Identity{}, ErrLogin
		}
		return c.signIn(ctx, m, required, id)
	}
}
