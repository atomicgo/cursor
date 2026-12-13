//go:build windows

package cursor

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestCursorWritesSequencesToWindowsFile(t *testing.T) {
	t.Parallel()

	// A file has a file descriptor but is no console, so enabling virtual
	// terminal processing must leave it alone and write the sequences.
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}

	c := NewCursor().WithWriter(f)
	c.Up(2)
	c.Hide()

	err = f.Close()
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	if want := "\x1b[2A\x1b[?25l"; string(got) != want {
		t.Errorf("Cursor wrote %q to a file; want %q", got, want)
	}
}

// openConsole opens the console output and input of the test process and
// restores their modes when the test ends. It skips the test if the process
// has no console.
func openConsole(t *testing.T) (out, in windows.Handle) {
	t.Helper()

	handles := make([]windows.Handle, 0, 2)

	for _, name := range []string{"CONOUT$", "CONIN$"} {
		f, err := os.OpenFile(name, os.O_RDWR, 0) //nolint:gosec // name is a console device.
		if err != nil {
			t.Skipf("no console: %v", err)
		}

		t.Cleanup(func() { _ = f.Close() })

		h := windows.Handle(f.Fd())

		var mode uint32
		if err := windows.GetConsoleMode(h, &mode); err != nil {
			t.Skipf("no console: %v", err)
		}

		t.Cleanup(func() { _ = windows.SetConsoleMode(h, mode) })

		handles = append(handles, h)
	}

	return handles[0], handles[1]
}

func consoleMode(t *testing.T, h windows.Handle) uint32 {
	t.Helper()

	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		t.Fatal(err)
	}

	return mode
}

// handleWriter is a writer with the Fd method of *os.File that writes nothing,
// so the tests change console modes without printing to the console.
type handleWriter windows.Handle

func (h handleWriter) Fd() uintptr { return uintptr(h) }

func (handleWriter) Write(p []byte) (int, error) { return len(p), nil }

const vt = windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING

func TestEnableVirtualTerminalOnConsole(t *testing.T) {
	out, _ := openConsole(t)

	off := consoleMode(t, out) &^ vt
	if err := windows.SetConsoleMode(out, off); err != nil {
		t.Fatal(err)
	}

	restore, err := EnableVirtualTerminal(handleWriter(out))
	if err != nil {
		t.Fatalf("EnableVirtualTerminal(console) returned %v; want nil", err)
	}

	if mode := consoleMode(t, out); mode != off|vt {
		t.Errorf("mode after EnableVirtualTerminal is %#x; want %#x", mode, off|vt)
	}

	restore()

	if mode := consoleMode(t, out); mode != off {
		t.Errorf("mode after restore is %#x; want %#x", mode, off)
	}
}

func TestCursorEnablesVirtualTerminalAgain(t *testing.T) {
	out, _ := openConsole(t)

	off := consoleMode(t, out) &^ vt
	c := NewCursor().WithWriter(handleWriter(out))

	for i := range 2 {
		if err := windows.SetConsoleMode(out, off); err != nil {
			t.Fatal(err)
		}

		c.Up(1)

		if mode := consoleMode(t, out); mode&vt == 0 {
			t.Errorf("write %d after the mode was reset left mode %#x; want virtual terminal processing on", i+1, mode)
		}
	}
}

func TestEnableVirtualTerminalLeavesConsoleInputAlone(t *testing.T) {
	_, in := openConsole(t)

	// On an input handle, the bit of virtual terminal processing turns on
	// ENABLE_ECHO_INPUT.
	off := consoleMode(t, in) &^ vt
	if err := windows.SetConsoleMode(in, off); err != nil {
		t.Fatal(err)
	}

	if _, err := EnableVirtualTerminal(handleWriter(in)); err != nil {
		t.Errorf("EnableVirtualTerminal(console input) returned %v; want nil", err)
	}

	if mode := consoleMode(t, in); mode != off {
		t.Errorf("console input mode is %#x; want %#x", mode, off)
	}
}
