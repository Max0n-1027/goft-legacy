package sftptest

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"sync/atomic"
	"testing"

	"golang.org/x/sys/windows"
)

// ListenAgent listens where an ssh-agent would until the test ends, and returns
// the address: a Unix socket, or on a Windows without them, such as Windows 7,
// a named pipe, which is all an agent has to listen on there.
func ListenAgent(t *testing.T) (net.Listener, string) {
	t.Helper()
	ln, sock, err := listenSocket(t)
	if err == nil {
		return ln, sock
	}

	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatal(err)
	}
	p := &pipeListener{name: `\\.\pipe\goft-sftptest-` + hex.EncodeToString(suffix)}
	if p.next, err = p.instance(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	return p, p.name
}

// pipeListener is a net.Listener on a named pipe.
type pipeListener struct {
	name   string
	next   windows.Handle // the instance the next client gets
	closed atomic.Bool
}

// instance makes a new instance of the pipe. Each client needs one to itself.
func (p *pipeListener) instance() (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(p.name)
	if err != nil {
		return windows.InvalidHandle, err
	}
	return windows.CreateNamedPipe(name, windows.PIPE_ACCESS_DUPLEX,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT,
		windows.PIPE_UNLIMITED_INSTANCES, 4096, 4096, 0, nil)
}

// Accept waits for a client. It is to be called from one goroutine only.
func (p *pipeListener) Accept() (net.Conn, error) {
	h := p.next
	err := windows.ConnectNamedPipe(h, nil)
	if p.closed.Load() {
		windows.CloseHandle(h)
		return nil, net.ErrClosed
	}
	if err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		windows.CloseHandle(h)
		return nil, err
	}
	if p.next, err = p.instance(); err != nil {
		windows.CloseHandle(h)
		return nil, err
	}
	return pipeConn{os.NewFile(uintptr(h), p.name)}, nil
}

// Close ends a waiting Accept, by being the client it waits for.
func (p *pipeListener) Close() error {
	if p.closed.Swap(true) {
		return nil
	}
	f, err := os.OpenFile(p.name, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return f.Close()
}

func (p *pipeListener) Addr() net.Addr { return pipeAddr(p.name) }

// pipeConn is the server's end of a pipe.
type pipeConn struct{ *os.File }

func (c pipeConn) LocalAddr() net.Addr  { return pipeAddr(c.Name()) }
func (c pipeConn) RemoteAddr() net.Addr { return pipeAddr(c.Name()) }

type pipeAddr string

func (pipeAddr) Network() string  { return "pipe" }
func (a pipeAddr) String() string { return string(a) }
