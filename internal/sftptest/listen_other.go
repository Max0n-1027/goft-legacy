//go:build !windows

package sftptest

import (
	"net"
	"testing"
)

// ListenAgent listens on a Unix socket, where an ssh-agent would, until the
// test ends, and returns the socket.
func ListenAgent(t *testing.T) (net.Listener, string) {
	t.Helper()
	ln, sock, err := listenSocket(t)
	if err != nil {
		t.Fatal(err)
	}
	return ln, sock
}
