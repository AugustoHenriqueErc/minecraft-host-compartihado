//go:build drive

package rclone

import "testing"

func TestAuthorizedDrive(t *testing.T) {
	first, second := AuthorizedDrive(t, id())
	transferBetweenHosts(t, first, second)
	transferBetweenHosts(t, second, first)
}
