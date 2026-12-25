// Package firebase integra o supervisor à autenticação REST do Firebase.
package firebase

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
)

var ErrLogin = errors.New("não foi possível confirmar o login Google no projeto Firebase")

type Identity struct {
	Account auth.Account
	Email   string
}

type Client struct {
	project, key, clientID, clientSecret string
	http                                 *http.Client
	now                                  func() time.Time
}

func NewClient(project, key, clientID, clientSecret string) (*Client, error) {
	if project == "" || key == "" || clientID == "" || clientSecret == "" {
		return nil, ErrLogin
	}
	return &Client{project: project, key: key, clientID: clientID, clientSecret: clientSecret, now: time.Now,
		http: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

type response struct {
	IDToken       string
	RefreshToken  string
	LocalID       string
	RenewedID     string `json:"id_token"`
	RenewedSecret string `json:"refresh_token"`
	UserID        string `json:"user_id"`
	Error         struct{ Message string }
}

func (c *Client) post(ctx context.Context, endpoint, kind, body string) (response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"?key="+url.QueryEscape(c.key), strings.NewReader(body))
	if err != nil {
		return response{}, auth.ErrRefresh
	}
	req.Header.Set("Content-Type", kind)
	res, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return response{}, ctx.Err()
		}
		return response{}, auth.ErrRefresh
	}
	defer res.Body.Close()
	var r response
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&r) != nil {
		return response{}, auth.ErrRefresh
	}
	if res.StatusCode == 400 {
		switch r.Error.Message {
		case "INVALID_REFRESH_TOKEN", "TOKEN_EXPIRED", "USER_DISABLED", "USER_NOT_FOUND":
			return response{}, auth.ErrReauth
		}
	}
	if res.StatusCode != 200 {
		return response{}, auth.ErrRefresh
	}
	return r, nil
}

// Os dados vêm exclusivamente da resposta HTTPS direta do Firebase.
// Esta leitura de campos não autentica tokens fornecidos por terceiros.
func (c *Client) session(uid, id, refresh string) (auth.Tokens, string, error) {
	var claims struct {
		Aud, Iss, Sub, Email string
		Exp                  int64
		Verified             bool `json:"email_verified"`
		Firebase             struct {
			Provider string `json:"sign_in_provider"`
		}
	}
	parts := strings.Split(id, ".")
	if len(parts) != 3 || parts[0] == "" || parts[2] == "" {
		return auth.Tokens{}, "", auth.ErrRefresh
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &claims) != nil || uid == "" || claims.Sub != uid ||
		claims.Aud != c.project || claims.Iss != "https://securetoken.google.com/"+c.project ||
		!claims.Verified || claims.Email == "" || claims.Firebase.Provider != "google.com" || !time.Unix(claims.Exp, 0).After(c.now()) {
		return auth.Tokens{}, "", auth.ErrRefresh
	}
	return auth.Tokens{Account: auth.Account{ProjectID: c.project, UID: uid}, IDToken: id, RefreshToken: refresh, ExpiresAt: time.Unix(claims.Exp, 0)}, claims.Email, nil
}

func (c *Client) Refresh(ctx context.Context, a auth.Account, secret string) (auth.Tokens, error) {
	if a.ProjectID != c.project || a.UID == "" || secret == "" {
		return auth.Tokens{}, auth.ErrAccount
	}
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {secret}}
	r, err := c.post(ctx, "https://securetoken.googleapis.com/v1/token", "application/x-www-form-urlencoded", form.Encode())
	if err != nil {
		return auth.Tokens{}, err
	}
	if r.UserID != a.UID {
		return auth.Tokens{}, auth.ErrRefresh
	}
	tokens, _, err := c.session(r.UserID, r.RenewedID, r.RenewedSecret)
	return tokens, err
}

func (c *Client) signIn(ctx context.Context, manager *auth.Manager, required auth.Account, googleID string) (Identity, error) {
	form := url.Values{"providerId": {"google.com"}, "id_token": {googleID}}
	body, _ := json.Marshal(map[string]any{"postBody": form.Encode(), "requestUri": "http://localhost", "returnSecureToken": true})
	r, err := c.post(ctx, "https://identitytoolkit.googleapis.com/v1/accounts:signInWithIdp", "application/json", string(body))
	if ctx.Err() != nil {
		return Identity{}, ctx.Err()
	}
	if err != nil || r.RefreshToken == "" {
		return Identity{}, ErrLogin
	}
	tokens, email, err := c.session(r.LocalID, r.IDToken, r.RefreshToken)
	if err != nil {
		return Identity{}, ErrLogin
	}
	if required != (auth.Account{}) && required != tokens.Account {
		return Identity{}, auth.ErrAccount
	}
	if err := manager.AcceptLogin(ctx, tokens); err != nil {
		return Identity{}, err
	}
	return Identity{tokens.Account, email}, nil
}

func (Client) String() string   { return "[cliente Firebase]" }
func (Client) GoString() string { return "[cliente Firebase]" }

// VerifiedEmail usa apenas o token recebido pelo gerenciador local do projeto.
func (c *Client) VerifiedEmail(ctx context.Context, m *auth.Manager, a auth.Account) (string, error) {
	id, err := m.IDToken(ctx, a, "")
	if err != nil {
		return "", err
	}
	_, email, err := c.session(a.UID, id, "")
	return email, err
}
