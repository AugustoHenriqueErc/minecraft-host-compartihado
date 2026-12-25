package ipc

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsPrivateAccess(t *testing.T) {
	if localPath(`\\servidor\pasta\run`) {
		t.Fatal("caminho de rede aceito")
	}
	dir := filepath.Join(t.TempDir(), "run")
	s, err := Listen(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !private(dir, true) || !private(filepath.Join(dir, credentialFile), false) {
		t.Fatal("ACL da instância inválida")
	}
	// Exercitar uma ACL compartilhada apenas em um diretório vazio.
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	dummy := filepath.Join(t.TempDir(), "dummy")
	if err = makePrivateDir(dummy); err != nil {
		t.Fatal(err)
	}
	if err = windows.SetNamedSecurityInfo(dummy, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
	if private(dummy, true) {
		t.Fatal("ACL compartilhada aceita")
	}
}
