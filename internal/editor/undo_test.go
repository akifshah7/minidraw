package editor_test

import (
	"fmt"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// shot is what the screen shows of the drawing: the canvas above the
// status line, with the marks of the selection, and the cell the cursor is
// on. The status line is not part of it, since after an undo it says what
// was undone.
type shot struct {
	canvas string
	x, y   int
}

func (s *session) shot() shot {
	s.t.Helper()
	scr := s.Term.Screen()
	return shot{s.canvas(), scr.CursorX, scr.CursorY}
}

func (a shot) String() string {
	rows := strings.Split(a.canvas, "\n")
	for len(rows) > 0 && rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}
	return fmt.Sprintf("%s\n(cursor at column %d, row %d of the screen)", strings.Join(rows, "\n"), a.x, a.y)
}

// drawing writes out every field of every shape of the drawing, IDs and
// attachments included, the size of the canvas, the grid and the guides.
func (s *session) drawing() string {
	doc := s.Editor.Doc()
	out := fmt.Sprintf("canvas %+v\n", doc.Bounds())
	out += fmt.Sprintf("grid %+v, guides on columns %v and rows %v\n", doc.Grid(), doc.Guides(diagram.Across), doc.Guides(diagram.Down))
	for _, sh := range doc.Shapes() {
		out += fmt.Sprintf("%T %+v\n", sh, sh)
	}
	return out
}

// goTo moves the cursor to a cell of the canvas with the arrow keys.
func (s *session) goTo(x, y int) *session {
	s.t.Helper()
	c := s.Editor.Cursor()
	script := ""
	for _, m := range []struct {
		key string
		n   int
	}{{"Right", x - c.X}, {"Left", c.X - x}, {"Down", y - c.Y}, {"Up", c.Y - y}} {
		if m.n > 0 {
			script += fmt.Sprintf("<%s*%d>", m.key, m.n)
		}
	}
	s.play(script)
	if got := s.Editor.Cursor(); got != (diagram.Point{X: x, Y: y}) {
		s.t.Fatalf("the cursor is at %v, want %d,%d", got, x, y)
	}
	return s
}

// wantHistory checks how many changes can be undone and redone.
func (s *session) wantHistory(undo, redo int) {
	s.t.Helper()
	if u, r := s.Editor.History(); u != undo || r != redo {
		s.t.Errorf("%d changes to undo and %d to redo, want %d and %d", u, r, undo, redo)
	}
}

// The walk: every kind of change there is, one after the other, with a
// save in the middle and another drawing opened near the end. Then undo
// goes all the way back to the empty drawing it started with and redo all
// the way forward again. At every step, in both directions, the screen is
// what it was at that point the first time: after an undo, the screen from
// just before the change was made, and after a redo, the one from just
// after. So is the drawing, down to the last attachment.
//
// Run it with -v to see every step and some of the screens.
func TestUndoAllTheWayBackAndRedoAllTheWayForward(t *testing.T) {
	files := newShelf()
	files.files["flow.mdr"] = flowFile
	s := startOnShelf(t, files, 72, 20)

	type change struct {
		name string
		// x, y is where the cursor goes first, and prepare the keys that
		// change nothing in the drawing: selecting, copying, saving.
		x, y    int
		prepare string
		// keys make the change, and what is what the status line calls
		// it when it is undone. A box and its label are two steps for
		// undo; every other change is one.
		keys string
		what []string
	}
	box := []string{"new box", "label edit"}
	changes := []change{
		{"draw a box, api", 2, 1, "", "b<Right*10><Down*4><Enter>api<Esc>", box},
		{"draw a box, db", 24, 1, "", "b<Right*10><Down*4><Enter>db<Esc>", box},
		{"draw a connector from db to api", 24, 3, "", "l<Left*11><lt><Enter>", []string{"new line"}},
		{"draw a box, cache", 2, 11, "", "b<Right*9><Down*2><Enter>cache<Esc>", box},
		{"draw a bent connector from cache to db, a head at each end", 11, 12, "", "l<Right*18><Up*7><gt><lt><Enter>", []string{"new line"}},
		{"type a text", 2, 16, "", "tnotes<Esc>", []string{"new text"}},
		{"put an arrow head on the other end of the first connector", 18, 3, "s", "<gt>", []string{"arrow head change"}},
		{"move db, and its two connectors with it", 24, 1, "<Esc>s", "m<Right*6><Down*2><Enter>", []string{"move"}},
		{"resize cache by its bottom right corner", 11, 13, "<Esc>s", "r<Right*4><Down><Enter>", []string{"resize"}},
		{"edit the label of api", 4, 2, "<Esc>", "e<Space>v2<Esc>", []string{"label edit"}},
		{"edit the text", 3, 16, "", "e<Home>my<Space><Esc>", []string{"text edit"}},
		{"give api a double border", 2, 1, "s", "2", []string{"style change"}},
		{"save as walk.mdr", 2, 1, "<Esc>wwalk.mdr<Enter>", "", nil},
		{"take the end of the bent connector off db", 35, 9, "s", "r<Down*2><Enter>", []string{"resize"}},
		{"attach it to db again, two cells along", 35, 9, "", "r<Right*2><Up*2><Enter>", []string{"resize"}},
		{"copy api and paste it", 2, 1, "<Esc>sc<Esc><Right*44><Down*9>", "p", []string{"paste"}},
		{"duplicate the copy", 46, 10, "", "+", []string{"duplicate"}},
		{"delete db, which has two connectors on it", 30, 3, "<Esc>s", "d", []string{"delete"}},
		{"cut the text", 2, 16, "s", "x", []string{"cut"}},
		{"paste it somewhere else", 20, 17, "", "p", []string{"paste"}},
		{"open flow.mdr, giving up what was not saved", 20, 17, "<Esc>", "oyflow.mdr<Enter>", []string{"opening flow.mdr"}},
		{"move api in that drawing", 2, 1, "s", "m<Down*3><Enter>", []string{"move"}},
		{"delete cache in that drawing", 24, 8, "<Esc>s", "<Del>", []string{"delete"}},
	}
	const saveAt, openAt = 12, 20 // the changes that save and open, counted from 0

	// before[i] is the screen and the drawing just before change i, and
	// after[i] just after it.
	type moment struct {
		shot    shot
		drawing string
	}
	now := func() moment { return moment{s.shot(), s.drawing()} }
	same := func(when string, want moment) {
		t.Helper()
		got := now()
		if got.shot != want.shot {
			t.Fatalf("%s, the screen is:\n%v\nwant:\n%v", when, got.shot, want.shot)
		}
		if got.drawing != want.drawing {
			t.Fatalf("%s, the drawing is:\n%s\nwant:\n%s", when, got.drawing, want.drawing)
		}
	}
	var before, after []moment
	steps := 0
	for i, c := range changes {
		s.goTo(c.x, c.y).play(c.prepare)
		before = append(before, now())
		s.play(c.keys)
		s.wantMode(editor.Normal)
		after = append(after, now())
		steps += len(c.what)
		s.wantHistory(steps, 0)
		if len(c.what) > 0 && after[i].drawing == before[i].drawing {
			t.Fatalf("change %d, %s, changed nothing", i+1, c.name)
		}
		t.Logf("change %2d: %s", i+1, c.name)
		if i == openAt-1 {
			t.Logf("the screen after change %d, before the other drawing is opened:\n%v", i+1, after[i].shot)
		}
	}
	s.wantFile("flow.mdr", true)
	total := steps
	t.Logf("the screen after all %d changes, which are %d steps for undo:\n%v", len(changes), total, after[len(after)-1].shot)

	// All the way back.
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		if len(c.what) == 0 {
			continue
		}
		for n := len(c.what) - 1; n >= 0; n-- {
			s.play("u")
			s.wantStatus(" NORMAL ", "Undid "+c.what[n]+": U redoes it")
			steps--
		}
		s.wantHistory(steps, total-steps)
		same(fmt.Sprintf("with change %d undone, %s", i+1, c.name), before[i])
		t.Logf("undo, %d left: the screen and the drawing are as they were before change %d, %s", steps, i+1, c.name)
		switch {
		case i > openAt+1:
			s.wantFile("flow.mdr", true)
		case i == openAt+1:
			// The other drawing as it was opened.
			s.wantFile("flow.mdr", false)
		case i > saveAt+1:
			// Back in the drawing that was open before, with the changes
			// to it that were given up when the other was opened.
			s.wantFile("walk.mdr", true)
		case i == saveAt+1:
			// Just what was saved.
			s.wantFile("walk.mdr", false)
		default:
			// Back past the save: the file holds a later drawing than
			// this one, so there is something to save.
			s.wantFile("walk.mdr", true)
		}
	}
	s.wantShapes(0)
	if blank := strings.TrimSpace(s.canvas()); blank != "" {
		t.Errorf("with everything undone, the canvas shows:\n%s", blank)
	}
	t.Logf("the screen with everything undone:\n%v", s.shot())
	s.play("u")
	s.wantStatus(" NORMAL ", "Nothing to undo")
	s.wantHistory(0, total)
	same("after one undo too many", before[0])

	// And all the way forward again.
	for i, c := range changes {
		if len(c.what) == 0 {
			continue
		}
		for _, what := range c.what {
			s.play("U")
			s.wantStatus(" NORMAL ", "Redid "+what+": u undoes it")
			steps++
		}
		s.wantHistory(steps, total-steps)
		same(fmt.Sprintf("with change %d redone, %s", i+1, c.name), after[i])
		t.Logf("redo, %d left: the screen and the drawing are as they were after change %d, %s", total-steps, i+1, c.name)
		switch {
		case i < saveAt-1:
			s.wantFile("walk.mdr", true)
		case i == saveAt-1:
			// What was saved again, so there is nothing to save.
			s.wantFile("walk.mdr", false)
		case i < openAt:
			s.wantFile("walk.mdr", true)
		case i == openAt:
			s.wantFile("flow.mdr", false)
		default:
			s.wantFile("flow.mdr", true)
		}
	}
	t.Logf("the screen with everything redone:\n%v", s.shot())
	s.play("U")
	s.wantStatus(" NORMAL ", "Nothing to redo")
	same("after one redo too many", after[len(after)-1])
	// Nothing on the way wrote to a file but the save.
	if files.writes != 1 || !strings.Contains(files.files["walk.mdr"], `style double label "api v2"`) || files.files["flow.mdr"] != flowFile {
		t.Errorf("%d drawings were written; walk.mdr holds:\n%s\nflow.mdr holds:\n%s", files.writes, files.files["walk.mdr"], files.files["flow.mdr"])
	}
}

// Deleting a box frees the ends of the lines attached to it. Undo brings
// the box back with every one of them on it as it was: the same box, the
// same side, the same cell, from outside or from inside, the same route
// and arrow heads. They are attached and not just lying there: when the
// box is moved they follow.
func TestUndoDeleteBringsTheBoxBackWithItsConnectors(t *testing.T) {
	s, api, db, line, _ := startScene(t)
	// A second connector, coming up to db from below with an arrow head,
	// a stub out of its top, and a divider across the inside of it.
	s.goTo(25, 9).play("l<Up*4><gt><Enter>")
	s.goTo(27, 1).play("l<Up><lt><Enter>").wantStatus(" NORMAL ", `Attached to box "db"`)
	s.goTo(20, 4).play("l<Right*10><Enter>")
	s.wantShapes(7)
	attached := 0
	for _, sh := range s.Editor.Doc().Shapes() {
		if l, ok := sh.(*diagram.Line); ok {
			for _, end := range l.Ends {
				if end.Attach.Box == db.ID() {
					attached++
				}
			}
		}
	}
	if attached != 5 {
		t.Fatalf("%d line ends are attached to db, want 5:\n%s", attached, s.drawing())
	}
	s.goTo(20, 1).play("s")
	before, drawing := s.shot(), s.drawing()

	s.play("d")
	s.wantStatus(" NORMAL  20,1 │ Deleted box \"db\": u undoes it")
	s.wantShapes(6)
	for _, sh := range s.Editor.Doc().Shapes() {
		if l, ok := sh.(*diagram.Line); ok && (l.Ends[0].Attach.Box == db.ID() || l.Ends[1].Attach.Box == db.ID()) {
			t.Errorf("line %v is still attached to the box that was deleted", l.Points)
		}
	}
	if line.Ends[0].Attach.Box != api.ID() {
		t.Errorf("the line came off api as well: %+v", line.Ends)
	}

	s.play("u")
	s.wantStatus(" NORMAL  20,1  1 selected │ Undid delete: U redoes it")
	if got := s.shot(); got != before {
		t.Errorf("after undo the screen is:\n%v\nwant:\n%v", got, before)
	}
	if got := s.drawing(); got != drawing {
		t.Errorf("after undo the drawing is:\n%s\nwant:\n%s", got, drawing)
	}
	back := s.Editor.Doc().Box(db.ID())
	if back == nil {
		t.Fatal("the box is not back under its ID")
	}
	s.wantSelected(back)
	s.wantCanvas(`
                           ▼
  ┌─────────┐       ┌────◆────┐
  │         │       │         │
  │   api   ├───────◆   db    ◆
  │         │       ├─────────┤
  └─────────┘       └────◆────┘
                         ▲
    notes                │
                         │
                         │`)

	// The box is selected again, as it was before it was deleted, so m
	// moves it, and its lines go with it.
	s.play("m<Right*6><Down*2><Enter>")
	for _, sh := range s.Editor.Doc().Shapes() {
		if l, ok := sh.(*diagram.Line); ok {
			if why := misattached(s.Editor.Doc(), l); why != "" {
				t.Errorf("after the move, line %v %s", l.Points, why)
			}
		}
	}
	s.play("<Esc>").wantCanvas(`
                           │
  ┌─────────┐              └─────┐
  │         │                    ▼
  │   api   ├──────┐      ┌─────────┐
  │         │      │      │         │
  └─────────┘      └──────┤   db    │
                          ├─────────┤
    notes                 └─────────┘
                               ▲
                         ──────┘`)

	// Redo deletes it again, and undo brings it back as it is now.
	moved := s.drawing()
	s.play("uuUUuU")
	if got := s.drawing(); got != moved {
		t.Errorf("after undo and redo of the move and the delete, the drawing is:\n%s\nwant:\n%s", got, moved)
	}
}

// Undo is not kept track of by counting changes against saves: whether
// there is something to save is whether the drawing differs from the file.
// So going back past a save leaves a drawing that is not the one in the
// file, and the star says so; going forward to it again takes the star
// away.
func TestUndoPastASaveLeavesSomethingToSave(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 100, 6).play("tone<Esc><Down>ttwo<Esc>")
	s.play("wab.mdr<Enter>").wantStatusLine(" NORMAL  0,1  ab.mdr │ Saved ab.mdr: 2 shapes")
	saved := files.files["ab.mdr"]
	s.play("<Down>tthree<Esc>").wantStatus(" NORMAL  0,2  ab.mdr* │ ")

	// Back to what was saved: nothing to save.
	s.play("u").wantStatusLine(" NORMAL  0,2  ab.mdr │ Undid new text: U redoes it")
	s.wantFile("ab.mdr", false)
	// Back past it: the file has a text that the drawing has not.
	s.play("u").wantStatusLine(" NORMAL  0,1  ab.mdr* │ Undid new text: U redoes it")
	s.wantFile("ab.mdr", true)
	s.wantCanvas("one")
	s.play("u").wantStatusLine(" NORMAL  0,0  ab.mdr* │ Undid new text: U redoes it")
	s.wantFile("ab.mdr", true)
	if files.files["ab.mdr"] != saved || files.writes != 1 {
		t.Errorf("undo wrote to the file, which holds:\n%s", files.files["ab.mdr"])
	}

	// So quitting asks, and opening another drawing asks.
	s.play("q").wantMode(editor.ConfirmQuit)
	s.play("n").wantMode(editor.Normal)
	s.play("o").wantMode(editor.ConfirmOpen)
	s.play("n")

	// Forward to the save again, and past it.
	s.play("U").wantFile("ab.mdr", true)
	s.play("U").wantStatusLine(" NORMAL  0,1  ab.mdr │ Redid new text: u undoes it")
	s.wantFile("ab.mdr", false)
	s.play("U").wantStatusLine(" NORMAL  0,2  ab.mdr* │ Redid new text: u undoes it")

	// A save while undone is a save of the drawing as it is then. What
	// redo goes on to differs from that, and can still be gone on to.
	s.play("uuw").wantStatusLine(" NORMAL  0,1  ab.mdr │ Saved ab.mdr: 1 shape")
	s.wantHistory(1, 2)
	if got := files.files["ab.mdr"]; !strings.Contains(got, `"one"`) || strings.Contains(got, `"two"`) {
		t.Errorf("saved while undone, the file holds:\n%s", got)
	}
	s.play("U").wantFile("ab.mdr", true)
	s.wantCanvas("one\ntwo")
	s.play("u").wantFile("ab.mdr", false)
	s.play("q")
	if !s.Done() {
		t.Error("with the drawing as it was saved, q did not quit")
	}
}

// Opening a drawing is a step like any other. Undo goes back to the
// drawing that was open before, in its file, with the changes that were
// not saved when the other was opened; redo goes to the one that was
// opened, in its file.
func TestUndoOpen(t *testing.T) {
	files := newShelf()
	files.files["flow.mdr"] = flowFile
	s := startOnShelf(t, files, 110, 16).play("<Right*3><Down>tfirst<Esc>wfirst.mdr<Enter><Down>tnot saved<Esc>")
	s.wantFile("first.mdr", true)
	first := s.shot()
	firstDrawing := s.drawing()

	s.play("oyflow.mdr<Enter>").wantStatusLine(" NORMAL  2,1  flow.mdr │ Opened flow.mdr: 6 shapes")
	s.wantHistory(3, 0)
	flow := s.shot()
	// The drawing that was opened is changed and saved under a name of its
	// own on the way.
	s.goTo(24, 8).play("sd").wantFile("flow.mdr", true)
	s.play("W<C-u>flow2.mdr<Enter>").wantFile("flow2.mdr", false)

	s.play("u").wantFile("flow2.mdr", true)
	s.play("u").wantStatusLine(" NORMAL  3,2  first.mdr* │ Undid opening flow.mdr: U redoes it")
	s.wantFile("first.mdr", true)
	if got := s.shot(); got != first {
		t.Errorf("after undoing the open the screen is:\n%v\nwant:\n%v", got, first)
	}
	if got := s.drawing(); got != firstDrawing {
		t.Errorf("after undoing the open the drawing is:\n%s\nwant:\n%s", got, firstDrawing)
	}
	// It is the drawing of first.mdr again: w saves there, with no name
	// asked for and no question about writing over it.
	s.play("w").wantStatusLine(" NORMAL  3,2  first.mdr │ Saved first.mdr: 2 shapes")
	if got := files.files["first.mdr"]; !strings.Contains(got, `"not saved"`) {
		t.Errorf("first.mdr holds:\n%s", got)
	}
	s.play("u").wantFile("first.mdr", true)
	s.play("U").wantFile("first.mdr", false)

	// Redo: the other drawing, in the file it was last saved in.
	s.play("U").wantStatusLine(" NORMAL  2,1  flow2.mdr* │ Redid opening flow.mdr: u undoes it")
	if got := s.shot(); got != flow {
		t.Errorf("after redoing the open the screen is:\n%v\nwant:\n%v", got, flow)
	}
	s.play("U").wantFile("flow2.mdr", false)
	s.wantHistory(4, 0)
	if files.files["flow.mdr"] != flowFile {
		t.Errorf("flow.mdr was changed:\n%s", files.files["flow.mdr"])
	}

	// A file that cannot be opened is no step, and neither is a name
	// that was given up.
	files.files["broken.mdr"] = flowFile[:len(flowFile)/2]
	s.play("obroken.mdr<Enter>").wantStatus(" ", "Cannot open broken.mdr")
	s.play("oflow.mdr<Esc>")
	s.wantHistory(4, 0)

	// Opening is a step even when the drawing opened looks the same as
	// the one that was open: it is in another file.
	files.files["empty.mdr"] = string(diagram.New(400, 200).Encode())
	e := startOnShelf(t, files, 80, 6).play("oempty.mdr<Enter>")
	e.wantFile("empty.mdr", false)
	e.wantHistory(1, 0)
	e.play("u").wantFile("", false)
	e.play("U").wantFile("empty.mdr", false)
}

// A drawing that undo goes back to may no longer be what its file holds:
// while another drawing was open, that one was saved over the file, or
// exported over it. Then the drawing has changes to save, and saving it
// there asks first, as writing over any file does that the drawing did not
// come from.
func TestUndoOpenToADrawingWhoseFileWasWrittenOver(t *testing.T) {
	files := newShelf()
	files.files["flow.mdr"] = flowFile
	s := startOnShelf(t, files, 110, 16).play("tfirst<Esc>wfirst.mdr<Enter>")
	s.play("Et<C-u>out.txt<Enter>").wantStatus(" NORMAL ", "Exported to out.txt")
	s.play("oflow.mdr<Enter>")
	// Saved over the file of the first drawing, and then over the file it
	// was exported to.
	s.play("W<C-u>first.mdr<Enter>").wantMode(editor.ConfirmOverwrite)
	s.play("y").wantFile("first.mdr", false)
	s.play("W<C-u>out.txt<Enter>y").wantFile("out.txt", false)
	if !strings.Contains(files.files["first.mdr"], "cache") || !strings.Contains(files.files["out.txt"], "cache") {
		t.Fatal("the drawing that was opened was not saved over both files")
	}

	s.play("u").wantStatusLine(" NORMAL  0,0  first.mdr* │ Undid opening flow.mdr: U redoes it")
	s.wantFile("first.mdr", true)
	s.wantCanvas("first")
	s.play("q").wantMode(editor.ConfirmQuit)
	s.play("n")
	s.play("w").wantMode(editor.ConfirmOverwrite)
	s.play("n").wantStatus(" NORMAL ", "Not saved")
	if !strings.Contains(files.files["first.mdr"], "cache") {
		t.Fatal("first.mdr was written over without a question")
	}
	// The export, which went to out.txt without a question before, asks
	// now that out.txt is a drawing.
	s.play("Et<Enter>").wantMode(editor.ConfirmOverwrite)
	s.play("n").wantStatus(" NORMAL ", "Not exported")
	// Said yes to, the save goes through and the drawing is in its file
	// again.
	s.play("wy").wantFile("first.mdr", false)
	if got := files.files["first.mdr"]; !strings.Contains(got, `"first"`) || strings.Contains(got, "cache") {
		t.Errorf("first.mdr holds:\n%s", got)
	}

	// The same goes for a drawing that redo goes on to. The one that was
	// opened is in out.txt now. This one is saved there, and redo then
	// leads to a drawing that its file does not hold.
	s.play("W<C-u>out.txt<Enter>y").wantFile("out.txt", false)
	s.wantHistory(1, 1)
	s.play("U").wantStatusLine(" NORMAL  2,1  out.txt* │ Redid opening flow.mdr: u undoes it")
	s.wantFile("out.txt", true)
	s.play("w").wantMode(editor.ConfirmOverwrite)
	s.play("y").wantFile("out.txt", false)
	if !strings.Contains(files.files["out.txt"], "cache") {
		t.Errorf("out.txt holds:\n%s", files.files["out.txt"])
	}
}

// What is one step for undo, and what is none.
func TestUndoSteps(t *testing.T) {
	s, _, _, _, _ := startScene(t)
	// The scene is two boxes with a label each, a line and a text.
	s.wantHistory(6, 0)
	drawing := s.drawing()

	// Moving about, selecting, copying, and changes that are taken back
	// or come to nothing are no steps.
	for _, keys := range []string{
		"<Right*3><Up>", "s", "a", "<Esc>", "v<Up*8><Left*10><Enter><Esc>",
		"sc<Esc>",                         // copy
		"sm<Right*5><Esc><Esc>",           // a move put back
		"sm<Right*5><Left*5><Enter><Esc>", // a move there and back
		"sr<Down*2><Esc><Esc>",            // a resize put back
		"b<Right*3><Down*2><Esc>",         // a box given up
		"l<Right*3><Esc>",                 // a line given up
		"t<Esc>", "t   <Esc>",             // a text with nothing in it
		"<Up*3>exyz<C-c>",  // a label put back
		"e<Esc>",           // a label left as it is
		"exy<BS><BS><Esc>", // a label typed back to what it was
		"1",                // the style the box has
		"u", "U", "<C-z>", "<C-y>", "<C-r>",
	} {
		s.play(keys)
		s.wantMode(editor.Normal)
		if u, r := s.Editor.History(); u != 6 && !strings.ContainsAny(keys, "uUzyr") {
			t.Fatalf("after %q there are %d changes to undo and %d to redo, want 6 and 0", keys, u, r)
		}
	}
	s.play("<Esc>")
	s.wantHistory(6, 0)
	if got := s.drawing(); got != drawing {
		t.Fatalf("the drawing is:\n%s\nwant:\n%s", got, drawing)
	}

	// A box and its label are two steps, so that the label can be taken
	// back without the box.
	s.goTo(40, 1).play("b<Right*8><Down*2><Enter>new<Esc>")
	s.wantHistory(8, 0)
	s.play("u").wantStatus(" NORMAL  48,3 │ Undid label edit: U redoes it")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐         ┌───────┐
  │         │       │         │         │       │
  │   api   ├───────┤   db    │         └───────┘
  │         │       │         │
  └─────────┘       └─────────┘

    notes`)
	s.play("u").wantStatus(" NORMAL  40,1 │ Undid new box: U redoes it")
	s.wantShapes(4)
	s.play("U").wantStatus(" NORMAL  48,3 │ Redid new box: u undoes it")
	s.play("U").wantStatus(" NORMAL  48,3 │ Redid label edit: u undoes it")
	s.play("U").wantStatus(" NORMAL  48,3 │ Nothing to redo")
	// A box whose label is given up with Ctrl+C is the box alone.
	s.play("uu").goTo(40, 1).play("b<Right*8><Down*2><Enter>new<C-c>")
	s.wantHistory(7, 0)

	// A change made after an undo is where the drawing goes on from: what
	// was undone cannot be redone any more.
	s.play("uuu").wantHistory(4, 3)
	s.goTo(2, 1).play("3").wantStatus(" NORMAL ", "Rounded")
	s.wantHistory(5, 0)
	s.play("U").wantStatus(" NORMAL ", "Nothing to redo")
	s.wantHistory(5, 0)

	// The other keys for it: Ctrl+Z, and Ctrl+Y or Ctrl+R.
	s.play("<C-z>").wantStatus(" NORMAL ", "Undid style change: U redoes it")
	s.play("<C-y>").wantStatus(" NORMAL ", "Redid style change: u undoes it")
	s.play("<C-z><C-r>").wantStatus(" NORMAL ", "Redid style change: u undoes it")
	s.wantHistory(5, 0)

	// The keys are commands in Normal mode only. In a text u is a letter,
	// and while something is being moved or placed it does nothing.
	s.play("<Esc>").goTo(40, 9).play("tuU<C-z><Esc>")
	s.wantHistory(6, 0)
	s.wantStatus(" NORMAL  40,9 │ ")
	s.play("sm<Right*2>u<C-z>U").wantMode(editor.Move)
	s.wantHistory(6, 0)
	s.play("<Enter>").wantHistory(7, 0)
	s.wantCanvas(`

  ╭─────────╮       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤         │
  │         │       │         │
  ╰─────────╯       └─────────┘



                                         ◆uU◆`)
}

// Undo puts the cursor, the view and the selection back where they were
// when the change was made, so that what it changes is in sight, however
// far away the cursor has gone since.
func TestUndoShowsWhereTheChangeWas(t *testing.T) {
	s := start(t, 60, 12)
	s.goTo(300, 150).play("b<Right*8><Down*3><Enter>far<Esc>s")
	s.goTo(304, 151).play("m<Right*10><Down*4><Enter>")
	moved, view := s.shot(), s.Editor.View()
	s.play("<Esc>").goTo(0, 0)
	if s.Editor.View() == view {
		t.Fatal("the view did not scroll away")
	}
	home := s.shot()

	// Redo of nothing, then undo: the box is back where it was drawn,
	// selected as it was, the cursor on it where the move began.
	s.play("u").wantStatus(" NORMAL  304,151  1 selected │ Undid move")
	if c := s.Editor.Cursor(); c != (diagram.Point{X: 304, Y: 151}) {
		t.Errorf("the cursor is at %v, want 304,151", c)
	}
	if len(s.Editor.Selected()) != 1 {
		t.Errorf("%d shapes are selected, want the box", len(s.Editor.Selected()))
	}
	if !strings.Contains(s.canvas(), "far") || !strings.Contains(s.canvas(), "◆") {
		t.Errorf("the box is not in sight, selected:\n%s", s.canvas())
	}
	// Redo: as it was when the move was finished.
	s.play("U").wantStatus(" NORMAL  314,155  1 selected │ Redid move")
	if got := s.shot(); got != moved {
		t.Errorf("after redo the screen is:\n%v\nwant:\n%v", got, moved)
	}
	if s.Editor.View() != view {
		t.Errorf("after redo the view is at %v, want %v", s.Editor.View(), view)
	}

	// On a screen of another size the place is still in sight.
	s.play("<Esc>").goTo(0, 0)
	if got := s.shot(); got != home {
		t.Errorf("back at the corner the screen is:\n%v\nwant:\n%v", got, home)
	}
	s.play("<Resize 30x8>u")
	if !strings.Contains(s.canvas(), "far") {
		t.Errorf("on a smaller screen the box is not in sight:\n%s", s.canvas())
	}
	s.play("<Resize 60x12>")
}

// Only so many changes are kept. When there are more, the oldest are
// forgotten, and undo says so when it gets there.
func TestUndoKeepsTheLastChanges(t *testing.T) {
	defer editor.SetMaxHistory(5)()
	s := start(t, 60, 12)
	for i := 0; i < 8; i++ {
		s.goTo(0, i).play(fmt.Sprintf("t%d<Esc>", i))
	}
	s.wantHistory(5, 0)
	s.play("uuuuu").wantStatus(" NORMAL  0,3 │ Undid new text: U redoes it")
	s.wantHistory(0, 5)
	s.wantCanvas("0\n1\n2")
	s.play("u").wantStatus(" NORMAL ", "Nothing more to undo: older changes are not kept")
	s.wantCanvas("0\n1\n2")
	s.play("UUUUU").wantCanvas("0\n1\n2\n3\n4\n5\n6\n7")
	s.wantHistory(5, 0)

	// A drawing of very many shapes keeps fewer, since every step has a
	// list of them all.
	for _, tt := range []struct{ shapes, want int }{{0, 5}, {4000, 5}, {8000, 5}, {1000000, 5}} {
		if got := editor.HistoryLimit(tt.shapes); got != tt.want {
			t.Errorf("with 5 changes kept, a drawing of %d shapes keeps %d, want %d", tt.shapes, got, tt.want)
		}
	}
	editor.SetMaxHistory(1000)
	for _, tt := range []struct{ shapes, want int }{{60, 1000}, {4000, 1000}, {8000, 500}, {40000, 100}, {1000000, 20}} {
		if got := editor.HistoryLimit(tt.shapes); got != tt.want {
			t.Errorf("a drawing of %d shapes keeps %d changes, want %d", tt.shapes, got, tt.want)
		}
	}
}

// Shapes get the IDs they would have got if what was undone had never been
// done, so the file of a drawing does not show that something was drawn
// and taken back.
func TestUndoGivesTheIDsBack(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 60, 10)
	s.play("b<Right*5><Down*2><Enter>gone<Esc>" + "<Right*3>tgone too<Esc>" + "uuu")
	s.wantShapes(0)
	s.goTo(0, 0).play("tkept<Esc>wkept.mdr<Enter>")
	if got, want := files.files["kept.mdr"], "minidraw 1\ncanvas 400x200\n\ntext 1 at 0,0 \"kept\"\nend\n"; got != want {
		t.Errorf("the file holds:\n%s\nwant:\n%s", got, want)
	}
}
