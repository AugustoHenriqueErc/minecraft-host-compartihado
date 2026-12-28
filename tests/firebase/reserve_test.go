//go:build firebase

package firebase_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

type lease struct {
	UID     string `json:"uid"`
	ID      string `json:"id"`
	Machine string `json:"machine"`
	Name    string `json:"name"`
	Purpose string `json:"purpose"`
	Base    string `json:"base,omitempty"`
}

type revision struct {
	Session string `json:"sessionId"`
	Author  string `json:"authorUid"`
	Parent  string `json:"parent,omitempty"`
	Object  string `json:"objectId"`
	Size    int    `json:"bytes"`
	Digest  string `json:"sha256"`
}

type world struct {
	Head    string              `json:"head"`
	History map[string]revision `json:"history"`
}

type state struct {
	Schema     int              `json:"schema"`
	Generation int              `json:"generation"`
	Phase      string           `json:"phase"`
	Session    *lease           `json:"session,omitempty"`
	Worlds     map[string]world `json:"worlds,omitempty"`
}

func (s state) reserve(a account, id, name string) state {
	s.Generation++
	s.Phase = "PREPARING"
	purpose := "CREATE"
	if s.Worlds != nil {
		purpose = "HOST"
	}
	s.Session = &lease{a.uid, id, "pc-" + id, name, purpose, s.Worlds["w"].Head}
	return s
}

func (s state) advance(phase string) state { s.Phase = phase; s.Generation++; return s }

func (s state) publish(id string) state {
	w := s.Worlds["w"]
	history := make(map[string]revision)
	for k, v := range w.History {
		history[k] = v
	}
	history[id] = revision{s.Session.ID, s.Session.UID, w.Head, "object-" + id, 128, strings.Repeat("a", 64)}
	s.Worlds = map[string]world{"w": {id, history}}
	s.Session = nil
	return s.advance("FREE")
}

func compete(t *testing.T, run func(int) response, conflicts ...int) int {
	t.Helper()
	var ready, done sync.WaitGroup
	ready.Add(2)
	done.Add(2)
	gate := make(chan struct{})
	var results [2]response
	for n := range 2 {
		go func() { defer done.Done(); ready.Done(); <-gate; results[n] = run(n) }()
	}
	ready.Wait()
	close(gate)
	done.Wait()
	winner := 0
	if results[0].code != 200 {
		winner = 1
	}
	results[winner].expect(t, 200)
	if len(conflicts) == 0 {
		conflicts = []int{412}
	}
	results[1-winner].expect(t, conflicts...)
	return winner
}

func TestL07(t *testing.T) {
	requireEmulators(t)
	owner, admin, operator, outsider := login(t, "augusto"), login(t, "vitor"), login(t, "host"), login(t, "outsider")
	fixture := account{token: "owner"}
	fixture.call("PUT", "bootstrap/ownerUid", owner.uid, "").expect(t, 200)
	owner.call("PUT", "bootstrap/ownerUid", outsider.uid, "").expect(t, 401, 403)
	path := "groups/first"
	fixture.call("DELETE", path, nil, "").expect(t, 200)
	initial := state{Schema: 1, Phase: "FREE"}
	group := fields{"ownerUid": owner.uid, "state": initial}
	outsider.call("PUT", path, group, "").expect(t, 401, 403)
	compete(t, func(int) response { return owner.call("PUT", path, group, "null_etag") })
	fixture.call("PUT", path+"/members", fields{admin.uid: "ADMIN", operator.uid: "OPERATOR"}, "").expect(t, 200)
	operator.call("PUT", path+"/members/"+operator.uid, "ADMIN", "").expect(t, 401, 403)
	owner.call("PUT", "groups/missing/state", initial.reserve(owner, "bad", "Casa"), "").expect(t, 401, 403)
	fixture.call("PUT", "groups/broken", fields{"ownerUid": owner.uid}, "").expect(t, 200)
	owner.call("PUT", "groups/broken/state", initial.reserve(owner, "bad", "Casa"), "").expect(t, 401, 403)
	path += "/state"
	outsider.call("GET", path, nil, "").expect(t, 401, 403)
	operator.call("PUT", path, initial.reserve(operator, "bad", "Casa"), "").expect(t, 401, 403)
	for n := range 2 {
		if n > 0 {
			path = fmt.Sprintf("groups/trial%d/state", n)
			fixture.call("PUT", strings.TrimSuffix(path, "/state"), fields{"ownerUid": owner.uid, "members": fields{admin.uid: "ADMIN", operator.uid: "OPERATOR"}, "state": initial}, "").expect(t, 200)
		}
		current, tag := owner.read(t, path)
		actors := [2]account{owner, admin}
		names := [2]string{"Casa", "Casa"}
		if n > 0 {
			names[1] = "Outro"
		}
		winner := compete(t, func(k int) response {
			return actors[k].call("PUT", path, current.reserve(actors[k], fmt.Sprint(k), names[k]), tag)
		})
		host, other := actors[winner], actors[1-winner]
		// Reler após perder a confirmação da primeira reserva.
		held, tag := host.read(t, path)
		if held.Session == nil || held.Session.UID != host.uid || held.Session.ID != fmt.Sprint(winner) || held.Generation != 1 {
			t.Fatal("reserva divergente")
		}
		forged := held.advance("UPLOADING")
		changed := *held.Session
		changed.ID = "other-session"
		forged.Session = &changed
		host.call("PUT", path, forged, "").expect(t, 401, 403)
		other.call("PUT", path, held.advance("UPLOADING"), "").expect(t, 401, 403)
		uploading := held.advance("UPLOADING")
		host.call("PUT", path, uploading, tag).expect(t, 200)
		proposed := uploading.publish("r1")
		other.call("PUT", path, proposed, "").expect(t, 401, 403)
		host.call("PUT", path, proposed, "").expect(t, 200)
		if n == 1 {
			runRounds(t, fixture, owner, operator, proposed)
		}
	}
}

// runRounds repete CA02 em grupos independentes com a mesma revisão inicial.
func runRounds(t *testing.T, fixture, owner, operator account, seed state) {
	t.Helper()
	hosts := [2]account{owner, operator}

	for n := range 100 {
		groupPath := fmt.Sprintf("groups/race%d", n)
		fixture.call("PUT", groupPath, fields{"ownerUid": owner.uid, "members": fields{operator.uid: "OPERATOR"}, "state": seed}, "").expect(t, 200)
		path := groupPath + "/state"
		s, tag := owner.read(t, path)
		winner := compete(t, func(i int) response {
			return hosts[i].call("PUT", path, s.reserve(hosts[i], fmt.Sprintf("%d-%d", n, i), "Casa"), tag)
		})
		current, tag := owner.read(t, path)
		if current.Session == nil || current.Session.UID != hosts[winner].uid || current.Generation != s.Generation+1 {
			t.Fatalf("reserva incorreta na rodada %d", n)
		}
		host := hosts[winner]
		for _, phase := range []string{"RUNNING", "COUNTDOWN", "STOPPING", "UPLOADING"} {
			current = current.advance(phase)
			host.call("PUT", path, current, tag).expect(t, 200)
			current, tag = host.read(t, path)
			if current.Phase != phase {
				t.Fatal(current)
			}
		}
		if n == 0 {
			altered := current.publish("r2")
			delete(altered.Worlds["w"].History, "r1")
			host.call("PUT", path, altered, "").expect(t, 401, 403)
			altered = current.publish("r2")
			altered.Worlds["w"].History["r1"] = altered.Worlds["w"].History["r2"]
			host.call("PUT", path, altered, "").expect(t, 401, 403)
			invalid := current.publish("r2")
			rev := invalid.Worlds["w"].History["r2"]
			rev.Digest = "invalid"
			invalid.Worlds["w"].History["r2"] = rev
			host.call("PUT", path, invalid, "").expect(t, 401, 403)
		}
		publication := current.publish("r2")
		hosts[1-winner].call("PUT", path, publication, "").expect(t, 401, 403)
		if n%2 == 0 {
			// A recuperação já autorizada é injetada pelo arranjo local de L07.
			recovered := seed
			recovered.Generation = current.Generation + 1
			fixture.call("PUT", path, recovered, "").expect(t, 200)
			host.call("PUT", path, publication, tag).expect(t, 412)
			host.call("PUT", path, publication, "").expect(t, 401, 403)
			next := hosts[1-winner]
			free, nextTag := next.read(t, path)
			next.call("PUT", path, free.reserve(next, "next", "Casa"), nextTag).expect(t, 200)
			host.call("PUT", path, publication, "").expect(t, 401, 403)
			after, _ := owner.read(t, path)
			if after.Session == nil || after.Session.UID != next.uid || after.Worlds["w"].Head != "r1" || after.Generation != recovered.Generation+1 {
				t.Fatal("cliente antigo alterou a revisão")
			}
			continue
		}
		// A gravação ocorre, mas a retomada precisa decidir somente pela releitura.
		host.call("PUT", path, publication, tag)
		after, _ := owner.read(t, path)
		w := after.Worlds["w"]
		if after.Phase != "FREE" || after.Session != nil || w.Head != "r2" || len(w.History) != 2 || w.History["r2"].Session != current.Session.ID || w.History["r2"].Parent != "r1" {
			t.Fatal("publicação não reconciliada")
		}
		host.call("PUT", path, publication, tag).expect(t, 412)
	}
	t.Log("CA02: 100 disputas, 50 invalidações e 50 confirmações perdidas")
}
