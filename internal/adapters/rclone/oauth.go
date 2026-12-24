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

func validFolderID(folder string) bool {
	return safeValue.MatchString(folder) && folder != "root" && folder != "appDataFolder"
}

func desktop(path, project, folder string) (string, []byte, error) {
	if !validFolderID(folder) {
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
	return checkPair(ctx, c, "m2ba", "m2bb", folder, transport)
}

type folderMetadata struct {
	ID, MimeType, DriveID string
	Trashed               *bool
	Capabilities          struct{ CanListChildren, CanAddChildren bool }
	Permissions           []struct{ ID, Type, Role string }
}

var errDriveQuery = errors.New("consulta ao Drive inconclusiva. Tente novamente")
var errFolderAccess = errors.New("confira o acesso à pasta privada do Meu Drive e conceda edição individual às duas contas")

func checkPair(ctx context.Context, c streamer, a, b, folder string, transport http.RoundTripper) error {
	if !validFolderID(folder) {
		return ErrDriveFolder
	}
	var ids [2]string
	var files [2]folderMetadata
	for i, name := range []string{a, b} {
		token, err := accessToken(ctx, c, name)
		if err != nil {
			return err
		}
		var about struct{ User struct{ PermissionID string } }
		if err = driveGet(ctx, transport, token, "about?fields=user(permissionId)", &about); err != nil {
			return fmt.Errorf("conta %d: %w", i+1, err)
		}
		ids[i] = strings.TrimSpace(about.User.PermissionID)
		if ids[i] == "" {
			return ErrDriveAuthorization
		}
		file := &files[i]
		path := "files/" + folder + "?fields=id,mimeType,driveId,trashed,capabilities(canListChildren,canAddChildren),permissions(id,type,role)&supportsAllDrives=true"
		if err = driveGet(ctx, transport, token, path, file); err != nil {
			return fmt.Errorf("pasta da conta %d: %w", i+1, err)
		}
		if file.ID != folder || file.MimeType != "application/vnd.google-apps.folder" || file.DriveID != "" || file.Trashed == nil || *file.Trashed {
			return ErrDriveFolder
		}
		if !file.Capabilities.CanListChildren || !file.Capabilities.CanAddChildren {
			return fmt.Errorf("conta %d: %w", i+1, errFolderAccess)
		}
	}
	if ids[0] == ids[1] {
		return errors.New("autorize duas contas Google distintas")
	}
	// Apenas quem pode compartilhar recebe a lista completa de permissões.
	verified := false
	for _, file := range files {
		if file.Permissions == nil {
			continue
		}
		editors := map[string]bool{}
		for _, p := range file.Permissions {
			if p.Type != "user" {
				return errFolderAccess
			}
			if p.Role == "owner" || p.Role == "writer" {
				editors[p.ID] = true
			}
		}
		if !editors[ids[0]] || !editors[ids[1]] {
			return errFolderAccess
		}
		verified = true
	}
	if !verified {
		return errors.New("não foi possível conferir o compartilhamento. Inclua o proprietário entre as duas contas")
	}
	return nil
}

// O Drive do rclone v1.76.1 não oferece userinfo. Ler o token após about renová-lo.
func accessToken(ctx context.Context, c streamer, name string) (string, error) {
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
	return token.Access, nil
}

func driveGet(ctx context.Context, transport http.RoundTripper, token, path string, dest any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/drive/v3/"+path, nil)
	if err != nil {
		return ErrDriveAuthorization
	}
	req.Header.Set("Authorization", "Bearer "+token)
	// RoundTrip não segue redirecionamentos nem encaminha o token para outro destino.
	res, err := transport.RoundTrip(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errDriveQuery
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusUnauthorized:
		return ErrDriveAuthorization
	case http.StatusForbidden, http.StatusNotFound:
		if strings.HasPrefix(path, "files/") {
			return errFolderAccess
		}
	case http.StatusOK:
		data, err := io.ReadAll(io.LimitReader(res.Body, maxConfigSize+1))
		if err == nil && len(data) <= maxConfigSize && json.Unmarshal(data, dest) == nil {
			return nil
		}
	}
	return errDriveQuery
}
