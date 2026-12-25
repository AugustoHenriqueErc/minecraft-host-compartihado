package supervisor

import (
	"context"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

// RecoverPublications verifica o diário na abertura e após cada interrupção.
// Só o publicador decide se ainda há tentativas automáticas.
func (c *Controller) RecoverPublications(ctx context.Context) error {
	for {
		next, err := c.recoverDue(ctx)
		if err != nil {
			return err
		}
		var timer <-chan time.Time
		if !next.IsZero() {
			timer = time.After(next.Sub(c.publisher.Now()))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.wake:
		case <-timer:
		}
	}
}

func (c *Controller) recoverDue(ctx context.Context) (time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var next time.Time
	ids, err := c.journal.PendingIDs()
	if err != nil {
		return next, err
	}
	for _, id := range ids {
		o, err := c.journal.Get(id)
		if err != nil {
			return next, err
		}
		l := o.Lease
		if o.Kind != "PUBLISH" || l.InstallationID != c.commands.installationID || o.Status == session.Blocked || o.Status == session.Cancelling {
			continue
		}
		if o.Status != session.Waiting || !c.publisher.Now().Before(o.Next) {
			stop, err := c.journal.ConfirmedStop(id)
			if err != nil {
				return next, err
			}
			if stop.Status != session.Completed || stop.Result != "STOPPED" || !stop.Lease.SameSession(l) || !o.Intent.ValidPublication() {
				return next, session.ErrTransition
			}
			if _, err = c.Lookup(ctx, World{Key: l.Key, WorldID: l.WorldID}, "", id); err != nil {
				return next, err
			}
			if err = ctx.Err(); err != nil {
				return next, err
			}
			if err = c.publisher.Resume(id, false); err == nil {
				if err = c.installation.Reconcile(); err != nil {
					return next, err
				}
				continue
			}
			updated, readErr := c.journal.Get(id)
			if readErr != nil {
				return next, readErr
			}
			if updated.Status != session.Waiting {
				return next, err
			}
			o = updated
		}
		if next.IsZero() || o.Next.Before(next) {
			next = o.Next
		}
	}
	return next, nil
}
