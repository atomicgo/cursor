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
