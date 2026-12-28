//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"testing"
)

func checkHostReservation(t *testing.T, path string, owner, admin account, free fields, world, head string) {
	t.Helper()
	fixture := account{token: "owner"}
	operator := login(t, "published-operator")
	group := path[:len(path)-len("/state")]
	operator.call("GET", path, nil, "").expect(t, 401, 403)
	operator.call("PUT", path, free, "").expect(t, 401, 403)
	member := group + "/members/" + operator.uid
	fixture.call("PUT", member, fields{"role": "OPERATOR"}, "").expect(t, 200)
	worlds := free["worlds"].(fields)
	record := worlds[world].(fields)
	entry := record["history"].(fields)[head].(fields)
	file := entry["object"].(fields)
	// M2A só cria o primeiro mundo. Preparar o segundo diretamente no emulador.
	const siblingID = "019b5123-4567-7abc-8def-123456789ab9"
	const siblingHead = "019b5124-7890-7c12-9123-abcdef123458"
	const object = "cb473024-54ec-4912-a117-a31ae9a1c708"
	siblingEntry := maps.Clone(entry)
	siblingEntry["sessionId"] = "cdcd0000-1111-4234-8123-123456789ab9"
	siblingEntry["object"] = fields{"objectId": object, "fileId": "file-2", "path": "worlds/" + siblingID + "/snapshots/" + object + ".zip"}
	sibling := fields{"name": "Vizinho", "head": siblingHead, "history": fields{siblingHead: siblingEntry}}
	worlds[siblingID] = sibling
	fixture.call("PUT", path+"/worlds/"+siblingID, sibling, "").expect(t, 200)
	read := operator.call("GET", path, nil, "")
	read.expect(t, 200)
	if read.etag == "" {
		t.Fatal("estado sem ETag")
	}
	host := func(a account, n int) fields {
		return fields{"schema": 1, "phase": "PREPARING", "generation": 4, "worlds": worlds, "session": fields{
			"purpose": "HOST", "worldId": world, "baseRevisionId": head, "uid": a.uid, "name": record["name"],
			"installationId": fmt.Sprintf("abab0000-1111-4234-8123-123456789ab%d", n),
			"sessionId":      fmt.Sprintf("dddd0000-1111-4234-8123-123456789ab%d", n),
			"operationId":    fmt.Sprintf("host%d", n), "startedAt": fields{".sv": "timestamp"},
		}}
	}
	patch := func(a account, n int) fields {
		value := host(a, n)
		delete(value, "schema")
		delete(value, "worlds")
		return value
	}
	// A revogação muda members, mas mantém a versão de state.
	fixture.call("DELETE", member, nil, "").expect(t, 200)
	operator.call("PATCH", path, patch(operator, 0), "").expect(t, 401, 403)
	fixture.call("PUT", member, fields{"role": "OPERATOR"}, "").expect(t, 200)
	bad := host(operator, 0)
	claim := bad["session"].(fields)
	for _, tc := range []struct {
		target fields
		key    string
		value  any
	}{
		{claim, "sessionId", entry["sessionId"]}, {claim, "uid", owner.uid}, {claim, "baseRevisionId", nil}, {claim, "baseRevisionId", "019b5124-7890-7c12-9123-abcdef123457"},
		{claim, "purpose", "CREATE"}, {bad, "worlds", nil}, {bad, "generation", 7}, {bad, "phase", "RUNNING"}, {record, "name", "alterado"}, {record, "history", nil},
		{entry, "authorUid", operator.uid}, {entry, "bytes", 1234}, {file, "fileId", "forged"}, {entry, "sha256", nil}, {worlds, "other", record},
		{sibling, "name", "alterado"}, {sibling, "head", head},
	} {
		old := tc.target[tc.key]
		tc.target[tc.key] = tc.value
		res := operator.call("PUT", path, bad, "")
		if res.code == 200 {
			t.Fatalf("alteração indevida em %s", tc.key)
		}
		res.expect(t, 401, 403)
		if old == nil {
			delete(tc.target, tc.key)
		} else {
			tc.target[tc.key] = old
		}
	}
	contenders := [2]account{admin, operator}
	if group == "groups/first-world-0" {
		contenders[0] = operator
	}
	other := contenders[0].call("GET", path, nil, "")
	other.expect(t, 200)
	if other.etag != read.etag {
		t.Fatal("tentativa recusada alterou o estado")
	}
	index := compete(t, func(n int) response {
		return contenders[n].call("PATCH", path, patch(contenders[n], n), "")
	}, 401, 403)
	winner := contenders[index]
	expected := host(winner, index)["session"].(fields)
	result := owner.call("GET", path, nil, "")
	result.expect(t, 200)
	var got struct {
		Worlds     json.RawMessage
		Generation int
		Phase      string
		Session    struct{ UID, BaseRevisionID, InstallationID, SessionID, OperationID, WorldID string }
	}
	if json.Unmarshal(result.body, &got) != nil || got.Generation != 4 || got.Phase != "PREPARING" || got.Session.UID != winner.uid || got.Session.BaseRevisionID != head || got.Session.WorldID != world {
		t.Fatal("reserva incorreta")
	}
	if got.Session.InstallationID != expected["installationId"] || got.Session.SessionID != expected["sessionId"] || got.Session.OperationID != expected["operationId"] {
		t.Fatal("reserva não corresponde à instalação vencedora")
	}
	var catalog fields
	if json.Unmarshal(got.Worlds, &catalog) != nil {
		t.Fatal("catálogo inválido")
	}
	before, _ := json.Marshal(worlds)
	after, _ := json.Marshal(catalog)
	if string(before) != string(after) {
		t.Fatal("catálogo alterado")
	}
	loser := 1 - index
	contenders[loser].call("PUT", path, host(contenders[loser], loser), "").expect(t, 401, 403)
	contenders[loser].call("PATCH", path, patch(contenders[loser], loser), "").expect(t, 401, 403)
	owner.call("PUT", path, free, "").expect(t, 401, 403)
	kept := owner.call("GET", path, nil, "")
	kept.expect(t, 200)
	if result.etag == "" || kept.etag != result.etag {
		t.Fatal("reserva vencedora alterada")
	}
}
