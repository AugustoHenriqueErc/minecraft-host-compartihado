//go:build compatibility

package integration_test

import (
	"archive/tar"
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/client"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/testkit/coordinator"
	"github.com/google/uuid"
)

// O ensaio optativo exige o histórico Git local e dependências já presentes no cache.
func TestPreviousClientProtocol(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	legacy := buildPreviousIPC(t, ctx)
	t.Run("previous-client", func(t *testing.T) {
		r := request(key)
		r.InstallationID, r.WorldID, r.SessionID = uuid.NewString(), uuid.Must(uuid.NewV7()).String(), uuid.NewString()
		base := uuid.Must(uuid.NewV7()).String()
		memory := coordinator.New(time.Now)
		check(t, memory.Init(key, r.UID))
		lease, err := memory.Reserve(r)
		check(t, err)
		lease = advance(t, memory, lease, session.Uploading)
		check(t, memory.Publish(lease, session.Revision{ID: base, ObjectID: uuid.NewString(), SessionID: lease.SessionID}))
		f := &files{local: t.TempDir(), remote: t.TempDir()}
		m := &match{r: r, remote: &remote{Memory: memory}, local: f.local}
		journal := db(t, t.TempDir())
		controller := supervisor.NewController(r.InstallationID, journal, m, m.remote, m, m, f, time.Now)
		w := supervisor.World{Key: key, WorldID: r.WorldID}
		start, err := controller.Submit(ctx, supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: base})
		check(t, err)
		stop, err := controller.Submit(ctx, supervisor.Command{World: w, RequestID: uuid.NewString(), SessionID: start.Lease.SessionID})
		check(t, err)
		run := filepath.Join(t.TempDir(), "run")
		server, err := ipc.ListenWithController(run, 8, controller)
		check(t, err)
		defer server.Close()
		check(t, server.Events.Publish(supervisor.Running))
		cmd := exec.CommandContext(ctx, legacy, "client", run, key.ProjectID, key.GroupID, r.WorldID, stop.RequestID, stop.ID)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("cliente anterior: %v\n%s", err, output)
		}
		if m.starts != 1 || m.stops != 1 || f.uploads != 1 {
			t.Fatal("consulta repetiu efeitos")
		}
	})
	t.Run("previous-server", func(t *testing.T) {
		run := filepath.Join(t.TempDir(), "run")
		cmd := exec.CommandContext(ctx, legacy, "server", run)
		in, err := cmd.StdinPipe()
		check(t, err)
		out, err := cmd.StdoutPipe()
		check(t, err)
		var diagnostic bytes.Buffer
		cmd.Stderr = &diagnostic
		check(t, cmd.Start())
		defer func() {
			in.Close()
			if err := cmd.Wait(); err != nil {
				t.Errorf("servidor anterior: %v\n%s", err, diagnostic.String())
			}
		}()
		line, err := bufio.NewReader(out).ReadString('\n')
		check(t, err)
		if line != "ready\n" {
			t.Fatal("servidor anterior não confirmou abertura")
		}
		c, err := client.Open(run)
		check(t, err)
		defer c.Close()
		state, err := c.Status(ctx)
		check(t, err)
		if state.State != supervisor.Running {
			t.Fatal(state)
		}
		end := errors.New("snapshot recebido")
		err = c.Watch(ctx, supervisor.Cursor{}, func(snapshot supervisor.Update) error {
			if snapshot != state {
				return errors.New("snapshot divergente")
			}
			return end
		})
		if !errors.Is(err, end) {
			t.Fatal(err)
		}
		w := supervisor.World{Key: key, WorldID: uuid.Must(uuid.NewV7()).String()}
		command := supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: uuid.Must(uuid.NewV7()).String()}
		pending, err := c.Submit(ctx, command)
		var failure *client.CommandError
		if !errors.As(err, &failure) || failure.Code != "NOT_READY" || pending.RequestID != command.RequestID {
			t.Fatal(pending, err)
		}
		_, err = c.AcknowledgeIsolation(ctx, w, uuid.NewString(), true)
		if !errors.As(err, &failure) || failure.Code != "NOT_READY" {
			t.Fatal("RPC novo não recusado", err)
		}
	})
}

func buildPreviousIPC(t *testing.T, ctx context.Context) string {
	t.Helper()
	// Snapshot anterior aos campos session_id/publication_id e ao RPC de isolamento.
	archive, err := exec.CommandContext(ctx, "git", "-C", "../..", "archive", "--format=tar", "7316fa9593e1bc7c190cf5f4ad8995844eb33cb2", "go.mod", "go.sum", "internal").Output()
	check(t, err)
	dir := t.TempDir()
	reader := tar.NewReader(bytes.NewReader(archive))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		check(t, err)
		if !filepath.IsLocal(header.Name) {
			t.Fatal("caminho inválido no snapshot")
		}
		path := filepath.Join(dir, filepath.FromSlash(header.Name))
		switch header.Typeflag {
		case tar.TypeXGlobalHeader:
			continue
		case tar.TypeDir:
			check(t, os.MkdirAll(path, 0700))
		case tar.TypeReg:
			check(t, os.MkdirAll(filepath.Dir(path), 0700))
			data, err := io.ReadAll(reader)
			check(t, err)
			check(t, os.WriteFile(path, data, 0600))
		default:
			t.Fatal("tipo inesperado no snapshot")
		}
	}
	helper, err := os.ReadFile(filepath.Join("testdata", "legacy-client", "main.go"))
	check(t, err)
	check(t, os.MkdirAll(filepath.Join(dir, "cmd", "compatibility"), 0700))
	check(t, os.WriteFile(filepath.Join(dir, "cmd", "compatibility", "main.go"), helper, 0600))
	bin := filepath.Join(dir, "legacy-ipc.exe")
	cmd := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", bin, "./cmd/compatibility")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOSUMDB=off", "GOWORK=off", "GOTOOLCHAIN=local")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build do snapshot anterior: %v\n%s", err, output)
	}
	return bin
}
