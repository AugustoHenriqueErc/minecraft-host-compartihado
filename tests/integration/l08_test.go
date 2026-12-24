package integration_test

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

// O receptor mantém o prefixo recebido quando a conexão termina antes do tamanho anunciado.
type tcpFiles struct{ *files }

func (f tcpFiles) Upload(i session.Intent) error {
	data, err := os.ReadFile(filepath.Join(f.local, i.ID))
	if err != nil {
		return err
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer listener.Close()
	deadline := time.Now().Add(5 * time.Second)
	if err = listener.SetDeadline(deadline); err != nil {
		return err
	}
	sender, err := net.DialTimeout("tcp4", listener.Addr().String(), 5*time.Second)
	if err != nil {
		return err
	}
	defer sender.Close()
	receiver, err := listener.Accept()
	if err != nil {
		return err
	}
	defer receiver.Close()
	if err = receiver.SetDeadline(deadline); err != nil {
		return err
	}
	if err = sender.SetDeadline(deadline); err != nil {
		return err
	}
	target, err := os.OpenFile(filepath.Join(f.remote, i.Revision.ObjectID), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	f.uploads++
	if f.uploads == 1 {
		data = data[:len(data)/2]
	}
	sent := make(chan error, 1)
	go func() {
		_, err := io.Copy(sender, bytes.NewReader(data))
		sent <- errors.Join(err, sender.Close())
	}()
	_, readErr := io.CopyN(target, receiver, i.Size)
	if err = errors.Join(target.Close(), <-sent); err != nil {
		return err
	}
	if errors.Is(readErr, io.EOF) {
		return session.ErrOffline
	}
	return readErr
}

func TestL08ExistingWorld(t *testing.T) {
	x := scenarioA(t)
	before := read(t, x.c, key)
	if before.Head.ID != x.pub.Lease.Base || before.Phase != session.Uploading {
		t.Fatal("base inválida")
	}
	protected := map[string]string{before.Head.ObjectID: "revisão anterior"}
	checkpoints := map[string]session.Operation{}
	for _, id := range []string{"checkpoint1", "checkpoint2"} {
		op, err := x.a.Get(id)
		check(t, err)
		if op.Kind != "CHECKPOINT" || op.Status != session.Completed || op.Lease.SessionID != x.pub.Lease.SessionID {
			t.Fatal("checkpoint inválido")
		}
		checkpoints[id] = op
		protected[op.Result] = "captura " + id
	}
	for name, content := range protected {
		check(t, os.WriteFile(filepath.Join(x.f.remote, name), []byte(content), 0600))
	}
	verify := func() {
		t.Helper()
		old, ok, err := x.c.Lookup(key, x.pub.Lease.WorldID, before.Head.ID)
		check(t, err)
		if !ok || old != before.Head {
			t.Fatal("revisão anterior alterada")
		}
		for id, want := range checkpoints {
			got, err := x.a.Get(id)
			check(t, err)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("checkpoint alterado", id)
			}
		}
		for name, want := range protected {
			got, err := os.ReadFile(filepath.Join(x.f.remote, name))
			check(t, err)
			if string(got) != want {
				t.Fatal("objeto alterado", name)
			}
		}
	}
	resume := func() error {
		p := session.Publisher{Journal: x.a, Remote: x.c, Storage: tcpFiles{x.f}, Now: func() time.Time { return x.now }, NewObjectID: x.newID}
		return p.Resume(x.pub.ID, false)
	}
	check(t, expect(resume(), session.ErrOffline))
	if read(t, x.c, key) != before || x.c.publishes != 0 {
		t.Fatal("corte alterou a reserva ou a revisão")
	}
	x.startB(t, session.ErrBusy)
	data, err := os.ReadFile(filepath.Join(x.f.local, x.pub.ID))
	check(t, err)
	protected[firstObject] = string(data[:len(data)/2])
	verify()
	x.restart(t)
	x.now = x.now.Add(5 * time.Second)
	x.c.lose = true
	check(t, expect(resume(), session.ErrUncertain))
	after := read(t, x.c, key)
	if len(x.ids) != 1 || after.Phase != session.Free || after.Head.ID != x.pub.Revision.ID || after.Head.ObjectID != x.ids[0] || after.Head.Parent != before.Head.ID {
		t.Fatal("publicação divergente")
	}
	protected[x.ids[0]] = string(data)
	verify()
	x.restart(t)
	x.now = x.now.Add(5 * time.Second)
	check(t, resume())
	check(t, resume())
	verify()
	published(t, x, x.ids[0])
	op, err := x.a.Get(x.pub.ID)
	check(t, err)
	entries, err := os.ReadDir(x.f.remote)
	check(t, err)
	if op.Status != session.Completed || len(op.Discarded) != 1 || op.Discarded[0] != firstObject || len(entries) != 5 || x.f.uploads != 2 || x.c.publishes != 1 || read(t, x.c, key) != after {
		t.Fatal("retomada divergente ou efeito duplicado")
	}
}
