//go:build vault

package keyring

import (
	"crypto/rand"
	"testing"

	"github.com/zalando/go-keyring"
)

// TestNativeVault grava uma entrada fictícia no cofre da conta atual e a remove.
func TestNativeVault(t *testing.T) {
	id, secret := "teste-"+rand.Text(), rand.Text()
	s := NewRcloneStore()
	if _, found, err := s.Load(t.Context(), id); found || err != nil {
		t.Fatal(found, err)
	}
	t.Cleanup(func() {
		if err := keyring.Delete(rcloneService, id); err != nil {
			t.Error("remova manualmente a entrada", rcloneService, id, err)
		}
	})
	if err := s.Save(t.Context(), id, secret); err != nil {
		t.Fatal(err)
	}
	if got, found, err := NewRcloneStore().Load(t.Context(), id); got != secret || !found || err != nil {
		t.Fatal("senha não recuperada", found, err)
	}
}
