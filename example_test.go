package cursor_test

import (
	"fmt"
	"strings"

	"atomicgo.dev/cursor"
)

// A live region redraws its two lines as one frame, built in a buffer and
// written at once inside synchronized output.
func ExampleUpSequence() {
	var frame strings.Builder

	frame.WriteString(cursor.BeginSyncSequence)
	frame.WriteString(cursor.UpSequence(2))
	frame.WriteString(cursor.HorizontalAbsoluteSequence(0))
	frame.WriteString(cursor.ClearScreenDownSequence)
	frame.WriteString("line 1\nline 2\n")
	frame.WriteString(cursor.EndSyncSequence)

	fmt.Printf("%q\n", frame.String())
	// Output:
	// "\x1b[?2026h\x1b[2A\x1b[1G\x1b[Jline 1\nline 2\n\x1b[?2026l"
}

// A status line at the top of the screen is drawn without losing the place
// where the program writes its other output.
func ExamplePositionSequence() {
	frame := cursor.SaveSequence +
		cursor.PositionSequence(0, 0) +
		cursor.ClearLineSequence +
		"3 of 10 files copied" +
		cursor.RestoreSequence

	fmt.Printf("%q\n", frame)
	// Output:
	// "\x1b7\x1b[1;1H\x1b[2K3 of 10 files copied\x1b8"
}
