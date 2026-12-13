//go:build !windows

package cursor

import "io"

// enableVirtualTerminal does nothing outside of Windows, where every terminal
// interprets escape sequences.
func enableVirtualTerminal(io.Writer) (restore func(), err error) {
	return func() {}, nil
}
