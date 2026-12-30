//go:build firebase && bootstrap

package firebase_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/filesystem"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/firebase"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/ziparchive"
	authpkg "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

type matchTransport struct {
	lose   atomic.Bool
	writes atomic.Int32
}

func (h *matchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host != "demo-minehost.firebaseio.com" || !strings.HasPrefix(req.URL.Path, "/groups/controller/") {
		return nil, session.ErrOffline
	}
	r := req.Clone(req.Context())
	r.Host, r.URL.Host, r.URL.Scheme = database, database, "http"
	r.URL.RawQuery += "&ns=" + namespace
	res, err := local.Transport.RoundTrip(r)
	if r.Method == "PATCH" && err == nil && res.StatusCode == 200 {
		h.writes.Add(1)
		// A resposta é perdida somente depois da gravação efetiva no emulador.
		if h.lose.CompareAndSwap(true, false) {
			res.Body.Close()
			return nil, io.ErrUnexpectedEOF
		}
	}
	return res, err
}

type matchFiles struct {
	root          string
	remote        *firebase.Match
	starts, stops atomic.Int32
	stopped       atomic.Pointer[session.Lease]
}

func (f *matchFiles) Start(r session.Request) error {
	s, err := f.remote.Read(r.Key, r.WorldID)
	if err != nil {
		return err
	}
	if s.Active.Request != r || s.Phase != session.Preparing {
		return session.ErrStale
	}
	f.starts.Add(1)
	return nil
}
func (f *matchFiles) Stop(l session.Lease, _ string) error {
	s, err := f.remote.Read(l.Key, l.WorldID)
	if err != nil {
		return err
	}
	if s.Active != l || l.Phase != session.Stopping {
		return session.ErrStale
	}
	f.stops.Add(1)
	f.stopped.Store(&l)
	return nil
}

func (f *matchFiles) Capture(l session.Lease, id string) (session.Capture, error) {
	if stopped := f.stopped.Load(); stopped == nil || *stopped != l || l.Phase != session.Stopping {
		return session.Capture{}, session.ErrStale
	}
	data := []byte(fmt.Sprintf("captura descartável %d", f.stops.Load()))
	var packed bytes.Buffer
	z := zip.NewWriter(&packed)
	entry, err := z.Create("level.dat")
	if err != nil {
		return session.Capture{}, err
	}
	if _, err = entry.Write(data); err != nil {
		return session.Capture{}, err
	}
	if err = z.Close(); err != nil {
		return session.Capture{}, err
	}
	return session.Capture{Size: int64(packed.Len()), UncompressedSize: int64(len(data)), Digest: fmt.Sprintf("%x", sha256.Sum256(packed.Bytes())), ProfileHash: strings.Repeat("b", 64), DriveAccount: "drive"}, os.WriteFile(filepath.Join(f.root, id+".zip"), packed.Bytes(), 0600)
}

type controllerObjects struct {
	localObjects
	world   string
	uploads atomic.Int32
}

func (c *controllerObjects) Upload(ctx context.Context, id string, r io.Reader, n int64) (storage.ObjectReference, error) {
	c.uploads.Add(1)
	ref, err := c.Store.Upload(ctx, id, r, n)
	ref.Path = "worlds/" + c.world + "/snapshots/" + id + ".zip"
	ref.FileID = "local"
	return ref, err
}

func TestBootstrapController(t *testing.T) {
	requireEmulators(t)
	owner, host := login(t, "controller-owner"), login(t, "controller-host")
	fixture := account{token: "owner"}
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	world, base, object := uuid.Must(uuid.NewV7()).String(), uuid.Must(uuid.NewV7()).String(), uuid.NewString()
	entry := fields{"sessionId": uuid.NewString(), "authorUid": owner.uid, "sha256": strings.Repeat("a", 64), "profileHash": strings.Repeat("b", 64), "bytes": 10, "uncompressedBytes": 15, "publishedAt": "2026-12-28T12:00:00Z", "object": fields{"objectId": object, "fileId": "first", "path": "worlds/" + world + "/snapshots/" + object + ".zip"}}
	fixture.call("PUT", "groups/controller", fields{"ownerUid": owner.uid, "creationId": "fixture", "members": fields{host.uid: fields{"role": "OPERATOR"}}, "state": cycleState{Schema: 1, Generation: 3, Phase: "FREE", Worlds: map[string]fields{world: {"name": "Casa", "head": base, "history": fields{base: entry}}}}}, "").expect(t, 200)
	transport := &matchTransport{}
	original := http.DefaultTransport
	http.DefaultTransport = transport
	defer func() { http.DefaultTransport = original }()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	reg, err := firebase.NewRegistry("demo-minehost", "demo-minehost.firebaseio.com", emulatorOwner{host})
	must(err)
	account := authpkg.Account{ProjectID: "demo-minehost", UID: host.uid}
	installation := uuid.NewString()
	authority, err := firebase.NewAuthority(reg, account, installation, hostEligibility{})
	must(err)
	files := &matchFiles{root: t.TempDir()}
	dir := t.TempDir()
	db, err := sqlite.Open(dir)
	must(err)
	defer func() { db.Close() }()
	now := time.Now().UTC()
	w := supervisor.World{Key: session.Key{ProjectID: "demo-minehost", GroupID: "controller"}, WorldID: world}
	must(db.SetQuota("drive", 1<<20, 0))
	must(db.SetGroupQuota("drive", w.Key, 1<<20))
	scope := session.Request{Key: w.Key, WorldID: world, UID: host.uid, InstallationID: installation}
	captures, err := ziparchive.NewCaptures(files.root, scope, strings.Repeat("b", 64), storage.ArchiveCheck{MaxBytes: 1 << 20, MaxFiles: 10, Required: []string{"level.dat"}, AllowedFiles: map[string]bool{"level.dat": true}})
	must(err)
	defer captures.Close()
	store, err := filesystem.New(t.TempDir())
	must(err)
	objects := &controllerObjects{localObjects: localObjects{store}, world: world}
	var remote *firebase.Match
	var controller *supervisor.Controller
	cut := &publicationCut{transport: transport}
	cut.lose.Store(true)
	compose := func() {
		stored, err := session.NewPublicationStorage(t.Context(), "drive", db, objects, captures, func() time.Time { return now })
		must(err)
		remote, err = firebase.NewMatch(t.Context(), reg, account, installation, stored)
		must(err)
		files.remote = remote
		cut.Match = remote
		controller = supervisor.NewController(installation, db, authority, cut, files, files, stored, func() time.Time { return now })
	}
	compose()
	for cycle := 0; cycle < 2; cycle++ {
		start := supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: base}
		// Também exercita a releitura após perder a resposta da reserva.
		transport.lose.Store(true)
		op, err := controller.Submit(t.Context(), start)
		must(err)
		if op.Status != session.Completed || op.Result != "STARTED" {
			t.Fatal(op)
		}
		_, err = controller.Submit(t.Context(), start)
		must(err)
		if files.starts.Load() != int32(cycle+1) {
			t.Fatal("início repetido")
		}
		bad := supervisor.Command{World: w, RequestID: uuid.NewString(), SessionID: uuid.NewString()}
		if _, err = controller.Submit(t.Context(), bad); !errors.Is(err, session.ErrStale) {
			t.Fatal(err)
		}
		stop := supervisor.Command{World: w, RequestID: uuid.NewString(), SessionID: op.Lease.SessionID}
		// O corte da publicação é instalado após o salvamento e a verificação.
		if _, err = controller.Submit(t.Context(), stop); !errors.Is(err, session.ErrUncertain) {
			t.Fatal(err)
		}
		stopped, err := controller.Lookup(t.Context(), w, stop.RequestID, "")
		must(err)
		pending, err := db.Get(stopped.PublicationID)
		must(err)
		if stopped.Result != "STOPPED" || pending.Status != session.Waiting || files.stops.Load() != int32(cycle+1) || objects.uploads.Load() != int32(cycle+1) {
			t.Fatal(stopped, pending)
		}
		before := transport.writes.Load()
		s, err := remote.Read(w.Key, w.WorldID)
		must(err)
		if s.Phase != session.Free || s.Generation != uint64(9+cycle*6) || s.Head != pending.Publication().Revision {
			t.Fatal(s)
		}
		base = s.Head.ID
		must(db.Close())
		db, err = sqlite.Open(dir)
		must(err)
		now = pending.Next
		compose()
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() { done <- controller.RecoverPublications(ctx) }()
		deadline := time.After(5 * time.Second)
		ticker := time.NewTicker(5 * time.Millisecond)
		for {
			recovered, readErr := db.Get(pending.ID)
			must(readErr)
			if recovered.Status == session.Completed {
				break
			}
			select {
			case err := <-done:
				t.Fatal(err)
			case <-deadline:
				t.Fatal("reconciliação não concluiu")
			case <-ticker.C:
			}
		}
		ticker.Stop()
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		_, err = controller.Submit(t.Context(), stop)
		must(err)
		if transport.writes.Load() != before || files.stops.Load() != int32(cycle+1) || objects.uploads.Load() != int32(cycle+1) {
			t.Fatal("retomada repetiu efeitos")
		}
	}
	// Sem perda de resposta, a mesma instância deve liberar o vínculo local.
	cut.lose.Store(false)
	for cycle := 0; cycle < 2; cycle++ {
		start := supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: base}
		op, err := controller.Submit(t.Context(), start)
		must(err)
		stop := supervisor.Command{World: w, RequestID: uuid.NewString(), SessionID: op.Lease.SessionID}
		_, err = controller.Submit(t.Context(), stop)
		must(err)
		s, err := remote.Read(w.Key, w.WorldID)
		must(err)
		if s.Phase != session.Free {
			t.Fatal(s)
		}
		base = s.Head.ID
	}
	// Exercita a CLI compilada pelo canal autenticado, sem acesso direto ao controlador.
	bin := filepath.Join(t.TempDir(), "minehost.exe")
	if output, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../../cmd/minehost").CombinedOutput(); err != nil {
		t.Fatal(err, string(output))
	}
	server, err := ipc.ListenWithController(filepath.Join(dir, "run"), 8, controller)
	must(err)
	defer func() { server.Close() }()
	must(server.Events.Publish(supervisor.Running))
	runCLI := func(code int, want string, args ...string) string {
		t.Helper()
		args = append(args, "--dir", dir, "--project", w.Key.ProjectID, "--group", w.Key.GroupID, "--world", w.WorldID)
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, args...)
		output, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code || !strings.Contains(string(output), want) {
			t.Fatalf("CLI: %v %s", err, output)
		}
		return string(output)
	}
	startRequest := uuid.NewString()
	started := runCLI(0, "Estado COMPLETED", "start", "--base", base, "--request-id", startRequest)
	sessionID := ""
	for _, line := range strings.Split(started, "\n") {
		if value, ok := strings.CutPrefix(line, "Sessão "); ok {
			sessionID = strings.TrimSpace(value)
		}
	}
	if sessionID == "" {
		t.Fatal(started)
	}
	starts, writes := files.starts.Load(), transport.writes.Load()
	runCLI(0, "Estado COMPLETED", "start", "--base", base, "--request-id", startRequest)
	runCLI(0, "Estado COMPLETED", "operation", startRequest, "--request")
	runCLI(1, "REQUEST_MISMATCH", "start", "--base", uuid.Must(uuid.NewV7()).String(), "--request-id", startRequest)
	if files.starts.Load() != starts || transport.writes.Load() != writes {
		t.Fatal("repetição pela CLI causou efeitos")
	}
	stopRequest := uuid.NewString()
	cut.lose.Store(true)
	stopped := runCLI(0, "Publicação ", "stop", sessionID, "--request-id", stopRequest)
	stopOp, err := db.LookupOperation(stopRequest, "")
	must(err)
	pending, err := db.Get(stopOp.PublicationID)
	must(err)
	if !strings.Contains(stopped, pending.ID) || pending.Status != session.Waiting || pending.Step != "PUBLISH" {
		t.Fatal(stopped, pending)
	}
	runCLI(0, "WAITING_RETRY", "operation", pending.ID)
	stops, uploads, writes := files.stops.Load(), objects.uploads.Load(), transport.writes.Load()
	runCLI(0, "Publicação ", "stop", sessionID, "--request-id", stopRequest)
	if files.stops.Load() != stops || objects.uploads.Load() != uploads || transport.writes.Load() != writes {
		t.Fatal("parada repetida pela CLI causou efeitos")
	}
	must(server.Close())
	must(db.Close())
	db, err = sqlite.Open(dir)
	must(err)
	now = pending.Next
	compose()
	server, err = ipc.ListenWithController(filepath.Join(dir, "run"), 8, controller)
	must(err)
	deadline := time.After(5 * time.Second)
	ticker := time.NewTicker(5 * time.Millisecond)
	for {
		op, err := db.Get(pending.ID)
		must(err)
		if op.Status == session.Completed {
			break
		}
		select {
		case <-deadline:
			t.Fatal("publicação não reconciliada após reinício IPC")
		case <-ticker.C:
		}
	}
	ticker.Stop()
	runCLI(0, "Estado COMPLETED", "operation", pending.ID)
	if files.stops.Load() != stops || objects.uploads.Load() != uploads || transport.writes.Load() != writes {
		t.Fatal("reinício IPC repetiu efeitos")
	}
	s, err := remote.Read(w.Key, w.WorldID)
	must(err)
	base = s.Head.ID
	must(server.Events.Publish(supervisor.Running))
	// Revogação impede novos comandos mesmo com a sessão Firebase autenticada.
	fixture.call("DELETE", "groups/controller/members/"+host.uid, nil, "").expect(t, 200)
	runCLI(1, "OPERATION_DENIED", "operation", startRequest, "--request")
	runCLI(1, "OPERATION_DENIED", "start", "--base", base)
	before := transport.writes.Load()
	if _, err = controller.Submit(t.Context(), supervisor.Command{World: w, RequestID: uuid.NewString(), BaseRevisionID: base}); !errors.Is(err, session.ErrDenied) {
		t.Fatal(err)
	}
	if transport.writes.Load() != before {
		t.Fatal("conta revogada escreveu")
	}
	raw, _ := json.Marshal(fields{"starts": files.starts.Load(), "stops": files.stops.Load(), "uploads": objects.uploads.Load(), "patches": before})
	t.Log(string(raw))
}

type publicationCut struct {
	*firebase.Match
	transport *matchTransport
	lose      atomic.Bool
}

func (c *publicationCut) Publish(l session.Lease, r session.Revision) error {
	c.transport.lose.Store(c.lose.Load())
	return c.Match.Publish(l, r)
}
