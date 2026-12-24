package storage

import (
	"errors"
	"time"
)

// Retention reserva vagas independentes para checkpoints e revisões finais.
type Retention struct{ Checkpoints, Revisions int }

// Validate rejeita limites que removem a cópia atual ou omitem todos os backups.
func (r Retention) Validate() error {
	if r.Checkpoints < 1 || r.Revisions < 1 {
		return errors.New("retenção deve preservar a revisão vigente e ao menos um checkpoint")
	}
	return nil
}

// Checkpoint descreve a elegibilidade sem conceder autorização para apagar.
type Checkpoint struct {
	ID, ObjectID, OwnerUID      string
	CreatedAt                   time.Time
	Protected, Shared, Eligible bool
}

// Deletable exige OWNER e revalida proteções e consentimento.
func (c Checkpoint) Deletable(owner bool) error {
	if !owner {
		return ErrPermission
	}
	if c.Protected || c.Shared || !c.Eligible {
		return ErrProtected
	}
	if c.ID == "" || c.ObjectID == "" || c.OwnerUID == "" {
		return ErrChanged
	}
	return nil
}
