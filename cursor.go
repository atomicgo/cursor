package cursor

import (
	"io"
	"os"
	"strings"
	"sync"
)

// Cursor moves the terminal cursor of a writer.
// You can use this to create live output, charts, dropdowns, etc.
//
// A Cursor writes ANSI escape sequences. On Windows, before each write to a
// console, it turns on virtual terminal processing with EnableVirtualTerminal,
// which every console of Windows 10 and later supports.
//
// A Cursor counts the lines it moved up, so Bottom can return below the lowest
// line it wrote to. All methods are safe for concurrent use, and each method
// writes its sequences with a single Write.
type Cursor struct {
	mu     sync.Mutex
	writer io.Writer
	// height is the number of lines the cursor is above the lowest line it
	// was on since the last Bottom.
	height int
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
		c.mu.Unlock()
	}

	return c
}

// Up moves the cursor n lines up relative to the current position.
func (c *Cursor) Up(n int) {
	c.write(func(b *strings.Builder) { c.up(b, n) })
}

// Down moves the cursor n lines down relative to the current position.
func (c *Cursor) Down(n int) {
	c.write(func(b *strings.Builder) { c.down(b, n) })
}

// Right moves the cursor n characters to the right relative to the current position.
func (c *Cursor) Right(n int) {
	c.writeString(RightSequence(n))
}

// Left moves the cursor n characters to the left relative to the current position.
func (c *Cursor) Left(n int) {
	c.writeString(LeftSequence(n))
}

// HorizontalAbsolute moves the cursor to n horizontally.
// The position n is absolute to the start of the line.
func (c *Cursor) HorizontalAbsolute(n int) {
	c.writeString(HorizontalAbsoluteSequence(n))
}

// Show the cursor if it was hidden previously.
// Don't forget to show the cursor at least at the end of your application.
// Otherwise the user might have a terminal with a permanently hidden cursor, until they reopen the terminal.
func (c *Cursor) Show() {
	c.writeString(ShowSequence)
}

// Hide the cursor.
// Don't forget to show the cursor at least at the end of your application with Show.
// Otherwise the user might have a terminal with a permanently hidden cursor, until they reopen the terminal.
func (c *Cursor) Hide() {
	c.writeString(HideSequence)
}

// ClearLine clears the current line.
func (c *Cursor) ClearLine() {
	c.writeString(ClearLineSequence)
}

// Clear clears the line from the cursor position to its end.
func (c *Cursor) Clear() {
	c.writeString(ClearSequence)
}

// ClearScreenDown clears the screen from the cursor position to its end.
func (c *Cursor) ClearScreenDown() {
	c.writeString(ClearScreenDownSequence)
}

// Bottom moves the cursor down by the lines it was moved up since the last
// Bottom, then to the start of the line.
func (c *Cursor) Bottom() {
	c.write(func(b *strings.Builder) {
		if c.height > 0 {
			c.down(b, c.height)
			b.WriteString(HorizontalAbsoluteSequence(0))
		}
	})
}

// StartOfLine moves the cursor to the start of the current line.
func (c *Cursor) StartOfLine() {
	c.writeString(HorizontalAbsoluteSequence(0))
}

// StartOfLineDown moves the cursor down by n lines, then moves the cursor to the start of the line.
func (c *Cursor) StartOfLineDown(n int) {
	c.write(func(b *strings.Builder) {
		c.down(b, n)
		b.WriteString(HorizontalAbsoluteSequence(0))
	})
}

// StartOfLineUp moves the cursor up by n lines, then moves the cursor to the start of the line.
func (c *Cursor) StartOfLineUp(n int) {
	c.write(func(b *strings.Builder) {
		c.up(b, n)
		b.WriteString(HorizontalAbsoluteSequence(0))
	})
}

// UpAndClear moves the cursor up by n lines, then clears the line.
func (c *Cursor) UpAndClear(n int) {
	c.write(func(b *strings.Builder) {
		c.up(b, n)
		b.WriteString(ClearLineSequence)
	})
}

// DownAndClear moves the cursor down by n lines, then clears the line.
func (c *Cursor) DownAndClear(n int) {
	c.write(func(b *strings.Builder) {
		c.down(b, n)
		b.WriteString(ClearLineSequence)
	})
}

// Move moves the cursor relative by x and y. A positive x moves it right, a
// positive y moves it up.
func (c *Cursor) Move(x, y int) {
	c.write(func(b *strings.Builder) {
		if x > 0 {
			b.WriteString(RightSequence(x))
		} else if x < 0 {
			b.WriteString(LeftSequence(-x))
		}

		if y > 0 {
			c.up(b, y)
		} else if y < 0 {
			c.down(b, -y)
		}
	})
}

// ClearLinesUp moves the cursor up and clears the line, n times.
func (c *Cursor) ClearLinesUp(n int) {
	c.write(func(b *strings.Builder) {
		for range n {
			c.up(b, 1)
			b.WriteString(ClearLineSequence)
		}
	})
}

// ClearLinesDown moves the cursor down and clears the line, n times.
func (c *Cursor) ClearLinesDown(n int) {
	c.write(func(b *strings.Builder) {
		for range n {
			c.down(b, 1)
			b.WriteString(ClearLineSequence)
		}
	})
}

// up appends the sequence that moves the cursor n lines up. The caller holds
// the lock.
func (c *Cursor) up(b *strings.Builder, n int) {
	if n > 0 {
		b.WriteString(UpSequence(n))
		c.height += n
	}
}

// down appends the sequence that moves the cursor n lines down. The caller
// holds the lock.
func (c *Cursor) down(b *strings.Builder, n int) {
	if n > 0 {
		b.WriteString(DownSequence(n))
		c.height = max(c.height-n, 0)
	}
}

// writeString writes sequence to the writer of the cursor.
func (c *Cursor) writeString(sequence string) {
	c.write(func(b *strings.Builder) { b.WriteString(sequence) })
}

// write locks the cursor, lets build append sequences to a buffer and writes
// the buffer with a single Write. An empty buffer is not written.
func (c *Cursor) write(build func(b *strings.Builder)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var b strings.Builder

	build(&b)

	if b.Len() == 0 {
		return
	}

	if c.writer == nil {
		c.writer = os.Stdout
	}

	// A Windows console that refuses virtual terminal processing predates
	// Windows 10, which Go does not support; the sequences are written anyway.
	_, _ = EnableVirtualTerminal(c.writer)
	_, _ = io.WriteString(c.writer, b.String())
}
