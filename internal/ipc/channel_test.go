package ipc

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestInstanceAuthentication(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	start := func() (*Server, []byte) {
		s, err := Listen(dir, 2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := s.Close(); err != nil {
				t.Error(err)
			}
		})
		data, err := os.ReadFile(filepath.Join(dir, credentialFile))
		if err != nil || len(data) != 68 || string(data[:36]) != s.Events.Status().Cursor.InstanceID {
			t.Fatal("credencial inválida")
		}
		return s, data[36:]
	}
	first, old := start()
	if other, err := Listen(dir, 2); err == nil {
		other.Close()
		t.Fatal("segunda instância substituiu a primeira")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("diretório não removido", err)
	}
	second, current := start()
	id := second.Events.Status().Cursor.InstanceID
	if bytes.Equal(old, current) || id == first.Events.Status().Cursor.InstanceID {
		t.Fatal("instância ou token reutilizado")
	}
	for _, tc := range []struct {
		name   string
		secret []byte
		want   codes.Code
	}{
		{"ausente", nil, codes.Unauthenticated}, {"inválida", make([]byte, 32), codes.Unauthenticated}, {"antiga", old, codes.Unauthenticated}, {"atual", current, codes.OK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			conn, err := connect(dir, id, tc.secret)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			c := v1.NewSupervisorServiceClient(conn)
			_, err = c.GetStatus(ctx, &v1.GetStatusRequest{})
			if status.Code(err) != tc.want {
				t.Fatal("consulta", status.Code(err))
			}
			stream, err := c.WatchStatus(ctx, &v1.WatchStatusRequest{})
			if err == nil {
				_, err = stream.Recv()
			}
			if status.Code(err) != tc.want {
				t.Fatal("assinatura", status.Code(err))
			}
			_, err = c.Start(ctx, &v1.StartRequest{})
			want := tc.want
			if want == codes.OK {
				want = codes.Unimplemented
			}
			if status.Code(err) != want {
				t.Fatal("comando", status.Code(err))
			}
		})
	}
}

func TestInvalidCredentialFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	if err := makePrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, credentialFile), []byte("incompleta"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Dial(dir); !errors.Is(err, ErrUnsafe) {
		t.Fatal("credencial truncada aceita")
	}
}
