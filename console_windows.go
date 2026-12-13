//go:build windows

package cursor

import (
	"fmt"
	"io"

	"golang.org/x/sys/windows"
)

// enableVirtualTerminal turns on virtual terminal processing if w is the
// output of a Windows console.
func enableVirtualTerminal(w io.Writer) (restore func(), err error) {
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
