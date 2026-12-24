//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestBootstrap(t *testing.T) {
	requireEmulators(t)
	fixture := account{token: "owner"}
	owner, other := login(t, "creator"), login(t, "third")
	const registry = "bootstrap/ownerUid"
	const path = "groups/first"
	initial := state{Schema: 1, Phase: "FREE"}
	record := func(id string) fields { return fields{"ownerUid": owner.uid, "creationId": id, "state": initial} }
	fixture.call("DELETE", registry, nil, "").expect(t, 200)
	other.call("PUT", registry, other.uid, "").expect(t, 401, 403)
	owner.call("PUT", path, record("first"), "").expect(t, 401, 403)
	fixture.call("PUT", registry, owner.uid, "").expect(t, 200)
	owner.call("GET", registry, nil, "").expect(t, 200)
	other.call("GET", registry, nil, "").expect(t, 401, 403)
	owner.call("PUT", registry, other.uid, "").expect(t, 401, 403)
	other.call("PUT", path, record("other"), "").expect(t, 401, 403)
	for key, value := range (fields{"ownerUid": other.uid, "creationId": nil, "state": nil, "members": fields{other.uid: "OWNER"}, "worlds": true}) {
		bad := record("invalid")
		bad[key] = value
		owner.call("PUT", path, bad, "").expect(t, 401, 403)
	}
	for key, value := range (fields{"schema": 2, "generation": 1, "phase": "RUNNING", "session": true, "worlds": true}) {
		bad := record("invalid")
		s := fields{"schema": 1, "generation": 0, "phase": "FREE"}
		s[key] = value
		bad["state"] = s
		owner.call("PUT", path, bad, "").expect(t, 401, 403)
	}
	winner := compete(t, func(n int) response { return owner.call("PUT", path, record(fmt.Sprint(n)), "null_etag") })
	owner.call("PUT", path, record("replace"), "").expect(t, 401, 403)
	owner.call("DELETE", path, nil, "").expect(t, 401, 403)
	other.call("GET", path, nil, "").expect(t, 401, 403)
	owner.call("PUT", "groups/second", record("second"), "null_etag").expect(t, 200)
	r := owner.call("GET", path, nil, "")
	r.expect(t, 200)
	var got struct {
		OwnerUID, CreationID string
		State                state
	}
	if json.Unmarshal(r.body, &got) != nil || got.OwnerUID != owner.uid || got.CreationID != fmt.Sprint(winner) || got.State.Schema != 1 || got.State.Generation != 0 || got.State.Phase != "FREE" || got.State.Session != nil || got.State.Worlds != nil {
		t.Fatal("grupo inicial incorreto")
	}
}
