package app

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"minidraw/internal/editor"
)

// CommandError is a line of a script of commands that was not carried
// out.
type CommandError struct {
	// Line is the number of the line in the script, from 1.
	Line int
	// Err says why, as the status line of the editor would.
	Err error
}

func (e *CommandError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }
func (e *CommandError) Unwrap() error { return e.Err }

// Commands runs a script of commands on the editor with no screen and
// nobody at the keys: the commands of the editor's command line, one to a
// line, as they are typed after the colon there. The colon may be written
// or left out. Lines with nothing on them are passed over, and so are
// lines that begin with #, which are for remarks.
//
// What the status line would say after each command is written to said, a
// line for each. The script ends at its last line or at a command that
// quits. It also ends at the first command that is not carried out, with a
// *CommandError; the commands before it have been. A command that would
// ask something is one of those, since nobody is there to answer, unless
// it asks whether to write over a file and overwrite says yes.
func Commands(ed *editor.Editor, script io.Reader, said io.Writer, overwrite bool) error {
	lines := bufio.NewScanner(script)
	lines.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for n := 1; lines.Scan(); n++ {
		line := strings.TrimSpace(strings.TrimPrefix(lines.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		msg, err := ed.Command(line, overwrite)
		if err != nil {
			return &CommandError{Line: n, Err: err}
		}
		if msg != "" {
			if _, err := fmt.Fprintln(said, msg); err != nil {
				return err
			}
		}
		if ed.Done() {
			return nil
		}
	}
	return lines.Err()
}
