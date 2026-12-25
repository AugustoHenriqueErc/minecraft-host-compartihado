package ipc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnixPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	s, err := Listen(dir, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	token := filepath.Join(dir, credentialFile)
	socket := filepath.Join(dir, "supervisor.sock")
	for path, want := range map[string]os.FileMode{dir: os.ModeDir | 0700, token: 0600, socket: os.ModeSocket | 0600} {
		info, err := os.Lstat(path)
		if err != nil || info.Mode() != want {
			t.Fatal("tipo ou permissão incorreta", path)
		}
	}
	for _, path := range []string{dir, token} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.Chmod(path, info.Mode().Perm()|0040); err != nil {
			t.Fatal(err)
		}
		if _, err = Dial(dir); err != ErrUnsafe {
			t.Fatal("acesso compartilhado aceito")
		}
		if err = os.Chmod(path, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(filepath.Dir(dir), "link")
	if err = os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	if _, err = Dial(link); err != ErrUnsafe {
		t.Fatal("link aceito")
	}
}
