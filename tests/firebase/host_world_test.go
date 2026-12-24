//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"fmt"
	"testing"
)

func checkHostReservation(t *testing.T, path string, owner, admin account, free fields, world, head string) {
	t.Helper()
	fixture := account{token: "owner"}
	operator := login(t, "published-operator")
	group := path[:len(path)-len("/state")]
	operator.call("GET", path, nil, "").expect(t, 401, 403)
	operator.call("PUT", path, free, "").expect(t, 401, 403)
	fixture.call("PUT", group+"/members/"+operator.uid, fields{"role": "OPERATOR"}, "").expect(t, 200)
	read := operator.call("GET", path, nil, "")
	read.expect(t, 200)
	worlds := free["worlds"].(fields)
	record := worlds[world].(fields)
	entry := record["history"].(fields)[head].(fields)
	file := entry["object"].(fields)
	host := func(a account, n int) fields {
		return fields{"schema": 1, "phase": "PREPARING", "generation": 4, "worlds": worlds, "session": fields{
			"purpose": "HOST", "worldId": world, "baseRevisionId": head, "uid": a.uid, "name": record["name"],
			"installationId": fmt.Sprintf("abab0000-1111-4234-8123-123456789ab%d", n),
			"sessionId":      fmt.Sprintf("dddd0000-1111-4234-8123-123456789ab%d", n),
			"operationId":    fmt.Sprintf("host%d", n), "startedAt": fields{".sv": "timestamp"},
		}}
	}
	bad := host(operator, 0)
	claim := bad["session"].(fields)
	for _, tc := range []struct {
		target fields
		key    string
		value  any
	}{
		{claim, "sessionId", entry["sessionId"]}, {claim, "uid", owner.uid}, {claim, "baseRevisionId", nil}, {claim, "baseRevisionId", "019b5124-7890-7c12-9123-abcdef123457"},
		{claim, "purpose", "CREATE"}, {bad, "worlds", nil}, {bad, "generation", 7}, {record, "name", "alterado"}, {record, "history", nil},
		{entry, "authorUid", operator.uid}, {entry, "bytes", 1234}, {file, "fileId", "forged"}, {entry, "sha256", nil}, {worlds, "other", record},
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
	winner := operator
	if group == "groups/first-world-0" {
		operator.call("PUT", path, host(operator, 0), read.etag).expect(t, 200)
	} else {
		contenders := [2]account{admin, operator}
		index := compete(t, func(n int) response { return contenders[n].call("PUT", path, host(contenders[n], n), read.etag) })
		winner = contenders[index]
	}
	result := owner.call("GET", path, nil, "")
	result.expect(t, 200)
	var got struct {
		Worlds     json.RawMessage
		Generation int
		Phase      string
		Session    struct{ UID, BaseRevisionID string }
	}
	if json.Unmarshal(result.body, &got) != nil || got.Generation != 4 || got.Phase != "PREPARING" || got.Session.UID != winner.uid || got.Session.BaseRevisionID != head {
		t.Fatal("reserva incorreta")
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
	owner.call("PUT", path, free, "").expect(t, 401, 403)
}
