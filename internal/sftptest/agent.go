package sftptest

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh/agent"
)

// StartAgent runs an ssh-agent holding keys, and returns the address it listens
// on, as [ListenAgent] does. Pass it as SSH_AUTH_SOCK, or as remote.ssh_agent.
func StartAgent(t *testing.T, keys ...any) string {
	t.Helper()
	keyring := agent.NewKeyring()
	for _, k := range keys {
		if err := keyring.Add(agent.AddedKey{PrivateKey: k}); err != nil {
			t.Fatal(err)
		}
	}
	ln, addr := ListenAgent(t)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_ = agent.ServeAgent(keyring, conn)
			}()
		}
	}()
	return addr
}

// listenSocket listens on a Unix socket until the test ends.
func listenSocket(t *testing.T) (net.Listener, string, error) {
	t.Helper()
	sock := filepath.Join(ShortTempDir(t), "s")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return nil, "", err
	}
	t.Cleanup(func() { ln.Close() })
	return ln, sock, nil
}

// ShortTempDir returns a directory whose path is short enough for a Unix
// socket, which t.TempDir's often is not.
func ShortTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "agent")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}
