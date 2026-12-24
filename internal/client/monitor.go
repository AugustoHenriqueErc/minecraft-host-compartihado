package client

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
)

// Observation conserva a última atualização mesmo enquanto o canal está indisponível.
type Observation struct {
	Last       supervisor.Update
	ReceivedAt time.Time
	Current    bool
}

func (o Observation) State() string {
	if !o.Current {
		return "UNKNOWN"
	}
	return string(o.Last.State)
}

// Monitor acompanha a instância sem iniciar processos ou repetir comandos.
// Cancelar ctx encerra também uma espera de reconexão.
func Monitor(ctx context.Context, dir string, notify func(Observation)) error {
	return monitor(ctx, dir, notify, waitRetry)
}

func waitRetry(ctx context.Context, limit time.Duration) error {
	delay := limit/2 + rand.N(limit/2)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		return nil
	}
}

func monitor(ctx context.Context, dir string, notify func(Observation), wait func(context.Context, time.Duration) error) error {
	var observed Observation
	var limit time.Duration
	var rejected, offline bool
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		c, err := Open(dir)
		if err == nil {
			err = c.Watch(ctx, observed.Last.Cursor, func(u supervisor.Update) error {
				observed = Observation{Last: u, ReceivedAt: time.Now().UTC(), Current: u.Cursor.Sequence == u.Latest}
				offline, rejected, limit = false, false, 0
				notify(observed)
				return ctx.Err()
			})
			c.Close()
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !offline {
			observed.Current = false
			offline = true
			notify(observed)
		}
		switch {
		case errors.Is(err, ErrUnauthorized):
			if rejected {
				return err
			}
			rejected = true
			continue
		case errors.Is(err, os.ErrNotExist), errors.Is(err, ErrUnavailable):
			if limit == 0 {
				limit = 250 * time.Millisecond
				continue
			}
			if err = wait(ctx, limit); err != nil {
				return err
			}
			limit = min(2*limit, 8*time.Second)
		default:
			return err
		}
	}
}
