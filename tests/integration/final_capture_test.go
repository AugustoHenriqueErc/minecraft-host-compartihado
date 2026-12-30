package integration_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/testkit/coordinator"
	"github.com/google/uuid"
)

type observedStop struct {
	supervisor.Worker
	stop func(session.Lease, string) error
}

func (w observedStop) Stop(l session.Lease, id string) error { return w.stop(l, id) }

type finalCapture func(session.Lease, string) (session.Capture, error)

func (f finalCapture) Capture(l session.Lease, id string) (session.Capture, error) {
	return f(l, id)
}

func TestFinalCaptureRequiresSafeStop(t *testing.T) {
	for _, failure := range []string{"stop", "capture", "metadata", ""} {
		t.Run("failure="+failure, func(t *testing.T) {
			ctx := t.Context()
			r := request(key)
			r.InstallationID, r.WorldID, r.SessionID = uuid.NewString(), uuid.Must(uuid.NewV7()).String(), uuid.NewString()
			base := uuid.Must(uuid.NewV7()).String()
			memory := coordinator.New(time.Now)
			check(t, memory.Init(key, r.UID))
			lease, err := memory.Reserve(r)
			check(t, err)
			lease = advance(t, memory, lease, session.Uploading)
			check(t, memory.Publish(lease, session.Revision{ID: base, ObjectID: uuid.NewString(), SessionID: lease.SessionID}))
			files := &files{local: t.TempDir(), remote: t.TempDir()}
			original := filepath.Join(files.local, "world.keep")
			check(t, os.WriteFile(original, []byte("progresso preservado"), 0600))
			m := &match{r: r, remote: &remote{Memory: memory}, local: files.local}
			dir := t.TempDir()
			journal := db(t, dir)
			requestID := uuid.NewString()
			stopCalls, captureCalls := 0, 0
			var stopID, publicationID string
			worker := observedStop{Worker: m, stop: func(l session.Lease, id string) error {
				stopCalls++
				op, err := journal.LookupOperation(requestID, "")
				check(t, err)
				if op.ID != id || op.Kind != "STOP" || op.Status != session.Executing || op.Step != "FINAL_SAVE" || op.PublicationID == "" || op.PublicationID == id || !op.Lease.SameSession(l) {
					t.Fatal("parada sem intenção e identificadores distintos", op)
				}
				stopID, publicationID = id, op.PublicationID
				if failure == "stop" {
					return session.ErrUncertain
				}
				return m.Stop(l, id)
			}}
			captures := finalCapture(func(l session.Lease, id string) (session.Capture, error) {
				captureCalls++
				if stopCalls != 1 || id != publicationID || id == stopID {
					t.Fatal("captura antes da parada ou com identificador errado")
				}
				current, err := memory.Read(r.Key, r.WorldID)
				check(t, err)
				if current.Phase != session.Stopping || current.Active != l {
					t.Fatal("reserva alterada antes da captura", current)
				}
				if failure == "capture" {
					return session.Capture{}, os.ErrPermission
				}
				capture, err := m.Capture(l, id)
				if failure == "metadata" {
					capture.ProfileHash = ""
				}
				return capture, err
			})
			controller := supervisor.NewController(r.InstallationID, journal, m, m.remote, worker, captures, files, time.Now)
			world := supervisor.World{Key: key, WorldID: r.WorldID}
			start, err := controller.Submit(ctx, supervisor.Command{World: world, RequestID: uuid.NewString(), BaseRevisionID: base})
			check(t, err)
			command := supervisor.Command{World: world, RequestID: requestID, SessionID: start.Lease.SessionID}
			_, err = controller.Submit(ctx, command)
			if failure == "" {
				check(t, err)
			} else if !errors.Is(err, session.ErrUncertain) {
				t.Fatal("falha não preservou resultado incerto", err)
			}
			before, err := journal.LookupOperation(requestID, "")
			check(t, err)
			state, err := memory.Read(key, r.WorldID)
			check(t, err)
			wantCaptures := 1
			if failure == "stop" {
				wantCaptures = 0
			}
			if stopCalls != 1 || captureCalls != wantCaptures {
				t.Fatal("efeitos incorretos", stopCalls, captureCalls)
			}
			if failure != "" {
				if state.Phase != session.Stopping || state.Active.SessionID != command.SessionID || state.Head.ID != base || files.uploads != 0 || m.remote.publishes != 0 || before.Status != session.Executing {
					t.Fatal("falha liberou reserva ou permitiu publicação", state, before)
				}
				if _, err = journal.LookupOperation("", publicationID); !errors.Is(err, session.ErrMissing) {
					t.Fatal("publicação registrada antes da captura válida", err)
				}
			} else {
				publication, err := journal.Get(publicationID)
				check(t, err)
				if state.Phase != session.Free || before.Status != session.Completed || publication.Status != session.Completed || files.uploads != 1 || m.remote.publishes != 1 {
					t.Fatal("ciclo completo não confirmou publicação", state, before, publication)
				}
			}
			// Reabrir o diário não autoriza repetir parada ou captura de resultado incerto.
			check(t, journal.Close())
			journal = db(t, dir)
			controller = supervisor.NewController(r.InstallationID, journal, m, m.remote, worker, captures, files, time.Now)
			again, err := controller.Submit(ctx, command)
			check(t, err)
			if again.ID != before.ID || again.Version != before.Version || again.Status != before.Status || stopCalls != 1 || captureCalls != wantCaptures {
				t.Fatal("repetição reabriu a operação", again)
			}
			after, err := memory.Read(key, r.WorldID)
			check(t, err)
			if after.Phase != state.Phase || after.Active != state.Active || after.Head != state.Head {
				t.Fatal("repetição alterou a reserva ou publicação")
			}
			preserved, err := os.ReadFile(original)
			check(t, err)
			if string(preserved) != "progresso preservado" {
				t.Fatal("dados locais alterados")
			}
		})
	}
}
