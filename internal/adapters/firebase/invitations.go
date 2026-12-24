package firebase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/group"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

func invitationPath(c group.Command) string { return "groups/" + c.Key.GroupID + "/invitations" }

// InvitationsFor consulta apenas o e-mail verificado pelo Firebase.
// A consulta não altera a associação nem consome convites.
func (r *Registry) InvitationsFor(ctx context.Context, c group.Command, email string) (map[string]group.Invitation, error) {
	encoded, _ := json.Marshal(email)
	q := url.Values{"orderBy": {`"email"`}, "equalTo": {string(encoded)}}
	var result map[string]group.Invitation
	err := r.request(ctx, c, http.MethodGet, invitationPath(c), q, nil, &result)
	return result, err
}

func (r *Registry) FindInvitation(ctx context.Context, c group.Command, id string) (*group.Invitation, error) {
	if !group.ValidID(id) {
		return nil, session.ErrInvalid
	}
	var result *group.Invitation
	err := r.request(ctx, c, http.MethodGet, invitationPath(c)+"/"+id, nil, nil, &result)
	return result, err
}

func (r *Registry) SendInvitation(ctx context.Context, c group.Command, email string) error {
	body, _ := json.Marshal(map[string]any{"issuerUid": c.UID, "email": email, "issuedAt": map[string]string{".sv": "timestamp"}})
	return r.request(ctx, c, http.MethodPut, invitationPath(c)+"/"+c.OperationID, nil, body, nil)
}

func (r *Registry) Decide(ctx context.Context, c group.Command, id string, d group.Decision) error {
	if !group.ValidID(id) || strings.ContainsAny(c.UID, "/.#$[]") || d.UID != c.UID || d.OperationID != c.OperationID {
		return session.ErrInvalid
	}
	changes := map[string]any{"invitations/" + id + "/decision": d}
	switch d.Action {
	case "ACCEPT":
		changes["members/"+c.UID] = map[string]string{"invitationId": id, "role": "OPERATOR"}
	case "DECLINE":
	default:
		return session.ErrInvalid
	}
	body, _ := json.Marshal(changes)
	return r.request(ctx, c, http.MethodPatch, "groups/"+c.Key.GroupID, nil, body, nil)
}
