package cmd

import (
	"os"

	"golang.org/x/sys/windows"
)

// colorTerminal reports whether f is a console that understands ANSI colours,
// asking it to if it does not already.
//
// Being a console is not enough here. Windows understands escape sequences only
// since Windows 10, and there only once a program asks; before that, Windows 7
// included, SetConsoleMode refuses the flag, and the sequences would be printed
// as they are, as in "←[32mok".
func colorTerminal(f *os.File) bool {
	h := windows.Handle(f.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return false
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return true
	}
	return windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}
