package cmd

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// Colours may be used exactly when the console ends up interpreting escape
// sequences: always on a current Windows, never on Windows 7, whose console
// would print them.
func TestColourNeedsAConsoleThatInterpretsIt(t *testing.T) {
	f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("no console to try: %v", err)
	}
	defer f.Close()

	var before uint32
	if err := windows.GetConsoleMode(windows.Handle(f.Fd()), &before); err != nil {
		t.Skipf("no console to try: %v", err)
	}
	defer windows.SetConsoleMode(windows.Handle(f.Fd()), before)

	got := colorTerminal(f)

	var after uint32
	if err := windows.GetConsoleMode(windows.Handle(f.Fd()), &after); err != nil {
		t.Fatal(err)
	}
	if want := after&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0; got != want {
		t.Errorf("colorTerminal() = %v on a console with mode %#x, want %v", got, after, want)
	}
	major, minor, _ := windows.RtlGetNtVersionNumbers()
	if major < 10 && got {
		t.Errorf("colours were turned on for Windows %d.%d, which prints escape sequences as they are", major, minor)
	}
}
