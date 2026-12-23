package session

import "testing"

func TestTransitions(t *testing.T) {
	for _, tc := range []struct {
		from, to Phase
		purpose  Purpose
		allow    bool
	}{
		{Free, Preparing, Host, false}, {Preparing, Running, Host, true}, {Preparing, Uploading, Host, false},
		{Preparing, Uploading, Create, true}, {Preparing, Uploading, Restore, true}, {Running, Countdown, Host, true},
		{Countdown, Running, Host, true}, {Countdown, Stopping, Host, true}, {Stopping, PublishPending, Host, true},
		{Uploading, PublishPending, Host, true}, {PublishPending, Uploading, Host, true},
		{Running, Free, Host, false}, {Running, Recovery, Host, true}, {Recovery, Uploading, Host, false},
		{Uploading, Free, Host, false},
	} {
		l := Lease{Phase: tc.from, Request: Request{Purpose: tc.purpose}}
		if l.Allows(tc.to) != tc.allow {
			t.Errorf("%s %s → %s", tc.purpose, tc.from, tc.to)
		}
	}
}
