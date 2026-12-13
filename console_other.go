//go:build !windows

package cursor

import "io"

// enableVirtualTerminal does nothing outside of Windows, where every terminal
// understands escape sequences.
func enableVirtualTerminal(io.Writer) {}

// normalizeNewlines returns content unchanged outside of Windows.
func normalizeNewlines(content string) string {
	return content
}
