package firebase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

// PublicationObjects fornece metadados somente após conferir o objeto remoto,
// seu tamanho, hash, conteúdo descompactado e perfil contra a captura local.
type PublicationObjects interface {
	VerifiedWorld(context.Context, session.Lease, session.Revision) (session.PublishedWorld, error)
}

// Match conecta o controlador ao contrato HOST da C4. O contexto pertence ao
// supervisor; cancelar a chamada da interface não cancela os efeitos aceitos.
type Match struct {
	ctx          context.Context
	registry     *Registry
	account      auth.Account
	installation string
	objects      PublicationObjects
}

var _ supervisor.MatchCoordinator = (*Match)(nil)

func NewMatch(ctx context.Context, r *Registry, account auth.Account, installation string, objects PublicationObjects) (*Match, error) {
	if ctx == nil || r == nil || account.ProjectID != r.project || !group.ValidID(account.UID) || !group.ValidID(installation) || objects == nil {
		return nil, session.ErrInvalid
	}
	return &Match{ctx, r, account, installation, objects}, nil
}

// Init não cria grupos por este caminho; a criação exige o fluxo do bootstrap.
func (m *Match) Init(session.Key, string) error { return session.ErrTransition }

func (m *Match) Read(k session.Key, world string) (session.Snapshot, error) {
	if !(supervisor.World{Key: k, WorldID: world}).Valid() || k.ProjectID != m.account.ProjectID {
		return session.Snapshot{}, session.ErrInvalid
	}
	data, _, err := m.registry.readCatalog(m.ctx, group.Command{Key: k, UID: m.account.UID, InstallationID: m.installation, OperationID: "read"})
	if err != nil {
		return session.Snapshot{}, err
	}
	return data.snapshot(k, world)
}

func (s hostState) snapshot(k session.Key, world string) (session.Snapshot, error) {
	var empty session.Snapshot
	record, ok := s.Worlds[world]
	if !ok {
		return empty, session.ErrMissing
	}
	if s.Generation < 3 || s.Generation >= 1<<53 || !supervisor.ValidWorldID(record.Head) {
		return empty, session.ErrInvalid
	}
	w, err := s.published(session.Intent{Lease: session.Lease{Request: session.Request{WorldID: world, Name: record.Name, Base: record.Head}}})
	if err != nil {
		return empty, err
	}
	if !w.Matches(session.Request{WorldID: world, Name: record.Name, Base: record.Head}) {
		return empty, session.ErrBase
	}
	rev := record.History[record.Head]
	result := session.Snapshot{Generation: s.Generation, Phase: s.Phase, Head: session.Revision{ID: record.Head, ObjectID: rev.Object.ID, Parent: rev.Parent, SessionID: rev.SessionID}}
	if s.Phase == session.Free {
		if s.Session != nil {
			return empty, session.ErrInvalid
		}
		return result, nil
	}
	switch s.Phase {
	case session.Preparing, session.Running, session.Countdown, session.Stopping, session.Uploading, session.PublishPending:
	default:
		return empty, session.ErrTransition
	}
	c := s.Session
	var ms int64
	if c == nil || s.Generation < 4 || c.WorldID != world || c.Name != record.Name || c.Base != record.Head || json.Unmarshal(c.StartedAt, &ms) != nil || ms <= 0 {
		return empty, session.ErrInvalid
	}
	req := session.Request{Key: k, WorldID: world, Name: c.Name, Base: c.Base, UID: c.UID, InstallationID: c.InstallationID, SessionID: c.SessionID, Purpose: c.Purpose, Generation: s.Generation - 1}
	if !session.ValidHostWorld(session.Intent{ID: c.OperationID, Kind: session.HostWorldKind, Lease: session.Lease{Request: req}}) {
		return empty, session.ErrInvalid
	}
	req.Generation++
	result.Active = session.Lease{Request: req, Phase: s.Phase, StartedAt: time.UnixMilli(ms).UTC()}
	return result, nil
}

// Lookup consulta apenas a referência atual, sem inferir sucesso de sua ausência.
func (m *Match) Lookup(k session.Key, world, revision string) (session.Revision, bool, error) {
	if !supervisor.ValidWorldID(revision) {
		return session.Revision{}, false, session.ErrInvalid
	}
	s, err := m.Read(k, world)
	return s.Head, err == nil && s.Head.ID == revision, err
}

func (m *Match) owns(r session.Request) bool {
	return r.Key.ProjectID == m.account.ProjectID && r.UID == m.account.UID && r.InstallationID == m.installation && r.Purpose == session.Host
}

// Reserve usa a sessão já persistida pelo START como ID estável da reserva.
// O controlador deve registrar a intenção antes de chamar este adaptador.
func (m *Match) Reserve(r session.Request) (session.Lease, error) {
	if !m.owns(r) {
		return session.Lease{}, session.ErrDenied
	}
	i := session.Intent{ID: r.SessionID, Kind: session.HostWorldKind, Lease: session.Lease{Request: r}}
	if !session.ValidHostWorld(i) {
		return session.Lease{}, session.ErrInvalid
	}
	state, _, err := m.registry.InspectHost(m.ctx, i)
	if err != nil {
		return session.Lease{}, err
	}
	expected := r
	expected.Generation++
	matches := func(s session.ReservationState) bool {
		return s.OperationID == i.ID && s.Lease.Request == expected && s.Lease.Phase == session.Preparing && !s.Lease.StartedAt.IsZero()
	}
	if matches(state) {
		return state.Lease, nil
	}
	if state.Lease.Phase != session.Free {
		return session.Lease{}, session.ErrBusy
	}
	if state.Lease.Generation != r.Generation {
		return session.Lease{}, session.ErrStale
	}
	writeErr := m.registry.ClaimHost(m.ctx, i, state.Version)
	if errors.Is(writeErr, session.ErrDenied) {
		return session.Lease{}, writeErr
	}
	state, _, err = m.registry.InspectHost(m.ctx, i)
	if err != nil {
		return session.Lease{}, session.ErrUncertain
	}
	if matches(state) {
		return state.Lease, nil
	}
	if state.Lease.Phase != session.Free {
		return session.Lease{}, session.ErrBusy
	}
	return session.Lease{}, session.ErrUncertain
}

func (m *Match) patch(l session.Lease, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return session.ErrInvalid
	}
	err = m.registry.exchangeAccount(m.ctx, m.account, http.MethodPatch, "groups/"+l.Key.GroupID+"/state", nil, body, nil, nil)
	if errors.Is(err, session.ErrOffline) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return session.ErrUncertain
	}
	if errors.Is(err, session.ErrDenied) {
		current, readErr := m.Read(l.Key, l.WorldID)
		if readErr == nil && current.Generation != l.Generation {
			return session.ErrStale
		}
	}
	return err
}

func (m *Match) Advance(l session.Lease, next session.Phase) (session.Lease, error) {
	if !m.owns(l.Request) {
		return session.Lease{}, session.ErrDenied
	}
	if !l.Allows(next) || next == session.Recovery || l.Generation >= 1<<53-1 {
		return session.Lease{}, session.ErrTransition
	}
	l.StartedAt = l.StartedAt.UTC()
	expected := l
	expected.Phase, expected.Generation = next, l.Generation+1
	s, err := m.Read(l.Key, l.WorldID)
	if err != nil {
		return session.Lease{}, err
	}
	if s.Active == expected {
		return expected, nil
	}
	if s.Active != l || s.Head.ID != l.Base {
		return session.Lease{}, session.ErrStale
	}
	writeErr := m.patch(l, map[string]any{"generation": expected.Generation, "phase": next})
	if errors.Is(writeErr, session.ErrDenied) || errors.Is(writeErr, session.ErrStale) {
		return session.Lease{}, writeErr
	}
	s, err = m.Read(l.Key, l.WorldID)
	if err != nil {
		return session.Lease{}, session.ErrUncertain
	}
	if s.Active == expected {
		return expected, nil
	}
	if s.Active == l {
		return session.Lease{}, session.ErrUncertain
	}
	return session.Lease{}, session.ErrStale
}

func (m *Match) Publish(l session.Lease, rev session.Revision) error {
	if !m.owns(l.Request) {
		return session.ErrDenied
	}
	if l.Phase != session.Uploading || rev.SessionID != l.SessionID || rev.Parent != l.Base || rev.ID == l.Base || !supervisor.ValidWorldID(rev.ID) || l.Generation >= 1<<53-1 {
		return session.ErrInvalid
	}
	l.StartedAt = l.StartedAt.UTC()
	s, err := m.Read(l.Key, l.WorldID)
	if err != nil {
		return err
	}
	if s.Head == rev {
		return nil
	}
	if s.Active != l || s.Head.ID != l.Base {
		return session.ErrStale
	}
	w, err := m.objects.VerifiedWorld(m.ctx, l, rev)
	if err != nil {
		return err
	}
	expected := l.Request
	expected.Base = rev.ID
	if !w.Matches(expected) || w.Object.ObjectID != rev.ObjectID || rev.ObjectID == s.Head.ObjectID || w.Object.Size >= 1<<53 || w.Object.UncompressedSize >= 1<<53 {
		return session.ErrInvalid
	}
	entry := initialRevision{SessionID: l.SessionID, Author: l.UID, Parent: l.Base,
		Object: initialObject{ID: rev.ObjectID, FileID: w.Object.FileID, Path: w.Object.Path}, Digest: w.Object.SHA256,
		Size: w.Object.Size, Uncompressed: w.Object.UncompressedSize, Profile: w.ProfileHash, Published: time.Now().UTC().Format(time.RFC3339)}
	return m.patch(l, map[string]any{"generation": l.Generation + 1, "phase": session.Free, "session": nil,
		"worlds/" + l.WorldID: hostedWorld{Name: l.Name, Head: rev.ID, History: map[string]initialRevision{rev.ID: entry}}})
}
