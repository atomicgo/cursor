//go:build windows

package cursor

import (
	"io"
	"strings"

	"golang.org/x/sys/windows"
)

// enableVirtualTerminal turns on virtual terminal processing if w is a Windows
// console, so the console interprets escape sequences instead of printing
// them. Writers that are no console, such as files and pipes, stay untouched.
func enableVirtualTerminal(w io.Writer) {
	f, ok := w.(interface{ Fd() uintptr })
	if !ok {
		return
	}

	handle := windows.Handle(f.Fd())

	var mode uint32
	if windows.GetConsoleMode(handle, &mode) != nil || mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return
	}

	// A console that refuses the mode predates Windows 10, which Go no longer
	// supports; the sequences are written anyway.
	_ = windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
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
