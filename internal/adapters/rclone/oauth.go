package rclone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var desktopID = regexp.MustCompile(`^[0-9]+-[a-zA-Z0-9_-]+\.apps\.googleusercontent\.com$`)
var safeValue = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func desktop(path, project, folder string) (string, []byte, error) {
	if !safeValue.MatchString(folder) || folder == "root" || folder == "appDataFolder" {
		return "", nil, ErrDriveFolder
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return "", nil, ErrOAuthClient
	}
	f, err := os.Open(path)
	if err != nil {
		return "", nil, ErrOAuthClient
	}
	defer f.Close()
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	defer clear(data)
	var doc struct {
		Installed struct {
			Project string `json:"project_id"`
			ID      string `json:"client_id"`
			Secret  string `json:"client_secret"`
		} `json:"installed"`
	}
	if err != nil || len(data) > limit || json.Unmarshal(data, &doc) != nil {
		return "", nil, ErrOAuthClient
	}
	d := doc.Installed
	if project == "" || d.Project != project || !desktopID.MatchString(d.ID) || !safeValue.MatchString(d.Secret) {
		return "", nil, ErrOAuthClient
	}
	var ini bytes.Buffer
	for _, name := range []string{"m2ba", "m2bb"} {
		fmt.Fprintf(&ini, "[%s]\ntype = drive\nclient_id = %s\nclient_secret = %s\nscope = drive\nroot_folder_id = %s\n\n", name, d.ID, d.Secret, folder)
	}
	return d.ID, ini.Bytes(), nil
}

// AuthorizePair exige um arquivo novo e exclusivo para o ensaio entre contas.
func (c *Client) AuthorizePair(ctx context.Context, path, project, folder string, notify func(string)) (string, error) {
	id, initial, err := desktop(path, project, folder)
	if err != nil {
		return "", err
	}
	err = c.config.prepare(ctx, initial)
	clear(initial)
	if err != nil {
		return "", err
	}
	if err = authorizePair(ctx, c, id, folder, notify, http.DefaultTransport); err != nil {
		return "", err
	}
	return id, nil
}

func authorizePair(ctx context.Context, c streamer, id, folder string, notify func(string), transport http.RoundTripper) error {
	for _, name := range []string{"m2ba", "m2bb"} {
		notify(name)
		// Sem token anterior, as perguntas são navegador local e Drive institucional.
		if err := c.stream(ctx, strings.NewReader("y\nn\n"), io.Discard, "config", "reconnect", name+":"); err != nil {
			return err
		}
		o := Objects{client: c, remote: name + ":", drive: &DriveRemote{Name: name, FolderID: folder, ClientID: id}}
		if _, err := o.DriveSpace(ctx); err != nil {
			return err
		}
	}
	return distinctAccounts(ctx, c, "m2ba", "m2bb", transport)
}

func distinctAccounts(ctx context.Context, c streamer, a, b string, transport http.RoundTripper) error {
	first, err := permissionID(ctx, c, a, transport)
	if err != nil {
		return err
	}
	second, err := permissionID(ctx, c, b, transport)
	if err != nil {
		return err
	}
	if first == second {
		return errors.New("autorize duas contas Google distintas")
	}
	return nil
}

// O Drive do rclone v1.76.1 não oferece userinfo. Após about renovar o
// token, consultar apenas o ID do usuário, sem seguir redirecionamentos.
func permissionID(ctx context.Context, c streamer, name string, transport http.RoundTripper) (string, error) {
	var out bytes.Buffer
	defer func() { clear(out.Bytes()) }()
	if err := c.stream(ctx, nil, &out, "config", "show", name+":"); err != nil {
		return "", err
	}
	var token struct {
		Access string `json:"access_token"`
	}
	for line := range bytes.Lines(out.Bytes()) {
		key, v, ok := bytes.Cut(line, []byte("="))
		if ok && string(bytes.TrimSpace(key)) == "token" {
			if json.Unmarshal(v, &token) != nil {
				return "", ErrDriveAuthorization
			}
			break
		}
	}
	if token.Access == "" {
		return "", ErrDriveAuthorization
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/drive/v3/about?fields=user(permissionId)", nil)
	if err != nil {
		return "", ErrDriveAuthorization
	}
	req.Header.Set("Authorization", "Bearer "+token.Access)
	res, err := transport.RoundTrip(req)
	if err != nil {
		return "", ErrDriveAuthorization
	}
	defer res.Body.Close()
	var about struct{ User struct{ PermissionID string } }
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&about) != nil || strings.TrimSpace(about.User.PermissionID) == "" {
		return "", ErrDriveAuthorization
	}
	return about.User.PermissionID, nil
}
