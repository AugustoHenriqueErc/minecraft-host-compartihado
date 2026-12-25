package ipc

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"syscall"
)

func localPath(dir string) bool { return filepath.IsAbs(dir) }

func makePrivateDir(dir string) error { return os.Mkdir(dir, 0700) }

func private(path string, dir bool) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return false
	}
	if dir {
		return info.IsDir() && info.Mode().Perm() == 0700
	}
	return info.Mode().IsRegular() && info.Mode().Perm() == 0600
}

func listenLocal(dir, _ string) (net.Listener, error) {
	path := filepath.Join(dir, "supervisor.sock")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err = os.Chmod(path, 0600); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

func dialLocal(ctx context.Context, dir, _ string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", filepath.Join(dir, "supervisor.sock"))
}
