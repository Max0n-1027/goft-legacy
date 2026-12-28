package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// Output that is redirected must stay free of escape sequences, whichever way
// it is redirected.
func TestRedirectedOutputIsNotColoured(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "out.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if colorTerminal(f) {
		t.Error("a file was taken for a terminal")
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if colorTerminal(w) {
		t.Error("a pipe was taken for a terminal")
	}
}
