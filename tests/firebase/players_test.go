//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"testing"
)

func TestBootstrapPlayers(t *testing.T) {
	fixture := account{token: "owner"}
	owner, admin, host, other := login(t, "players-owner"), login(t, "players-admin"), login(t, "players-host"), login(t, "players-other")
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	const id = "ab123456-7890-4abc-8123-1234567890ab"
	const base = "groups/players"
	const path = base + "/players/" + id
	const sibling = "groups/sibling/players/" + id
	initial := fields{"ownerUid": owner.uid, "creationId": "init", "state": state{Schema: 1, Phase: "FREE"}}
	owner.call("PUT", "groups/sibling", initial, "null_etag").expect(t, 200)
	record := func(name, op string) fields { return fields{"name": name, "operationId": op} }
	first := record("Alex_1", "one")
	initial["players"] = fields{id: first}
	owner.call("PUT", base, initial, "null_etag").expect(t, 401, 403)
	delete(initial, "players")
	owner.call("PUT", base, initial, "null_etag").expect(t, 200)
	fixture.call("PUT", base+"/members", fields{admin.uid: fields{"role": "ADMIN"}, host.uid: fields{"role": "OPERATOR"}}, "").expect(t, 200)
	fixture.call("PUT", base+"/state", fields{"schema": 1, "generation": 2, "phase": "RUNNING", "session": fields{"uid": host.uid}}, "").expect(t, 200)
	owner.call("PUT", sibling, first, "null_etag").expect(t, 200)
	admin.call("PUT", sibling, record("Other", "other"), "").expect(t, 401, 403)
	other.call("GET", path, nil, "").expect(t, 401, 403)
	host.call("PUT", path, first, "").expect(t, 401, 403)
	owner.call("PUT", base+"/players/not-a-uuid", first, "").expect(t, 401, 403)
	owner.call("PUT", path, record("invalid name", "bad"), "").expect(t, 401, 403)
	owner.call("PUT", path, fields{"name": "Alex", "operationId": "bad", "role": "ADMIN"}, "").expect(t, 401, 403)
	missing := owner.call("GET", path, nil, "")
	missing.expect(t, 200)
	if missing.etag == "" {
		t.Fatal("UUID ausente sem versão")
	}
	owner.call("PUT", path, first, missing.etag).expect(t, 200)
	host.call("GET", base+"/players", nil, "").expect(t, 200)
	host.call("PATCH", base, fields{"players/" + id: record("Other", "second")}, "").expect(t, 401, 403)
	host.call("DELETE", path, nil, "").expect(t, 401, 403)
	before := admin.call("GET", path, nil, "")
	before.expect(t, 200)
	if before.etag == "" {
		t.Fatal("ETag ausente")
	}
	editors := [2]account{owner, admin}
	edits := [2]fields{record("Renamed", "two"), record("Updated", "update")}
	winner := compete(t, func(n int) response { return editors[n].call("PUT", path, edits[n], before.etag) })
	owner.call("PUT", path, nil, before.etag).expect(t, 412)
	current := owner.call("GET", path, nil, "")
	current.expect(t, 200)
	var saved fields
	if json.Unmarshal(current.body, &saved) != nil || saved["name"] != edits[winner]["name"] || saved["operationId"] != edits[winner]["operationId"] || current.etag == "" || current.etag == before.etag {
		t.Fatal("cadastro divergente da edição vencedora")
	}
	owner.call("PUT", path, nil, current.etag).expect(t, 200)
	membership := host.call("GET", base+"/members/"+host.uid+"/role", nil, "")
	membership.expect(t, 200)
	if string(membership.body) != `"OPERATOR"` {
		t.Fatal("remoção alterou o papel do host")
	}
	admin.call("PUT", path, first, "null_etag").expect(t, 200)
	fixture.call("DELETE", base+"/members/"+host.uid, nil, "").expect(t, 200)
	host.call("GET", path, nil, "").expect(t, 401, 403)
	kept := admin.call("GET", path, nil, "")
	kept.expect(t, 200)
	var player fields
	if json.Unmarshal(kept.body, &player) != nil || player["name"] != "Alex_1" {
		t.Fatal("remoção de membro excluiu jogador")
	}
	admin.call("PUT", path, record("Third", "three"), "").expect(t, 200)
	admin.call("DELETE", path, nil, "").expect(t, 200)
	owner.call("PUT", path, first, "null_etag").expect(t, 200)
	version := admin.call("GET", path, nil, "")
	version.expect(t, 200)
	fixture.call("DELETE", base+"/members/"+admin.uid, nil, "").expect(t, 200)
	admin.call("PUT", path, record("Denied", "four"), version.etag).expect(t, 401, 403)
	admin.call("PUT", path, nil, version.etag).expect(t, 401, 403)
	unchanged := owner.call("GET", path, nil, "")
	unchanged.expect(t, 200)
	if version.etag == "" || unchanged.etag != version.etag {
		t.Fatal("administrador revogado alterou o jogador")
	}
	preserved := owner.call("GET", sibling, nil, "")
	preserved.expect(t, 200)
	var got fields
	if json.Unmarshal(preserved.body, &got) != nil || got["name"] != "Alex_1" {
		t.Fatal("cadastro do outro grupo alterado")
	}
}
