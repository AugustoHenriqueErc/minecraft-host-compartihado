package firebase

import (
	"net/http"
	"testing"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

func TestWorlds(t *testing.T) {
	r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := publishedFixture()
	body := "null"
	r.http.Transport = transport(func(q *http.Request) (*http.Response, error) {
		if q.Method != "GET" || q.URL.Path != "/groups/first/state/worlds.json" {
			t.Fatal("consulta fora do grupo")
		}
		return reply(200, body), nil
	})
	a := auth.Account{ProjectID: "demo", UID: "owner"}
	if worlds, err := r.Worlds(t.Context(), a, req.Key); err != nil || len(worlds) != 0 {
		t.Fatal(err)
	}
	body = `{"` + req.Base + `":{"name":"Casa","head":"` + req.Base + `"},"` + req.WorldID + `":{"name":"Casa","head":"` + req.Base + `"}}`
	if worlds, err := r.Worlds(t.Context(), a, req.Key); err != nil || len(worlds) != 2 || worlds[0].ID != req.WorldID || worlds[1].ID != req.Base {
		t.Fatal(worlds, err)
	}
	body = `{"` + req.WorldID + `":{"name":"Casa\nFalsa","head":"` + req.Base + `"}}`
	if _, err = r.Worlds(t.Context(), a, req.Key); err != session.ErrInvalid {
		t.Fatal(err)
	}
	a.ProjectID = "other"
	if _, err = r.Worlds(t.Context(), a, req.Key); err != session.ErrInvalid {
		t.Fatal(err)
	}
}
