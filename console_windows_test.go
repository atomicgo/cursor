//go:build windows

package cursor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCursorWritesSequencesToWindowsFile(t *testing.T) {
	t.Parallel()

	// A file has a file descriptor but is no console, so enabling virtual
	// terminal processing must leave it alone and write the sequences.
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}

	c := NewCursor().WithWriter(f)
	c.Up(2)
	c.Hide()

	err = f.Close()
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	if want := "\x1b[2A\x1b[?25l"; string(got) != want {
		t.Errorf("Cursor wrote %q to a file; want %q", got, want)
	}
}
