/*
Package cursor contains cross-platform methods to move the terminal cursor in different directions.
This package can be used to create interactive CLI tools and games, live charts, algorithm visualizations
and other updatable output of any kind.

A Cursor and an Area write to any io.Writer. The package level functions move the cursor
of os.Stdout. To draw a whole frame with a single write, build it from the sequence
strings, such as UpSequence and ClearLineSequence, and wrap it in BeginSyncSequence and
EndSyncSequence, so terminals with synchronized output draw it at once. On Windows, call
EnableVirtualTerminal for the writer first, so the console interprets the sequences.

Works nicely with https://github.com/atomicgo/keyboard

Special thanks to github.com/k0kubun/go-ansi which this project is based on.
*/
package cursor
