// Package session define as condições para alterar uma reserva de grupo.
package session

import "time"

// Phase identifica a etapa compartilhada da sessão.
type Phase string

const (
	Free           Phase = "FREE"
	Preparing      Phase = "PREPARING"
	Running        Phase = "RUNNING"
	Countdown      Phase = "COUNTDOWN"
	Stopping       Phase = "STOPPING"
	Uploading      Phase = "UPLOADING"
	PublishPending Phase = "PUBLISH_PENDING"
	Recovery       Phase = "RECOVERY"
)

// Purpose distingue a primeira revisão de uma partida ou restauração.
type Purpose string

const (
	Create  Purpose = "CREATE"
	Host    Purpose = "HOST"
	Restore Purpose = "RESTORE"
)

// Key isola grupos homônimos em projetos diferentes.
type Key struct{ ProjectID, GroupID string }

// Request identifica a leitura usada para disputar uma reserva.
type Request struct {
	Key                            Key
	Generation                     uint64
	WorldID, Name, Base            string
	UID, InstallationID, SessionID string
	Purpose                        Purpose
}

// Lease é a evidência devolvida após cada escrita condicional.
type Lease struct {
	Request
	Phase     Phase
	StartedAt time.Time
}

// Allows limita as mudanças de fase sem liberar a reserva.
func (l Lease) Allows(next Phase) bool {
	if next == Recovery {
		return l.Phase == Preparing || l.Phase == Running || l.Phase == Countdown || l.Phase == Stopping || l.Phase == Uploading || l.Phase == PublishPending
	}
	switch l.Phase {
	case Preparing:
		return next == Running && l.Purpose != Restore || next == Uploading && (l.Purpose == Create || l.Purpose == Restore)
	case Running:
		return next == Countdown
	case Countdown:
		return next == Running || next == Stopping
	case Stopping:
		return next == Uploading || next == PublishPending
	case Uploading:
		return next == PublishPending
	case PublishPending:
		return next == Uploading
	}
	return false
}
