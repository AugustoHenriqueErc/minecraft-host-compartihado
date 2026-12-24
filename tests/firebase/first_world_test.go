//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestBootstrapFirstWorld(t *testing.T) {
	fixture := account{token: "owner"}
	owner, admin, operator := login(t, "first-owner"), login(t, "first-admin"), login(t, "first-operator")
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	seed := fields{"ownerUid": owner.uid, "creationId": "init", "members": fields{admin.uid: fields{"role": "ADMIN"}, operator.uid: fields{"role": "OPERATOR"}}}
	claim := func(a account, n int, name string) fields {
		return fields{"schema": 1, "generation": 1, "phase": "PREPARING", "session": fields{
			"uid": a.uid, "purpose": "CREATE", "worldId": fmt.Sprintf("019b5123-4567-7abc-8def-123456789ab%d", n), "name": name, "installationId": fmt.Sprintf("abab0000-1111-4234-8123-123456789ab%d", n), "sessionId": fmt.Sprintf("cdcd0000-1111-4234-8123-123456789ab%d", n), "operationId": fmt.Sprintf("op%d", n), "startedAt": fields{".sv": "timestamp"}}}
	}
	fixture.call("PUT", "groups/no-state", seed, "").expect(t, 200)
	for _, path := range []string{"groups/no-state/state", "groups/absent/state"} {
		owner.call("PUT", path, claim(owner, 0, "Casa"), "").expect(t, 401, 403)
	}
	seed["state"] = state{Schema: 1, Phase: "FREE"}
	people := [2]account{owner, admin}
	for i, second := range []string{"Casa", "Outro"} {
		base := fmt.Sprintf("groups/first-world-%d", i)
		fixture.call("PUT", base, seed, "").expect(t, 200)
		path := base + "/state"
		operator.call("PUT", path, claim(operator, 0, "Casa"), "").expect(t, 401, 403)
		admin.call("PUT", path, claim(owner, 0, "Casa"), "").expect(t, 401, 403)
		for k, v := range (fields{"installationId": "pc", "sessionId": "bad", "startedAt": 1, "operationId": nil, "purpose": "HOST", "worldId": "invalid", "base": "old", "name": "   "}) {
			bad := claim(owner, 0, "Casa")
			bad["session"].(fields)[k] = v
			owner.call("PUT", path, bad, "").expect(t, 401, 403)
		}
		for k, v := range (fields{"generation": 2, "phase": "RUNNING", "worlds": true, "session": nil}) {
			bad := claim(owner, 0, "Casa")
			bad[k] = v
			owner.call("PUT", path, bad, "").expect(t, 401, 403)
		}
		_, tag := owner.read(t, path)
		_, otherTag := admin.read(t, path)
		if tag != otherTag {
			t.Fatal("leituras divergentes")
		}
		names := [2]string{"Casa", second}
		winner := compete(t, func(n int) response { return people[n].call("PUT", path, claim(people[n], n, names[n]), tag) })
		r := people[winner].call("GET", path, nil, "")
		r.expect(t, 200)
		var result struct {
			Generation int
			Phase      string
			Session    struct {
				UID, OperationID, Name string
				StartedAt              int64
			}
		}
		if json.Unmarshal(r.body, &result) != nil || result.Generation != 1 || result.Phase != "PREPARING" || result.Session.UID != people[winner].uid || result.Session.OperationID != fmt.Sprintf("op%d", winner) || result.Session.Name != names[winner] || result.Session.StartedAt <= 0 {
			t.Fatal("reserva divergente")
		}
		owner.call("PUT", path, seed["state"], "").expect(t, 401, 403)
		admin.call("DELETE", path, nil, "").expect(t, 401, 403)
		checkInitialPublish(t, path, owner, admin, people[winner], people[1-winner], r)
	}
}
