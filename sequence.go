package cursor

import (
	"math"
	"strconv"
)

// The escape sequences that take no parameter. Write them to a buffer to build
// a whole frame, then write the buffer to the terminal at once. A Windows
// console interprets them only with virtual terminal processing on, which
// EnableVirtualTerminal turns on.
const (
	// HideSequence hides the cursor.
	HideSequence = "\x1b[?25l"
	// ShowSequence shows the cursor.
	ShowSequence = "\x1b[?25h"
	// ClearLineSequence erases the whole line the cursor is on.
	ClearLineSequence = "\x1b[2K"
	// ClearSequence erases the line from the cursor to its end.
	ClearSequence = "\x1b[K"
	// ClearScreenDownSequence erases the screen from the cursor to its end.
	ClearScreenDownSequence = "\x1b[J"
	// BeginSyncSequence starts synchronized output (mode 2026): the terminal
	// holds back drawing until EndSyncSequence, so a frame appears at once
	// instead of line by line. Terminals without the mode ignore it.
	BeginSyncSequence = "\x1b[?2026h"
	// EndSyncSequence ends synchronized output and draws what was written
	// since BeginSyncSequence.
	EndSyncSequence = "\x1b[?2026l"
	// SaveSequence saves the cursor position and the text attributes (DECSC).
	SaveSequence = "\x1b7"
	// RestoreSequence moves the cursor to the position saved by SaveSequence
	// and restores the text attributes (DECRC).
	RestoreSequence = "\x1b8"
	// RequestPositionSequence asks the terminal for the cursor position
	// (DECXCPR). The terminal answers on its input with "\x1b[?row;columnR",
	// where row and column start at 1; some terminals add a page number as a
	// third parameter. Unlike the answer to "\x1b[6n", the answer cannot be
	// mistaken for a function key with modifiers, such as Shift+F3
	// ("\x1b[1;2R"). Read the answer with a timeout, since a terminal without
	// the request does not answer.
	RequestPositionSequence = "\x1b[?6n"
)

// UpSequence returns the escape sequence that moves the cursor n lines up, or
// an empty string if n is not positive.
func UpSequence(n int) string {
	return csi(n, 'A')
}

// DownSequence returns the escape sequence that moves the cursor n lines down,
// or an empty string if n is not positive.
func DownSequence(n int) string {
	return csi(n, 'B')
}

// RightSequence returns the escape sequence that moves the cursor n columns to
// the right, or an empty string if n is not positive.
func RightSequence(n int) string {
	return csi(n, 'C')
}

// LeftSequence returns the escape sequence that moves the cursor n columns to
// the left, or an empty string if n is not positive.
func LeftSequence(n int) string {
	return csi(n, 'D')
}

// HorizontalAbsoluteSequence returns the escape sequence that moves the cursor
// to column n of the current line. Columns start at 0; a negative n is 0.
func HorizontalAbsoluteSequence(n int) string {
	return csi(oneBased(n), 'G')
}

// PositionSequence returns the escape sequence that moves the cursor to row
// and column of the screen (CUP). Rows and columns start at 0 at the top left
// corner; a negative row or column is 0.
func PositionSequence(row, column int) string {
	return "\x1b[" + strconv.Itoa(oneBased(row)) + ";" + strconv.Itoa(oneBased(column)) + "H"
}

// oneBased converts the 0-based position n to the 1-based parameter that
// terminals expect. A negative n is 0, and math.MaxInt stays math.MaxInt.
func oneBased(n int) int {
	return min(max(n, 0), math.MaxInt-1) + 1
}

// csi returns the control sequence with the parameter n and the final byte, or
// an empty string if n is not positive. Terminals read a parameter of 0 as 1.
func csi(n int, final byte) string {
	if n <= 0 {
		return ""
	}

	return "\x1b[" + strconv.Itoa(n) + string(final)
}
