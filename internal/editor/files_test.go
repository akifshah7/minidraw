package editor_test

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/file"
	"minidraw/internal/input"
)

// shelf keeps drawings in memory, each as the text its file would hold, so
// that tests can save and open without a disk.
type shelf struct {
	files map[string]string
	// full makes every Write fail, as a full disk would.
	full bool
	// writes counts the drawings written, refused the files that were
	// there but could not be read as a drawing, and exports the pictures
	// written.
	writes, refused, exports int
}

func newShelf() *shelf { return &shelf{files: map[string]string{}} }

func (s *shelf) Exists(name string) bool {
	_, ok := s.files[name]
	return ok
}

func (s *shelf) Read(name string) (*diagram.Document, bool, error) {
	data, ok := s.files[name]
	if !ok {
		return nil, false, fs.ErrNotExist
	}
	doc, described, err := file.Decode([]byte(data))
	if err != nil {
		s.refused++
	}
	return doc, described, err
}

func (s *shelf) Write(name string, doc *diagram.Document) error {
	if s.full {
		return errors.New("no space left on device")
	}
	s.writes++
	s.files[name] = string(doc.Encode())
	return nil
}

func (s *shelf) WriteText(name string, text []byte) error {
	if s.full {
		return errors.New("no space left on device")
	}
	s.exports++
	s.files[name] = string(text)
	return nil
}

func (s *shelf) Same(a, b string) bool { return a == b }

// startOnShelf starts an editor that keeps its files on the shelf.
func startOnShelf(t *testing.T, files *shelf, w, h int) *session {
	t.Helper()
	ed := editor.New(diagram.New(400, 200), w, h)
	ed.SetFiles(files)
	return startEditor(t, ed)
}

// canvas returns the part of the screen above the status line.
func (s *session) canvas() string {
	s.t.Helper()
	scr := s.Term.Screen()
	var rows []string
	for y := 0; y < scr.H-1; y++ {
		rows = append(rows, scr.Row(y))
	}
	return strings.Join(rows, "\n")
}

// wantStatusLine checks the whole status line.
func (s *session) wantStatusLine(want string) {
	s.t.Helper()
	scr := s.Term.Screen()
	if got := scr.Row(scr.H - 1); got != want {
		s.t.Errorf("status line %q, want %q", got, want)
	}
}

func (s *session) wantFile(name string, modified bool) {
	s.t.Helper()
	if got := s.Editor.File(); got != name {
		s.t.Errorf("the file is %q, want %q", got, name)
	}
	if got := s.Editor.Modified(); got != modified {
		s.t.Errorf("modified is %v, want %v", got, modified)
	}
}

// flow draws three boxes of different styles, a straight connector, one
// with a corner and an arrow head at both ends, and a text of two lines:
//
//	╔══════════╗          ╭────────╮
//	║          ║          │        │
//	║   api    ╟─────────►│   db   │
//	║          ║          │        │
//	╚══════════╝          ╰────────╯
//	     ▲
//	     │
//	     │                ┌┄┄┄┄┄┄┄┄┐
//	     └───────────────►┆ cache  ┆
//	                      └┄┄┄┄┄┄┄┄┘
//
//	flow: api reads db,
//	then fills the cache
//
// It leaves the cursor at 2,12, on the text.
const flow = "<Right*2><Down>b<Right*11><Down*4><Enter>api<Esc>2<Esc>" +
	"<Right*11><Up*4>b<Right*9><Down*4><Enter>db<Esc>3<Esc>" +
	"<Down*3><Left*9>b<Right*9><Down*2><Enter>cache<Esc>5<Esc>" +
	"<Left*20><Up*7>l<Right*11><gt><Enter>" +
	"<Left*17><Down*2>l<Down*4><Right*17><Tab><gt><lt><Enter>" +
	"<Left*22><Down*3>tflow: api reads db,<Enter>then fills the cache<Esc>"

const flowFile = `minidraw 1
canvas 400x200

box 1 at 2,1 size 12x5 style double label "api"
box 2 at 24,1 size 10x5 style rounded label "db"
box 3 at 24,8 size 10x3 style dashed label "cache"
line 4 from 13,3 on box 1 to 24,3 on box 2 arrow
line 5 from 7,5 on box 1 arrow via 7,9 to 24,9 on box 3 arrow
text 6 at 2,12 "flow: api reads db,\nthen fills the cache"
end
`

// A drawing with connectors is saved, opened in another editor, and is
// there as it was: the same picture, the same file when saved again, and
// lines that follow their boxes as before.
func TestSaveAndOpen(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 90, 18).play(flow)
	s.wantFile("", true)
	s.wantStatus(" NORMAL  2,12 │ b box")

	// With no file yet, w asks for a name.
	s.play("w")
	s.wantMode(editor.SaveAs)
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as:")
	s.wantCursor(42, 17)
	s.play("flow.mdr")
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as: flow.mdr")
	s.wantCursor(50, 17)
	if len(files.files) != 0 {
		t.Fatal("saved before Enter")
	}
	drawn := s.canvas()
	s.play("<Enter>")
	s.wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  2,12  flow.mdr │ Saved flow.mdr: 6 shapes")
	s.wantFile("flow.mdr", false)
	if got := files.files["flow.mdr"]; got != flowFile {
		t.Fatalf("the file holds:\n%s\nwant:\n%s", got, flowFile)
	}
	if got := s.canvas(); got != drawn {
		t.Errorf("saving changed the picture:\n%s\nwas:\n%s", got, drawn)
	}

	// Another editor opens it.
	o := startOnShelf(t, files, 90, 18).play("o")
	o.wantMode(editor.OpenFile)
	o.wantStatusLine(" OPEN │ Enter open  Esc cancel │ Open:")
	o.play("flow.mdr<Enter>")
	o.wantMode(editor.Normal)
	o.wantStatusLine(" NORMAL  2,1  flow.mdr │ Opened flow.mdr: 6 shapes")
	o.wantFile("flow.mdr", false)
	if got := o.canvas(); got != drawn {
		t.Errorf("opened, the picture is:\n%s\nwant:\n%s", got, drawn)
	}
	if got := string(o.Editor.Doc().Encode()); got != flowFile {
		t.Errorf("opened, the drawing would be saved as:\n%s\nwant:\n%s", got, flowFile)
	}

	// The lines are attached in the opened drawing as in the one that
	// was saved: moving the db box takes them along the same way.
	move := "<Esc>" + strings.Repeat("<Left>", 400) + strings.Repeat("<Up>", 200) + "<Right*28><Down*3>sm<Right*14><Down*5><Enter><Esc>"
	s.play(move)
	o.play(move)
	if got, want := o.canvas(), s.canvas(); got != want || got == drawn {
		t.Errorf("after moving the db box, the opened drawing shows:\n%s\nand the one that was saved:\n%s", got, want)
	}
	s.wantCanvas(`

  ╔══════════╗
  ║          ║
  ║   api    ╟──────────────────────┐
  ║          ║                      │
  ╚══════════╝                      │
       ▲                            │ ╭────────╮
       │                            │ │        │
       │                ┌┄┄┄┄┄┄┄┄┐  └►│   db   │
       └───────────────►┆ cache  ┆    │        │
                        └┄┄┄┄┄┄┄┄┘    ╰────────╯

  flow: api reads db,
  then fills the cache`)

	// The change shows as a star by the name until it is saved, which w
	// now does without asking anything.
	o.wantFile("flow.mdr", true)
	o.wantStatus(" NORMAL  42,8  flow.mdr* │ b box")
	o.play("w")
	o.wantMode(editor.Normal)
	o.wantStatusLine(" NORMAL  42,8  flow.mdr │ Saved flow.mdr: 6 shapes")
	o.wantFile("flow.mdr", false)
	if got := files.files["flow.mdr"]; got != string(s.Editor.Doc().Encode()) || got == flowFile {
		t.Errorf("the file holds:\n%s\nwant:\n%s", got, s.Editor.Doc().Encode())
	}

	// A change that is taken back leaves nothing to save.
	o.play("sm<Left*3>")
	o.wantFile("flow.mdr", true)
	o.wantStatus(" MOVE  39,8  -3,+0  flow.mdr* │ ")
	o.play("<Esc>")
	o.wantFile("flow.mdr", false)
	o.play("<Esc>e!<Esc>")
	o.wantFile("flow.mdr", true)
	o.play("e<BS><Esc>")
	o.wantFile("flow.mdr", false)

	// Ctrl+S saves and Ctrl+O opens, for hands that know those.
	writes := files.writes
	o.play("<C-s>")
	o.wantStatus(" NORMAL  42,8  flow.mdr │ Saved flow.mdr")
	if files.writes != writes+1 {
		t.Error("Ctrl+S did not save")
	}
	o.play("<C-o>")
	o.wantMode(editor.OpenFile)
}

// Quitting asks only when there are changes that are in no file, and can
// save them on the way out.
func TestQuitAsksOnlyAboutUnsavedChanges(t *testing.T) {
	files := newShelf()

	// Saved: no question.
	s := startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>wa.mdr<Enter>q")
	if !s.Done() {
		t.Error("q asked although everything is saved")
	}

	// Changed since: the question, and w saves first.
	s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter><Down*2>l<Right*3><Enter>q")
	s.wantMode(editor.ConfirmQuit)
	s.wantStatusLine(" QUIT  3,2  a.mdr* │ Unsaved changes. Quit anyway?  y quit  w save first")
	if s.Done() {
		t.Fatal("q quit without asking although there are changes")
	}
	s.play("w")
	if !s.Done() || !strings.Contains(files.files["a.mdr"], "line 2 from 0,2 to 3,2") {
		t.Errorf("w at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}

	// y quits without saving, and the file is as it was.
	before := files.files["a.mdr"]
	s = startOnShelf(t, files, 80, 8).play("oa.mdr<Enter>sd")
	s.wantShapes(1)
	s.play("qy")
	if !s.Done() || files.files["a.mdr"] != before {
		t.Errorf("y at the question: done %v, file:\n%s", s.Done(), files.files["a.mdr"])
	}

	// A drawing with no file yet is asked for a name on the way out. Esc
	// there is neither a save nor a quit.
	s = startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>qw")
	s.wantMode(editor.SaveAs)
	s.play("b.mdr<Esc>")
	s.wantMode(editor.Normal)
	if s.Done() || files.Exists("b.mdr") {
		t.Fatalf("Esc at the name: done %v, saved %v", s.Done(), files.Exists("b.mdr"))
	}
	// Having backed out, a later save is only a save.
	s.play("wb.mdr<Enter>")
	if s.Done() || !files.Exists("b.mdr") {
		t.Fatalf("w after backing out: done %v, saved %v", s.Done(), files.Exists("b.mdr"))
	}
	s.play("<Down>l<Right*3><Enter>qw")
	if !s.Done() || !strings.Contains(files.files["b.mdr"], "line 2 ") {
		t.Errorf("q then w: done %v, file:\n%s", s.Done(), files.files["b.mdr"])
	}

	// A save that fails does not quit: the drawing is still only here.
	s = startOnShelf(t, files, 80, 8).play("l<Right*3><Enter>")
	files.full = true
	s.play("qwc.mdr<Enter>")
	s.wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  3,0 │ Not saved: c.mdr: no space left on device")
	s.wantFile("", true)
	if s.Done() {
		t.Fatal("quit although the save failed")
	}
	s.play("q")
	s.wantMode(editor.ConfirmQuit)
	files.full = false

	// A drawing that the editor was given and that is in no file counts
	// as unsaved, whoever drew it.
	given := diagram.New(40, 10)
	if _, err := given.AddText(diagram.Point{X: 1, Y: 1}, "given"); err != nil {
		t.Fatal(err)
	}
	s = startOn(t, given, 80, 8).play("q")
	s.wantMode(editor.ConfirmQuit)

	// A new file named on the command line that nothing was drawn in is
	// left without a question, and without a file.
	s = startOnShelf(t, files, 80, 8)
	s.Editor.NewFile("new.mdr")
	s.play("<Right>")
	s.wantStatus(" NORMAL  1,0  new.mdr │ b box")
	s.play("q")
	if !s.Done() || files.Exists("new.mdr") {
		t.Errorf("q on an untouched new file: done %v, saved %v", s.Done(), files.Exists("new.mdr"))
	}
}

// Opening another drawing asks first if this one has changes to lose.
func TestOpenAsksBeforeLosingChanges(t *testing.T) {
	files := newShelf()
	startOnShelf(t, files, 80, 8).play("tone<Esc>wone.mdr<Enter>")

	s := startOnShelf(t, files, 100, 8).play("ttwo<Esc>o")
	s.wantMode(editor.ConfirmOpen)
	s.wantStatusLine(" OPEN  0,0 │ Unsaved changes. Open another drawing?  y open  w save first  other keys stay")
	s.play("n")
	s.wantMode(editor.Normal)
	s.wantCanvas("two")

	// y goes on to the name. Until a file has been opened, nothing is
	// lost: Esc at the name leaves the drawing as it is.
	s.play("oy")
	s.wantMode(editor.OpenFile)
	s.play("one<Esc>")
	s.wantMode(editor.Normal)
	s.wantCanvas("two")
	s.wantFile("", true)

	s.play("oyone.mdr<Enter>")
	s.wantCanvas("one")
	s.wantFile("one.mdr", false)

	// With nothing to lose there is no question.
	s.play("o")
	s.wantMode(editor.OpenFile)
	s.play("<Esc>")

	// w saves first, under a name if the drawing has none, and goes on
	// to the name of the file to open.
	s = startOnShelf(t, files, 100, 8).play("ttwo<Esc>ow")
	s.wantMode(editor.SaveAs)
	s.play("two.mdr<Enter>")
	s.wantMode(editor.OpenFile)
	s.wantFile("two.mdr", false)
	s.wantStatusLine(" OPEN │ Enter open  Esc cancel │ Open:")
	s.play("one.mdr<Enter>")
	s.wantCanvas("one")
	if !strings.Contains(files.files["two.mdr"], `"two"`) {
		t.Errorf("two.mdr holds:\n%s", files.files["two.mdr"])
	}

	// If that save fails, nothing is opened.
	s.play("<Right*5>tmore<Esc>")
	files.full = true
	s.play("ow")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  5,0  one.mdr* │ Not saved: one.mdr: no space left on device")
	s.wantCanvas("one  more")
}

// A file that is not a whole drawing is not opened: the status line says
// what is wrong with it, and the drawing on screen stays.
func TestOpeningABrokenFileKeepsTheDrawing(t *testing.T) {
	files := newShelf()
	files.files["cut.mdr"] = flowFile[:len(flowFile)-40]
	files.files["empty.mdr"] = ""
	files.files["notes.txt"] = "shopping: eggs, flour\n"
	files.files["edited.mdr"] = strings.Replace(flowFile, "size 10x5", "size 10", 1)
	files.files["loose.mdr"] = strings.Replace(flowFile, "to 24,3 on box 2", "to 20,3 on box 2", 1)

	s := startOnShelf(t, files, 180, 18).play(flow + "wflow.mdr<Enter><Right>")
	drawn := s.canvas()
	for name, want := range map[string]string{
		"cut.mdr":    "Cannot open cut.mdr: line 9: not written out in full: the file stops here, before its last line, \"end\"",
		"empty.mdr":  "Cannot open empty.mdr: the file is empty",
		"notes.txt":  "Cannot open notes.txt: line 1: not a minidraw drawing or a description of one: it begins with neither \"minidraw 1\" nor \"box\" nor an arrow",
		"edited.mdr": "Cannot open edited.mdr: line 5: expected the size of the box as WIDTHxHEIGHT, found \"10\"",
		"loose.mdr":  "Cannot open loose.mdr: line 7: the end of line 4 is at 20,3, which is not on the border of box 2",
		"none.mdr":   "Cannot open none.mdr: file does not exist",
	} {
		s.play("o" + name + "<Enter>")
		s.wantMode(editor.Normal)
		s.wantStatus(" NORMAL  3,12  flow.mdr │ "+want, want)
		s.wantFile("flow.mdr", false)
		if got := s.canvas(); got != drawn {
			t.Errorf("after trying to open %s the screen shows:\n%s\nwant the drawing as it was:\n%s", name, got, drawn)
		}
		if got := string(s.Editor.Doc().Encode()); got != flowFile {
			t.Errorf("after trying to open %s the drawing is:\n%s", name, got)
		}
	}

	// The same with changes that are not saved: they are still there.
	s.play("tx<Esc>oycut.mdr<Enter>")
	s.wantStatus(" NORMAL  3,12  flow.mdr* │ Cannot open cut.mdr: line 9")
	s.wantShapes(7)
	s.wantFile("flow.mdr", true)
}

// Saving under the name of a file that is there already, and is not the
// one the drawing came from, asks before it replaces that file.
func TestSavingOverAnotherFileAsks(t *testing.T) {
	files := newShelf()
	startOnShelf(t, files, 80, 8).play("tprecious<Esc>wold.mdr<Enter>")
	old := files.files["old.mdr"]

	s := startOnShelf(t, files, 100, 8).play("tnew<Esc>wold.mdr<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.wantStatusLine(" SAVE  0,0 │ old.mdr is already there. Overwrite it?  y overwrite  other keys stay")
	s.play("n")
	s.wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  0,0 │ Not saved")
	s.wantFile("", true)
	if files.files["old.mdr"] != old {
		t.Fatalf("old.mdr was replaced although the answer was no:\n%s", files.files["old.mdr"])
	}

	s.play("wold.mdr<Enter>y")
	s.wantStatusLine(" NORMAL  0,0  old.mdr │ Saved old.mdr: 1 shape")
	s.wantFile("old.mdr", false)
	if !strings.Contains(files.files["old.mdr"], `"new"`) {
		t.Errorf("old.mdr holds:\n%s", files.files["old.mdr"])
	}
	// It is this drawing's file now, and saving to it again asks nothing.
	s.play("<Down>tmore<Esc>w")
	s.wantMode(editor.Normal)
	s.wantFile("old.mdr", false)

	// W saves under another name, starting from the one the drawing has.
	// From then on that is the drawing's file, and the first is left as
	// it was.
	first := files.files["old.mdr"]
	s.play("<Down>teven more<Esc>W")
	s.wantMode(editor.SaveAs)
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as: old.mdr")
	s.play("<Home><Del*3>copy<Enter>")
	s.wantStatusLine(" NORMAL  0,2  copy.mdr │ Saved copy.mdr: 3 shapes")
	s.wantFile("copy.mdr", false)
	if files.files["old.mdr"] != first || !strings.Contains(files.files["copy.mdr"], "even more") {
		t.Errorf("old.mdr:\n%s\ncopy.mdr:\n%s", files.files["old.mdr"], files.files["copy.mdr"])
	}
	// Back under the first name, which is no longer this drawing's file.
	s.play("W")
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as: copy.mdr")
	s.play("<C-a><Del*4>old<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.wantStatusLine(" SAVE  0,2  copy.mdr │ old.mdr is already there. Overwrite it?  y overwrite  other keys stay")
	s.play("<Esc>")
	s.wantStatusLine(" NORMAL  0,2  copy.mdr │ Not saved")
	s.wantFile("copy.mdr", false)
	if files.files["old.mdr"] != first {
		t.Errorf("old.mdr was replaced:\n%s", files.files["old.mdr"])
	}

	// A file that turned up under the name given for a new drawing is
	// asked about as well.
	s = startOnShelf(t, files, 80, 8)
	s.Editor.NewFile("old.mdr")
	s.play("tmine<Esc>w")
	s.wantMode(editor.ConfirmOverwrite)

	// The question can come on the way out, and a no there stays in.
	s = startOnShelf(t, files, 80, 8).play("tbye<Esc>qwold.mdr<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.play("n")
	if s.Done() {
		t.Fatal("quit after a no to overwriting")
	}
	s.play("qwold.mdr<Enter>y")
	if !s.Done() || !strings.Contains(files.files["old.mdr"], `"bye"`) {
		t.Errorf("done %v, old.mdr:\n%s", s.Done(), files.files["old.mdr"])
	}
}

// The name is typed in the status line, with a caret that moves.
func TestTypingAFileName(t *testing.T) {
	files := newShelf()
	const lead = " SAVE │ Enter save  Esc cancel │ Save as: "
	s := startOnShelf(t, files, 80, 6).play("tx<Esc>w")
	s.play("draft<Left*2>-1-<Home>my <End>.mdr")
	s.wantStatusLine(lead + "my dra-1-ft.mdr")
	s.wantCursor(42+15, 5)
	s.play("<Left*6><BS*3><Right><Del><C-e><BS*4><C-a><Right*3><BS>_")
	s.wantStatusLine(lead + "my_draf")
	s.wantCursor(42+3, 5)

	// The arrow keys move in the name, not on the canvas, and the keys
	// that are commands elsewhere are letters here.
	s.play("<End><Right><Up><Down>qwob<Tab>")
	s.wantStatusLine(lead + "my_drafqwob")
	if c := s.Editor.Cursor(); c != (diagram.Point{}) {
		t.Errorf("the canvas cursor moved to %v", c)
	}

	// Pasted text goes in as far as its first line; what cannot show in
	// one cell is left out.
	s.play("<C-a>")
	for i := 0; i < 11; i++ {
		s.play("<Del>")
	}
	s.press(input.Key{Code: input.Paste, Text: "  plans/q3 été漢.mdr\r\nrm -rf\n"})
	s.wantStatusLine(lead + "plans/q3 été.mdr")

	// Enter with no name does nothing; spaces around a name do not count.
	s.play("<Esc>w<Enter>   <Enter>")
	s.wantMode(editor.SaveAs)
	s.play("a.mdr  <Enter>")
	s.wantFile("a.mdr", false)
	if !files.Exists("a.mdr") || len(files.files) != 1 {
		t.Errorf("the shelf holds %v", files.files)
	}

	// W starts from the name the drawing has, for a name much like it.
	// Ctrl+U clears it, or as much of it as is before the caret.
	s.play("W<Left*4><C-u>")
	s.wantStatusLine(lead + ".mdr")
	s.wantCursor(42, 5)
	s.play("<C-e><C-u>b.mdr<Esc>")

	// Ctrl+C backs out, as Esc does.
	s.play("Wb<C-c>")
	s.wantMode(editor.Normal)
	s.wantFile("a.mdr", false)
	if s.Done() {
		t.Error("Ctrl+C at the name quit")
	}
}

// On a narrow screen the name is what stays: the reminders go first, and a
// name wider than the screen shows the part the caret is in.
func TestFileNameOnANarrowScreen(t *testing.T) {
	s := startOnShelf(t, newShelf(), 80, 4).play("tx<Esc>wdrawings/flow.mdr")
	for _, tt := range []struct {
		w, cursor int
		want      string
	}{
		{60, 59, " SAVE │ Enter save  Esc cancel │ Save as: drawings/flow.mdr"},
		{59, 34, " SAVE │ Save as: drawings/flow.mdr"},
		{35, 34, " SAVE │ Save as: drawings/flow.mdr"},
		{34, 27, " Save as: drawings/flow.mdr"},
		{28, 27, " Save as: drawings/flow.mdr"},
		{27, 18, " drawings/flow.mdr"},
		{19, 18, " drawings/flow.mdr"},
		{18, 17, "drawings/flow.mdr"},
		{17, 16, "…awings/flow.mdr"},
		{9, 8, "…low.mdr"},
		{2, 1, "…"},
		{1, 0, ""},
	} {
		s.play(fmt.Sprintf("<Resize %dx4>", tt.w))
		s.wantStatusLine(tt.want)
		s.wantCursor(tt.cursor, 3)
	}

	// The caret moved back into a long name brings that part into view.
	s.play("<Resize 9x4><Left*12>")
	s.wantStatusLine("drawings/")
	s.wantCursor(5, 3)
	s.play("<Right*4>")
	s.wantStatusLine("…awings/f")
	s.wantCursor(8, 3)

	// A screen of one row shows the name instead of the canvas while it
	// is typed, and the canvas again afterwards.
	s.play("<Resize 30x1>")
	if got, want := s.Screen(), " Save as: drawings/flow.mdr\n"; got != want {
		t.Errorf("at 30x1 the screen is %q, want %q", got, want)
	}
	s.wantCursor(19, 0)
	s.play("<Esc>")
	if got, want := s.Screen(), "x\n"; got != want {
		t.Errorf("at 30x1 after Esc the screen is %q, want %q", got, want)
	}
	s.wantCursor(0, 0)
}

// The status line names the file, with a star while there are changes. The
// name gives way before the last reminder and before a message.
func TestStatusLineNamesTheFile(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 100, 4).play("tx<Esc>wplans/network.mdr<Enter><Right*3>")
	for _, tt := range []struct {
		w    int
		want string
	}{
		{140, " NORMAL  3,0  network.mdr │ b box  l line  t text  e edit  s select  v area  p paste  w save  o open  E export  q quit  Shift+arrows jump"},
		{130, " NORMAL  3,0  network.mdr │ b box  l line  t text  e edit  s select  v area  w save  o open  E export  q quit"},
		{100, " NORMAL  3,0  network.mdr │ b box  l line  t text  e edit  s select  v area  w save  o open  q quit"},
		{80, " NORMAL  3,0  network.mdr │ b box  l line  t text  e edit  w save  q quit"},
		{60, " NORMAL  3,0  network.mdr │ b l t e s v w o  q quit"},
		{34, " NORMAL  3,0  network.mdr │ q quit"},
		{33, " NORMAL  3,0 │ q quit"},
		{21, " NORMAL  3,0 │ q quit"},
		{20, " NORMAL  3,0"},
	} {
		s.play(fmt.Sprintf("<Resize %dx4>", tt.w))
		s.wantStatusLine(tt.want)
	}

	// With changes, in every mode.
	s.play("<Resize 60x4>b<Right*5><Down*2><Enter>")
	s.wantStatusLine(" LABEL  6,1  network.mdr* │ Esc done  Enter new line")
	s.play("<Esc>")
	s.wantStatusLine(" NORMAL  8,2  network.mdr* │ b l t e s v w o  q quit")

	// A message matters more than the name.
	s.play("<Resize 70x4>p")
	s.wantStatusLine(" NORMAL  8,2 │ Nothing to paste: c copies the selection, x cuts it")
	s.play("<Resize 90x4>p")
	s.wantStatusLine(" NORMAL  8,2  network.mdr* │ Nothing to paste: c copies the selection, x cuts it")

	// A name too long to show whole keeps its end, and one with a
	// character that takes two cells shows a ? for it.
	s.play("<Resize 120x4>Wplans/a very long name for a small drawing of a network.mdr<Enter>")
	s.wantStatusLine(" NORMAL  8,2  …rawing of a network.mdr │ Saved …me for a small drawing of a network.mdr: 2 shapes")
	s.Editor.NewFile("図.mdr")
	s.play("<Right>")
	s.wantStatus(" NORMAL  9,2  ?.mdr │ ")
	s.play("<Left>sd")
	s.wantStatus(" NORMAL  8,2  ?.mdr* │ ")
	// Such a name is not offered for editing, since it cannot be shown.
	s.play("W")
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as:")
}

// A drawing that is not near the corner of the canvas is in view when it
// is opened, with the cursor on its top left corner.
func TestOpenBringsTheDrawingIntoView(t *testing.T) {
	files := newShelf()
	startOnShelf(t, files, 80, 24).play("<Right*200><Down*100>b<Right*9><Down*4><Enter>far<Esc>wfar.mdr<Enter>")
	startOnShelf(t, files, 80, 24).play("<Right*3><Down*2>b<Right*9><Down*4><Enter>near<Esc>wnear.mdr<Enter>")

	s := startOnShelf(t, files, 40, 12).play("ofar.mdr<Enter>")
	s.wantView(196, 98)
	s.wantCursor(4, 2)
	s.wantStatusLine(" NORMAL │ Opened far.mdr: 1 shape")
	s.play("<Esc>")
	s.wantStatusLine(" NORMAL  200,100  far.mdr │ q quit")
	s.wantCanvas(`


    ┌────────┐
    │        │
    │  far   │
    │        │
    └────────┘`)

	// One that shows whole from the corner of the canvas is shown from
	// there, where it was drawn.
	s.play("onear.mdr<Enter>")
	s.wantView(0, 0)
	s.wantCursor(3, 2)

	// An empty drawing starts in the corner.
	files.files["empty.mdr"] = string(diagram.New(50, 20).Encode())
	s.play("<Right*20>oempty.mdr<Enter>")
	s.wantView(0, 0)
	s.wantCursor(0, 0)
	s.wantStatusLine(" NORMAL │ Opened empty.mdr: no shapes")
	if got := s.Editor.Doc().Bounds(); got != (diagram.Rect{W: 50, H: 20}) {
		t.Errorf("the canvas is %+v, want the 50x20 of the file", got)
	}

	// What was selected or copied in the old drawing: the selection is
	// let go of, and what was copied can be pasted into the new one.
	s.play("onear.mdr<Enter>sc")
	s.play("oempty.mdr<Enter>")
	if n := len(s.Editor.Selected()); n != 0 {
		t.Errorf("%d shapes of the old drawing are still selected", n)
	}
	s.play("<Right*2><Down>p")
	s.wantShapes(1)
	s.wantFile("empty.mdr", true)
	s.wantCanvas(`

  ┌───◆────┐
  │        │
  ◆  near  ◆
  │        │
  └───◆────┘`)
}
