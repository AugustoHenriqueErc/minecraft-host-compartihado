package supervisor

import (
	"context"
	"errors"
	"testing"
	"time"
)

func stream(t *testing.T) *StatusStream {
	t.Helper()
	s, err := NewStatusStream(2)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func publish(t *testing.T, s *StatusStream, state State) {
	t.Helper()
	if err := s.Publish(state); err != nil {
		t.Fatal(err)
	}
}

func TestStatusReplay(t *testing.T) {
	if _, err := NewStatusStream(0); err == nil {
		t.Fatal("capacidade nula aceita")
	}
	s := stream(t)
	initial := s.Status()
	if initial.State != Starting || initial.Cursor.InstanceID == "" || !initial.Snapshot {
		t.Fatal(initial)
	}
	if s.Publish("UNKNOWN") == nil || s.Status() != initial {
		t.Fatal("observação do cliente publicada")
	}
	publish(t, s, Recovering)
	publish(t, s, Running)
	publish(t, s, Running)
	current := s.Status()
	if current.Cursor.Sequence != 2 {
		t.Fatal(current)
	}
	end := errors.New("fim da assinatura")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var events []Update
	err := s.Watch(ctx, initial.Cursor, func(u Update) error {
		events = append(events, u)
		if u.Cursor.Sequence == u.Latest {
			return end
		}
		return nil
	})
	if err != end || len(events) != 2 || events[0].State != Recovering || events[0].Cursor.Sequence != 1 || events[0].Latest != 2 || events[1].State != Running || events[0].Snapshot || events[1].Snapshot {
		t.Fatal(events, err)
	}
	publish(t, s, Degraded)
	for _, after := range []Cursor{{}, initial.Cursor, s.Status().Cursor, {InstanceID: initial.Cursor.InstanceID, Sequence: 99}, stream(t).Status().Cursor} {
		err = s.Watch(ctx, after, func(u Update) error {
			if u != s.Status() {
				t.Fatal("sincronização incompleta", u)
			}
			return end
		})
		if err != end {
			t.Fatal(err)
		}
	}
}

func TestWatchSlowConsumer(t *testing.T) {
	s := stream(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := 0
	err := s.Watch(ctx, Cursor{}, func(u Update) error {
		calls++
		switch calls {
		case 1:
			if !u.Snapshot || u.State != Starting {
				t.Fatal(u)
			}
			publish(t, s, Running)
		case 2:
			if u.Snapshot || u.State != Running || u.Cursor.Sequence != 1 {
				t.Fatal(u)
			}
			for _, state := range []State{Degraded, Running, Stopping} {
				publish(t, s, state)
			}
		case 3:
			if !u.Snapshot || u.State != Stopping || u.Cursor.Sequence != 4 {
				t.Fatal(u)
			}
			cancel()
		default:
			t.Fatal("atualização duplicada")
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) || calls != 3 {
		t.Fatal(calls, err)
	}
}

func TestWatchIndependentClients(t *testing.T) {
	s := stream(t)
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	first, cancel := context.WithCancel(ctx)
	defer cancel()
	updates := make(chan Update, 4)
	watch := func(ctx context.Context) <-chan error {
		done := make(chan error, 1)
		go func() {
			done <- s.Watch(ctx, Cursor{}, func(u Update) error {
				select {
				case updates <- u:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			})
		}()
		return done
	}
	a, b := watch(first), watch(ctx)
	receive := func() Update {
		t.Helper()
		select {
		case u := <-updates:
			return u
		case <-ctx.Done():
			t.Fatal("assinatura sem resposta")
			return Update{}
		}
	}
	if receive() != s.Status() || receive() != s.Status() {
		t.Fatal("estado inicial divergente")
	}
	cancel()
	if err := <-a; err != context.Canceled {
		t.Fatal(err)
	}
	publish(t, s, Running)
	if u := receive(); u.State != Running || u.Snapshot || u.Cursor.Sequence != 1 {
		t.Fatal(u)
	}
	stop()
	if err := <-b; err != context.Canceled {
		t.Fatal(err)
	}
}
