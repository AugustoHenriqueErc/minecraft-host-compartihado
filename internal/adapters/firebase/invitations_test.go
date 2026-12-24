package firebase

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/sqlite"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

func TestInvitationJournal(t *testing.T) {
	for _, action := range []string{"ISSUE", "ACCEPT", "DECLINE"} {
		t.Run(action, func(t *testing.T) {
			db, err := sqlite.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			r, err := NewRegistry("demo", "demo.firebaseio.com", fakeTokens{})
			if err != nil {
				t.Fatal(err)
			}
			c := group.Command{Key: session.Key{ProjectID: "demo", GroupID: "g"}, UID: "owner", InstallationID: "pc", OperationID: "op"}
			service := group.NewInvitations(r, db)
			const email = "guest@example.test"
			const path = "/groups/g/invitations/"
			var current *group.Invitation
			id := "op"
			if action != "ISSUE" {
				id = "invite"
				current = &group.Invitation{IssuerUID: "issuer", Email: email, IssuedAt: 1000}
			}
			writes := 0
			r.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
				if req.Method == "GET" {
					if req.URL.Path != path+id+".json" {
						t.Fatal("consulta incorreta")
					}
					b, _ := json.Marshal(current)
					return reply(200, string(b)), nil
				}
				writes++
				op, err := db.Get("op")
				if err != nil || op.Status != session.Reconciling {
					t.Fatal("escrita anterior ao diário")
				}
				var fields map[string]json.RawMessage
				if json.NewDecoder(req.Body).Decode(&fields) != nil {
					t.Fatal("JSON inválido")
				}
				if action == "ISSUE" {
					if req.Method != "PUT" || req.Header.Get("If-Match") != "null_etag" || req.URL.Path != path+"op.json" || string(fields["issuedAt"]) != `{".sv":"timestamp"}` || string(fields["issuerUid"]) != `"owner"` || string(fields["email"]) != `"guest@example.test"` {
						t.Fatal("emissão inválida")
					}
					current = &group.Invitation{IssuerUID: c.UID, Email: email, IssuedAt: 1000}
				} else {
					if req.Method != "PATCH" || req.URL.Path != "/groups/g.json" || req.Header.Get("If-Match") != "" {
						t.Fatal("alteração não atômica")
					}
					if json.Unmarshal(fields["invitations/invite/decision"], &current.Decision) != nil || current.Decision.Action != action {
						t.Fatal("resposta inválida")
					}
					if action == "ACCEPT" && string(fields["members/owner"]) != `{"invitationId":"invite","role":"OPERATOR"}` {
						t.Fatal("papel incorreto")
					}
					if action == "DECLINE" && len(fields) != 1 {
						t.Fatal("recusa alterou associação")
					}
				}
				return nil, errors.New("resposta perdida")
			})
			run := func() error {
				switch action {
				case "ISSUE":
					return service.Issue(t.Context(), c, email)
				case "ACCEPT":
					return service.Accept(t.Context(), c, id)
				default:
					return service.Decline(t.Context(), c, id)
				}
			}
			for range 2 {
				if err := run(); err != nil {
					t.Fatal(err)
				}
			}
			if writes != 1 || !current.ExpiresAt().Equal(time.Unix(1, 0).Add(168*time.Hour)) {
				t.Fatal("repetição ou validade incorreta")
			}
			if action == "ISSUE" {
				if err := service.Issue(t.Context(), c, "other@example.test"); err != session.ErrInvalid {
					t.Fatal("destino trocado")
				}
			} else {
				c.OperationID = "another"
				if err := run(); err != session.ErrExists {
					t.Fatal("convite reutilizado")
				}
			}
		})
	}
}
