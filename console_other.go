//go:build !windows

package cursor

import "io"

// EnableVirtualTerminal prepares w for escape sequences. Outside of Windows
// every terminal interprets them, so it does nothing and returns a restore
// function that does nothing.
func EnableVirtualTerminal(io.Writer) (restore func(), err error) {
	return func() {}, nil
}

// normalizeNewlines returns content unchanged outside of Windows.
func normalizeNewlines(content string) string {
	return content
}
