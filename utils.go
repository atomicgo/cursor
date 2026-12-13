package cursor

import "io"

// The package level functions move the cursor of os.Stdout, or of the writer
// passed to SetTarget. Use a Cursor to write to any other writer.

var cursor = NewCursor() //nolint:gochecknoglobals // The package level functions share one cursor.

// Writer is an io.Writer with a file descriptor.
//
// Deprecated: Cursor.WithWriter and Area.WithWriter accept any io.Writer.
type Writer interface {
	io.Writer
	Fd() uintptr
}

// SetTarget sets the writer of the package level functions. A nil writer is
// ignored. Cursors and Areas keep their own writers.
//
// Deprecated: Use NewCursor().WithWriter(w) and the methods of the Cursor.
func SetTarget(w Writer) {
	cursor.WithWriter(w)
}

// Up moves the cursor n lines up relative to the current position.
func Up(n int) {
	cursor.Up(n)
}

// Down moves the cursor n lines down relative to the current position.
func Down(n int) {
	cursor.Down(n)
}

// Right moves the cursor n characters to the right relative to the current position.
func Right(n int) {
	cursor.Right(n)
}

// Left moves the cursor n characters to the left relative to the current position.
func Left(n int) {
	cursor.Left(n)
}

// HorizontalAbsolute moves the cursor to n horizontally.
// The position n is absolute to the start of the line.
func HorizontalAbsolute(n int) {
	cursor.HorizontalAbsolute(n)
}

// Show the cursor if it was hidden previously.
// Don't forget to show the cursor at least at the end of your application.
// Otherwise the user might have a terminal with a permanently hidden cursor, until they reopen the terminal.
func Show() {
	cursor.Show()
}

// Hide the cursor.
// Don't forget to show the cursor at least at the end of your application with Show.
// Otherwise the user might have a terminal with a permanently hidden cursor, until they reopen the terminal.
func Hide() {
	cursor.Hide()
}

// ClearLine clears the current line.
func ClearLine() {
	cursor.ClearLine()
}

// Clear clears the line from the cursor position to its end.
func Clear() {
	cursor.Clear()
}

// Bottom moves the cursor down by the lines it was moved up since the last
// Bottom, then to the start of the line.
func Bottom() {
	cursor.Bottom()
}

// StartOfLine moves the cursor to the start of the current line.
func StartOfLine() {
	cursor.StartOfLine()
}

// StartOfLineDown moves the cursor down by n lines, then moves the cursor to the start of the line.
func StartOfLineDown(n int) {
	cursor.StartOfLineDown(n)
}

// StartOfLineUp moves the cursor up by n lines, then moves the cursor to the start of the line.
func StartOfLineUp(n int) {
	cursor.StartOfLineUp(n)
}

// UpAndClear moves the cursor up by n lines, then clears the line.
func UpAndClear(n int) {
	cursor.UpAndClear(n)
}

// DownAndClear moves the cursor down by n lines, then clears the line.
func DownAndClear(n int) {
	cursor.DownAndClear(n)
}

// Move moves the cursor relative by x and y. A positive x moves it right, a
// positive y moves it up.
func Move(x, y int) {
	cursor.Move(x, y)
}

// ClearLinesUp moves the cursor up and clears the line, n times.
func ClearLinesUp(n int) {
	cursor.ClearLinesUp(n)
}

// ClearLinesDown moves the cursor down and clears the line, n times.
func ClearLinesDown(n int) {
	cursor.ClearLinesDown(n)
}
