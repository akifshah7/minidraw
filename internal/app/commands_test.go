package app

import (
	"errors"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// labelled is an editor on a drawing of three boxes, one under the other,
// with the labels web, api and db.
func labelled(t *testing.T) *editor.Editor {
	t.Helper()
	doc := diagram.New(100, 50)
	for i, label := range []string{"web", "api", "db"} {
		b, err := doc.AddBox(diagram.Rect{X: 2 + 10*i, Y: 1 + 5*i, W: 9, H: 3})
		if err != nil {
			t.Fatal(err)
		}
		b.Label = label
	}
	return editor.New(doc, 80, 24)
}

func TestCommands(t *testing.T) {
	ed := labelled(t)
	var said strings.Builder
	script := "\ufeff# where things are\n" +
		"\n" +
		"find api\r\n" +
		"   \t\n" +
		"  :find DB  \n" +
		"\t# a remark that is set in\n" +
		"find web"
	if err := Commands(ed, strings.NewReader(script), &said, false); err != nil {
		t.Fatal(err)
	}
	if got, want := said.String(), "Found \"api\"\nFound \"DB\"\nFound \"web\"\n"; got != want {
		t.Errorf("said:\n%s\nwant:\n%s", got, want)
	}
	if c := ed.Cursor(); c != (diagram.Point{X: 2, Y: 1}) {
		t.Errorf("the cursor is on %v, want it on the box found last", c)
	}

	// The first command that is not carried out ends the script, with
	// its line. The ones before it were carried out, and the ones after
	// it are not.
	said.Reset()
	err := Commands(ed, strings.NewReader("find db\n\n# next\nfind cache\nfind api\n"), &said, false)
	var failed *CommandError
	if !errors.As(err, &failed) || failed.Line != 4 || err.Error() != `line 4: Not found: no label or text has "cache" in it` {
		t.Errorf("a script with a command that fails: %v", err)
	}
	if got, c := said.String(), ed.Cursor(); got != "Found \"db\"\n" || c != (diagram.Point{X: 22, Y: 11}) {
		t.Errorf("said %q with the cursor on %v, want what the first command said and did", got, c)
	}
	err = Commands(ed, strings.NewReader("find api\nfind\n"), &said, false)
	if !errors.As(err, &failed) || failed.Line != 2 {
		t.Errorf("find with nothing to find: %v", err)
	}
	err = Commands(ed, strings.NewReader("\n\nb\n"), &said, false)
	if !errors.As(err, &failed) || failed.Line != 3 || !strings.Contains(err.Error(), "Not a command: :b.") || len(ed.Doc().Shapes()) != 3 {
		t.Errorf("a key of the editor as a command: %v, with %d shapes", err, len(ed.Doc().Shapes()))
	}

	// A # only begins a remark at the start of a line.
	err = Commands(ed, strings.NewReader("find api # the middle one\n"), &said, false)
	if !errors.As(err, &failed) || !strings.Contains(err.Error(), `"api # the middle one"`) {
		t.Errorf("a # after a command: %v", err)
	}

	// A script with nothing to do does nothing.
	said.Reset()
	for _, empty := range []string{"", "\n\n", "# only this\n"} {
		if err := Commands(ed, strings.NewReader(empty), &said, false); err != nil || said.Len() != 0 || ed.Done() {
			t.Errorf("the script %q: %v, said %q, done %v", empty, err, said.String(), ed.Done())
		}
	}

	// The drawing was given to the editor and is in no file, so q would
	// ask about it, which is a command that is not carried out.
	err = Commands(ed, strings.NewReader("q\n"), &said, false)
	if !errors.As(err, &failed) || failed.Line != 1 || !strings.Contains(err.Error(), "Not quit: there are changes that are not saved") || ed.Done() {
		t.Errorf("q with changes that are not saved: %v, done %v", err, ed.Done())
	}

	// It ends at the command that quits: what comes after is not run,
	// not even to be found wrong.
	said.Reset()
	if err := Commands(ed, strings.NewReader("find db\nq!\nfind api\nnonsense\n"), &said, false); err != nil || !ed.Done() {
		t.Errorf("a script that quits: %v, done %v", err, ed.Done())
	}
	if got, c := said.String(), ed.Cursor(); got != "Found \"db\"\n" || c != (diagram.Point{X: 22, Y: 11}) {
		t.Errorf("said %q with the cursor on %v, want nothing run after q!", got, c)
	}
}

// A line too long to be a command is an error and not a command cut short.
func TestCommandsRefusesAnEndlessLine(t *testing.T) {
	ed := labelled(t)
	var said strings.Builder
	err := Commands(ed, strings.NewReader("find api\nfind "+strings.Repeat("a", 2<<20)+"\n"), &said, false)
	if err == nil || said.String() != "Found \"api\"\n" {
		t.Errorf("a line of 2 MB: %v, said %q", err, said.String())
	}
}

type brokenPipe struct{}

func (brokenPipe) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

// If what the commands say cannot be written, the script stops.
func TestCommandsStopsWhenNothingListens(t *testing.T) {
	ed := labelled(t)
	err := Commands(ed, strings.NewReader("find api\nfind db\n"), brokenPipe{}, false)
	if err == nil || err.Error() != "broken pipe" {
		t.Errorf("with output that cannot be written: %v", err)
	}
	if c := ed.Cursor(); c != (diagram.Point{X: 12, Y: 6}) {
		t.Errorf("the cursor is on %v, want the script stopped after its first command", c)
	}
}
