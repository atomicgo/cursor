//go:build windows

package cursor

import (
	"fmt"
	"io"
	"strings"

	"golang.org/x/sys/windows"
)

// EnableVirtualTerminal turns on virtual terminal processing if w is the
// output of a Windows console, so the console interprets escape sequences
// instead of printing them. Call it before you write the sequence strings of
// this package yourself; a Cursor and an Area call it before each write, so
// they turn the mode on again if other code turned it off.
//
// A writer counts as a console only through its Fd method, as *os.File has
// it; for a bufio.Writer around os.Stdout, call EnableVirtualTerminal with
// os.Stdout. Other writers, files, pipes and console input stay untouched, and
// the function returns a nil error for them.
//
// The returned restore function turns virtual terminal processing off again,
// if EnableVirtualTerminal turned it on. Cursor and Area never call it: they
// leave the mode on when the program exits, so the console keeps
// interpreting sequences, as Windows Terminal does by default.
func EnableVirtualTerminal(w io.Writer) (restore func(), err error) {
	restore = func() {}

	handle, mode, ok := consoleOutput(w)
	if !ok || mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return restore, nil
	}

	err = windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	if err != nil {
		return restore, fmt.Errorf("enable virtual terminal processing: %w", err)
	}

	return func() {
		var current uint32
		if windows.GetConsoleMode(handle, &current) == nil {
			_ = windows.SetConsoleMode(handle, current&^windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
		}
	}, nil
}

// consoleOutput returns the handle and the mode of w if w is the output of a
// Windows console.
func consoleOutput(w io.Writer) (handle windows.Handle, mode uint32, ok bool) {
	f, ok := w.(interface{ Fd() uintptr })
	if !ok {
		return 0, 0, false
	}

	handle = windows.Handle(f.Fd())

	if windows.GetConsoleMode(handle, &mode) != nil {
		return 0, 0, false
	}

	// Console input has a mode too, where the bit of virtual terminal
	// processing turns on ENABLE_ECHO_INPUT. Only an output has a screen
	// buffer.
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(handle, &info) != nil {
		return 0, 0, false
	}

	return handle, mode, true
}

// normalizeNewlines replaces every "\n" that is not part of "\r\n" with "\r\n",
// so multi-line content starts each line in the first column on Windows.
func normalizeNewlines(content string) string {
	if !strings.Contains(content, "\n") {
		return content
	}

	var b strings.Builder

	b.Grow(len(content) + strings.Count(content, "\n"))

	var last rune

	for _, r := range content {
		if r == '\n' && last != '\r' {
			b.WriteByte('\r')
		}

		b.WriteRune(r)

		last = r
	}

	return b.String()
}
