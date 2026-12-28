//go:build !windows

package cmd

import (
	"os"

	"golang.org/x/term"
)

// colorTerminal reports whether f is a terminal, all of which understand ANSI
// colours outside Windows.
func colorTerminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }
