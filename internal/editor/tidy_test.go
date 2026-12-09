package editor_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/seeds"
)

// row is four boxes of different sizes in a ragged row, with a connector
// from each to the next, and it returns them in drawing order: the boxes
// web (1), api (2), queue (3) and db (4), then the lines from web to api
// (5), from api to queue (6) and from queue to db (7). Nothing is
// selected, and the cursor is left at 50,4.
//
//	                               ┌───────┐
//	┌───────┐                      │       │
//	│  web  │    ┌─────────┐       │ queue │        ┌──────┐
//	│       ├───►│         ├──────►│       ├───────►│  db  │
//	└───────┘    │   api   │       └───────┘        │      │
//	             │         │                        └──────┘
//	             └─────────┘
func startRow(t *testing.T) (s *session, shapes []diagram.Shape) {
	t.Helper()
	s = start(t, 80, 16)
	s.goTo(2, 2).play("b<Right*8><Down*3><Enter>web<Esc>")
	s.goTo(15, 3).play("b<Right*10><Down*4><Enter>api<Esc>")
	s.goTo(33, 1).play("b<Right*8><Down*4><Enter>queue<Esc>")
	s.goTo(50, 3).play("b<Right*7><Down*3><Enter>db<Esc>")
	s.goTo(10, 4).play("l<gt><Right*5><Enter>")
	s.goTo(25, 4).play("l<gt><Right*8><Enter>")
	s.goTo(41, 4).play("l<gt><Right*9><Enter>").wantStatus(" NORMAL  50,4 │ Attached to box \"queue\" and box \"db\"")
	shapes = s.Editor.Doc().Shapes()
	if len(shapes) != 7 {
		t.Fatalf("the row has %d shapes, want 7", len(shapes))
	}
	return s, shapes
}

// boxes says where the boxes of the drawing are, in drawing order: the
// column and row of the top left corner of each, and its width and height.
func (s *session) boxes() string {
	out := ""
	for _, b := range s.Editor.Doc().Boxes() {
		if out != "" {
			out += "  "
		}
		out += fmt.Sprintf("%d,%d %dx%d", b.Rect.X, b.Rect.Y, b.Rect.W, b.Rect.H)
	}
	return out
}

// The run: a ragged row of boxes with connectors between them is aligned
// at the top, spread evenly across, made one size, and spread again,
// since boxes that grow change the gaps. Each of the four is one change.
// Then all of it is undone and redone: after each undo the screen and the
// drawing are what they were before that change, and after each redo what
// they were after it, and the connectors are on their boxes all the way.
//
// Run it with -v to see the screens.
func TestMessyRowTidiedAndUndone(t *testing.T) {
	s, _ := startRow(t)
	type moment struct {
		shot                 shot
		drawing, attachments string
	}
	now := func() moment { return moment{s.shot(), s.drawing(), s.attachments()} }
	same := func(when string, want moment) {
		t.Helper()
		got := now()
		if got.shot != want.shot {
			t.Fatalf("%s, the screen is:\n%v\nwant:\n%v", when, got.shot, want.shot)
		}
		if got.drawing != want.drawing {
			t.Fatalf("%s, the drawing is:\n%s\nwant:\n%s", when, got.drawing, want.drawing)
		}
		if got.attachments != want.attachments {
			t.Fatalf("%s, the lines are:\n%s\nwant:\n%s", when, got.attachments, want.attachments)
		}
	}
	// An area round all of it selects the four boxes and the three lines.
	s.goTo(0, 0).play("v").goTo(60, 9).play("<Enter>")
	s.wantStatus(" NORMAL  60,9  7 selected │ ")
	t.Logf("the row as it was drawn, all of it selected:\n%v", s.shot())
	start, _ := s.Editor.History()

	// boxes is where the four boxes are after each change, as column,
	// row, width and height.
	changes := []struct{ name, keys, what, says, boxes string }{
		// One top row. The gaps are still 4, 7 and 8.
		{"align the tops", "Tt", "align top", "Aligned 4 shapes at the top",
			"2,1 9x4  15,1 11x5  33,1 9x5  50,1 8x4"},
		// The 19 cells between them are shared out: 6, 7 and 6.
		{"spread evenly across", "Ta", "spread across", "Spread 4 shapes evenly across",
			"2,1 9x4  17,1 11x5  35,1 9x5  50,1 8x4"},
		// The size of the largest, each from its top left corner, which
		// leaves gaps of 4, 7 and 4.
		{"make them one size", "Ts", "same size", "Made 4 shapes the same size",
			"2,1 11x5  17,1 11x5  35,1 11x5  50,1 11x5"},
		// 5, 5 and 5.
		{"spread again, now that they are one size", "Ta", "spread across", "Spread 4 shapes evenly across",
			"2,1 11x5  18,1 11x5  34,1 11x5  50,1 11x5"},
	}
	if got, want := s.boxes(), "2,2 9x4  15,3 11x5  33,1 9x5  50,3 8x4"; got != want {
		t.Fatalf("at the start the boxes are at %s, want %s", got, want)
	}
	var before, after []moment
	for i, c := range changes {
		before = append(before, now())
		s.play(c.keys).wantStatus(" NORMAL  60,9  7 selected │ " + c.says)
		after = append(after, now())
		// Each is one change for undo, however many shapes it moved.
		s.wantHistory(start+i+1, 0)
		if got := s.boxes(); got != c.boxes {
			t.Errorf("after change %d, %s, the boxes are at %s, want %s", i+1, c.name, got, c.boxes)
		}
		t.Logf("change %d, %s (%s):\n%v", i+1, c.name, c.keys, after[i].shot)
	}
	s.wantCanvas(`

  ┌────◆────┐     ┌────◆────┐     ┌────◆────┐     ┌────◆────┐
  │         ├──◆─►│         │     │         ├──◆─►│         │
  ◆   web   ◆     ◆   api   ◆──◆─►◆  queue  ◆     ◆   db    ◆
  │         │     │         │     │         │     │         │
  └────◆────┘     └────◆────┘     └────◆────┘     └────◆────┘`)

	// Back.
	for i := len(changes) - 1; i >= 0; i-- {
		s.play("u").wantStatus(" NORMAL ", "Undid "+changes[i].what+": U redoes it")
		same(fmt.Sprintf("with change %d undone, %s", i+1, changes[i].name), before[i])
		t.Logf("undo of change %d: the screen and the drawing are as they were before it:\n%v", i+1, s.shot())
	}
	s.wantHistory(start, len(changes))
	s.wantCanvas(`

                                 ┌───◆───┐
  ┌───◆───┐                      │       │
  ◆  web  ◆    ┌────◆────┐       ◆ queue ◆        ┌──◆───┐
  │       ├─◆─►│         ├───◆──►│       ├───◆───►◆  db  ◆
  └───◆───┘    ◆   api   ◆       └───◆───┘        │      │
               │         │                        └──◆───┘
               └────◆────┘`)

	// And forward.
	for i, c := range changes {
		s.play("U").wantStatus(" NORMAL ", "Redid "+c.what+": u undoes it")
		same(fmt.Sprintf("with change %d redone, %s", i+1, c.name), after[i])
		t.Logf("redo of change %d: the screen and the drawing are as they were after it", i+1)
	}
	s.wantHistory(start+len(changes), 0)
}

// T asks how to tidy what is selected, and the next key says how: each of
// the eleven ways is one change, which undo takes back by itself.
func TestTidyKeys(t *testing.T) {
	s, _ := startRow(t)
	s.goTo(0, 0).play("v").goTo(60, 9).play("<Enter>")
	steps, _ := s.Editor.History()
	whole := s.drawing()
	const first = "2,2 9x4  15,3 11x5  33,1 9x5  50,3 8x4"
	for _, c := range []struct{ key, what, says, boxes string }{
		{"l", "align left", "Aligned 4 shapes on the left", "2,2 9x4  2,3 11x5  2,1 9x5  2,3 8x4"},
		{"r", "align right", "Aligned 4 shapes on the right", "49,2 9x4  47,3 11x5  49,1 9x5  50,3 8x4"},
		{"t", "align top", "Aligned 4 shapes at the top", "2,1 9x4  15,1 11x5  33,1 9x5  50,1 8x4"},
		{"b", "align bottom", "Aligned 4 shapes at the bottom", "2,4 9x4  15,3 11x5  33,3 9x5  50,4 8x4"},
		{"c", "align centres", "Centred 4 shapes on one column", "25,2 9x4  24,3 11x5  25,1 9x5  25,3 8x4"},
		{"m", "align middles", "Centred 4 shapes on one row", "2,2 9x4  15,2 11x5  33,2 9x5  50,2 8x4"},
		{"a", "spread across", "Spread 4 shapes evenly across", "2,2 9x4  17,3 11x5  35,1 9x5  50,3 8x4"},
		{"w", "same width", "Made 4 shapes the same width", "2,2 11x4  15,3 11x5  33,1 11x5  50,3 11x4"},
		{"h", "same height", "Made 4 shapes the same height", "2,2 9x5  15,3 11x5  33,1 9x5  50,3 8x5"},
		{"s", "same size", "Made 4 shapes the same size", "2,2 11x5  15,3 11x5  33,1 11x5  50,3 11x5"},
	} {
		s.play("T").wantMode(editor.Tidy)
		if undo, _ := s.Editor.History(); undo != steps {
			t.Errorf("T by itself is a change: %d to undo, want %d", undo, steps)
		}
		s.play(c.key).wantMode(editor.Normal)
		s.wantStatus(" ", c.says)
		if got := s.boxes(); got != c.boxes {
			t.Errorf("T%s: the boxes are at %s, want %s\n%v", c.key, got, c.boxes, s.shot())
		}
		s.attachments() // every line is on its boxes
		s.wantHistory(steps+1, 0)
		// The same again finds nothing to do, and is no change.
		s.play("T"+c.key).wantStatus(" NORMAL  60,9  7 selected │ ", "already")
		s.wantHistory(steps+1, 0)
		s.play("u").wantStatus(" NORMAL  60,9  7 selected │ Undid " + c.what + ": U redoes it")
		if got := s.drawing(); got != whole {
			t.Fatalf("T%s undone, the drawing is:\n%s\nwant:\n%s", c.key, got, whole)
		}
		s.wantHistory(steps, 1)
	}
	if got := s.boxes(); got != first {
		t.Errorf("the boxes are at %s, want %s", got, first)
	}

	// Down, the four happen to be evenly spread as they are: from the top
	// each starts a row below the one before.
	s.play("Td").wantStatus(" NORMAL  60,9  7 selected │ They are evenly spread down already")
	s.play("<Esc>").goTo(52, 4).play("sm<Down*6><Enter>").goTo(0, 0).play("v").goTo(60, 15).play("<Enter>")
	s.play("Td").wantStatus(" NORMAL  60,15  7 selected │ Spread 4 shapes evenly down")
	if got, want := s.boxes(), "2,4 9x4  15,6 11x5  33,1 9x5  50,9 8x4"; got != want {
		t.Errorf("Td: the boxes are at %s, want %s\n%v", got, want, s.shot())
	}
	s.play("u").wantStatus(" NORMAL ", "Undid spread down: U redoes it")
	s.play("u<Esc>")
	if got := s.drawing(); got != whole {
		t.Fatalf("with all of it undone, the drawing is:\n%s\nwant:\n%s", got, whole)
	}
	steps, _ = s.Editor.History()

	// Esc leaves Tidy mode, and so does any key that is not one of its
	// own, without doing what it does elsewhere.
	s.goTo(0, 0).play("v").goTo(60, 9).play("<Enter>")
	s.play("T").wantStatus(" TIDY  60,9  7 selected │ l r t b c m align  a d spread  w h s size  Esc cancel")
	s.play("<Esc>").wantMode(editor.Normal)
	s.wantStatus(" NORMAL  60,9  7 selected │ ")
	for _, key := range []string{"x", "<Enter>", "u", "T", "<C-c>", "<Down>", "L"} {
		s.play("T" + key).wantMode(editor.Normal)
		if got := s.drawing(); got != whole || len(s.Editor.Selected()) != 7 || s.Editor.Cursor() != (diagram.Point{X: 60, Y: 9}) {
			t.Fatalf("T and then %s changed something:\n%v", key, s.shot())
		}
	}
	if undo, _ := s.Editor.History(); undo != steps {
		t.Errorf("%d changes to undo, want %d", undo, steps)
	}

	// There has to be enough to tidy.
	s.play("<Esc>T").wantStatus(" NORMAL ", "Nothing selected: select the shapes to tidy with s and a, or with v")
	s.goTo(4, 3).play("sT").wantStatus(" NORMAL ", "Tidying needs two or more shapes: a adds the shape under the cursor")
	s.play("<Esc>").goTo(12, 4).play("s").goTo(28, 4).play("aT")
	s.wantStatus(" NORMAL ", "Lines attached to boxes follow their boxes: select the boxes to tidy")
	s.goTo(4, 3).play("aT").wantStatus(" NORMAL ", "Tidying needs two or more shapes: a adds the shape under the cursor")
	s.wantMode(editor.Normal)
	s.goTo(18, 5).play("aT").wantMode(editor.Tidy)
	s.play("a").wantStatus(" ", "Spreading needs three or more shapes: the two at the ends stay where they are")
	// Sizes are for boxes and groups.
	s.play("<Esc>").goTo(4, 10).play("tnote<Esc>").goTo(4, 10).play("s").goTo(4, 3).play("a")
	s.play("Tw").wantStatus(" NORMAL ", "Only boxes and groups have a size to set: select two or more of them")
	s.play("Tl").wantStatus(" NORMAL  4,3  2 selected │ Aligned 2 shapes on the left")
	s.wantHistory(steps+2, 0)
	s.wantMode(editor.Normal)
}

// A group is tidied as one shape: it is put in line by the area that all
// of it takes up, it moves whole, and it is resized whole.
func TestTidyTakesAGroupAsOneShape(t *testing.T) {
	s, sh := startRow(t)
	web, api := sh[0].(*diagram.Box), sh[1].(*diagram.Box)
	s.goTo(4, 3).play("s").goTo(18, 5).play("a").goTo(12, 4).play("ag<Esc>")
	s.wantGroups("group 8 of 1 2 5")
	s.goTo(0, 0).play("v").goTo(60, 9).play("<Enter>").wantStatus(" NORMAL  60,9  7 selected │ ")
	steps, _ := s.Editor.History()
	var before []string
	for i, c := range []struct{ keys, says, boxes string }{
		// The group is the two boxes on the left, from 2,2 to 25,7. It
		// goes up a row, as it is.
		{"Tt", "Aligned 3 shapes and groups at the top", "2,1 9x4  15,2 11x5  33,1 9x5  50,1 8x4"},
		// 15 cells between three: 8 and 7.
		{"Ta", "Spread 3 shapes and groups evenly across", "2,1 9x4  15,2 11x5  34,1 9x5  50,1 8x4"},
		// As tall as the group, which is 6 rows.
		{"Th", "Made 3 shapes and groups the same height", "2,1 9x4  15,2 11x5  34,1 9x6  50,1 8x6"},
		// As wide as the widest, which is the box on the right now: the
		// group grows as one, each of its boxes in proportion.
		{"Tr", "Aligned 3 shapes and groups on the right", "34,1 9x4  47,2 11x5  49,1 9x6  50,1 8x6"},
	} {
		before = append(before, s.drawing())
		s.play(c.keys).wantStatus(" ", c.says)
		if got := s.boxes(); got != c.boxes {
			t.Errorf("%s: the boxes are at %s, want %s\n%v", c.keys, got, c.boxes, s.shot())
		}
		if dx, dy := api.Rect.X-web.Rect.X, api.Rect.Y-web.Rect.Y; dx != 13 || dy != 1 {
			t.Errorf("%s: api is %d,%d from web, want 13,1 as it was", c.keys, dx, dy)
		}
		s.attachments()
		s.wantHistory(steps+i+1, 0)
		s.wantGroups("group 8 of 1 2 5")
	}
	for i := len(before) - 1; i >= 0; i-- {
		s.play("u")
		if got := s.drawing(); got != before[i] {
			t.Fatalf("with change %d undone the drawing is:\n%s\nwant:\n%s", i+1, got, before[i])
		}
		s.wantGroups("group 8 of 1 2 5")
	}

	// Made one size with a box that is larger, the group grows as one:
	// each of its boxes in proportion, the line between them still on
	// both.
	s.play("<Esc>").goTo(56, 6).play("sr<Right*10><Down*3><Enter><Esc>").goTo(4, 3).play("s").goTo(56, 9).play("a")
	s.play("Ts").wantStatus(" NORMAL  56,9  4 selected │ Made 2 shapes and groups the same size")
	s.play("<Esc>").wantCanvas(`

                                 ┌───────┐
  ┌───────┐                      │       │
  │       │    ┌─────────┐       │ queue │        ┌──────────────────────┐
  │  web  ├───►│         ├──────►│       ├───────►│                      │
  │       │    │   api   │       └───────┘        │                      │
  └───────┘    │         │                        │          db          │
               │         │                        │                      │
               └─────────┘                        │                      │
                                                  └──────────────────────┘`)
	if got, want := s.boxes(), "2,2 9x5  15,3 11x6  33,1 9x5  50,3 24x7"; got != want {
		t.Errorf("Ts: the boxes are at %s, want %s", got, want)
	}
	s.attachments()
	s.wantGroups("group 8 of 1 2 5")
	s.play("u")
	if got := s.boxes(); got != "2,2 9x4  15,3 11x5  33,1 9x5  50,3 18x7" {
		t.Errorf("with that undone the boxes are at %s", got)
	}
}

// What is locked cannot be selected, so it is not tidied: it stays where
// it is and the others are put in line with each other, not with it. The
// lines from it to the others follow them.
func TestTidyLeavesLockedShapesWhereTheyAre(t *testing.T) {
	s, sh := startRow(t)
	queue := sh[2].(*diagram.Box)
	s.goTo(36, 3).play("sk").wantStatus(" NORMAL  36,3 │ Locked box \"queue\": K with the cursor on it unlocks it")
	steps, _ := s.Editor.History()
	// The area takes everything in it but the locked box.
	s.goTo(0, 0).play("v").goTo(60, 9).play("<Enter>").wantStatus(" NORMAL  60,9  6 selected │ ")
	whole := s.drawing()
	for _, c := range []struct{ keys, says, boxes string }{
		{"Tt", "Aligned 3 shapes at the top", "2,2 9x4  15,2 11x5  33,1 9x5  50,2 8x4"},
		{"Tb", "Aligned 3 shapes at the bottom", "2,4 9x4  15,3 11x5  33,1 9x5  50,4 8x4"},
		{"Tr", "Aligned 3 shapes on the right", "49,2 9x4  47,3 11x5  33,1 9x5  50,3 8x4"},
		// Evenly between the first and the last, wherever the locked
		// box is: here it comes to lie on it.
		{"Ta", "Spread 3 shapes evenly across", "2,2 9x4  25,3 11x5  33,1 9x5  50,3 8x4"},
		{"Ts", "Made 3 shapes the same size", "2,2 11x5  15,3 11x5  33,1 9x5  50,3 11x5"},
	} {
		s.play(c.keys).wantStatus(" ", c.says)
		if got := s.boxes(); got != c.boxes {
			t.Errorf("%s: the boxes are at %s, want %s\n%v", c.keys, got, c.boxes, s.shot())
		}
		if queue.Rect != (diagram.Rect{X: 33, Y: 1, W: 9, H: 5}) || !queue.Locked() {
			t.Errorf("%s: the locked box is at %+v", c.keys, queue.Rect)
		}
		s.attachments()
		s.wantHistory(steps+1, 0)
		s.play("u")
		if got := s.drawing(); got != whole {
			t.Fatalf("%s undone, the drawing is:\n%s\nwant:\n%s", c.keys, got, whole)
		}
	}
	// The lines to the locked box follow the boxes that moved, and are
	// still straight: the box is a row higher, and its sides have rows in
	// common with theirs.
	s.play("Tt<Esc>").wantCanvas(`

                                 ┌───────┐
  ┌───────┐    ┌─────────┐       │       │        ┌──────┐
  │  web  ├───►│         ├──────►│ queue ├───────►│  db  │
  │       │    │   api   │       │       │        │      │
  └───────┘    │         │       └───────┘        └──────┘
               └─────────┘`)
}

// A box that is tidied onto the end of a line takes that line, as a box
// that is moved there does.
func TestTidyAttachesTheLineABoxComesToLieOn(t *testing.T) {
	s := start(t, 80, 12)
	s.goTo(2, 2).play("b<Right*6><Down*2><Enter>p<Esc>")
	s.goTo(20, 5).play("b<Right*6><Down*2><Enter>q<Esc>")
	s.goTo(14, 3).play("l<Right*6><Enter>").wantStatus(" NORMAL  20,3 │ b box")
	sh := s.Editor.Doc().Shapes()
	q, line := sh[1], sh[2].(*diagram.Line)
	s.goTo(2, 2).play("s").goTo(20, 5).play("aTt").wantStatus(" NORMAL  20,5  2 selected │ Aligned 2 shapes at the top")
	s.play("<Esc>").wantCanvas(`


  ┌─────┐           ┌─────┐
  │  p  │     ──────┤  q  │
  └─────┘           └─────┘`)
	if line.Ends[1].Attach.Box != q.ID() || line.Ends[0].Attach.Box != 0 {
		t.Errorf("the line is attached to %d and %d, want its end on q", line.Ends[0].Attach.Box, line.Ends[1].Attach.Box)
	}
	// It is part of the same change.
	s.play("u")
	if line.Ends[1].Attach.Box != 0 {
		t.Errorf("with the change undone the line is still attached to %d", line.Ends[1].Attach.Box)
	}
}

// In Tidy mode the status line says what the keys are, in fewer words
// the narrower the screen.
func TestTidyReminders(t *testing.T) {
	s := start(t, 80, 6)
	s.goTo(2, 1).play("b<Right*4><Down*2><Enter><Esc>")
	s.goTo(10, 1).play("b<Right*4><Down*2><Enter><Esc>")
	s.goTo(2, 1).play("s").goTo(14, 3).play("aT")
	s.wantMode(editor.Tidy)
	for _, c := range []struct {
		width int
		want  string
	}{
		{161, " TIDY  14,3  2 selected │ align: l left  r right  t top  b bottom  c centres  m middles   spread: a across  d down   same: w width  h height  s size   Esc cancel"},
		{160, " TIDY  14,3  2 selected │ l left  r right  t top  b bottom  c centre  m middle  a across  d down  w width  h height  s size  Esc cancel"},
		{135, " TIDY  14,3  2 selected │ l left  r right  t top  b bottom  c centre  m middle  a across  d down  w width  h height  s size  Esc cancel"},
		{134, " TIDY  14,3  2 selected │ l r t b c m align  a d spread  w h s size  Esc cancel"},
		{79, " TIDY  14,3  2 selected │ l r t b c m align  a d spread  w h s size  Esc cancel"},
		{78, " TIDY  14,3  2 selected │ l r t b c m align  a d spread  w h s size"},
		{67, " TIDY  14,3  2 selected │ l r t b c m align  a d spread  w h s size"},
		{66, " TIDY  14,3  2 selected │ l r t b c m  a d  w h s  Esc cancel"},
		{61, " TIDY  14,3  2 selected │ l r t b c m  a d  w h s  Esc cancel"},
		{60, " TIDY  14,3  2 selected │ l r t b c m a d w h s"},
		{47, " TIDY  14,3  2 selected │ l r t b c m a d w h s"},
		{46, " TIDY  14,3  2 selected │ Esc cancel"},
		{36, " TIDY  14,3  2 selected │ Esc cancel"},
		{35, " TIDY  14,3  2 selected"},
	} {
		s.play(fmt.Sprintf("<Resize %dx6>", c.width))
		if got := s.Term.Screen().Row(5); got != c.want {
			t.Errorf("at width %d the status line is %q, want %q", c.width, got, c.want)
		}
	}
	// With something selected, the fullest reminder of Normal mode has T.
	s.play("<Resize 196x6><Esc>").wantStatus(" NORMAL  14,3  2 selected │ ", "k lock  T tidy  1-5 style")
	s.play("<Resize 195x6>").wantStatus(" NORMAL  14,3  2 selected │ ", "k lock  1-5 style")
}

// Random keys in a drawing with connectors, most of them the keys that
// select, group, lock and tidy, with undo and redo among them. At every
// step every shape is on the canvas, every line is on its boxes, the
// groups are groups, what is locked is as it was, tidying leaves the
// selection and the cursor alone and is one change or none, and the
// drawing is the one that the history has for the place it is at.
//
// Every round begins with a group of two things chosen at random, and
// another is made now and then when there is none, so that there are
// groups to tidy on every seed; and half the time the way of tidying is
// the one that has changed the fewest drawings so far, so that every way
// gets its share.
func TestRandomKeysWithTidying(t *testing.T) { seeds.Each(t, 11, randomKeysWithTidying) }

func randomKeysWithTidying(t *testing.T, rng *rand.Rand) {
	keys := []string{
		"<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>",
		"<S-Up>", "<S-Down>", "<S-Left>", "<S-Right>",
		"s", "a", "a", "a", "a", "v", "v", "<Enter>", "<Enter>", "<Esc>",
		"T", "T", "T", "T", "g", "G", "k", "K", "K", "K",
		"m", "r", "p", "+", "d", "u", "u", "U", "<Tab>",
	}
	// An area round the whole canvas, so that there is often enough
	// selected to tidy, and a new box, so that there is enough to select:
	// of a size of its own, so that there are sizes to make the same.
	const (
		everything = "<S-Left*7><S-Up*6>v<S-Right*7><S-Down*6><Enter>"
		box        = "<Esc>b<Right*%d><Down*%d><Enter><Esc>"
	)
	ways := []string{"l", "r", "t", "b", "c", "m", "a", "d", "w", "h", "s"}
	const rounds = 24
	tidied, built, grouped, locked, undone := map[string]int{}, 0, 0, 0, 0
	for round := 0; round < rounds; round++ {
		doc, err := diagram.Decode([]byte(strings.Replace(flowFile, "canvas 400x200", "canvas 56x22", 1)))
		if err != nil {
			t.Fatal(err)
		}
		s := startEditor(t, editor.New(doc, 60, 24))
		var script strings.Builder
		history := []string{s.drawing()}
		for i := 0; i < 500; i++ {
			k := keys[rng.Intn(len(keys))]
			mode := s.Editor.Mode()
			grouping := false
			switch {
			case mode == editor.Normal && !anyGrouped(doc) && (i == 0 || rng.Intn(20) == 0):
				// A group of two things, or there would seldom be one
				// to tidy. Every round begins with one.
				if made := groupKeys(doc, s.Editor.Cursor(), rng, 1); made != nil {
					k, grouping = made[0], true
				} else if i == 0 {
					t.Fatalf("round %d: there are not two things to pick in the drawing it begins with\n%s", round, doc.Encode())
				}
			case mode == editor.Tidy && rng.Intn(10) > 0:
				k = ways[rng.Intn(len(ways))]
				if rng.Intn(2) == 0 {
					// The way that has changed the fewest drawings so
					// far, so that none of them is left to chance.
					for _, way := range ways {
						if tidied[way] < tidied[k] {
							k = way
						}
					}
				}
			case mode == editor.MarkArea && rng.Intn(4) == 0:
				k = "<Enter>"
			case mode == editor.Normal && diagram.Units(s.Editor.Selected()) > 1 && rng.Intn(3) == 0:
				k = "T"
			case mode == editor.Normal && rng.Intn(10) == 0:
				k = everything
			case mode == editor.Normal && len(doc.Shapes()) < 14 && rng.Intn(12) == 0:
				k = fmt.Sprintf(box, 1+rng.Intn(9), 1+rng.Intn(5))
			}
			undo, redo := s.Editor.History()
			kept := map[diagram.ID]string{}
			for _, sh := range doc.Shapes() {
				if _, isLine := sh.(*diagram.Line); !isLine && doc.Locked(sh) {
					kept[sh.ID()] = fmt.Sprintf("%+v", sh)
				}
			}
			sel, cursor := ids(s.Editor.Selected()), s.Editor.Cursor()
			script.WriteString(k)
			s.play(k)
			fail := func(format string, a ...any) {
				t.Helper()
				t.Fatalf("round %d: %s\n%s\nscript: %s", round, fmt.Sprintf(format, a...), doc.Encode(), script.String())
			}

			nowUndo, nowRedo := s.Editor.History()
			if grouping {
				if sel := s.Editor.Selected(); diagram.Units(sel) != 1 || len(sel) < 2 || nowUndo != undo+1 {
					fail("the keys that make a group left %s selected", ids(sel))
				}
				built++
			}
			if mode == editor.Tidy {
				if s.Editor.Mode() != editor.Normal {
					fail("%s in Tidy mode left the editor in mode %v", k, s.Editor.Mode())
				}
				if got := ids(s.Editor.Selected()); got != sel || s.Editor.Cursor() != cursor {
					fail("%s in Tidy mode left %s selected and the cursor at %v; they were %s and %v", k, got, s.Editor.Cursor(), sel, cursor)
				}
				if nowUndo == undo+1 {
					tidied[k]++
				}
			}
			if why := misgrouped(doc); why != "" {
				fail("%s", why)
			}
			selected := map[diagram.ID]bool{}
			for _, sh := range s.Editor.Selected() {
				selected[sh.ID()] = true
			}
			undoing := mode == editor.Normal && (k == "u" || k == "U")
			for _, sh := range doc.Shapes() {
				if sh.Group() != 0 {
					grouped++
				}
				if doc.Locked(sh) {
					locked++
				}
				if selected[sh.ID()] && doc.Locked(sh) {
					fail("shape %d is locked and selected", sh.ID())
				}
				if before, ok := kept[sh.ID()]; ok && !undoing && doc.Locked(sh) && fmt.Sprintf("%+v", sh) != before {
					fail("%s changed a locked shape from %s to %+v", k, before, sh)
				}
				if !doc.Bounds().ContainsRect(sh.Bounds()) {
					fail("shape %+v is not on the canvas", sh)
				}
				if l, ok := sh.(*diagram.Line); ok {
					if why := misattached(doc, l); why != "" {
						fail("line %v %s", l.Points, why)
					}
				}
				if why := malformed(sh); why != "" {
					fail("shape %#v %s", sh, why)
				}
			}
			switch {
			case mode == editor.Normal && k == "u":
				undone += undo - nowUndo
			case mode == editor.Normal && k == "U":
			case nowUndo == undo+1 && nowRedo == 0:
				history = append(history[:nowUndo], s.drawing())
			case nowUndo != undo || nowRedo != redo:
				fail("%s left %d changes to undo and %d to redo, of %d and %d", k, nowUndo, nowRedo, undo, redo)
			}
			if s.Editor.Mode() != editor.Normal {
				continue
			}
			if got := s.drawing(); got != history[nowUndo] {
				fail("with %d changes to undo and %d to redo the drawing is\n%s\nand was, at that point\n%s", nowUndo, nowRedo, got, history[nowUndo])
			}
			if back, err := diagram.Decode(doc.Encode()); err != nil {
				fail("the drawing would not open again: %v", err)
			} else if !sameShapes(back.Shapes(), doc.Shapes()) {
				fail("the drawing would open again as\n%s", back.Encode())
			}
		}
	}
	for _, way := range ways {
		if tidied[way] < 8 {
			t.Errorf("T%s changed the drawing %d times, so it was hardly tried: %v", way, tidied[way], tidied)
		}
	}
	if built < rounds || grouped < 10000 || locked < 1000 || undone < 40 {
		t.Errorf("%d groups were made, shapes were seen in a group %d times and locked %d times, and %d changes were undone, so those were hardly tried", built, grouped, locked, undone)
	}
	t.Logf("changes by way of tidying: %v; %d groups made, shapes seen in a group %d times and locked %d times, %d changes undone", tidied, built, grouped, locked, undone)
}
