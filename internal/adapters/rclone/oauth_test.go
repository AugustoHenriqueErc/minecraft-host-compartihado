package rclone

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeDesktop(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "oauth.json")
	if err := os.WriteFile(path, []byte(`{"installed":{"project_id":"demo","client_id":"123-demo.apps.googleusercontent.com","client_secret":"segredo-ficticio"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDesktop(t *testing.T) {
	path := fakeDesktop(t)
	_, ini, err := desktop(path, "demo", "pasta_1")
	if err != nil || bytes.Count(ini, []byte("root_folder_id = pasta_1\n")) != 2 || bytes.Count(ini, []byte("client_secret = segredo-ficticio\n")) != 2 {
		t.Fatal("remotos incompletos")
	}
	c, _ := newConfig(t)
	if err = c.prepare(t.Context(), ini); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(mustRead(t, c.path), "segredo-ficticio") {
		t.Fatal("segredo exposto")
	}
	if err = c.prepare(t.Context(), ini); !errors.Is(err, os.ErrExist) {
		t.Fatal("substituiu configuração")
	}
	for _, folder := range []string{"root", "appDataFolder", "x\ntoken = x", "https://drive.google.com"} {
		if _, _, err = desktop(path, "demo", folder); err != ErrDriveFolder {
			t.Fatal("pasta aceita")
		}
	}
	if _, _, err = desktop(path, "outro", "pasta"); err != ErrOAuthClient {
		t.Fatal("projeto incorreto")
	}
	for _, bad := range []string{`{"web":{}}`, `{"installed":{"project_id":"demo","client_id":"123-demo.apps.googleusercontent.com","client_secret":"x\ntoken = y"}}`, `{segredo`} {
		if err = os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err = desktop(path, "demo", "pasta"); err != ErrOAuthClient {
			t.Fatal("JSON aceito")
		}
	}
}

type accounts struct{ same, redirect bool }

func (a accounts) stream(_ context.Context, in io.Reader, w io.Writer, args ...string) error {
	if len(args) == 3 && args[0] == "config" && args[1] == "reconnect" && (args[2] == "m2ba:" || args[2] == "m2bb:") {
		responses, err := io.ReadAll(in)
		if err == nil && string(responses) == "y\nn\n" {
			return nil
		}
		return errors.New("respostas inesperadas")
	}
	if len(args) == 3 && args[0] == "about" && args[1] == "--json" {
		_, err := io.WriteString(w, `{"free":100}`)
		return err
	}
	if len(args) != 3 || args[0] != "config" || args[1] != "show" || args[2] != "m2ba:" && args[2] != "m2bb:" {
		return errors.New("comando inesperado")
	}
	_, err := fmt.Fprintf(w, "type = drive\nclient_id = cliente\nclient_secret = ficticio\nroot_folder_id = pasta\ntoken = {\"access_token\":\"teste-%s\"}\n", args[2])
	return err
}
func (a accounts) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != "GET" || r.URL.Host != "www.googleapis.com" || r.URL.Query().Get("fields") != "user(permissionId)" {
		return nil, errors.New("consulta inesperada")
	}
	id := "1"
	switch r.Header.Get("Authorization") {
	case "Bearer teste-m2ba:":
	case "Bearer teste-m2bb:":
		if !a.same {
			id = "2"
		}
	default:
		return nil, errors.New("token inesperado")
	}
	status := 200
	if a.redirect {
		status = 302
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"user":{"permissionId":"` + id + `"}}`))}, nil
}

func TestDistinctAccounts(t *testing.T) {
	for _, a := range []accounts{{}, {same: true}, {redirect: true}} {
		var names []string
		err := authorizePair(t.Context(), a, "cliente", "pasta", func(name string) { names = append(names, name) }, a)
		if strings.Join(names, ",") != "m2ba,m2bb" {
			t.Fatal("ordem inesperada")
		}
		if (err != nil) != (a.same || a.redirect) {
			t.Fatal("identidade incorreta")
		}
	}
}
