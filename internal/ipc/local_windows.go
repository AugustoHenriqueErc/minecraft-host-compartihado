package ipc

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func localPath(dir string) bool {
	volume := filepath.VolumeName(dir)
	if !filepath.IsAbs(dir) || len(volume) != 2 || volume[1] != ':' {
		return false
	}
	root, err := windows.UTF16PtrFromString(volume + "\\")
	if err != nil {
		return false
	}
	kind := windows.GetDriveType(root)
	return kind == windows.DRIVE_FIXED || kind == windows.DRIVE_RAMDISK
}

func currentSID() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid, nil
}

func makePrivateDir(dir string) error {
	sid, err := currentSID()
	if err != nil {
		return err
	}
	id := sid.String()
	sd, err := windows.SecurityDescriptorFromString("O:" + id + "D:P(A;OICI;FA;;;" + id + ")")
	if err != nil {
		return err
	}
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	return windows.CreateDirectory(path, &sa)
}

func private(path string, dir bool) bool {
	info, err := os.Lstat(path)
	if err != nil || info.IsDir() != dir || (!dir && !info.Mode().IsRegular()) {
		return false
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := windows.GetFileAttributes(name)
	if err != nil || attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return false
	}
	sid, err := currentSID()
	if err != nil {
		return false
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false
	}
	owner, _, err := sd.Owner()
	if err != nil || !owner.Equals(sid) {
		return false
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil || acl.AceCount != 1 {
		return false
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if windows.GetAce(acl, 0, &ace) != nil || ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return false
	}
	return (*windows.SID)(unsafe.Pointer(&ace.SidStart)).Equals(sid)
}

const pipePrefix = `\\.\pipe\minehost-supervisor-`

func listenLocal(_, id string) (net.Listener, error) {
	sid, err := currentSID()
	if err != nil {
		return nil, err
	}
	// go-winio também define FILE_PIPE_REJECT_REMOTE_CLIENTS.
	return winio.ListenPipe(pipePrefix+id, &winio.PipeConfig{SecurityDescriptor: "D:P(A;;GA;;;" + sid.String() + ")"})
}

func dialLocal(ctx context.Context, _, id string) (net.Conn, error) {
	return winio.DialPipeContext(ctx, pipePrefix+id)
}
