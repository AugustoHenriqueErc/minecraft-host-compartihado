package session

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestAcknowledgeIsolationRequiresBlockedPublication(t *testing.T) {
	l := Lease{Request: Request{Base: "base", SessionID: "session"}, Phase: Uploading}
	valid := Operation{Intent: Intent{Kind: "PUBLISH", Lease: l, Digest: "hash", Size: 1,
		Revision: Revision{ID: "revision", ObjectID: "object", Parent: l.Base, SessionID: l.SessionID}},
		Progress: Progress{Status: Blocked, Step: "ISOLATE", Reason: "DIVERGENT", Next: time.Now()}}
	for _, tc := range []struct {
		name   string
		change func(*Operation)
	}{
		{"aguardando", func(o *Operation) { o.Status = Waiting }},
		{"concluída", func(o *Operation) { o.Status = Completed }},
		{"cancelada", func(o *Operation) { o.Status = Cancelled }},
		{"falha diferente", func(o *Operation) { o.Status = Failed }},
		{"não isolada", func(o *Operation) { o.Step = "PUBLISH" }},
		{"outro bloqueio", func(o *Operation) { o.Reason = "AUTHORIZATION" }},
		{"outra operação", func(o *Operation) { o.Kind = "STOP" }},
		{"captura inválida", func(o *Operation) { o.Digest = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := valid
			tc.change(&o)
			before := o
			if err := o.AcknowledgeIsolation(); !errors.Is(err, ErrTransition) || !reflect.DeepEqual(o, before) {
				t.Fatal("transição indevida", o, err)
			}
		})
	}
	o := valid
	if err := o.AcknowledgeIsolation(); err != nil || o.Status != Failed || o.Result != "ISOLATION_ACKNOWLEDGED" || !o.Next.IsZero() || o.Intent != valid.Intent {
		t.Fatal(o, err)
	}
	before := o
	if err := o.AcknowledgeIsolation(); err != nil || !reflect.DeepEqual(o, before) {
		t.Fatal("repetição mudou a operação", o, err)
	}
}

func TestIsolationAcknowledgementPreservesAnotherSession(t *testing.T) {
	r := Request{Key: Key{ProjectID: "project", GroupID: "group"}, WorldID: "world", UID: "user", InstallationID: "pc", SessionID: "old", Base: "base"}
	o := Operation{Intent: Intent{Kind: "PUBLISH", Lease: Lease{Request: r, Phase: Uploading}, Digest: "hash", Size: 1,
		Revision: Revision{ID: "revision", ObjectID: "object", Parent: r.Base, SessionID: r.SessionID}},
		Progress: Progress{Status: Failed, Step: "ISOLATE", Reason: "DIVERGENT", Result: "ISOLATION_ACKNOWLEDGED"}}
	i := NewInstallation("pc", nil)
	current := r
	current.SessionID = "new"
	i.pending = &current
	if err := i.AcknowledgeIsolation(o); err != nil || i.pending != &current {
		t.Fatal("reconhecimento liberou outra sessão", err)
	}
	i.pending = &r
	if err := i.AcknowledgeIsolation(o); err != nil || i.pending != nil {
		t.Fatal("vínculo isolado permaneceu", err)
	}
}
