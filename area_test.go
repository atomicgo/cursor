package cursor

import (
	"io/fs"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// lines returns s as an Area writes it to a writer that is not a terminal.
func lines(s string) string {
	if runtime.GOOS == "windows" {
		return normalizeNewlines(s)
	}

	return s
}

// ttyBuffer is a syncBuffer that reports itself as a character device, as a
// terminal does.
type ttyBuffer struct {
	syncBuffer
}

func (*ttyBuffer) Stat() (os.FileInfo, error) { return charDevice{}, nil }

type charDevice struct{}

func (charDevice) Name() string       { return "tty" }
func (charDevice) Size() int64        { return 0 }
func (charDevice) Mode() fs.FileMode  { return fs.ModeDevice | fs.ModeCharDevice }
func (charDevice) ModTime() time.Time { return time.Time{} }
func (charDevice) IsDir() bool        { return false }
func (charDevice) Sys() any           { return nil }

func TestAreaUpdate(t *testing.T) {
	t.Parallel()

	var buf syncBuffer

	area := NewArea().WithWriter(&buf)

	area.Update("a\nb\n")

	if got, want := buf.take(), lines("\x1b[1G\x1b[2Ka\nb\n"); got != want {
		t.Errorf("Update(%q) wrote %q; want %q", "a\nb\n", got, want)
	}

	// The second update clears the two lines of the first one.
	area.Update("c")

	want := "\x1b[1G\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1Gc"
	if got := buf.take(); got != want {
		t.Errorf("Update(%q) after Update(%q) wrote %q; want %q", "c", "a\nb\n", got, want)
	}
}

func TestAreaMovementStaysInside(t *testing.T) {
	t.Parallel()

	var buf syncBuffer

	area := NewArea().WithWriter(&buf)
	area.Update("1\n2\n3\n")
	buf.take()

	area.Up(10)
	area.Up(1)
	area.Down(1)
	area.Down(10)
	area.Top()
	area.Bottom()
	area.Down(1)

	want := "\x1b[3A\x1b[1B\x1b[2B\x1b[3A\x1b[3B"
	if got := buf.take(); got != want {
		t.Errorf("movements in a 3 line Area wrote %q; want %q", got, want)
	}
}

func TestAreaWithWriterDoesNotChangeGlobalCursor(t *testing.T) {
	global := useGlobalBuffer(t)

	var buf syncBuffer

	area := NewArea().WithWriter(&buf)
	area.Update("x\n")
	area.Up(1)

	if got := global.take(); got != "" {
		t.Errorf("Area wrote %q to the global cursor; want nothing", got)
	}

	if !strings.Contains(buf.take(), "\x1b[1A") {
		t.Error("Area.Up(1) did not write to the writer of the Area")
	}
}

func TestZeroValueArea(t *testing.T) {
	var buf syncBuffer

	area := Area{writer: &buf}
	area.Update("x\n")
	area.Up(1)

	if got := buf.take(); !strings.HasSuffix(got, "\x1b[1A") {
		t.Errorf("Area{}.Up(1) wrote %q; want a suffix %q", got, "\x1b[1A")
	}
}

func TestAreaConcurrentUse(t *testing.T) {
	t.Parallel()

	var buf syncBuffer

	area := NewArea().WithWriter(&buf)

	var wg sync.WaitGroup

	for i := range 8 {
		wg.Go(func() {
			for j := range 50 {
				area.Update(strings.Repeat("line\n", (i+j)%4))
				area.Up(1)
				area.Move(1, -1)
				area.StartOfLineUp(1)
				area.Top()
				area.Bottom()
				area.ClearLinesDown(1)
				area.Clear()
			}
		})
	}

	wg.Wait()

	if buf.take() == "" {
		t.Error("concurrent Area calls wrote nothing; want output")
	}
}

func TestAreaUpdateBelowTheCursor(t *testing.T) {
	t.Parallel()

	var buf syncBuffer

	area := NewArea().WithWriter(&buf)
	area.Update("1\n2\n3\n")
	area.Up(2)
	buf.take()

	// Update returns to the bottom before it clears the three lines.
	area.Update("x\n")

	want := "\x1b[2B\x1b[1G\x1b[2K" + strings.Repeat("\x1b[1A\x1b[2K", 3) + lines("\x1b[1Gx\n")
	if got := buf.take(); got != want {
		t.Errorf("Update(%q) after Up(2) wrote %q; want %q", "x\n", got, want)
	}

	// The cursor is below the content again, so the next Update moves no
	// further down.
	area.Update("y")

	if got, want := buf.take(), "\x1b[1G\x1b[2K\x1b[1A\x1b[2K\x1b[1Gy"; got != want {
		t.Errorf("Update(%q) after Update(%q) wrote %q; want %q", "y", "x\n", got, want)
	}
}

func TestAreaClearBelowTheCursor(t *testing.T) {
	t.Parallel()

	var buf syncBuffer

	area := NewArea().WithWriter(&buf)
	area.Update("1\n2\n")
	area.Up(1)
	buf.take()

	area.Clear()

	want := "\x1b[1B\x1b[1G\x1b[2K\x1b[1A\x1b[2K\x1b[1A\x1b[2K\x1b[1G"
	if got := buf.take(); got != want {
		t.Errorf("Clear() after Up(1) wrote %q; want %q", got, want)
	}
}

func TestAreaEndsLinesWithCRLFOnATerminal(t *testing.T) {
	t.Parallel()

	var buf ttyBuffer

	area := NewArea().WithWriter(&buf)
	// Bytes that are no valid UTF-8 pass unchanged.
	area.Update("\na\r\nb\n\xffc")

	if got, want := buf.take(), "\x1b[1G\x1b[2K\r\na\r\nb\r\n\xffc"; got != want {
		t.Errorf("Update(%q) wrote %q; want %q", "\na\r\nb\n\xffc", got, want)
	}
}

// countingWriter counts the calls to Write. It is not safe for concurrent use.
type countingWriter struct {
	writes int
	buf    strings.Builder
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.writes++

	return w.buf.Write(p)
}

func TestAreaWritesEachCallAtOnce(t *testing.T) {
	t.Parallel()

	var w countingWriter

	area := NewArea().WithWriter(&w)
	area.Update(strings.Repeat("x\n", 10))

	calls := []struct {
		name string
		do   func()
	}{
		{"Update", func() { area.Update(strings.Repeat("y\n", 10)) }},
		{"ClearLinesUp", func() { area.ClearLinesUp(3) }},
		{"ClearLinesDown", func() { area.ClearLinesDown(3) }},
		{"StartOfLineUp", func() { area.StartOfLineUp(2) }},
		{"Move", func() { area.Move(2, -1) }},
		{"Clear", area.Clear},
	}

	for _, call := range calls {
		w.writes = 0

		call.do()

		if w.writes != 1 {
			t.Errorf("Area.%s called Write %d times; want 1", call.name, w.writes)
		}
	}
}

func TestAreaSerializesWrites(t *testing.T) {
	t.Parallel()

	// countingWriter is not safe for concurrent use, so the race detector
	// reports two writes that the Area does not serialize.
	var w countingWriter

	area := NewArea().WithWriter(&w)

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			for range 50 {
				area.Update("a\nb\n")
				area.Up(1)
				area.Clear()
			}
		})
	}

	wg.Wait()

	if w.writes == 0 {
		t.Error("concurrent Area calls wrote nothing; want output")
	}
}
