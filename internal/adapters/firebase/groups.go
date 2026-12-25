package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

type TokenSource interface {
	IDToken(context.Context, auth.Account, string) (string, error)
}

type Registry struct {
	project, base string
	tokens        TokenSource
	http          *http.Client
}

var databaseHost = regexp.MustCompile(`^[a-z0-9-]+(\.firebaseio\.com|\.[a-z0-9-]+\.firebasedatabase\.app)$`)

func NewRegistry(project, host string, tokens TokenSource) (*Registry, error) {
	if project == "" || !databaseHost.MatchString(host) || tokens == nil {
		return nil, session.ErrInvalid
	}
	return &Registry{project: project, base: "https://" + host, tokens: tokens, http: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (r *Registry) request(ctx context.Context, c group.Command, method, path string, query url.Values, body []byte, out any) error {
	return r.exchange(ctx, c, method, path, query, body, out, nil)
}

// tag recebe a versão na leitura e condiciona a escrita seguinte.
func (r *Registry) exchange(ctx context.Context, c group.Command, method, path string, query url.Values, body []byte, out any, tag *string) error {
	if !c.Valid() || c.Key.ProjectID != r.project {
		return session.ErrInvalid
	}
	return r.exchangeAccount(ctx, auth.Account{ProjectID: r.project, UID: c.UID}, method, path, query, body, out, tag)
}

func (r *Registry) exchangeAccount(ctx context.Context, account auth.Account, method, path string, query url.Values, body []byte, out any, tag *string) error {
	token, err := r.tokens.IDToken(ctx, account, "")
	if err != nil {
		return err
	}
	if token == "" {
		return auth.ErrSignedOut
	}
	if query == nil {
		query = url.Values{}
	}
	query.Set("auth", token)
	req, err := http.NewRequestWithContext(ctx, method, r.base+"/"+path+".json?"+query.Encode(), bytes.NewReader(body))
	if err != nil {
		return session.ErrInvalid
	}
	if method == http.MethodGet && tag != nil {
		req.Header.Set("X-Firebase-ETag", "true")
	}
	if method == http.MethodPut {
		match := "null_etag"
		if tag != nil {
			if *tag == "" || *tag == "*" {
				return session.ErrInvalid
			}
			match = *tag
		}
		req.Header.Set("If-Match", match)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := r.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return session.ErrOffline
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401, 403:
		return session.ErrDenied
	case 412:
		return session.ErrExists
	case 200:
		if method == http.MethodGet && tag != nil {
			*tag = res.Header.Get("ETag")
			if *tag == "" {
				return session.ErrOffline
			}
		}
		if out != nil && json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) != nil {
			return session.ErrOffline
		}
		return nil
	default:
		return session.ErrOffline
	}
}

func (r *Registry) CheckOwner(ctx context.Context, c group.Creation) error {
	var owner string
	err := r.request(ctx, c, http.MethodGet, "bootstrap/ownerUid", nil, nil, &owner)
	if err == session.ErrDenied || (err == nil && owner != c.UID) {
		return group.ErrBootstrap
	}
	return err
}

func (r *Registry) Lookup(ctx context.Context, c group.Creation) (string, error) {
	var record *struct{ OwnerUID, CreationID string }
	if err := r.request(ctx, c, http.MethodGet, "groups/"+c.Key.GroupID, nil, nil, &record); err != nil {
		return "", err
	}
	if record == nil {
		return "", nil
	}
	if record.OwnerUID != c.UID || record.CreationID == "" {
		return "", group.ErrBootstrap
	}
	return record.CreationID, nil
}

func (r *Registry) Insert(ctx context.Context, c group.Creation) error {
	body, err := json.Marshal(map[string]any{"ownerUid": c.UID, "creationId": c.OperationID, "state": map[string]any{"schema": 1, "generation": 0, "phase": "FREE"}})
	if err != nil {
		return session.ErrInvalid
	}
	return r.request(ctx, c, http.MethodPut, "groups/"+c.Key.GroupID, nil, body, nil)
}
