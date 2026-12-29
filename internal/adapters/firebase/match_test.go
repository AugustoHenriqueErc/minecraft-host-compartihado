package firebase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
)

type verifiedWorld struct {
	world session.PublishedWorld
	err   error
	calls int
}

func (v *verifiedWorld) VerifiedWorld(context.Context, session.Lease, session.Revision) (session.PublishedWorld, error) {
	v.calls++
	return v.world, v.err
}

func TestMatchTransitions(t *testing.T) {
	req, data := publishedFixture()
	reg, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	objects := &verifiedWorld{}
	m, err := NewMatch(t.Context(), reg, auth.Account{ProjectID: "demo", UID: req.UID}, req.InstallationID, objects)
	if err != nil {
		t.Fatal(err)
	}
	writes, lost, denied := 0, false, false
	reg.http.Transport = transport(func(q *http.Request) (*http.Response, error) {
		if q.URL.Path != "/groups/first/state.json" {
			t.Fatal(q.URL.Path)
		}
		if q.Method == "PATCH" {
			writes++
			if denied {
				return reply(403, "null"), nil
			}
			if q.Header.Get("If-Match") != "" {
				t.Fatal("PATCH condicional por ETag")
			}
			var delta struct {
				Phase      session.Phase `json:"phase"`
				Generation uint64        `json:"generation"`
				Session    *hostClaim    `json:"session"`
			}
			dec := json.NewDecoder(q.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&delta); err != nil {
				t.Fatal(err)
			}
			if delta.Generation != data.Generation+1 {
				t.Fatal("geração divergente")
			}
			data.Phase, data.Generation = delta.Phase, delta.Generation
			if delta.Session != nil {
				data.Session = delta.Session
				data.Session.StartedAt = json.RawMessage("1000")
			}
			if lost {
				lost = false
				return nil, session.ErrOffline
			}
		}
		b, _ := json.Marshal(data)
		res := reply(200, string(b))
		res.Header.Set("ETag", "v1")
		return res, nil
	})
	lost = true
	l, err := m.Reserve(req)
	if err != nil || l.Generation != 4 || writes != 1 {
		t.Fatal(l, err, writes)
	}
	repeated, err := m.Reserve(req)
	if err != nil || repeated != l || writes != 1 {
		t.Fatal(repeated, err, writes)
	}
	lost = true
	running, err := m.Advance(l, session.Running)
	if err != nil || running.Generation != 5 || writes != 2 {
		t.Fatal(running, err, writes)
	}
	repeated, err = m.Advance(l, session.Running)
	if err != nil || repeated != running || writes != 2 {
		t.Fatal(repeated, err, writes)
	}
	bad := running
	bad.InstallationID = uuid.NewString()
	if _, err = m.Advance(bad, session.Countdown); !errors.Is(err, session.ErrDenied) {
		t.Fatal(err)
	}
	bad = running
	bad.StartedAt = bad.StartedAt.Add(time.Millisecond)
	if _, err = m.Advance(bad, session.Countdown); !errors.Is(err, session.ErrStale) {
		t.Fatal(err)
	}
	if _, err = m.Advance(running, session.Recovery); !errors.Is(err, session.ErrTransition) {
		t.Fatal(err)
	}
	if _, err = m.Read(session.Key{ProjectID: "other", GroupID: "first"}, req.WorldID); !errors.Is(err, session.ErrInvalid) {
		t.Fatal(err)
	}
	if writes != 2 {
		t.Fatal("recusa local escreveu")
	}
	denied = true
	if _, err = m.Advance(running, session.Countdown); !errors.Is(err, session.ErrDenied) {
		t.Fatal(err)
	}
	if data.Phase != session.Running || writes != 3 {
		t.Fatal(data, writes)
	}
}

func TestPrepareStopping(t *testing.T) {
	req, data := publishedFixture()
	data.Generation = 5
	data.Phase = session.Running
	data.Session = &hostClaim{Base: req.Base, firstClaim: firstClaim{UID: req.UID, InstallationID: req.InstallationID, SessionID: req.SessionID, OperationID: req.SessionID, WorldID: req.WorldID, Name: req.Name, Purpose: session.Host, StartedAt: json.RawMessage("1000")}}
	reg, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	reg.http.Transport = transport(func(q *http.Request) (*http.Response, error) {
		if q.Method != "GET" {
			t.Fatal("preparação escreveu")
		}
		b, _ := json.Marshal(data)
		res := reply(200, string(b))
		res.Header.Set("ETag", "v1")
		return res, nil
	})
	gate := &capacityCheck{}
	a, _ := NewAuthority(reg, auth.Account{ProjectID: "demo", UID: req.UID}, req.InstallationID, gate)
	p := supervisor.Principal{UID: req.UID, InstallationID: req.InstallationID, Role: session.Operator}
	cmd := supervisor.Command{World: supervisor.World{Key: req.Key, WorldID: req.WorldID}, RequestID: "stop", SessionID: req.SessionID}
	l, err := a.Prepare(t.Context(), p, cmd)
	if err != nil || l.SessionID != req.SessionID || l.Phase != session.Running || gate.calls != 0 {
		t.Fatal(l, err)
	}
	for _, tc := range []struct {
		name   string
		change func()
		want   error
	}{
		{"sessão", func() { cmd.SessionID = uuid.NewString() }, session.ErrStale},
		{"instalação", func() { cmd.SessionID = req.SessionID; data.Session.InstallationID = uuid.NewString() }, session.ErrDenied},
		{"fase", func() { data.Session.InstallationID = req.InstallationID; data.Phase = session.Stopping }, session.ErrStale},
		{"base", func() { data.Phase = session.Running; data.Session.Base = uuid.Must(uuid.NewV7()).String() }, session.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.change()
			if _, err := a.Prepare(t.Context(), p, cmd); !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestMatchPublicationMetadata(t *testing.T) {
	req, data := publishedFixture()
	data.Generation = 8
	data.Phase = session.Uploading
	data.Session = &hostClaim{Base: req.Base, firstClaim: firstClaim{UID: req.UID, InstallationID: req.InstallationID, SessionID: req.SessionID, OperationID: req.SessionID, WorldID: req.WorldID, Name: req.Name, Purpose: session.Host, StartedAt: json.RawMessage("1000")}}
	s, err := data.snapshot(req.Key, req.WorldID)
	if err != nil {
		t.Fatal(err)
	}
	reg, _ := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	writes := 0
	reg.http.Transport = transport(func(q *http.Request) (*http.Response, error) {
		if q.Method != "GET" {
			writes++
		}
		b, _ := json.Marshal(data)
		res := reply(200, string(b))
		res.Header.Set("ETag", "v1")
		return res, nil
	})
	objects := &verifiedWorld{err: session.ErrOffline}
	m, _ := NewMatch(t.Context(), reg, auth.Account{ProjectID: "demo", UID: req.UID}, req.InstallationID, objects)
	rev := session.Revision{ID: uuid.Must(uuid.NewV7()).String(), ObjectID: uuid.NewString(), SessionID: req.SessionID, Parent: req.Base}
	if err = m.Publish(s.Active, rev); !errors.Is(err, session.ErrOffline) {
		t.Fatal(err)
	}
	objects.err = nil
	if err = m.Publish(s.Active, rev); !errors.Is(err, session.ErrInvalid) {
		t.Fatal(err)
	}
	if writes != 0 || objects.calls != 2 {
		t.Fatal("publicou objeto sem metadados verificados")
	}
	world, err := data.published(session.Intent{Lease: session.Lease{Request: req}})
	if err != nil {
		t.Fatal(err)
	}
	world.Head = rev.ID
	world.Object.ObjectID = rev.ObjectID
	world.Object.Path = "worlds/" + req.WorldID + "/snapshots/" + rev.ObjectID + ".zip"
	for _, tc := range []struct {
		name   string
		change func(*session.PublishedWorld)
	}{
		{"objeto", func(w *session.PublishedWorld) { w.Object.ObjectID = uuid.NewString() }},
		{"caminho", func(w *session.PublishedWorld) { w.Object.Path = "outro.zip" }},
		{"arquivo", func(w *session.PublishedWorld) { w.Object.FileID = "" }},
		{"hash", func(w *session.PublishedWorld) { w.Object.SHA256 = "inválido" }},
		{"perfil", func(w *session.PublishedWorld) { w.ProfileHash = "" }},
		{"tamanho", func(w *session.PublishedWorld) { w.Object.Size = 1 << 53 }},
		{"nome", func(w *session.PublishedWorld) { w.Name = "Outro" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			objects.world = world
			tc.change(&objects.world)
			if err := m.Publish(s.Active, rev); !errors.Is(err, session.ErrInvalid) {
				t.Fatal(err)
			}
		})
	}
	if writes != 0 {
		t.Fatal("metadados inválidos causaram escrita")
	}
	objects.world = world
	reg.http.Transport = transport(func(q *http.Request) (*http.Response, error) {
		if q.Method == "PATCH" {
			writes++
			var patch map[string]json.RawMessage
			if err := json.NewDecoder(q.Body).Decode(&patch); err != nil {
				t.Fatal(err)
			}
			if len(patch) != 4 || string(patch["session"]) != "null" || string(patch["phase"]) != `"FREE"` || string(patch["generation"]) != "9" {
				t.Fatal(patch)
			}
			var record hostedWorld
			if err := json.Unmarshal(patch["worlds/"+req.WorldID], &record); err != nil {
				t.Fatal(err)
			}
			data.Worlds[req.WorldID] = record
			data.Phase = session.Free
			data.Generation = 9
			data.Session = nil
			return nil, session.ErrOffline
		}
		b, _ := json.Marshal(data)
		res := reply(200, string(b))
		res.Header.Set("ETag", "v2")
		return res, nil
	})
	if err = m.Publish(s.Active, rev); !errors.Is(err, session.ErrUncertain) {
		t.Fatal(err)
	}
	known, found, err := m.Lookup(req.Key, req.WorldID, rev.ID)
	if err != nil || !found || known != rev {
		t.Fatal(known, found, err)
	}
	calls := objects.calls
	if err = m.Publish(s.Active, rev); err != nil || writes != 1 || objects.calls != calls {
		t.Fatal("publicação confirmada foi repetida", err)
	}
	stale := rev
	stale.ID = uuid.Must(uuid.NewV7()).String()
	if err = m.Publish(s.Active, stale); !errors.Is(err, session.ErrStale) || writes != 1 {
		t.Fatal(err)
	}
}
