package session

import "errors"

var (
	ErrUncertain  = errors.New("resultado da reserva desconhecido")
	ErrInvalid    = errors.New("dados de sessão inválidos")
	ErrMissing    = errors.New("grupo inexistente")
	ErrExists     = errors.New("grupo ou mundo já existe")
	ErrBusy       = errors.New("hospedagem em andamento")
	ErrStale      = errors.New("reserva desatualizada")
	ErrBase       = errors.New("revisão base divergente")
	ErrTransition = errors.New("transição inválida")
	ErrDenied     = errors.New("operação não autorizada")
)

// Revision associa a revisão lógica ao objeto já verificado pelo armazenamento.
type Revision struct{ ID, ObjectID, Parent, SessionID string }

// Snapshot contém o estado do grupo e a revisão solicitada em uma única leitura.
type Snapshot struct {
	Generation uint64
	Phase      Phase
	Active     Lease
	Head       Revision
}

// Coordinator compara e altera o estado do grupo atomicamente por operação.
// Em caso de resposta incerta, consultar Read antes de tentar outro efeito.
type Coordinator interface {
	Init(Key, string) error
	Read(Key, string) (Snapshot, error)
	Reserve(Request) (Lease, error)
	Advance(Lease, Phase) (Lease, error)
	Publish(Lease, Revision) error
}
