//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"net/url"
	"sync"
	"testing"
	"time"
)

func TestBootstrapInvitations(t *testing.T) {
	fixture := account{token: "owner"}
	owner, admin, guest, other := login(t, "issuer"), login(t, "admin"), login(t, "guest"), login(t, "outsider")
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	const path = "groups/invite"
	const invitations = path + "/invitations/"
	fixture.call("PUT", path, fields{"ownerUid": owner.uid, "creationId": "create", "state": state{Schema: 1, Phase: "FREE"}, "members": fields{admin.uid: fields{"role": "ADMIN"}}}, "").expect(t, 200)
	issue := func(a account) fields {
		return fields{"issuerUid": a.uid, "email": "guest@example.test", "issuedAt": fields{".sv": "timestamp"}}
	}
	respond := func(a account, id, role string) response {
		return a.call("PATCH", path, fields{
			"invitations/" + id + "/decision": fields{"uid": a.uid, "action": "ACCEPT", "operationId": "accept"},
			"members/" + a.uid:                fields{"role": role, "invitationId": id},
		}, "")
	}
	owner.call("PUT", invitations+"one", issue(owner), "null_etag").expect(t, 200)
	query := url.Values{"orderBy": {`"email"`}, "equalTo": {`"guest@example.test"`}}
	guest.callQuery("GET", path+"/invitations", nil, "", query).expect(t, 200)
	other.callQuery("GET", path+"/invitations", nil, "", query).expect(t, 401, 403)
	guest.call("GET", path+"/invitations", nil, "").expect(t, 401, 403)
	unverified := loginWithProvider(t, "unverified", "google.com", false)
	pending := issue(owner)
	pending["email"] = "unverified@example.test"
	owner.call("PUT", invitations+"unverified", pending, "").expect(t, 200)
	respond(unverified, "unverified", "OPERATOR").expect(t, 401, 403)
	forged := issue(owner)
	forged["issuedAt"] = time.Now().Add(24 * time.Hour).UnixMilli()
	owner.call("PUT", invitations+"future", forged, "").expect(t, 401, 403)
	owner.call("PUT", invitations+"one", issue(owner), "").expect(t, 401, 403)
	other.call("GET", invitations+"one", nil, "").expect(t, 401, 403)
	guest.call("GET", invitations+"one", nil, "").expect(t, 200)
	guest.call("GET", path, nil, "").expect(t, 401, 403)
	respond(other, "one", "OPERATOR").expect(t, 401, 403)
	respond(guest, "one", "ADMIN").expect(t, 401, 403)
	guest.call("PUT", path+"/members/"+guest.uid, fields{"role": "OPERATOR", "invitationId": "one"}, "").expect(t, 401, 403)
	decision := fields{"uid": guest.uid, "action": "ACCEPT", "operationId": "answer"}
	guest.call("PUT", invitations+"one/decision", decision, "").expect(t, 401, 403)
	decision["action"] = "DECLINE"
	guest.call("PUT", invitations+"one/decision", decision, "").expect(t, 200)
	respond(guest, "one", "OPERATOR").expect(t, 401, 403)
	expired := issue(owner)
	issued := owner.call("GET", invitations+"one/issuedAt", nil, "")
	issued.expect(t, 200)
	var issuedAt int64
	if json.Unmarshal(issued.body, &issuedAt) != nil || issuedAt <= 0 {
		t.Fatal("horário de emissão ausente")
	}
	expired["issuedAt"] = issuedAt - (7 * 24 * time.Hour).Milliseconds()
	fixture.call("PUT", invitations+"expired", expired, "").expect(t, 200)
	respond(guest, "expired", "OPERATOR").expect(t, 401, 403)
	guest.call("PUT", invitations+"expired/decision", decision, "").expect(t, 401, 403)
	for _, key := range []string{invitations + "expired/decision", path + "/members/" + guest.uid} {
		r := owner.call("GET", key, nil, "")
		r.expect(t, 200)
		if string(r.body) != "null" {
			t.Fatal("convite vencido gerou decisão ou vínculo")
		}
	}
	admin.call("PUT", invitations+"two", issue(admin), "").expect(t, 200)
	fixture.call("DELETE", path+"/members/"+admin.uid, nil, "").expect(t, 200)
	admin.call("PUT", invitations+"three", issue(admin), "").expect(t, 401, 403)
	// A decisão e o vínculo precisam concordar mesmo quando as respostas competem.
	split := issue(owner)
	split["email"] = "outsider@example.test"
	owner.call("PUT", invitations+"split", split, "").expect(t, 200)
	var wg sync.WaitGroup
	var accept, decline response
	wg.Go(func() { accept = respond(other, "split", "OPERATOR") })
	wg.Go(func() {
		decline = other.call("PUT", invitations+"split/decision", fields{"uid": other.uid, "action": "DECLINE", "operationId": "decline"}, "")
	})
	wg.Wait()
	action := "ACCEPT"
	if accept.code == 200 {
		decline.expect(t, 401, 403)
	} else {
		accept.expect(t, 401, 403)
		decline.expect(t, 200)
		action = "DECLINE"
	}
	saved := owner.call("GET", invitations+"split/decision", nil, "")
	saved.expect(t, 200)
	var got struct{ UID, Action string }
	if json.Unmarshal(saved.body, &got) != nil || got.UID != other.uid || got.Action != action {
		t.Fatal("decisão divergente da resposta vencedora")
	}
	member := owner.call("GET", path+"/members/"+other.uid, nil, "")
	member.expect(t, 200)
	var link struct{ Role, InvitationID string }
	if action == "DECLINE" {
		if string(member.body) != "null" {
			t.Fatal("recusa criou vínculo")
		}
	} else if json.Unmarshal(member.body, &link) != nil || link.Role != "OPERATOR" || link.InvitationID != "split" {
		t.Fatal("aceite sem vínculo correspondente")
	}

	results := make(chan response, 2)
	for range 2 {
		wg.Go(func() { results <- respond(guest, "two", "OPERATOR") })
	}
	wg.Wait()
	a, b := <-results, <-results
	if b.code == 200 {
		a, b = b, a
	}
	a.expect(t, 200)
	b.expect(t, 401, 403)
	guest.call("PUT", invitations+"three", issue(guest), "").expect(t, 401, 403)
	guest.call("PUT", path+"/members/"+guest.uid+"/role", "ADMIN", "").expect(t, 401, 403)
	fixture.call("DELETE", path+"/members/"+guest.uid, nil, "").expect(t, 200)
	respond(guest, "two", "OPERATOR").expect(t, 401, 403)
}
