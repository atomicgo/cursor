package cursor

import (
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
)

// Area displays content which can be updated on the fly.
// You can use this to create live output, charts, dropdowns, etc.
//
// An Area counts its lines by "\n" and does not know the terminal width. A line
// wider than the terminal wraps to more rows than the Area clears, so keep
// every line of the content narrower than the terminal.
//
// Each method builds its content and escape sequences in a buffer and writes
// it with a single Write, so output of other goroutines cannot land inside a
// frame. An Area does not wrap a frame in BeginSyncSequence and
// EndSyncSequence; build the frame from the sequence strings to do that. The
// writer receives the escape sequences whether it is a terminal or not.
//
// Create an Area with NewArea. All methods are safe for concurrent use, except
// WithWriter, which is meant to configure the Area before it is used. Pass an
// Area by pointer once it has drawn content: a copy counts the lines on its
// own, so the original and the copy clear the wrong number of lines.
type Area struct {
	mu         *sync.Mutex
	height     int
	writer     io.Writer
	cursorPosY int
}

// zeroAreaMu guards Areas that were not created with NewArea.
var zeroAreaMu sync.Mutex //nolint:gochecknoglobals // Fallback lock for zero value Areas.

// NewArea returns a new Area that writes to os.Stdout.
func NewArea() Area {
	return Area{
		mu:     &sync.Mutex{},
		writer: os.Stdout,
	}
}

// WithWriter returns a copy of the Area that writes its content and its cursor
// movements to writer. A nil writer is ignored.
func (area Area) WithWriter(writer io.Writer) Area {
	area.mu = &sync.Mutex{}

	if writer != nil {
		area.writer = writer
	}

	return area
}

// Clear clears the content of the Area.
func (area *Area) Clear() {
	area.draw(area.clear)
}

// Update overwrites the content of the Area and adjusts its height to the
// number of "\n" in content. On a terminal, and on Windows for every writer,
// it writes each "\n" as "\r\n", so each line starts in the first column,
// also while the terminal is in raw mode. Other writers receive content
// unchanged.
func (area *Area) Update(content string) {
	area.draw(func(b *strings.Builder) {
		area.clear(b)
		b.WriteString(endLines(area.writer, content))

		area.cursorPosY = 0
		area.height = strings.Count(content, "\n")
	})
}

// Up moves the cursor of the area up n lines, but not above the top of the Area.
func (area *Area) Up(n int) {
	area.draw(func(b *strings.Builder) { area.up(b, n) })
}

// Down moves the cursor of the area down n lines, but not below the bottom of the Area.
func (area *Area) Down(n int) {
	area.draw(func(b *strings.Builder) { area.down(b, n) })
}

// Bottom moves the cursor to the bottom of the area.
// This is done by calculating how many lines were moved by Up and Down.
func (area *Area) Bottom() {
	area.draw(area.bottom)
}

// Top moves the cursor to the top of the area.
// This is done by calculating how many lines were moved by Up and Down.
func (area *Area) Top() {
	area.draw(func(b *strings.Builder) { area.up(b, area.height-area.cursorPosY) })
}

// StartOfLine moves the cursor to the start of the current line.
func (area *Area) StartOfLine() {
	area.draw(startOfLine)
}

// StartOfLineDown moves the cursor down by n lines, then moves the cursor to the start of the line.
func (area *Area) StartOfLineDown(n int) {
	area.draw(func(b *strings.Builder) {
		area.down(b, n)
		startOfLine(b)
	})
}

// StartOfLineUp moves the cursor up by n lines, then moves the cursor to the start of the line.
func (area *Area) StartOfLineUp(n int) {
	area.draw(func(b *strings.Builder) {
		area.up(b, n)
		startOfLine(b)
	})
}

// UpAndClear moves the cursor up by n lines, then clears the line.
func (area *Area) UpAndClear(n int) {
	area.draw(func(b *strings.Builder) {
		area.up(b, n)
		b.WriteString(ClearLineSequence)
	})
}

// DownAndClear moves the cursor down by n lines, then clears the line.
func (area *Area) DownAndClear(n int) {
	area.draw(func(b *strings.Builder) {
		area.down(b, n)
		b.WriteString(ClearLineSequence)
	})
}

// Move moves the cursor relative by x and y. A positive x moves it right, a
// positive y moves it up.
func (area *Area) Move(x, y int) {
	area.draw(func(b *strings.Builder) {
		if x > 0 {
			b.WriteString(RightSequence(x))
		} else if x < 0 {
			b.WriteString(LeftSequence(-x))
		}

		if y > 0 {
			area.up(b, y)
		} else if y < 0 {
			area.down(b, -y)
		}
	})
}

// ClearLinesUp clears n lines upwards from the current position and moves the cursor.
func (area *Area) ClearLinesUp(n int) {
	area.draw(func(b *strings.Builder) { area.clearLinesUp(b, n) })
}

// ClearLinesDown clears n lines downwards from the current position and moves the cursor.
func (area *Area) ClearLinesDown(n int) {
	area.draw(func(b *strings.Builder) {
		startOfLine(b)
		b.WriteString(ClearLineSequence)

		for range n {
			area.down(b, 1)
			b.WriteString(ClearLineSequence)
		}
	})
}

// draw locks the Area, lets build append to a buffer and writes the buffer
// with a single Write. An empty buffer is not written.
func (area *Area) draw(build func(b *strings.Builder)) {
	mu := area.mu
	if mu == nil {
		mu = &zeroAreaMu
	}

	mu.Lock()
	defer mu.Unlock()

	if area.writer == nil {
		area.writer = os.Stdout
	}

	var b strings.Builder

	build(&b)

	if b.Len() == 0 {
		return
	}

	// A Windows console that refuses virtual terminal processing predates
	// Windows 10, which Go does not support; the sequences are written anyway.
	_, _ = EnableVirtualTerminal(area.writer)
	_, _ = io.WriteString(area.writer, b.String())
}

func (area *Area) clear(b *strings.Builder) {
	if area.height > 0 {
		area.bottom(b)
		area.clearLinesUp(b, area.height)
		startOfLine(b)
	} else {
		startOfLine(b)
		b.WriteString(ClearLineSequence)
	}
}

func (area *Area) clearLinesUp(b *strings.Builder, n int) {
	startOfLine(b)
	b.WriteString(ClearLineSequence)

	for range n {
		area.up(b, 1)
		b.WriteString(ClearLineSequence)
	}
}

// up moves the cursor up. cursorPosY counts the lines above the bottom of the Area.
func (area *Area) up(b *strings.Builder, n int) {
	n = min(n, area.height-area.cursorPosY)
	if n > 0 {
		b.WriteString(UpSequence(n))
		area.cursorPosY += n
	}
}

func (area *Area) down(b *strings.Builder, n int) {
	n = min(n, area.cursorPosY)
	if n > 0 {
		b.WriteString(DownSequence(n))
		area.cursorPosY -= n
	}
}

func (area *Area) bottom(b *strings.Builder) {
	area.down(b, area.cursorPosY)
}

func startOfLine(b *strings.Builder) {
	b.WriteString(HorizontalAbsoluteSequence(0))
}

// endLines returns content with each "\n" written as "\r\n" if w is a
// terminal or the program runs on Windows, and content unchanged otherwise.
func endLines(w io.Writer, content string) string {
	if runtime.GOOS == "windows" || isTerminal(w) {
		return normalizeNewlines(content)
	}

	return content
}

// isTerminal reports whether w is a character device, such as a terminal. It
// recognizes w by the Stat method of *os.File.
func isTerminal(w io.Writer) bool {
	f, ok := w.(interface{ Stat() (os.FileInfo, error) })
	if !ok {
		return false
	}

	info, err := f.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// normalizeNewlines replaces every "\n" that is not part of "\r\n" with
// "\r\n", so each line starts in the first column, also on a Windows console
// and on a terminal in raw mode.
func normalizeNewlines(content string) string {
	if !strings.Contains(content, "\n") {
		return content
	}

	var b strings.Builder

	b.Grow(len(content) + strings.Count(content, "\n"))

	for i := range len(content) {
		if content[i] == '\n' && (i == 0 || content[i-1] != '\r') {
			b.WriteByte('\r')
		}

		b.WriteByte(content[i])
	}

	return b.String()
}
