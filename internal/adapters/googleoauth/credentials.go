// Package googleoauth lê a configuração local dos clientes do Google.
package googleoauth

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"runtime"
)

var errFile = errors.New("configuração local do Google inválida ou desprotegida")
var desktopID = regexp.MustCompile(`^[0-9]+-[a-zA-Z0-9_-]+\.apps\.googleusercontent\.com$`)
var safeValue = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func Read(path string, dst any) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return errFile
	}
	f, err := os.Open(path)
	if err != nil {
		return errFile
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return errFile
	}
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	defer clear(data)
	if err != nil || len(data) > limit || json.Unmarshal(data, dst) != nil {
		return errFile
	}
	return nil
}

func Desktop(path, project string) (string, string, error) {
	var doc struct {
		Installed struct {
			Project string `json:"project_id"`
			ID      string `json:"client_id"`
			Secret  string `json:"client_secret"`
		} `json:"installed"`
	}
	if Read(path, &doc) != nil {
		return "", "", errFile
	}
	d := doc.Installed
	if project == "" || d.Project != project || !desktopID.MatchString(d.ID) || !safeValue.MatchString(d.Secret) {
		return "", "", errFile
	}
	return d.ID, d.Secret, nil
}
