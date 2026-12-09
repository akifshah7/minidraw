package editor_test

import (
	"fmt"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
)

const commandLead = " COMMAND │ Enter run  Esc cancel │ :"

// :w and Enter, typed as in vim, save the drawing as w does. The Enter
// belongs to the command: with the cursor on a box it used to go on to
// edit the label, which took the message of the save off the screen.
func TestColonWSaves(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 80, 8)
	s.Editor.NewFile("deploy.mdr")
	s.play("b<Right*9><Down*2><Enter>build<Esc>")
	s.wantFile("deploy.mdr", true)

	s.play(":").wantMode(editor.Command)
	s.wantStatusLine(commandLead)
	s.wantCursor(len([]rune(commandLead)), 7)
	s.play("w")
	s.wantStatusLine(commandLead + "w")
	s.wantCursor(len([]rune(commandLead))+1, 7)
	if files.writes != 0 {
		t.Errorf("%d files written before Enter", files.writes)
	}

	s.play("<Enter>").wantMode(editor.Normal)
	s.wantStatus(" NORMAL  9,2  deploy.mdr │ Saved deploy.mdr: 1 shape")
	s.wantFile("deploy.mdr", false)
	if want := "minidraw 1\ncanvas 400x200\n\nbox 1 at 0,0 size 10x3 label \"build\"\nend\n"; files.files["deploy.mdr"] != want || files.writes != 1 {
		t.Errorf("%d files written, deploy.mdr holds:\n%s\nwant:\n%s", files.writes, files.files["deploy.mdr"], want)
	}

	// The file is what the w key writes.
	s.play("s2<Esc>w")
	byKey := files.files["deploy.mdr"]
	s.play("u").wantFile("deploy.mdr", true)
	s.play("U:w<Enter>")
	s.wantFile("deploy.mdr", false)
	if got := files.files["deploy.mdr"]; got != byKey || !strings.Contains(got, "style double") {
		t.Errorf(":w wrote:\n%s\nand w:\n%s", got, byKey)
	}

	// Saving is not a change to the drawing: undo has the same steps to
	// take back, and taking one back leaves changes to save, which :w
	// saves.
	undo, redo := s.Editor.History()
	s.play(":w<Enter>")
	if u, r := s.Editor.History(); u != undo || r != redo {
		t.Errorf("after :w undo has %d steps and redo %d, want %d and %d", u, r, undo, redo)
	}
	s.play("u").wantFile("deploy.mdr", true)
	s.play(":w<Enter>").wantFile("deploy.mdr", false)
	if strings.Contains(files.files["deploy.mdr"], "style double") {
		t.Errorf("after undo and :w the file holds:\n%s", files.files["deploy.mdr"])
	}

	// Spaces around the command and a colon typed twice make no
	// difference.
	for _, typed := range []string{": w <Enter>", "::w<Enter>", ": :w<Enter>"} {
		before := files.writes
		s.play(typed).wantMode(editor.Normal)
		s.wantStatus(" NORMAL  9,2", "deploy.mdr │ Saved deploy.mdr: 1 shape")
		if files.writes != before+1 {
			t.Errorf("%q wrote %d files, want 1", typed, files.writes-before)
		}
	}
}

// :w with a name after it saves under that name, as W does with the name
// typed: the file is the drawing's file from then on, and one that is
// there already and is not this drawing's is asked about first.
func TestColonWWithAName(t *testing.T) {
	files := newShelf()
	files.files["other.mdr"] = flowFile

	// A drawing that has no file yet: nothing happens before Enter, and
	// then it has that one.
	s := startOnShelf(t, files, 80, 6).play("tx<Esc>:w deploy.mdr")
	s.wantStatusLine(commandLead + "w deploy.mdr")
	if files.writes != 0 {
		t.Fatalf("%d files written before Enter", files.writes)
	}
	s.play("<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  0,0  deploy.mdr │ Saved deploy.mdr: 1 shape")
	s.wantFile("deploy.mdr", false)
	const one = "minidraw 1\ncanvas 400x200\n\ntext 1 at 0,0 \"x\"\nend\n"
	if files.files["deploy.mdr"] != one || files.writes != 1 {
		t.Errorf("%d files written, deploy.mdr holds:\n%s\nwant:\n%s", files.writes, files.files["deploy.mdr"], one)
	}

	// Its own file by name is saved without a question, like :w alone.
	s.play("<Right*3>ty<Esc>:w deploy.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,0  deploy.mdr │ Saved deploy.mdr: 2 shapes")
	two := files.files["deploy.mdr"]

	// Another name: that file is written and is the drawing's file from
	// then on, so :w alone goes there. The file it had is as it was.
	s.play("<Down>tz<Esc>:w staging.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,1  staging.mdr │ Saved staging.mdr: 3 shapes")
	s.wantFile("staging.mdr", false)
	s.play("sd:w<Enter>")
	s.wantFile("staging.mdr", false)
	if files.files["deploy.mdr"] != two || strings.Contains(files.files["staging.mdr"], `"z"`) || files.writes != 4 {
		t.Errorf("%d files written; deploy.mdr holds:\n%s\nand staging.mdr:\n%s", files.writes, files.files["deploy.mdr"], files.files["staging.mdr"])
	}

	// A file that is there and is not this drawing's is asked about, in
	// the words W asks in. Any key but y leaves both as they were.
	s.play(":w other.mdr<Enter>").wantMode(editor.ConfirmOverwrite)
	s.wantStatusLine(" SAVE  3,1  staging.mdr │ other.mdr is already there. Overwrite it?  y overwrite")
	byColon := s.Screen()
	s.play("n").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,1  staging.mdr │ Not saved")
	s.wantFile("staging.mdr", false)
	if files.files["other.mdr"] != flowFile || files.writes != 4 {
		t.Errorf("no at the question: %d files written, other.mdr holds:\n%s", files.writes, files.files["other.mdr"])
	}
	if s.play("W<C-u>other.mdr<Enter>"); s.Screen() != byColon {
		t.Errorf("after W and the name the screen is:\n%s\nand after :w and the name it was:\n%s", s.Screen(), byColon)
	}
	// Enter is not y.
	s.play("<Enter>").wantMode(editor.Normal)
	if files.files["other.mdr"] != flowFile {
		t.Errorf("Enter at the question wrote other.mdr:\n%s", files.files["other.mdr"])
	}

	// y writes over it.
	s.play(":w other.mdr<Enter>y").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,1  other.mdr │ Saved other.mdr: 2 shapes")
	s.wantFile("other.mdr", false)
	if files.files["other.mdr"] != files.files["staging.mdr"] || files.writes != 5 {
		t.Errorf("yes at the question: %d files written, other.mdr holds:\n%s", files.writes, files.files["other.mdr"])
	}

	// The name is what follows the w, as it is typed: the spaces around
	// it do not count, and the ones inside it do.
	s.play(":  w   my flow.mdr  <Enter>").wantMode(editor.Normal)
	s.wantFile("my flow.mdr", false)
	s.play(":w plans/q3.mdr<Enter>")
	s.wantFile("plans/q3.mdr", false)
	if !files.Exists("my flow.mdr") || !files.Exists("plans/q3.mdr") || files.Exists("my") {
		t.Errorf("the shelf holds %v", files.files)
	}

	// A save that fails says so, and the drawing keeps the file it had.
	files.full = true
	s.play(":w lost.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,1  q3.mdr │ Not saved: lost.mdr: no space left on device")
	s.wantFile("plans/q3.mdr", false)
	if files.Exists("lost.mdr") {
		t.Error("lost.mdr was written")
	}
}

// :w goes on as w does where a save has something to ask: the name of a
// drawing that has none, and whether to write over a file that the drawing
// did not come from.
func TestColonWAsksWhatWAsks(t *testing.T) {
	files := newShelf()
	files.files["other.mdr"] = flowFile
	s := startOnShelf(t, files, 80, 6).play("tx<Esc>")

	s.play(":w<Enter>").wantMode(editor.SaveAs)
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as:")
	s.play("<Esc>").wantMode(editor.Normal)
	s.wantFile("", true)

	s.play(":w<Enter>other.mdr<Enter>").wantMode(editor.ConfirmOverwrite)
	s.wantStatus(" SAVE", "other.mdr is already there. Overwrite it?")
	s.play("n").wantMode(editor.Normal)
	s.wantStatus(" NORMAL", "Not saved")
	if files.writes != 0 || files.files["other.mdr"] != flowFile {
		t.Errorf("%d files written, other.mdr holds:\n%s", files.writes, files.files["other.mdr"])
	}

	s.play(":w<Enter>mine.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatus(" NORMAL  0,0  mine.mdr │ Saved mine.mdr: 1 shape")
	s.wantFile("mine.mdr", false)

	// A save that fails says so, and the drawing still has its changes.
	s.play("<Right*3>ty<Esc>")
	files.full = true
	s.play(":w<Enter>").wantMode(editor.Normal)
	s.wantStatus(" NORMAL", "Not saved: mine.mdr: no space left on device")
	s.wantFile("mine.mdr", true)
}

// Whatever else is typed after the colon is not a command yet. It is
// named in the status line and nothing happens: nothing is written, the
// drawing is as it was and the editor is still running.
func TestColonWithAnythingElse(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 110, 6)
	s.Editor.NewFile("a.mdr")
	s.play("tx<Esc>")
	drawing := string(s.Editor.Doc().Encode())

	for _, tt := range []struct{ typed, want string }{
		{"q!!", "Not a command: :q!!. There are :w, :q, :q!, :wq, :export and :find"},
		{"q !", "Not a command: :q !. There are :w, :q, :q!, :wq, :export and :find"},
		{"!", "Not a command: :!. There are :w, :q, :q!, :wq, :export and :find"},
		{"q now", "Not a command: :q now. There are :w, :q, :q!, :wq, :export and :find"},
		{"Q", "Not a command: :Q. There are :w, :q, :q!, :wq, :export and :find"},
		{"x", "Not a command: :x. There are :w, :q, :q!, :wq, :export and :find"},
		{"wq!", "Not a command: :wq!. There are :w, :q, :q!, :wq, :export and :find"},
		{"qw", "Not a command: :qw. There are :w, :q, :q!, :wq, :export and :find"},
		{"W", "Not a command: :W. There are :w, :q, :q!, :wq, :export and :find"},
		{"w!", "Not a command: :w!. There are :w, :q, :q!, :wq, :export and :find"},
		{"write", "Not a command: :write. There are :w, :q, :q!, :wq, :export and :find"},
		{"set number relativenumber", "Not a command: :set number relative…. There are :w, :q, :q!, :wq, :export and :find"},
		{"wb.mdr", "Not a command: :wb.mdr. There are :w, :q, :q!, :wq, :export and :find"},
		{"w! b.mdr", "Not a command: :w! b.mdr. There are :w, :q, :q!, :wq, :export and :find"},
		{"wq b.mdr", "Not a command: :wq b.mdr. There are :w, :q, :q!, :wq, :export and :find"},
		{"q b.mdr", "Not a command: :q b.mdr. There are :w, :q, :q!, :wq, :export and :find"},
		{"exportflow.txt", "Not a command: :exportflow.txt. There are :w, :q, :q!, :wq, :export and :find"},
		{"export! a.txt", "Not a command: :export! a.txt. There are :w, :q, :q!, :wq, :export and :find"},
		{"Export a.txt", "Not a command: :Export a.txt. There are :w, :q, :q!, :wq, :export and :find"},
		{"exp a.txt", "Not a command: :exp a.txt. There are :w, :q, :q!, :wq, :export and :find"},
		{"findgateway", "Not a command: :findgateway. There are :w, :q, :q!, :wq, :export and :find"},
		{"Find x", "Not a command: :Find x. There are :w, :q, :q!, :wq, :export and :find"},
		{"/x", "Not a command: :/x. There are :w, :q, :q!, :wq, :export and :find"},
	} {
		s.play(":" + tt.typed + "<Enter>").wantMode(editor.Normal)
		s.wantStatusLine(" NORMAL  0,0  a.mdr* │ " + tt.want)
	}
	if s.Done() {
		t.Error("the editor quit")
	}
	if got := string(s.Editor.Doc().Encode()); got != drawing || len(files.files) != 0 {
		t.Errorf("the drawing is:\n%s\nwant:\n%s\nand the shelf holds %v, want nothing", got, drawing, files.files)
	}
	if undo, _ := s.Editor.History(); undo != 1 {
		t.Errorf("undo has %d steps, want the text alone", undo)
	}

	// The message goes with the next key, like any other.
	s.play("<Right>")
	s.wantStatus(" NORMAL  1,0  a.mdr* │ b box")
}

// Esc and Ctrl+C leave the command line with nothing done, and so do
// Enter with nothing typed and Backspace when there is nothing left to
// take out. While a command is typed its keys are letters, not commands,
// and the arrow keys move in it, not on the canvas.
func TestLeavingTheCommandLine(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 80, 6)
	s.Editor.NewFile("a.mdr")
	s.play("<Right*2>b<Right*5><Down*2><Enter>x<Esc>")
	picture := s.canvas()

	for _, keys := range []string{":<Esc>", ":w<Esc>", ":w<C-c>", ":<Enter>", ":  <Enter>", ":<BS>", ":w<BS*2>", ":wq<Left><BS><Del><BS>"} {
		s.play(keys).wantMode(editor.Normal)
		s.wantStatus(" NORMAL  7,2  a.mdr* │ b box")
	}
	if files.writes != 0 || s.Done() {
		t.Errorf("%d files written, quit %v; want nothing done", files.writes, s.Done())
	}

	// Backspace with something still typed after the caret takes nothing
	// out and stays.
	s.play(":w<Home><BS>").wantMode(editor.Command)
	s.wantStatusLine(commandLead + "w")
	s.wantCursor(len([]rune(commandLead)), 5)
	s.play("<Esc>")

	s.play(":qbdtu<Up><Down><Right><Tab><Left*2>e")
	s.wantStatusLine(commandLead + "qbdetu")
	s.wantCursor(len([]rune(commandLead))+4, 5)
	if c := s.Editor.Cursor(); c != (diagram.Point{X: 7, Y: 2}) || s.Done() || s.canvas() != picture {
		t.Errorf("cursor at %v, quit %v, canvas:\n%s\nwant the cursor and the drawing left alone:\n%s", c, s.Done(), s.canvas(), picture)
	}

	// A click on the canvas does nothing while a command is typed.
	s.play("<Click 20,3>").wantMode(editor.Command)
	s.wantStatusLine(commandLead + "qbdetu")

	// What is pasted is typed into the command, as far as its first
	// line, and is not run.
	s.play("<Esc>:")
	s.press(input.Key{Code: input.Paste, Text: "w\nq\n"})
	s.wantMode(editor.Command)
	s.wantStatusLine(commandLead + "w")
	if files.writes != 0 {
		t.Errorf("a pasted command wrote %d files", files.writes)
	}
	s.play("<Enter>").wantFile("a.mdr", false)
	if s.Done() {
		t.Error("the q of what was pasted quit")
	}
}

// :q and Enter quit as q does: at once when there is nothing to lose, and
// with the same question when there are changes that are not saved.
func TestColonQQuits(t *testing.T) {
	files := newShelf()

	// Saved: no question. Nothing happens before Enter.
	s := startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>wa.mdr<Enter>:q")
	s.wantStatusLine(commandLead + "q")
	if s.Done() {
		t.Fatal(":q quit before Enter")
	}
	s.play("<Enter>")
	if !s.Done() {
		t.Error(":q asked although everything is saved")
	}

	// Nothing drawn at all: no question either.
	if s = startOnShelf(t, files, 80, 8).play(":q<Enter>"); !s.Done() {
		t.Error(":q asked in an empty drawing")
	}

	// Changed since the save: the question that q asks, and w saves first.
	s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter><Down*2>l<Right*3><Enter>:q<Enter>")
	s.wantMode(editor.ConfirmQuit)
	s.wantStatusLine(" QUIT  3,2  a.mdr* │ Unsaved changes. Quit anyway?  y quit  w save first")
	byColon := s.Screen()
	if s.Done() {
		t.Fatal(":q quit without asking although there are changes")
	}
	s.play("<Esc>").wantMode(editor.Normal)
	if s.play("q"); s.Screen() != byColon {
		t.Errorf("after q the screen is:\n%s\nand after :q it was:\n%s", s.Screen(), byColon)
	}
	s.play("n:q<Enter>w")
	if !s.Done() || !strings.Contains(files.files["a.mdr"], "line 2 from 0,2 to 3,2") {
		t.Errorf("w at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}

	// y quits without saving, and the file is as it was.
	before := files.files["a.mdr"]
	s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter>sd")
	s.wantShapes(1)
	s.play(":q<Enter>y")
	if !s.Done() || files.files["a.mdr"] != before {
		t.Errorf("y at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}

	// Any other key stays, with the changes, and Enter is such a key: one
	// pressed twice does not quit.
	s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter>sd:q<Enter><Enter>")
	s.wantMode(editor.Normal)
	s.wantFile("a.mdr", true)
	if s.Done() || files.files["a.mdr"] != before {
		t.Errorf("Enter at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}

	// A drawing with no file yet is asked for a name on the way out, and
	// a save that fails does not quit.
	s = startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>:q<Enter>w")
	s.wantMode(editor.SaveAs)
	files.full = true
	s.play("c.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,0 │ Not saved: c.mdr: no space left on device")
	if s.Done() {
		t.Fatal("quit although the save failed")
	}
	files.full = false
	s.play(":q<Enter>wc.mdr<Enter>")
	if !s.Done() || !files.Exists("c.mdr") {
		t.Errorf(":q, w and a name: done %v, saved %v", s.Done(), files.Exists("c.mdr"))
	}
}

// The colon opens the command line from NORMAL mode only: in a text or a
// label it is a character, and at a question it is one more key that is
// not the answer.
func TestColonInOtherModes(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 80, 6)
	s.Editor.NewFile("a.mdr")
	s.play("tnote: w<Enter>:w<Esc>").wantMode(editor.Normal)
	s.wantCanvas("\nnote: w\n:w\n")
	s.play("<Down*2>b<Right*9><Down*2><Enter>a:w<Esc>").wantMode(editor.Normal)
	if got := s.Editor.Doc().Boxes()[0].Label; got != "a:w" {
		t.Errorf("the label is %q, want a:w", got)
	}
	s.play("q").wantMode(editor.ConfirmQuit)
	s.play(":").wantMode(editor.Normal)
	s.play("w").wantFile("a.mdr", false)
	if files.writes != 1 || s.Done() {
		t.Errorf("%d files written, quit %v", files.writes, s.Done())
	}

	// With something selected the colon does the same, and the selection
	// is still there afterwards.
	s.play("s:w<Enter>").wantMode(editor.Normal)
	s.wantStatus(" NORMAL  9,4  1 selected  a.mdr │ Saved a.mdr: 2 shapes")
}

// :q! and Enter quit without asking, as y does at the question that q
// asks: the changes that were not saved are gone, and the file is as it
// was.
func TestColonQBangQuitsWithoutAsking(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>wa.mdr<Enter>")
	saved := files.files["a.mdr"]

	// Nothing happens before Enter.
	s.play("<Down*2>l<Right*3><Enter>:q!")
	s.wantStatusLine(commandLead + "q!")
	s.wantFile("a.mdr", true)
	if s.Done() {
		t.Fatal(":q! quit before Enter")
	}
	s.play("<Enter>")
	if !s.Done() || files.writes != 1 || files.files["a.mdr"] != saved {
		t.Errorf(":q! with changes: done %v, %d files written, file:\n%s\nwant it as it was saved:\n%s", s.Done(), files.writes, files.files["a.mdr"], saved)
	}

	// The same with nothing to lose, and in a drawing that has no file,
	// which gets none.
	if s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter>:q!<Enter>"); !s.Done() {
		t.Error(":q! did not quit a drawing that has no changes")
	}
	s = startOnShelf(t, files, 80, 8).play("tmine<Esc>:q!<Enter>")
	if !s.Done() || files.writes != 1 || len(files.files) != 1 {
		t.Errorf(":q! in a drawing with no file: done %v, %d files written, the shelf holds %v", s.Done(), files.writes, files.files)
	}

	// Backed out of, it is not a quit.
	s = startOnShelf(t, files, 80, 8).play("tmine<Esc>:q!<Esc>:q!<BS*3>")
	s.wantMode(editor.Normal)
	if s.Done() {
		t.Error(":q! quit although it was backed out of")
	}
}

// :wq and Enter save and then quit, as w does at the question that q
// asks. If the save does not go through, the editor stays open with the
// drawing and its changes, and says why.
func TestColonWQSavesAndQuits(t *testing.T) {
	files := newShelf()

	// Nothing happens before Enter.
	s := startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>wa.mdr<Enter><Down*2>l<Right*3><Enter>:wq")
	s.wantStatusLine(commandLead + "wq")
	if s.Done() || files.writes != 1 {
		t.Fatalf("before Enter: done %v, %d files written", s.Done(), files.writes)
	}
	s.play("<Enter>")
	if !s.Done() || files.writes != 2 || !strings.Contains(files.files["a.mdr"], "line 2 from 3,2 to 6,2") {
		t.Errorf(":wq: done %v, %d files written, file:\n%s", s.Done(), files.writes, files.files["a.mdr"])
	}

	// With nothing changed it quits all the same.
	if s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter>:wq<Enter>"); !s.Done() {
		t.Error(":wq did not quit a drawing that has no changes")
	}

	// A save that fails does not quit: the drawing is still only here.
	// It says why, and the changes are still to be saved.
	saved := files.files["a.mdr"]
	s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter>sd")
	files.full = true
	s.play(":wq<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  0,0  a.mdr* │ Not saved: a.mdr: no space left on device")
	s.wantFile("a.mdr", true)
	s.wantShapes(1)
	if s.Done() || files.files["a.mdr"] != saved {
		t.Fatalf("after a save that failed: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}
	// The editor goes on as before, and the quit is off: a save that
	// goes through later is only a save.
	files.full = false
	s.play("<Right>:w<Enter>")
	s.wantStatusLine(" NORMAL  1,0  a.mdr │ Saved a.mdr: 1 shape")
	if s.Done() {
		t.Fatal("a later :w quit")
	}
	// And :q, with nothing to lose, quits.
	if s.play(":q<Enter>"); !s.Done() {
		t.Error(":q did not quit after the save")
	}

	// A drawing with no file yet is asked for a name. Esc there is
	// neither a save nor a quit, and a later save is only a save.
	s = startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>:wq<Enter>")
	s.wantMode(editor.SaveAs)
	s.play("b.mdr<Esc>").wantMode(editor.Normal)
	s.wantFile("", true)
	if s.Done() || files.Exists("b.mdr") {
		t.Fatalf("Esc at the name: done %v, saved %v", s.Done(), files.Exists("b.mdr"))
	}
	s.play("wb.mdr<Enter>")
	if s.Done() || !files.Exists("b.mdr") {
		t.Fatalf("w after backing out: done %v, saved %v", s.Done(), files.Exists("b.mdr"))
	}

	// With a name it is saved and the editor quits. A failed save at
	// the name stays as well.
	s = startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>")
	files.full = true
	s.play(":wq<Enter>c.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,0 │ Not saved: c.mdr: no space left on device")
	if s.Done() || files.Exists("c.mdr") {
		t.Fatalf("a failed save at the name: done %v, saved %v", s.Done(), files.Exists("c.mdr"))
	}
	files.full = false
	s.play(":wq<Enter>c.mdr<Enter>")
	if !s.Done() || !strings.Contains(files.files["c.mdr"], "line 1 from 0,0 to 3,0") {
		t.Errorf(":wq and a name: done %v, file:\n%s", s.Done(), files.files["c.mdr"])
	}

	// A file that is there already and is not this drawing's is asked
	// about. No is neither a save nor a quit; yes is both.
	other := files.files["a.mdr"]
	s = startOnShelf(t, files, 80, 8).play("tmine<Esc>:wq<Enter>a.mdr<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.play("n").wantMode(editor.Normal)
	s.wantStatus(" NORMAL  0,0 │ Not saved")
	s.wantFile("", true)
	if s.Done() || files.files["a.mdr"] != other {
		t.Fatalf("no at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}
	s.play(":wq<Enter>a.mdr<Enter>y")
	if !s.Done() || !strings.Contains(files.files["a.mdr"], `"mine"`) {
		t.Errorf("yes at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}
}

// :export with a name writes the picture that E and then t write: the
// drawing as text the way it looks on screen, or the selection if there is
// one, with the same questions and the same refusals.
func TestColonExport(t *testing.T) {
	files := newShelf()
	files.files["notes.txt"] = "notes\n"
	s := startOnShelf(t, files, 100, 16)
	s.Editor.NewFile("flow.mdr")
	s.play(flow + "w")
	drawing := files.files["flow.mdr"]

	undo, redo := s.Editor.History()

	// Nothing happens before Enter.
	s.play(":export flow.txt")
	s.wantStatusLine(commandLead + "export flow.txt")
	if files.exports != 0 {
		t.Fatalf("%d pictures written before Enter", files.exports)
	}
	s.play("<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,12  flow.mdr │ Exported to flow.txt: 6 shapes")

	// The same text as E, t and a name, which is the canvas as it shows.
	s.play("Et<C-u>bykeys.txt<Enter>")
	if got, want := files.files["flow.txt"], files.files["bykeys.txt"]; got != want || !strings.HasPrefix(got, "╔══════════╗          ╭────────╮\n") || !strings.HasSuffix(got, "\nflow: api reads db,\nthen fills the cache\n") {
		t.Errorf(":export wrote:\n%s\nand E and t:\n%s", got, want)
	}

	// An export is no change to the drawing or to its file.
	s.wantFile("flow.mdr", false)
	if u, r := s.Editor.History(); files.files["flow.mdr"] != drawing || u != undo || r != redo {
		t.Errorf("undo has %d steps and redo %d, want %d and %d, and flow.mdr holds:\n%s", u, r, undo, redo, files.files["flow.mdr"])
	}

	// With a selection it is the selection that is exported.
	s.play("<Up*10>s:export one.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  1 selected  flow.mdr │ Exported to one.txt: the selection, 1 of 6 shapes")
	s.play("Et<C-u>onebykeys.txt<Enter><Esc>")
	if got, want := files.files["one.txt"], files.files["onebykeys.txt"]; got != want || !strings.HasPrefix(got, "╔══════════╗\n") || strings.Contains(got, "db") {
		t.Errorf(":export of the selection wrote:\n%s\nand E and t:\n%s", got, want)
	}

	// A file that is there and that this drawing was not exported to is
	// asked about, in the words E asks in. Any key but y leaves it.
	s.play(":export notes.txt<Enter>").wantMode(editor.ConfirmOverwrite)
	s.wantStatusLine(" EXPORT  2,2  flow.mdr │ notes.txt is already there. Overwrite it?  y overwrite  other keys stay")
	s.play("<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Not exported")
	if files.files["notes.txt"] != "notes\n" {
		t.Errorf("without a yes notes.txt holds:\n%s", files.files["notes.txt"])
	}
	s.play(":export notes.txt<Enter>y").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Exported to notes.txt: 6 shapes")
	if files.files["notes.txt"] != files.files["flow.txt"] {
		t.Errorf("after y notes.txt holds:\n%s", files.files["notes.txt"])
	}
	// One it was exported to before is written again without a question.
	before := files.exports
	s.play(":export flow.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Exported to flow.txt: 6 shapes")
	if files.exports != before+1 {
		t.Errorf("%d pictures written, want 1", files.exports-before)
	}

	// The drawing's own file is never exported over.
	s.play(":export flow.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Not exported: flow.mdr is the file of the drawing itself")
	if files.files["flow.mdr"] != drawing {
		t.Errorf("flow.mdr holds:\n%s", files.files["flow.mdr"])
	}

	// The name is what follows, as it is typed, spaces inside it and all.
	s.play(":  export   my flow.txt  <Enter>").wantMode(editor.Normal)
	if files.files["my flow.txt"] != files.files["flow.txt"] || files.Exists("my") {
		t.Errorf("the shelf holds %v", files.files)
	}

	// With no name it is asked for, with the one used last to start
	// from, as after E and t. Esc there exports nothing.
	before = files.exports
	s.play(":export<Enter>").wantMode(editor.ExportTo)
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to: my flow.txt")
	s.play("<Esc>").wantMode(editor.Normal)
	s.play(":export<Enter><C-u>asked.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Exported to asked.txt: 6 shapes")
	if files.exports != before+1 || files.files["asked.txt"] != files.files["flow.txt"] {
		t.Errorf("%d pictures written, asked.txt holds:\n%s", files.exports-before, files.files["asked.txt"])
	}

	// An export that fails says so.
	files.full = true
	s.play(":export lost.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Not exported: lost.txt: no space left on device")
	if files.Exists("lost.txt") {
		t.Error("lost.txt was written")
	}
	files.full = false

	// A drawing with nothing in it has nothing to export, with a name
	// or without.
	s = startOnShelf(t, files, 100, 6)
	for _, typed := range []string{":export empty.txt<Enter>", ":export<Enter>"} {
		s.play(typed).wantMode(editor.Normal)
		s.wantStatusLine(" NORMAL  0,0 │ Nothing to export: the drawing is empty")
	}
	if files.Exists("empty.txt") {
		t.Error("empty.txt was written")
	}
}

// :export ascii with a name writes the picture that E and then a write,
// in ASCII, and :export txt the one that :export alone does. The word is
// the kind only where it comes first.
func TestColonExportInASCII(t *testing.T) {
	files := newShelf()
	files.files["notes.txt"] = "notes\n"
	s := startOnShelf(t, files, 100, 16)
	s.Editor.NewFile("flow.mdr")
	s.play(flow + "w")

	// Nothing happens before Enter.
	s.play(":export ascii flow.txt")
	s.wantStatusLine(commandLead + "export ascii flow.txt")
	if files.exports != 0 {
		t.Fatalf("%d pictures written before Enter", files.exports)
	}
	s.play("<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,12  flow.mdr │ Exported to flow.txt: 6 shapes, in ASCII")

	// The same text as E, a and a name.
	s.play("Ea<C-u>bykeys.txt<Enter>")
	ascii := files.files["flow.txt"]
	if want := files.files["bykeys.txt"]; ascii != want || !strings.HasPrefix(ascii, "+----------+          +--------+\n") || !strings.HasSuffix(ascii, "\nflow: api reads db,\nthen fills the cache\n") {
		t.Errorf(":export ascii wrote:\n%s\nand E and a:\n%s", ascii, want)
	}
	for _, r := range ascii {
		if r > 0x7e {
			t.Fatalf(":export ascii wrote %q:\n%s", r, ascii)
		}
	}

	// :export txt is :export with nothing said, the picture as on screen.
	s.play(":export txt drawn.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,12  flow.mdr │ Exported to drawn.txt: 6 shapes")
	s.play(":export plain.txt<Enter>")
	drawn := files.files["drawn.txt"]
	if drawn != files.files["plain.txt"] || !strings.HasPrefix(drawn, "╔══════════╗          ╭────────╮\n") {
		t.Errorf(":export txt wrote:\n%s\nand :export:\n%s", drawn, files.files["plain.txt"])
	}

	// With a selection it is the selection, in ASCII.
	s.play("<Up*10>s:export ascii one.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  1 selected  flow.mdr │ Exported to one.txt: the selection, 1 of 6 shapes, in ASCII")
	if got, want := files.files["one.txt"], "+----------+\n|          |\n|   api    |\n|          |\n+----------+\n"; got != want {
		t.Errorf(":export ascii of the selection wrote:\n%s\nwant:\n%s", got, want)
	}
	s.play("<Esc>")

	// A file that is there is asked about, as after E and a.
	s.play(":export ascii notes.txt<Enter>").wantMode(editor.ConfirmOverwrite)
	s.wantStatusLine(" EXPORT  2,2  flow.mdr │ notes.txt is already there. Overwrite it?  y overwrite  other keys stay")
	s.play("n").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Not exported")
	if files.files["notes.txt"] != "notes\n" {
		t.Errorf("without a yes notes.txt holds:\n%s", files.files["notes.txt"])
	}
	s.play(":export ascii notes.txt<Enter>y").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Exported to notes.txt: 6 shapes, in ASCII")
	if files.files["notes.txt"] != ascii {
		t.Errorf("after y notes.txt holds:\n%s", files.files["notes.txt"])
	}

	// The kind is taken in capitals too, the name is all that follows
	// it, and the spaces between them do not count.
	s.play(":export  ASCII   my flow.txt <Enter>").wantMode(editor.Normal)
	s.play(":export Txt my drawn.txt<Enter>").wantMode(editor.Normal)
	if files.files["my flow.txt"] != ascii || files.files["my drawn.txt"] != drawn || files.Exists("ASCII") || files.Exists("my") {
		t.Errorf("the shelf holds %v", files.files)
	}

	// The word is the kind only where it is the first: after another
	// word it is part of the name, and so it is with more to it.
	s.play(":export notes ascii.txt<Enter>").wantMode(editor.Normal)
	s.play(":export ascii.txt<Enter>").wantMode(editor.Normal)
	s.play(":export txt ascii<Enter>").wantMode(editor.Normal)
	for _, name := range []string{"notes ascii.txt", "ascii.txt", "ascii"} {
		if files.files[name] != drawn {
			t.Errorf("%s holds:\n%s\nwant the picture as on screen", name, files.files[name])
		}
	}

	// With the kind and no name the name is asked for, as after E and
	// a, and what is written then is in ASCII. Esc there exports nothing.
	before := files.exports
	s.play(":export ascii<Enter>").wantMode(editor.ExportTo)
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to: ascii")
	s.play("<Esc>").wantMode(editor.Normal)
	s.play(":export ascii<Enter><C-u>asked.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Exported to asked.txt: 6 shapes, in ASCII")
	s.play(":export txt<Enter>").wantMode(editor.ExportTo)
	s.play("<C-u>asked too.txt<Enter>").wantMode(editor.Normal)
	if files.exports != before+2 || files.files["asked.txt"] != ascii || files.files["asked too.txt"] != drawn {
		t.Errorf("%d pictures written, asked.txt holds:\n%s\nand asked too.txt:\n%s", files.exports-before, files.files["asked.txt"], files.files["asked too.txt"])
	}

	// The refusals are the ones of :export.
	s.play(":export ascii flow.mdr<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Not exported: flow.mdr is the file of the drawing itself")
	files.full = true
	s.play(":export ascii lost.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,2  flow.mdr │ Not exported: lost.txt: no space left on device")
	files.full = false
	s = startOnShelf(t, files, 100, 6)
	s.play(":export ascii empty.txt<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  0,0 │ Nothing to export: the drawing is empty")
	if files.Exists("lost.txt") || files.Exists("empty.txt") {
		t.Errorf("the shelf holds %v", files.files)
	}
}

// Command runs a command with nobody at the keys, for a script. It says
// what the status line would, and that is an error if the command was not
// carried out. A command that goes on to ask something is not carried
// out either: the question is taken back, and nothing is written.
func TestCommandWithNobodyAtTheKeys(t *testing.T) {
	files := newShelf()
	files.files["other.mdr"] = flowFile
	files.files["notes.txt"] = "notes\n"
	s := startOnShelf(t, files, 100, 16)
	s.Editor.NewFile("flow.mdr")
	s.play(flow)
	ed := s.Editor
	run := func(line, want string) {
		t.Helper()
		said, err := ed.Command(line, false)
		if err != nil || said != want {
			t.Errorf("Command(%q) said %q, %v; want %q", line, said, err, want)
		}
		if err := s.Paint(); err != nil {
			t.Fatal(err)
		}
		s.check("after " + line)
	}
	refused := func(line, want string) {
		t.Helper()
		said, err := ed.Command(line, false)
		if err == nil || err.Error() != want || said != "" {
			t.Errorf("Command(%q) said %q, %v; want the error %q", line, said, err, want)
		}
		if ed.Mode() != editor.Normal || ed.Done() {
			t.Errorf("after Command(%q) the mode is %v and done is %v", line, ed.Mode(), ed.Done())
		}
		if err := s.Paint(); err != nil {
			t.Fatal(err)
		}
		s.check("after " + line)
	}

	// With or without the colon, and with spaces around it.
	run("w", "Saved flow.mdr: 6 shapes")
	run(":w", "Saved flow.mdr: 6 shapes")
	run("  : w  ", "Saved flow.mdr: 6 shapes")
	run("find CACHE", `Found "CACHE": the first of 2, from the top`)
	if c := ed.Cursor(); c != (diagram.Point{X: 24, Y: 8}) {
		t.Errorf("after find the cursor is on %v", c)
	}
	run("export flow.txt", "Exported to flow.txt: 6 shapes")
	run("export ascii flow.txt", "Exported to flow.txt: 6 shapes, in ASCII")
	run("w copy.mdr", "Saved copy.mdr: 6 shapes")
	run("", "")

	// What is not carried out is an error that says why.
	refused("x", "Not a command: :x. There are :w, :q, :q!, :wq, :export and :find")
	refused("find gatewya", `Not found: no label or text has "gatewya" in it`)
	refused("find", "Find what? Type part of a label after it, as in :find gateway")
	refused("export copy.mdr", "Not exported: copy.mdr is the file of the drawing itself")

	// What would ask is not carried out, and the question is not left
	// standing: the name of a file to export to, and whether to write
	// over a file.
	writes, exports := files.writes, files.exports
	refused("export", "Not exported: a script cannot be asked for the name of the file. Give one, as in export NAME")
	refused("export ascii", "Not exported: a script cannot be asked for the name of the file. Give one, as in export NAME")
	refused("w other.mdr", "Not saved: other.mdr is already there, and a script cannot be asked whether to write over it. With -overwrite it is written over")
	refused("export notes.txt", "Not exported: notes.txt is already there, and a script cannot be asked whether to write over it. With -overwrite it is written over")
	if files.writes != writes || files.exports != exports || files.files["other.mdr"] != flowFile || files.files["notes.txt"] != "notes\n" {
		t.Errorf("%d drawings and %d pictures written by commands that were refused", files.writes-writes, files.exports-exports)
	}
	if ed.File() != "copy.mdr" {
		t.Errorf("the file is %q, want copy.mdr still", ed.File())
	}
	// A save that fails is one too, and wq does not quit then.
	files.full = true
	refused("wq", "Not saved: copy.mdr: no space left on device")
	files.full = false

	// With the answer given beforehand, the file is written over.
	if said, err := ed.Command("export notes.txt", true); err != nil || said != "Exported to notes.txt: 6 shapes" || !strings.HasPrefix(files.files["notes.txt"], "╔══════════╗") {
		t.Errorf("export over a file, allowed: said %q, %v; notes.txt holds:\n%s", said, err, files.files["notes.txt"])
	}
	if said, err := ed.Command("w other.mdr", true); err != nil || said != "Saved other.mdr: 6 shapes" || ed.File() != "other.mdr" {
		t.Errorf("w over a file, allowed: said %q, %v; the file is %q", said, err, ed.File())
	}
	// It is no answer to anything else.
	if said, err := ed.Command("export", true); err == nil || ed.Mode() != editor.Normal {
		t.Errorf("export with no name, with overwrite: said %q, %v, mode %v", said, err, ed.Mode())
	}

	// The keys go on working afterwards, and the message of a command is
	// gone with the next key like any other.
	s.play("<Right>")
	s.wantStatus(" NORMAL  25,8  other.mdr │ b box")

	// A drawing with no file is not saved by w alone, nor by wq, which
	// does not quit either.
	fresh := startOnShelf(t, files, 80, 6).play("tx<Esc>")
	for _, line := range []string{"w", "wq"} {
		if said, err := fresh.Editor.Command(line, true); err == nil || err.Error() != "Not saved: the drawing has no file yet, and a script cannot be asked for a name. Give one, as in w NAME" || fresh.Editor.Done() || fresh.Editor.Mode() != editor.Normal {
			t.Errorf("Command(%q) in a drawing with no file said %q, %v; done %v, mode %v", line, said, err, fresh.Editor.Done(), fresh.Editor.Mode())
		}
	}
	// q asks about the changes, which nobody can answer; q! does not ask.
	if _, err := fresh.Editor.Command("q", false); err == nil || !strings.HasPrefix(err.Error(), "Not quit: there are changes that are not saved") || fresh.Editor.Done() {
		t.Errorf("q with changes: %v, done %v", err, fresh.Editor.Done())
	}
	if said, err := fresh.Editor.Command("q!", false); err != nil || said != "" || !fresh.Editor.Done() {
		t.Errorf("q!: said %q, %v, done %v", said, err, fresh.Editor.Done())
	}
	// Once it has quit, there is nothing to run a command in. Nor is
	// there while something else is going on.
	if _, err := fresh.Editor.Command("find x", false); err == nil {
		t.Error("a command ran after the editor had quit")
	}
	busy := startOnShelf(t, files, 80, 6).play("b")
	if _, err := busy.Editor.Command("find x", false); err == nil || busy.Editor.Mode() != editor.PlaceBox {
		t.Errorf("a command while a box is placed: %v, mode %v", err, busy.Editor.Mode())
	}
}

// On a narrow screen the command is what stays: the reminders go first,
// the colon stays in front for as long as there is room, and a command
// wider than the screen shows the part the caret is in.
func TestCommandLineOnANarrowScreen(t *testing.T) {
	s := startOnShelf(t, newShelf(), 80, 4).play("tx<Esc>:w")
	for _, tt := range []struct {
		w, cursor int
		want      string
	}{
		{80, 37, commandLead + "w"},
		{38, 37, commandLead + "w"},
		{37, 13, " COMMAND │ :w"},
		{14, 13, " COMMAND │ :w"},
		{13, 2, ":w"},
		{3, 2, ":w"},
		{2, 1, "w"},
		{1, 0, ""},
	} {
		s.play(fmt.Sprintf("<Resize %dx4>", tt.w))
		s.wantStatusLine(tt.want)
		s.wantCursor(tt.cursor, 3)
	}

	s.play("<Resize 9x4><BS>set number")
	s.wantStatusLine("… number")
	s.wantCursor(8, 3)
	s.play("<Home>")
	s.wantStatusLine("set numbe")
	s.wantCursor(0, 3)

	// A screen of one row shows the command instead of the canvas while
	// it is typed, and the canvas again afterwards.
	s.play("<C-e><C-u>w<Resize 30x1>")
	if got, want := s.Screen(), " COMMAND │ :w\n"; got != want {
		t.Errorf("at 30x1 the screen is %q, want %q", got, want)
	}
	s.wantCursor(13, 0)
	s.play("<Enter>").wantMode(editor.SaveAs)
	s.play("<Esc>")
	if got, want := s.Screen(), "x\n"; got != want {
		t.Errorf("at 30x1 after Esc the screen is %q, want %q", got, want)
	}
}
