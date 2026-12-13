package cursor

import (
	"io"
	"os"
	"sync"
)

// Cursor moves the terminal cursor of a writer.
// You can use this to create live output, charts, dropdowns, etc.
//
// A Cursor writes ANSI escape sequences. On Windows, before its first write to a
// console, it turns on virtual terminal processing, which every console of
// Windows 10 and later supports.
//
// All methods are safe for concurrent use.
type Cursor struct {
	mu     sync.Mutex
	writer io.Writer
	// prepared is true once the writer was prepared for escape sequences.
	prepared bool
}

// NewCursor creates a new Cursor instance writing to os.Stdout.
func NewCursor() *Cursor {
	return &Cursor{writer: os.Stdout}
}

// WithWriter sets the writer the cursor writes to and returns the cursor.
// A nil writer is ignored.
func (c *Cursor) WithWriter(w io.Writer) *Cursor {
	if w != nil {
		c.mu.Lock()
		c.writer = w
		c.prepared = false
		c.mu.Unlock()
	}

	return c
}

// Up moves the cursor n lines up relative to the current position.
func (c *Cursor) Up(n int) {
	if n > 0 {
		c.write(UpSequence(n))
	}
}

// Down moves the cursor n lines down relative to the current position.
func (c *Cursor) Down(n int) {
	if n > 0 {
		c.write(DownSequence(n))
	}
}

// Right moves the cursor n characters to the right relative to the current position.
func (c *Cursor) Right(n int) {
	if n > 0 {
		c.write(RightSequence(n))
	}
}

// Left moves the cursor n characters to the left relative to the current position.
func (c *Cursor) Left(n int) {
	if n > 0 {
		c.write(LeftSequence(n))
	}
}

// HorizontalAbsolute moves the cursor to n horizontally.
// The position n is absolute to the start of the line.
func (c *Cursor) HorizontalAbsolute(n int) {
	c.write(HorizontalAbsoluteSequence(n))
}

// Show the cursor if it was hidden previously.
// Don't forget to show the cursor at least at the end of your application.
// Otherwise the user might have a terminal with a permanently hidden cursor, until they reopen the terminal.
func (c *Cursor) Show() {
	c.write(ShowSequence)
}

// Hide the cursor.
// Don't forget to show the cursor at least at the end of your application with Show.
// Otherwise the user might have a terminal with a permanently hidden cursor, until they reopen the terminal.
func (c *Cursor) Hide() {
	c.write(HideSequence)
}

// ClearLine clears the current line.
func (c *Cursor) ClearLine() {
	c.write(ClearLineSequence)
}

// Clear clears the line from the cursor position to its end.
func (c *Cursor) Clear() {
	c.write(ClearSequence)
}

// write writes an escape sequence to the writer of the cursor.
func (c *Cursor) write(sequence string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.writer == nil {
		c.writer = os.Stdout
	}

	if !c.prepared {
		enableVirtualTerminal(c.writer)
		c.prepared = true
	}

	_, _ = io.WriteString(c.writer, sequence)
}
