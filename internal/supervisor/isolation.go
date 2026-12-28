package supervisor

import (
	"context"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

// AcknowledgeIsolation registra o aceite explícito do isolamento sem efeitos remotos.
func (c *Controller) AcknowledgeIsolation(ctx context.Context, w World, id string, confirmed bool) (session.Operation, error) {
	if !confirmed {
		return session.Operation{}, session.ErrInvalid
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	o, err := c.Lookup(ctx, w, "", id)
	if err != nil {
		return session.Operation{}, err
	}
	previous := o.Status
	if err = o.AcknowledgeIsolation(); err != nil {
		return session.Operation{}, err
	}
	stop, err := c.journal.ConfirmedStop(id)
	if err != nil {
		return session.Operation{}, err
	}
	if stop.Status != session.Completed || stop.Result != "STOPPED" || !stop.Lease.SameSession(o.Lease) {
		return session.Operation{}, session.ErrTransition
	}
	if err = ctx.Err(); err != nil {
		return session.Operation{}, err
	}
	if previous != session.Failed {
		if o, err = c.journal.Save(o); err != nil {
			return session.Operation{}, err
		}
	}
	if err = c.installation.AcknowledgeIsolation(o); err != nil {
		return session.Operation{}, err
	}
	return o, nil
}
