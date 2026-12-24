//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func checkInitialPublish(t *testing.T, path string, owner, admin, host, other account, preparing response) {
	t.Helper()
	var state fields
	if err := json.Unmarshal(preparing.body, &state); err != nil {
		t.Fatal(err)
	}
	claim := state["session"].(map[string]any)
	world := claim["worldId"].(string)
	state["generation"], state["phase"] = 2, "UPLOADING"
	original := claim["installationId"]
	claim["installationId"] = "22222222-1111-4234-8123-123456789abc"
	host.call("PUT", path, state, "").expect(t, 401, 403)
	claim["installationId"] = original
	other.call("PUT", path, state, "").expect(t, 401, 403)
	host.call("PUT", path, state, preparing.etag).expect(t, 200)
	active := host.call("GET", path, nil, "")
	active.expect(t, 200)
	const revision = "019b5124-7890-7c12-9123-abcdef123456"
	const object = "cb473024-54ec-4912-a117-a31ae9a1c709"
	file := fields{"objectId": object, "fileId": "file-1", "path": "worlds/" + world + "/snapshots/" + object + ".zip"}
	entry := fields{"sessionId": claim["sessionId"], "authorUid": host.uid, "sha256": strings.Repeat("a", 64), "profileHash": strings.Repeat("b", 64), "bytes": 10, "uncompressedBytes": 15, "publishedAt": "2026-12-24T12:00:00Z", "object": file}
	history := fields{revision: entry}
	record := fields{"name": claim["name"], "head": revision, "history": history}
	worlds := fields{world: record}
	released := fields{"schema": 1, "generation": 3, "phase": "FREE", "worlds": worlds}
	other.call("PUT", path, released, "").expect(t, 401, 403)
	host.call("PUT", path, released, preparing.etag).expect(t, 412)
	for _, change := range []struct {
		target fields
		key    string
		bad    any
	}{
		{entry, "sessionId", "another"}, {entry, "authorUid", other.uid}, {entry, "parent", "old"}, {entry, "bytes", 0}, {entry, "sha256", "bad"}, {file, "path", "wrong"}, {file, "fileId", nil}, {history, "extra", entry}, {worlds, "extra", record}, {record, "head", "invalid"}, {released, "session", claim}, {released, "worlds", nil},
	} {
		old, exists := change.target[change.key]
		change.target[change.key] = change.bad
		host.call("PUT", path, released, "").expect(t, 401, 403)
		if exists {
			change.target[change.key] = old
		} else {
			delete(change.target, change.key)
		}
	}
	// A preparação privilegiada simula a invalidação feita por recuperação.
	// Usar uma cópia para não interferir na disputa do grupo original.
	fixture := account{token: "owner"}
	const invalidated = "groups/invalidated"
	var upload fields
	if json.Unmarshal(active.body, &upload) != nil {
		t.Fatal("estado de envio inválido")
	}
	fixture.call("PUT", invalidated, fields{"ownerUid": owner.uid, "creationId": "fixture", "members": fields{admin.uid: fields{"role": "ADMIN"}}, "state": upload}, "").expect(t, 200)
	stale := host.call("GET", invalidated+"/state", nil, "")
	stale.expect(t, 200)
	upload["phase"] = "RECOVERY"
	upload["generation"] = 3
	fixture.call("PUT", invalidated+"/state", upload, "").expect(t, 200)
	host.call("PUT", invalidated+"/state", released, stale.etag).expect(t, 412)
	host.call("PUT", invalidated+"/state", released, "").expect(t, 401, 403)

	host.call("PUT", path, released, active.etag).expect(t, 200)
	// Ignorar a confirmação e verificar o resultado pelo histórico.
	confirmed := host.call("GET", path, nil, "")
	confirmed.expect(t, 200)
	var got fields
	if json.Unmarshal(confirmed.body, &got) != nil {
		t.Fatal("estado inválido")
	}
	expected, _ := json.Marshal(released)
	actual, _ := json.Marshal(got)
	if string(expected) != string(actual) {
		t.Fatal("publicação parcial")
	}
	host.call("PUT", path, released, active.etag).expect(t, 412)
	host.call("DELETE", path+"/worlds/"+world+"/history/"+revision, nil, "").expect(t, 401, 403)
	checkHostReservation(t, path, owner, admin, released, world, revision)
}
