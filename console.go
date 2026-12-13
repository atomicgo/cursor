package cursor

import "io"

// EnableVirtualTerminal turns on virtual terminal processing if w is the
// output of a Windows console, so the console interprets escape sequences
// instead of printing them. Call it before you write the sequence strings of
// this package yourself; a Cursor and an Area call it before each write, so
// they turn the mode on again if other code turned it off.
//
// A writer counts as a console only through its Fd method, as *os.File has
// it; for a bufio.Writer around os.Stdout, call EnableVirtualTerminal with
// os.Stdout. Other writers, files, pipes and console input stay untouched, and
// the function returns a nil error for them. Outside of Windows it does
// nothing.
//
// The returned restore function turns virtual terminal processing off again,
// if EnableVirtualTerminal turned it on. Cursor and Area never call it: they
// leave the mode on when the program exits, so the console keeps
// interpreting sequences, as Windows Terminal does by default.
func EnableVirtualTerminal(w io.Writer) (restore func(), err error) {
	return enableVirtualTerminal(w)
}
