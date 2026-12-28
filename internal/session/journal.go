package session

import (
	"errors"
	"slices"
	"time"
)

// Status é independente da etapa que produziu o último resultado.
type Status string

const (
	Pending     Status = "PENDING"
	Executing   Status = "RUNNING"
	Waiting     Status = "WAITING_RETRY"
	Reconciling Status = "RECONCILING"
	Blocked     Status = "BLOCKED"
	Cancelling  Status = "CANCELLING"
	Cancelled   Status = "CANCELLED"
	Completed   Status = "COMPLETED"
	Failed      Status = "FAILED"
)

// Terminal impede a reabertura de uma operação encerrada.
func (s Status) Terminal() bool { return s == Completed || s == Cancelled || s == Failed }

// AcknowledgeIsolation encerra apenas a pendência local, sem confirmar publicação.
func (o *Operation) AcknowledgeIsolation() error {
	if !o.Intent.ValidPublication() || o.Step != "ISOLATE" || o.Reason != "DIVERGENT" {
		return ErrTransition
	}
	if o.Status == Failed && o.Result == "ISOLATION_ACKNOWLEDGED" {
		return nil
	}
	if o.Status != Blocked {
		return ErrTransition
	}
	o.Status = Failed
	o.Result = "ISOLATION_ACKNOWLEDGED"
	o.Next = time.Time{}
	return nil
}

const (
	RegisterPlayer    = "REGISTER_PLAYER"
	RenamePlayer      = "RENAME_PLAYER"
	RemovePlayer      = "REMOVE_PLAYER"
	CreateGroup       = "CREATE_GROUP"
	IssueInvitation   = "ISSUE_INVITATION"
	AcceptInvitation  = "ACCEPT_INVITATION"
	DeclineInvitation = "DECLINE_INVITATION"
)

// Intent contém somente parâmetros estáveis, sem tokens ou credenciais.
type Intent struct {
	ID, RequestID, Kind string
	Lease               Lease
	Revision            Revision
	Digest              string
	Size                int64
	DriveAccount        string `json:",omitempty"`
	FirstID             string `json:",omitempty"`
	ProfileHash         string `json:",omitempty"`
	UncompressedSize    int64  `json:",omitempty"`
}

// Operation preserva intenção e evidências entre inicializações.
type Operation struct {
	Intent
	Version int64
	Progress
}

// Progress agrupa os campos mutáveis do diário.
type Progress struct {
	Status               Status
	Step, Result, Reason string
	Retries              int
	Next                 time.Time
	// ObjectID substitui o objeto da intenção após um envio incompleto.
	ObjectID string `json:",omitempty"`
	// Discarded preserva os objetos abandonados, que ainda podem ocupar cota.
	Discarded     []string        `json:",omitempty"`
	ReservedAtMS  int64           `json:",omitempty"`
	PublicationID string          `json:",omitempty"`
	FileID        string          `json:",omitempty"`
	PublishedAt   string          `json:",omitempty"`
	LevelPath     string          `json:",omitempty"`
	Download      *PublishedWorld `json:",omitempty"`
}

// Publication devolve a intenção com o objeto em uso. A intenção gravada, a
// revisão e a sessão permanecem as mesmas depois de uma substituição.
func (o Operation) Publication() Intent {
	i := o.Intent
	if o.ObjectID != "" {
		i.Revision.ObjectID = o.ObjectID
	}
	return i
}

// ReplaceObject troca um objeto comprovadamente incompleto antes do reenvio.
// Depois da etapa de publicação, o Firebase pode já referenciar o objeto atual.
func (o *Operation) ReplaceObject(id string) error {
	current := o.Publication().Revision.ObjectID
	if o.Step == "PUBLISH" || o.Status.Terminal() {
		return ErrTransition
	}
	if id == "" || id == current || slices.Contains(o.Discarded, id) {
		return ErrInvalid
	}
	o.Discarded = append(slices.Clone(o.Discarded), current)
	o.ObjectID = id
	return nil
}

// Journal salva alterações somente na versão lida pelo chamador.
type Journal interface {
	Begin(Intent) (Operation, error)
	Get(string) (Operation, error)
	Save(Operation) (Operation, error)
}

// ErrOffline indica que a consulta ou escrita remota não foi confirmada.
var ErrOffline = errors.New("comunicação interrompida")

// Retry agenda uma nova conferência sem repetir imediatamente o efeito.
func (o *Operation) Retry(now time.Time) {
	delays := [...]time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}
	o.Next = time.Time{}
	if o.Retries >= len(delays) {
		o.Status = Blocked
		o.Reason = "RETRIES_EXHAUSTED"
		return
	}
	o.Status = Waiting
	o.Next = now.Add(delays[o.Retries])
	o.Retries++
}

// Resume exige ação explícita após bloqueio e preserva o prazo após reinício.
func (o *Operation) Resume(now time.Time, manual bool) error {
	if o.Status.Terminal() || o.Status == Cancelling {
		return ErrTransition
	}
	if o.Status == Waiting && now.Before(o.Next) {
		return ErrBusy
	}
	if o.Status == Blocked {
		if !manual || o.Reason == "DIVERGENT" || o.Reason == "UNSAFE_SAVE" {
			return ErrTransition
		}
		o.Retries = 0
	}
	o.Status = Reconciling
	o.Next = time.Time{}
	o.Reason = ""
	return nil
}

// SameSession compara o contexto estável sem depender da fase ou da geração.
func (l Lease) SameSession(other Lease) bool {
	return l.Key == other.Key && l.WorldID == other.WorldID && l.SessionID == other.SessionID &&
		l.InstallationID == other.InstallationID && l.UID == other.UID && l.Base == other.Base
}

// ValidPublication confere a identidade da captura antes de registrar a intenção.
func (i Intent) ValidPublication() bool {
	r := i.Revision
	return i.Kind == "PUBLISH" && i.Lease.Phase == Uploading && i.Digest != "" && i.Size > 0 &&
		r.SessionID == i.Lease.SessionID && r.Parent == i.Lease.Base && r.ID != "" && r.ObjectID != ""
}
