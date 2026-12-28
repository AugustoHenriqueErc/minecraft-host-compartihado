//go:build firebase && bootstrap

package firebase_test

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type cycleState struct {
	Schema     int               `json:"schema"`
	Generation uint64            `json:"generation"`
	Phase      string            `json:"phase"`
	Session    fields            `json:"session,omitempty"`
	Worlds     map[string]fields `json:"worlds"`
}

func cycleRead(t *testing.T, a account, path string) (cycleState, string) {
	t.Helper()
	res := a.call("GET", path, nil, "")
	res.expect(t, 200)
	var s cycleState
	if err := json.Unmarshal(res.body, &s); err != nil {
		t.Fatal(err)
	}
	return s, res.etag
}

func copyFields(t *testing.T, v fields) fields {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var result fields
	if err = json.Unmarshal(b, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestBootstrapC4(t *testing.T) {
	requireEmulators(t)
	owner, a, b := login(t, "c4-owner"), login(t, "c4-a"), login(t, "c4-b")
	fixture := account{token: "owner"}
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	const path = "groups/c4/state"
	world, sibling := uuid.Must(uuid.NewV7()).String(), uuid.Must(uuid.NewV7()).String()
	initial, oldSession := uuid.Must(uuid.NewV7()).String(), uuid.NewString()
	object := uuid.NewString()
	entry := fields{"sessionId": oldSession, "authorUid": owner.uid, "sha256": strings.Repeat("a", 64), "profileHash": strings.Repeat("b", 64), "bytes": 10, "uncompressedBytes": 15, "publishedAt": "2026-12-28T12:00:00Z", "object": fields{"objectId": object, "fileId": "first-file", "path": "worlds/" + world + "/snapshots/" + object + ".zip"}}
	record := fields{"name": "Casa", "head": initial, "history": fields{initial: entry}}
	siblingRecord := copyFields(t, record)
	siblingObject := siblingRecord["history"].(fields)[initial].(fields)["object"].(fields)
	siblingObject["path"] = "worlds/" + sibling + "/snapshots/" + object + ".zip"
	free := cycleState{Schema: 1, Generation: 3, Phase: "FREE", Worlds: map[string]fields{world: record, sibling: siblingRecord}}
	fixture.call("PUT", "groups/c4", fields{"ownerUid": owner.uid, "creationId": "fixture", "members": fields{a.uid: fields{"role": "OPERATOR"}, b.uid: fields{"role": "ADMIN"}}, "state": free}, "").expect(t, 200)
	siblingBytes, _ := json.Marshal(siblingRecord)
	unchanged := func(t *testing.T, tag string) {
		t.Helper()
		s, after := cycleRead(t, owner, path)
		kept, _ := json.Marshal(s.Worlds[sibling])
		if tag != "" && after != tag || string(kept) != string(siblingBytes) {
			t.Fatal("escrita indevida mudou o estado ou o mundo vizinho")
		}
	}
	reject := func(t *testing.T, actor account, delta fields) {
		t.Helper()
		_, tag := cycleRead(t, owner, path)
		actor.call("PATCH", path, delta, "").expect(t, 401, 403)
		unchanged(t, tag)
	}
	claim := func(actor account) fields {
		s, _ := cycleRead(t, actor, path)
		return fields{"generation": s.Generation + 1, "phase": "PREPARING", "session": fields{"purpose": "HOST", "worldId": world, "name": "Casa", "baseRevisionId": s.Worlds[world]["head"], "uid": actor.uid, "installationId": uuid.NewString(), "sessionId": uuid.NewString(), "operationId": uuid.NewString(), "startedAt": fields{".sv": "timestamp"}}}
	}
	transition := func(actor account, phase string) cycleState {
		t.Helper()
		before, _ := cycleRead(t, actor, path)
		actor.call("PATCH", path, fields{"phase": phase, "generation": before.Generation + 1}, "").expect(t, 200)
		after, _ := cycleRead(t, actor, path)
		if after.Generation != before.Generation+1 || after.Phase != phase || after.Worlds[world]["head"] != before.Worlds[world]["head"] {
			t.Fatal("transição parcial")
		}
		unchanged(t, "")
		return after
	}
	publication := func(actor account) fields {
		s, _ := cycleRead(t, actor, path)
		head, obj := uuid.Must(uuid.NewV7()).String(), uuid.NewString()
		revision := fields{"parent": s.Worlds[world]["head"], "sessionId": s.Session["sessionId"], "authorUid": actor.uid, "sha256": strings.Repeat("c", 64), "profileHash": strings.Repeat("b", 64), "bytes": 20, "uncompressedBytes": 30, "publishedAt": "2026-12-28T12:01:00Z", "object": fields{"objectId": obj, "fileId": "next-file", "path": "worlds/" + world + "/snapshots/" + obj + ".zip"}}
		return fields{"phase": "FREE", "generation": s.Generation + 1, "session": nil, "worlds/" + world: fields{"name": "Casa", "head": head, "history": fields{head: revision}}}
	}
	for _, field := range []string{"uid", "installationId", "sessionId", "operationId", "worldId", "baseRevisionId", "startedAt", "purpose", "name"} {
		invalid := claim(a)
		invalid["session"].(fields)[field] = nil
		reject(t, a, invalid)
	}
	// Disputa com o mesmo UID: somente uma geração pode ser consumida.
	requests := [2]fields{claim(a), claim(a)}
	winner := compete(t, func(n int) response { return a.call("PATCH", path, requests[n], "") }, 401, 403)
	current, tag := cycleRead(t, a, path)
	if current.Session["sessionId"] != requests[winner]["session"].(fields)["sessionId"] {
		t.Fatal("reserva divergente")
	}
	// PUT antigo e DELETE em qualquer ancestral/descendente não contornam o PATCH.
	a.call("PUT", path, current, tag).expect(t, 401, 403)
	for _, suffix := range []string{"", "/worlds", "/worlds/" + world, "/worlds/" + sibling, "/worlds/" + world + "/history/" + initial, "/session", "/generation"} {
		a.call("DELETE", path+suffix, nil, "").expect(t, 401, 403)
		unchanged(t, tag)
	}
	for _, field := range []string{"uid", "installationId", "sessionId", "operationId", "worldId", "baseRevisionId", "startedAt", "purpose"} {
		altered := copyFields(t, current.Session)
		altered[field] = "forged"
		reject(t, a, fields{"phase": "RUNNING", "generation": current.Generation + 1, "session": altered})
	}
	reject(t, a, fields{"phase": "FREE", "generation": current.Generation + 1, "session": nil})
	reject(t, a, fields{"phase": "UPLOADING", "generation": current.Generation + 1})
	reject(t, a, fields{"phase": "RUNNING", "generation": current.Generation})
	reject(t, a, fields{"phase": "RUNNING", "generation": float64(current.Generation) + 1.5})
	reject(t, b, fields{"phase": "RUNNING", "generation": current.Generation + 1})
	transition(a, "RUNNING")
	transition(a, "COUNTDOWN")
	transition(a, "RUNNING")
	transition(a, "COUNTDOWN")
	transition(a, "STOPPING")
	current = transition(a, "UPLOADING")
	pubA := publication(a)
	nextWorld := func(p fields) fields { return p["worlds/"+world].(fields) }
	nextEntry := func(p fields) fields { w := nextWorld(p); return w["history"].(fields)[w["head"].(string)].(fields) }
	for name, change := range map[string]func(fields){
		"sem liberação":        func(p fields) { p["session"] = current.Session },
		"sem publicação":       func(p fields) { delete(p, "worlds/"+world) },
		"sem geração":          func(p fields) { delete(p, "generation") },
		"mundo removido":       func(p fields) { p["worlds/"+world] = nil },
		"vizinho removido":     func(p fields) { p["worlds/"+sibling] = nil },
		"vizinho alterado":     func(p fields) { p["worlds/"+sibling+"/name"] = "perdido" },
		"catálogo substituído": func(p fields) { delete(p, "worlds/"+world); p["worlds"] = fields{world: nextWorld(pubA)} },
		"nome alterado":        func(p fields) { nextWorld(p)["name"] = "alterado" },
		"histórico extra":      func(p fields) { nextWorld(p)["history"].(fields)[initial] = entry },
		"base errada":          func(p fields) { nextEntry(p)["parent"] = uuid.Must(uuid.NewV7()).String() },
		"sem base":             func(p fields) { delete(nextEntry(p), "parent") },
		"sessão errada":        func(p fields) { nextEntry(p)["sessionId"] = oldSession },
		"autor errado":         func(p fields) { nextEntry(p)["authorUid"] = b.uid },
		"sem hash":             func(p fields) { delete(nextEntry(p), "sha256") },
		"hash inválido":        func(p fields) { nextEntry(p)["sha256"] = "inválido" },
		"tamanho vazio":        func(p fields) { nextEntry(p)["bytes"] = 0 },
		"tamanho fracionário":  func(p fields) { nextEntry(p)["uncompressedBytes"] = 1.5 },
		"sem arquivo":          func(p fields) { delete(nextEntry(p)["object"].(fields), "fileId") },
		"objeto anterior":      func(p fields) { nextEntry(p)["object"] = entry["object"] },
		"caminho errado":       func(p fields) { nextEntry(p)["object"].(fields)["path"] = "outro.zip" },
	} {
		t.Run(name, func(t *testing.T) { bad := copyFields(t, pubA); change(bad); reject(t, a, bad) })
	}
	// Revogação após leitura mantém a geração, mas impede a publicação.
	// A invalidação ainda é preparação privilegiada, sem implementar recuperação administrativa.
	invalidated := current
	invalidated.Phase, invalidated.Generation = "RECOVERY", current.Generation+1
	fixture.call("PUT", "groups/c4-invalidated", fields{"ownerUid": owner.uid, "creationId": "fixture", "members": fields{a.uid: fields{"role": "OPERATOR"}}, "state": invalidated}, "").expect(t, 200)
	_, invalidatedTag := cycleRead(t, a, "groups/c4-invalidated/state")
	late := maps.Clone(pubA)
	late["generation"] = invalidated.Generation + 1
	a.call("PATCH", "groups/c4-invalidated/state", late, "").expect(t, 401, 403)
	_, afterInvalidated := cycleRead(t, a, "groups/c4-invalidated/state")
	if afterInvalidated != invalidatedTag {
		t.Fatal("publicação liberou sessão invalidada")
	}
	fixture.call("DELETE", "groups/c4/members/"+a.uid, nil, "").expect(t, 200)
	reject(t, a, pubA)
	fixture.call("PUT", "groups/c4/members/"+a.uid, fields{"role": "OPERATOR"}, "").expect(t, 200)
	// A resposta aceita é descartada; a consulta atual basta para reconciliar A.
	a.call("PATCH", path, pubA, "").expect(t, 200)
	afterA, _ := cycleRead(t, a, path)
	if afterA.Phase != "FREE" || afterA.Session != nil || afterA.Generation != 11 || afterA.Worlds[world]["head"] != nextWorld(pubA)["head"] {
		t.Fatal("publicação A parcial")
	}
	checkCurrentPublication(t, a, path, world, current, nextWorld(pubA), false)
	reject(t, a, pubA)
	// Segundo ciclo com outro UID, impedimento de envio e retomada explícita.
	b.call("PATCH", path, claim(b), "").expect(t, 200)
	transition(b, "RUNNING")
	transition(b, "COUNTDOWN")
	transition(b, "STOPPING")
	transition(b, "PUBLISH_PENDING")
	transition(b, "UPLOADING")
	pubB := publication(b)
	b.call("PATCH", path, pubB, "").expect(t, 200)
	afterB, before := cycleRead(t, b, path)
	if afterB.Generation != 18 || afterB.Phase != "FREE" || afterB.Worlds[world]["head"] != nextWorld(pubB)["head"] {
		t.Fatal("publicação B parcial")
	}
	reject(t, a, pubA)
	// Outra sessão já ativa: retomar A não pode liberá-la nem repetir o envio.
	b.call("PATCH", path, claim(b), "").expect(t, 200)
	_, before = cycleRead(t, b, path)
	checkCurrentPublication(t, a, path, world, current, nextWorld(pubA), true)
	unchanged(t, before)
	// Tentativa de retomada antiga com geração atual também é recusada.
	forged := maps.Clone(pubA)
	latest, _ := cycleRead(t, b, path)
	forged["generation"] = latest.Generation + 1
	reject(t, a, forged)
	checkHostAdapter(t, owner, b, world, afterB)
	t.Logf("dois ciclos confirmados: gerações 11 e 18; sessão posterior preservada na geração %d", latest.Generation)
}
