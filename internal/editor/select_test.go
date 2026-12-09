package editor_test

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

// scene draws two boxes joined by a line, and a text below them, and leaves
// the cursor on the first letter of the text at 4,7:
//
//	┌─────────┐       ┌─────────┐
//	│         │       │         │
//	│   api   ├───────┤   db    │
//	│         │       │         │
//	└─────────┘       └─────────┘
//
//	  notes
//
// The shapes are, in drawing order: the api box at 2,1, the line from 12,3
// to 20,3, the db box at 20,1, and the text.
const scene = "<Right*2><Down>b<Right*10><Down*4><Enter>api<Esc>" +
	"<Up*2>l<Right*8><Enter>" +
	"<Up*2>b<Right*10><Down*4><Enter>db<Esc>" +
	"<Down*2><Left*26>tnotes<Esc>"

func startScene(t *testing.T) (s *session, api, db *diagram.Box, line *diagram.Line, notes *diagram.Text) {
	t.Helper()
	return startSceneOn(t, 80, 14)
}

// startSceneOn draws the scene on a screen of w columns by h rows.
func startSceneOn(t *testing.T, w, h int) (s *session, api, db *diagram.Box, line *diagram.Line, notes *diagram.Text) {
	t.Helper()
	s = start(t, w, h).play(scene)
	shapes := s.Editor.Doc().Shapes()
	if len(shapes) != 4 {
		t.Fatalf("the scene has %d shapes, want 4", len(shapes))
	}
	return s, shapes[0].(*diagram.Box), shapes[2].(*diagram.Box), shapes[1].(*diagram.Line), shapes[3].(*diagram.Text)
}

// wantSelected checks which shapes are selected, in drawing order.
func (s *session) wantSelected(want ...diagram.Shape) {
	s.t.Helper()
	got := s.Editor.Selected()
	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = got[i] == want[i]
	}
	if !same {
		s.t.Errorf("selected: %s, want %s", ids(got), ids(want))
	}
}

func ids(shapes []diagram.Shape) string {
	out := ""
	for _, sh := range shapes {
		out += fmt.Sprintf(" #%d", sh.ID())
	}
	if out == "" {
		return "nothing"
	}
	return "shapes" + out
}

func (s *session) wantCursorOn(x, y int) {
	s.t.Helper()
	if got := s.Editor.Cursor(); got != (diagram.Point{X: x, Y: y}) {
		s.t.Errorf("cursor on %d,%d, want %d,%d", got.X, got.Y, x, y)
	}
}

func TestSelectMarksTheShapeAndHighlightsIt(t *testing.T) {
	s, api, _, _, notes := startScene(t)
	s.play("<Up*4>s") // inside the api box
	s.wantSelected(api)
	s.wantCanvas(`

  ┌────◆────┐       ┌─────────┐
  │         │       │         │
  ◆   api   ◆───────┤   db    │
  │         │       │         │
  └────◆────┘       └─────────┘

    notes
`)
	s.wantStatus(" NORMAL  4,3  1 selected │ ", "m move", "r resize", "d del", "c copy", "+ dup", "1-5 style")
	s.wantMode(editor.Normal)
	s.wantCursor(4, 3)

	// Its edges and its label are in the highlight; nothing else is.
	scr := s.Term.Screen()
	const highlight = term.Accent | term.Bold
	for _, c := range []struct {
		x, y int
		want term.Style
	}{
		{2, 1, highlight}, {12, 3, highlight}, {7, 5, highlight}, {6, 3, highlight},
		{4, 3, 0}, {13, 3, 0}, {20, 1, 0}, {25, 3, 0}, {4, 7, 0},
	} {
		if got := scr.At(c.x, c.y).Style; got != c.want {
			t.Errorf("cell %d,%d (%q) has style %d, want %d", c.x, c.y, scr.At(c.x, c.y).Ch, got, c.want)
		}
	}

	// A text has no sides to carry the marks, so it has them either side.
	s.play("<Down*4>s")
	s.wantSelected(notes)
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘

   ◆notes◆
`)
	scr = s.Term.Screen()
	for _, x := range []int{3, 6, 9} {
		if got := scr.At(x, 7).Style; got != highlight {
			t.Errorf("cell %d,7 of the selected text has style %d, want %d", x, got, highlight)
		}
	}
	if got := scr.At(2, 1); got.Style != 0 || got.Ch != '┌' {
		t.Errorf("the box that is no longer selected shows %q in style %d", got.Ch, got.Style)
	}

	// Esc lets go of it.
	s.play("<Esc>")
	s.wantSelected()
	s.wantStatus(" NORMAL  4,7 │ ", "s select")
	if got := s.Term.Screen().At(6, 7).Style; got != 0 {
		t.Errorf("text still has style %d after Esc", got)
	}
}

func TestSelectOnNothingKeepsTheSelection(t *testing.T) {
	s, api, _, _, _ := startScene(t)
	s.play("<Up*4>s<Down*6>s") // then on blank canvas
	s.wantSelected(api)
	s.wantStatus(" NORMAL  4,9  1 selected │ Nothing here to select")

	s.play("a")
	s.wantSelected(api)
	s.wantStatus(" NORMAL  4,9  1 selected │ Nothing here to add")

	s = start(t, 80, 14).play("s")
	s.wantSelected()
	s.wantStatus(" NORMAL  0,0 │ Nothing here to select")
}

// Where shapes are on top of each other, the one that shows in the cell is
// picked, and s again in the same cell goes on to the ones underneath.
func TestSelectPicksWhatShowsThenWhatIsUnder(t *testing.T) {
	s, api, db, line, _ := startScene(t)
	// A text on the api box, and a line that passes behind it.
	s.play("<Up*4>thi<Esc><Up*3><Right*3>l<Down*8><Enter>")
	shapes := s.Editor.Doc().Shapes()
	hi, behind := shapes[4], shapes[5]
	s.wantCanvas(`
       │
  ┌────┴────┐       ┌─────────┐
  │         │       │         │
  │ hiapi   ├───────┤   db    │
  │         │       │         │
  └────┬────┘       └─────────┘
       │
    notes
       │
`)

	// On the text: the text, then the box it is on.
	s.play("<Up*5><Left*3>s")
	s.wantCursorOn(4, 3)
	s.wantSelected(hi)
	s.wantStatus(" NORMAL  4,3  1 selected │ Text \"hi\": 1 of 2 here, s again for the next")
	s.play("s")
	s.wantSelected(api)
	s.wantStatus(" NORMAL  4,3  1 selected │ Box \"api\": 2 of 2 here")
	s.play("s")
	s.wantSelected(hi) // round again
	// It only steps on from a selection that s itself made here.
	s.play("aas")
	s.wantSelected(hi)
	s.play("s")
	s.wantSelected(api)

	// Inside the box where the line passes behind it: the box shows, so it
	// comes first and the hidden line second.
	s.play("<Right*3>s")
	s.wantSelected(api)
	s.wantStatus(" NORMAL  7,3  1 selected │ Box \"api\": 1 of 2 here")
	s.play("s")
	s.wantSelected(behind)
	s.wantStatus(" NORMAL  7,3  1 selected │ Line: 2 of 2 here")
	s.wantCanvas(`
       │
  ┌────┴────┐       ┌─────────┐
  │         │       │         │
  │ hiapi   ├───────┤   db    │
  │         │       │         │
  └────┬────┘       └─────────┘
       ◆
    notes
       │
`)

	// After s somewhere else, it starts from the top again.
	s.play("<Up*3>s")
	s.wantSelected(behind) // above the box, where only the line is
	s.play("<Down*3>s")
	s.wantSelected(api)

	// On a box's border the box is meant, also where a line joins it; the
	// line is next. Off the border, on the line's own cells, it is the line.
	s.play("<Right*5>s")
	s.wantCursorOn(12, 3)
	s.wantSelected(api)
	s.wantStatus(" NORMAL  12,3  1 selected │ Box \"api\": 1 of 2 here")
	s.play("s")
	s.wantSelected(line)
	s.play("<Right>s")
	s.wantSelected(line)
	s.wantStatus(" NORMAL  13,3  1 selected │ m move")
	s.play("<Right*7>s")
	s.wantSelected(db)
	s.play("s")
	s.wantSelected(line)
	// The same where a line passes behind a box: on the border, the box.
	s.play("<Up*2><Left*13>s")
	s.wantCursorOn(7, 1)
	s.wantSelected(api)
	s.play("s")
	s.wantSelected(behind)

	// A shape alone under the cursor is simply selected, with no message.
	s.play("<Down*2><Right*16>ss")
	s.wantSelected(db)
	s.wantStatus(" NORMAL  23,3  1 selected │ m move")
}

func TestAddAndTakeOutOneAtATime(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.play("a") // nothing selected yet: a starts the selection
	s.wantSelected(notes)
	s.play("<Up*4>a")
	s.wantSelected(api, notes)
	s.play("<Right*19>a")
	s.wantSelected(api, db, notes)
	s.wantStatus(" NORMAL  23,3  3 selected │ ")
	s.wantCanvas(`

  ┌────◆────┐       ┌────◆────┐
  │         │       │         │
  ◆   api   ◆───────◆   db    ◆
  │         │       │         │
  └────◆────┘       └────◆────┘

   ◆notes◆
`)

	// a on a selected shape takes it out again.
	s.play("<Left*19>a")
	s.wantSelected(db, notes)
	s.play("<Right*10>a")
	s.wantSelected(line, db, notes)

	// s starts over with just the one shape.
	s.play("<Left*10>s")
	s.wantSelected(api)
}

func TestMarkAreaAddsWhatIsWhollyInside(t *testing.T) {
	s, api, db, line, notes := startScene(t)

	// From above and left of the api box to just past the end of the line:
	// the db box is only partly inside.
	s.play("<Up*7><Left*3>v")
	s.wantMode(editor.MarkArea)
	s.wantStatus(" AREA  1,0  1x1 │ Enter select what is inside  Esc cancel")
	s.play("<Right*20><Down*6>")
	s.wantStatus(" AREA  21,6  21x7 │ ")
	s.wantCanvas(`
 ·····················
 ·┌────◆────┐       ┌─────────┐
 ·│         │       │·        │
 ·◆   api   ◆───◆───┤·  db    │
 ·│         │       │·        │
 ·└────◆────┘       └─────────┘
 ·····················
    notes
`)
	s.wantSelected() // nothing is selected until Enter
	s.play("<Enter>")
	s.wantMode(editor.Normal)
	s.wantSelected(api, line)
	s.wantStatus(" NORMAL  21,6  2 selected │ ")
	s.wantCanvas(`

  ┌────◆────┐       ┌─────────┐
  │         │       │         │
  ◆   api   ◆───◆───┤   db    │
  │         │       │         │
  └────◆────┘       └─────────┘

    notes
`)

	// A second area adds to the first; v ends it as well as Enter. The
	// corners can be marked in any order.
	s.play("<Down*2><Left*12>v<Up><Left*6>")
	s.wantStatus(" AREA  3,7  7x2 │ ")
	s.play("v")
	s.wantSelected(api, line, notes)

	// Esc leaves the selection as it was.
	s.play("<Esc><Up*7>v<Right*40><Down*9>")
	s.wantSelected()
	if got := s.Term.Screen().At(25, 3).Style; got != term.Accent|term.Bold {
		t.Errorf("a shape inside the area being marked has style %d, want the highlight", got)
	}
	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantSelected()

	// An area with nothing wholly inside says so and stays open.
	s.play("<Up*9><Left*42>v<Right*9><Down*4><Enter>") // ends inside the api box
	s.wantMode(editor.MarkArea)
	s.wantStatus(" AREA  10,4  10x5 │ Nothing lies wholly inside this area")
	s.wantSelected()
	s.play("<Right*3><Down*2><Enter>")
	s.wantMode(editor.Normal)
	s.wantSelected(api)

	// Around everything.
	s.play("<Esc><Up*20><Left*20>v<Right*40><Down*9><Enter>")
	s.wantSelected(api, line, db, notes)
	s.wantStatus(" NORMAL  40,9  4 selected │ ")
}

func TestMoveSelection(t *testing.T) {
	s, api, _, line, _ := startScene(t)
	s.play("<Up*4>a<Right*10>a") // the api box and the line
	s.wantSelected(api, line)
	s.play("m")
	s.wantMode(editor.Move)
	s.wantStatus(" MOVE  14,3  +0,+0 │ Enter done  Esc put back  arrows move the selection")
	s.play("<Right*3><Down*4>")
	s.wantStatus(" MOVE  17,7  +3,+4 │ ")
	s.wantCursorOn(17, 7)
	// The box is now under the text, which shows on top of its edge. The
	// line is selected too, but its other end is on the db box, which is
	// not: it stays on both boxes.
	s.wantCanvas(`

                    ┌─────────┐
                    │         │
                 ┌◆─┤   db    │
                 │  │         │
     ┌────◆────┐ ◆  └─────────┘
     │         │ │
    n◆tesapi   ◆◆┘
     │         │
     └────◆────┘
`)
	s.play("<Enter>")
	s.wantMode(editor.Normal)
	s.wantSelected(api, line) // still selected, to carry on with
	if api.Rect != (diagram.Rect{X: 5, Y: 5, W: 11, H: 5}) {
		t.Errorf("box after the move: %+v", api.Rect)
	}
	moved := []diagram.Point{{X: 15, Y: 7}, {X: 17, Y: 7}, {X: 17, Y: 3}, {X: 20, Y: 3}}
	if !slices.Equal(line.Points, moved) {
		t.Errorf("line after the move: %v", line.Points)
	}

	// Esc puts everything back where it was when m was pressed, the cursor
	// too. A jump moves the selection by a jump.
	s.play("m<S-Right><S-Down><Left>")
	s.wantStatus(" MOVE  24,11  +7,+4 │ ")
	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantCursorOn(17, 7)
	if api.Rect != (diagram.Rect{X: 5, Y: 5, W: 11, H: 5}) || !slices.Equal(line.Points, moved) {
		t.Errorf("after Esc: box %+v, line %v", api.Rect, line.Points)
	}

	// m again ends the move like Enter.
	s.play("m<Up>m")
	s.wantMode(editor.Normal)
	if api.Rect.Y != 4 {
		t.Errorf("box after m, Up, m: %+v", api.Rect)
	}
}

func TestMoveStopsAtTheCanvasEdgeAsOne(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.play("<Up*7><Left*4>v<Right*40><Down*9><Enter>m")
	s.wantSelected(api, line, db, notes)

	// The api box is two columns from the left edge and everything is one
	// row from the top: a jump goes as far as there is room, all together.
	s.play("<S-Left>")
	s.wantStatus(" MOVE  38,9  -2,+0 │ ")
	s.play("<S-Up>")
	s.wantStatus(" MOVE  38,8  -2,-1 │ ")
	s.wantCanvas(`
┌────◆────┐       ┌────◆────┐
│         │       │         │
◆   api   ◆───◆───◆   db    ◆
│         │       │         │
└────◆────┘       └────◆────┘

 ◆notes◆
`)
	s.play("<Left>")
	s.wantStatus(" MOVE  38,8  -2,-1 │ No room: the selection has reached the edge of the canvas")
	s.play("<Up><Enter>")
	if api.Rect.X != 0 || api.Rect.Y != 0 || db.Rect.X != 18 || notes.At != (diagram.Point{X: 2, Y: 6}) {
		t.Errorf("after pushing into the corner: api %+v, db %+v, notes at %v", api.Rect, db.Rect, notes.At)
	}
}

func TestMoveAndResizeTakeTheShapeUnderTheCursor(t *testing.T) {
	s, _, db, _, notes := startScene(t)
	s.play("m") // on the text, nothing selected
	s.wantMode(editor.Move)
	s.wantSelected(notes)
	s.play("<Right*2><Enter>")
	if notes.At != (diagram.Point{X: 6, Y: 7}) {
		t.Errorf("text at %v, want 6,7", notes.At)
	}

	s.play("<Esc><Up*3><Right*20>r") // inside the db box
	s.wantMode(editor.Resize)
	s.wantSelected(db)
	s.play("<Esc>")

	// On blank canvas there is nothing to take.
	for _, key := range []string{"m", "r", "d", "<Del>"} {
		s.play("<Esc><Down*5>" + key)
		s.wantMode(editor.Normal)
		s.wantSelected()
		s.wantShapes(4)
		s.wantStatus(" NORMAL ", "Nothing selected: s selects the shape under the cursor")
		s.play("<Up*5>")
	}
}

func TestResizeBox(t *testing.T) {
	s, _, db, _, _ := startScene(t)
	s.play("<Up*4><Right*22>sr") // inside the db box, nearest its bottom right corner
	s.wantMode(editor.Resize)
	s.wantCursorOn(30, 5)
	s.wantStatus(" RESIZE  30,5  11x5 │ Enter done  Esc put back  Tab next corner")

	s.play("<Right*6><Down*2>")
	s.wantStatus(" RESIZE  36,7  17x7 │ ")
	s.wantCursor(36, 7)
	// The label goes to the new middle, and the line still ends on the
	// edge that did not move.
	s.wantCanvas(`

  ┌─────────┐       ┌───────◆───────┐
  │         │       │               │
  │   api   ├───────┤               │
  │         │       ◆      db       ◆
  └─────────┘       │               │
                    │               │
    notes           └───────◆───────┘
`)

	// Tab goes round the corners clockwise, the cursor with it.
	for _, want := range []diagram.Point{{X: 20, Y: 7}, {X: 20, Y: 1}, {X: 36, Y: 1}, {X: 36, Y: 7}, {X: 20, Y: 7}} {
		s.play("<Tab>")
		s.wantCursorOn(want.X, want.Y)
	}
	// The bottom left corner: the right and top edges stay.
	s.play("<Right*2><Up*3>")
	if db.Rect != (diagram.Rect{X: 22, Y: 1, W: 15, H: 4}) {
		t.Errorf("after moving the bottom left corner: %+v", db.Rect)
	}
	s.play("<Enter>")
	s.wantMode(editor.Normal)
	s.wantSelected(db)
	s.wantCursorOn(22, 4)

	// It stops at 2 by 2, and Esc puts back the size it had at r.
	s.play("r")
	s.wantCursorOn(22, 4) // the corner the cursor is on
	s.play("<S-Right*3><S-Up*2>")
	if db.Rect != (diagram.Rect{X: 35, Y: 1, W: 2, H: 2}) {
		t.Errorf("shrunk as far as it goes: %+v", db.Rect)
	}
	s.wantStatus(" RESIZE  35,2  2x2 │ No room: a box stays on the canvas and at least 2 by 2")
	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantCursorOn(22, 4)
	if db.Rect != (diagram.Rect{X: 22, Y: 1, W: 15, H: 4}) {
		t.Errorf("after Esc: %+v", db.Rect)
	}

	// r ends the resize like Enter.
	s.play("r<Left>r")
	s.wantMode(editor.Normal)
	if db.Rect.X != 21 || db.Rect.W != 16 {
		t.Errorf("after r, Left, r: %+v", db.Rect)
	}
}

func TestResizeSeveralBoxesTogether(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.play("<Up*7><Left*4>v<Right*40><Down*9><Enter>")
	s.wantSelected(api, line, db, notes)
	// The corner nearest the cursor is the bottom right one of the db box.
	s.play("r")
	s.wantCursorOn(30, 5)
	s.play("<Right*2><Down>")
	s.wantStatus(" RESIZE  32,6  13x6 │ ")
	// Both boxes grew by the same amount. The text is as it was, and the
	// line still runs from the one box to the other, in the row it was in.
	s.wantCanvas(`

  ┌─────◆─────┐     ┌─────◆─────┐
  │           │     │           │
  ◆    api    ◆──◆──◆    db     ◆
  │           │     │           │
  │           │     │           │
  └─────◆─────┘     └─────◆─────┘
   ◆notes◆
`)
	if want := []diagram.Point{{X: 14, Y: 3}, {X: 20, Y: 3}}; !slices.Equal(line.Points, want) || notes.At.X != 4 {
		t.Errorf("line %v and text at %v", line.Points, notes.At)
	}

	// Shrinking stops for both when the smaller one cannot shrink further.
	s.play("<Esc><Esc><Up*5><Left*29>sr<Left*3><Up><Enter>") // the api box down to 8x4
	if api.Rect != (diagram.Rect{X: 2, Y: 1, W: 8, H: 4}) {
		t.Fatalf("api box is %+v", api.Rect)
	}
	s.play("<Right*20>ar<S-Left><S-Up>") // add the db box, at its bottom right corner
	if api.Rect != (diagram.Rect{X: 2, Y: 1, W: 2, H: 2}) || db.Rect != (diagram.Rect{X: 20, Y: 1, W: 5, H: 3}) {
		t.Errorf("shrunk together: api %+v, db %+v", api.Rect, db.Rect)
	}
}

func TestResizeLine(t *testing.T) {
	s, _, _, line, _ := startScene(t)
	pts := func(want ...diagram.Point) {
		t.Helper()
		if fmt.Sprint(line.Points) != fmt.Sprint(want) {
			t.Errorf("line is %v, want %v", line.Points, want)
		}
	}
	s.play("<Up*4><Right*13>sr") // on the line, nearer its right end
	s.wantMode(editor.Resize)
	s.wantCursorOn(20, 3)
	s.wantStatus(" RESIZE  20,3 │ Enter done  Esc put back  Tab next point")

	// Along the line it gets shorter; off its row it gets a corner.
	s.play("<Left*3>")
	pts(diagram.Point{X: 12, Y: 3}, diagram.Point{X: 17, Y: 3})
	s.play("<Down*4>")
	pts(diagram.Point{X: 12, Y: 3}, diagram.Point{X: 17, Y: 3}, diagram.Point{X: 17, Y: 7})
	s.wantCursorOn(17, 7)
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├─◆──┐  │   db    │
  │         │    │  │         │
  └─────────┘    ◆  └─────────┘
                 │
    notes        │
`)

	// Tab goes from point to point: the start, the corner, the end.
	s.play("<Tab>")
	s.wantCursorOn(12, 3)
	s.play("<Tab>")
	s.wantCursorOn(17, 3)
	// The corner takes the upright part along sideways and the level part
	// along up and down.
	s.play("<Right*2><Down>")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 19, Y: 4}, diagram.Point{X: 19, Y: 7})
	s.wantCursorOn(19, 4)
	s.play("<Enter>")
	s.wantMode(editor.Normal)

	// The end moved back level with the start: one straight line again.
	s.play("r<Tab>")
	s.wantCursorOn(19, 7)
	s.play("<Up*3>")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 19, Y: 4})
	s.wantCursorOn(19, 4)

	// It cannot be pushed onto its other end, and Esc undoes it all.
	s.play("<Left*6>")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 13, Y: 4})
	s.play("<Left>")
	s.wantStatus(" RESIZE  13,4 │ No room: a line cannot end where it starts")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 13, Y: 4})
	// A jump goes past the other end, which turns the line round.
	s.play("<S-Left>")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 5, Y: 4})
	s.play("<S-Left>")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 0, Y: 4})
	s.play("<Left>")
	s.wantStatus(" RESIZE  0,4 │ No room: the line would leave the canvas")
	s.play("<Esc>")
	pts(diagram.Point{X: 12, Y: 4}, diagram.Point{X: 19, Y: 4}, diagram.Point{X: 19, Y: 7})
	s.wantCursorOn(19, 4)
}

func TestResizeNeedsABoxOrOneLine(t *testing.T) {
	s, _, _, _, _ := startScene(t)
	s.play("r") // on the text
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  4,7  1 selected │ A text has no size to change")

	// Two lines and no box.
	s.play("<Down*2>l<Right*5><Enter><Up*6><Right*4>a<Down*6><Left*5>ar")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL ", "Resize one line at a time")
	if n := len(s.Editor.Selected()); n != 2 {
		t.Errorf("%d shapes selected, want the 2 lines", n)
	}
}

func TestDeleteSelection(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.play("<Up*4><Right*10>sd") // the line
	s.wantShapes(3)
	s.wantSelected()
	s.wantStatus(" NORMAL  14,3 │ Deleted line")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   │       │   db    │
  │         │       │         │
  └─────────┘       └─────────┘

    notes
`)
	_ = line

	// Several at once, with the Delete key.
	s.play("<Left*8>a<Down*4><Left*2>a")
	s.wantSelected(api, notes)
	s.play("<Del>")
	s.wantStatus(" NORMAL  4,7 │ Deleted 2 shapes")
	s.wantSelected()
	shapes := s.Editor.Doc().Shapes()
	if len(shapes) != 1 || shapes[0] != diagram.Shape(db) {
		t.Errorf("left after deleting: %s, want only the db box", ids(shapes))
	}
	s.wantCanvas(`

                    ┌─────────┐
                    │         │
                    │   db    │
                    │         │
                    └─────────┘
`)

	// A new shape gets a new ID, not one of the deleted ones.
	s.play("l<Right*3><Enter>")
	if id := s.Editor.Doc().Shapes()[1].ID(); id != 5 {
		t.Errorf("new shape has ID %d, want 5", id)
	}

	s.play("<Up*4><Right*20>sd")
	s.wantStatus(" NORMAL ", `Deleted box "db"`)
	s.wantShapes(1)
}

// Drawing something new lets go of the selection; typing into a shape does
// not, and a text that is emptied leaves the selection with the document.
func TestSelectionAndTheOtherCommands(t *testing.T) {
	for _, key := range []string{"b", "l", "t"} {
		s, _, _, _, _ := startScene(t)
		s.play("s" + key)
		s.wantSelected()
		if s.Editor.Mode() == editor.Normal {
			t.Errorf("%s with a selection did not start a shape", key)
		}
	}

	s, api, _, _, notes := startScene(t)
	s.play("<Up*4>se")
	s.wantMode(editor.TypeLabel)
	s.play("!<Esc>")
	s.wantSelected(api)
	if api.Label != "api!" {
		t.Errorf("label is %q", api.Label)
	}

	s.play("<Down*4>ae<BS*5><Esc>")
	s.wantShapes(3)
	s.wantSelected(api)
	s.wantStatus(" NORMAL  4,7  1 selected │ Text removed")
	_ = notes

	// Keys that are commands in Normal mode are still just letters while
	// typing.
	s.play("tsavmrdcxp+<Esc>")
	s.wantShapes(4)
	s.wantSelected()
	if got := s.Editor.Doc().Shapes()[3].(*diagram.Text).Content; got != "savmrdcxp+" {
		t.Errorf("typed text is %q", got)
	}

	// Quitting still asks, selection or not.
	s.play("sq")
	s.wantMode(editor.ConfirmQuit)
	s.play("n")
	if len(s.Editor.Selected()) != 1 {
		t.Errorf("the selection did not survive the quit question")
	}

	// Ctrl-C backs out of a move or a resize like Esc, without quitting.
	for _, key := range []string{"m", "r", "v"} {
		s, api, _, _, _ := startScene(t)
		s.play("<Up*4>" + key + "<Right*2><Down><C-c>")
		s.wantMode(editor.Normal)
		if s.Done() {
			t.Errorf("Ctrl-C after %s quit", key)
		}
		if api.Rect != (diagram.Rect{X: 2, Y: 1, W: 11, H: 5}) {
			t.Errorf("Ctrl-C after %s left the box at %+v", key, api.Rect)
		}
	}
}

// The view follows a selection that is moved or stretched off the screen.
func TestViewFollowsTheSelection(t *testing.T) {
	s := start(t, 30, 8).play("<Right*2><Down>b<Right*6><Down*2><Enter>a<Esc>")
	s.wantView(0, 0)
	s.play("sm<S-Right*5>")
	s.wantView(23, 0) // the cursor, on the box's corner at 48,3, is kept four columns from the edge
	s.wantCanvas(`

                   ┌──◆──┐
                   ◆  a  ◆
                   └──◆──┘
`)
	// Esc brings the cursor back, and the view just far enough to show it.
	s.play("<Esc>")
	s.wantView(4, 0)

	s.play("r<S-Down*3>")
	s.wantView(4, 11)
	s.wantStatus(" RESIZE  8,15  7x15")
	s.play("<Esc>")
	s.wantView(4, 1)
	s.wantCanvas(`
─◆──┐
 a  ◆
─◆──┘
`)
}

// Each mode's status line gives up its reminders one wording at a time as
// the screen narrows: every wording shows at the width that just holds it,
// and the next one a column below that.
func TestStatusLineForSelecting(t *testing.T) {
	tests := []struct {
		name, script string
		ladder       []string
	}{
		{"selected", "<Up*4>s", []string{
			" NORMAL  4,3  1 selected │ m move  r resize  d delete  c copy  x cut  + duplicate  1-5 style  a add/remove  v add area  Esc deselect",
			" NORMAL  4,3  1 selected │ m move  r resize  d delete  c copy  x cut  + dup  1-5 style  a add  v area  Esc deselect",
			" NORMAL  4,3  1 selected │ m move  r resize  d delete  c copy  x cut  + dup  1-5 style  a add",
			" NORMAL  4,3  1 selected │ m move  r resize  d del  c copy  x cut  + dup  1-5 style",
			" NORMAL  4,3  1 selected │ m move  r resize  d del  c copy  + dup  1-5 style",
			" NORMAL  4,3  1 selected │ m move  r resize  d delete",
			" NORMAL  4,3  1 selected │ m r d c x + 1-5 a v  Esc",
			" NORMAL  4,3  1 selected │ Esc deselect",
			" NORMAL  4,3  1 selected",
			"NORMAL 4,3 1 selected",
			" NORMAL",
		}},
		{"marking an area", "<Up*4>v<Right*3><Down*2>", []string{
			" AREA  7,5  4x3 │ Enter select what is inside  Esc cancel  arrows move the other corner",
			" AREA  7,5  4x3 │ Enter select what is inside  Esc cancel",
			" AREA  7,5  4x3 │ Enter select  Esc cancel",
			" AREA  7,5  4x3 │ Enter  Esc",
			" AREA  7,5  4x3",
			"AREA 7,5 4x3",
			" AREA",
		}},
		{"moving", "<Up*4>m<Right*3><Up>", []string{
			" MOVE  7,2  +3,-1 │ Enter done  Esc put back  arrows move the selection",
			" MOVE  7,2  +3,-1 │ Enter done  Esc put back",
			" MOVE  7,2  +3,-1 │ Enter  Esc",
			" MOVE  7,2  +3,-1",
			"MOVE 7,2 +3,-1",
			" MOVE",
		}},
		{"resizing a box", "<Up*4>r", []string{
			" RESIZE  2,5  11x5 │ Enter done  Esc put back  Tab next corner  arrows move the corner",
			" RESIZE  2,5  11x5 │ Enter done  Esc put back  Tab next corner",
			" RESIZE  2,5  11x5 │ Enter done  Esc put back",
			" RESIZE  2,5  11x5 │ Enter  Esc",
			" RESIZE  2,5  11x5",
			"RESIZE 2,5 11x5",
			" RESIZE",
		}},
		{"resizing a line", "<Up*4><Right*10>r", []string{
			" RESIZE  12,3 │ Enter done  Esc put back  Tab next point  arrows move the end or corner",
			" RESIZE  12,3 │ Enter done  Esc put back  Tab next point",
			" RESIZE  12,3 │ Enter done  Esc put back",
			" RESIZE  12,3 │ Enter  Esc",
			" RESIZE  12,3",
			"RESIZE 12,3",
			" RESIZE",
		}},
	}
	for _, tt := range tests {
		s := start(t, 140, 14).play(scene + tt.script)
		at := func(w int) string {
			s.play(fmt.Sprintf("<Resize %dx14>", w))
			return s.Term.Screen().Row(13)
		}
		for i, want := range tt.ladder {
			w := len([]rune(want))
			if got := at(w); got != want {
				t.Errorf("%s at width %d: status line is %q, want %q", tt.name, w, got, want)
			}
			if i+1 < len(tt.ladder) {
				if got := at(w - 1); got != tt.ladder[i+1] {
					t.Errorf("%s at width %d: status line is %q, want %q", tt.name, w-1, got, tt.ladder[i+1])
				}
			}
		}
	}
}

func TestDeleteKeyIsNotBackspace(t *testing.T) {
	s, _, _, _, _ := startScene(t)
	s.play("s<BS>")
	s.wantShapes(4)
	s.press(input.Key{Code: input.Delete})
	s.wantShapes(3)
}

// Whatever is selected and however it is pushed about, Esc leaves the
// drawing and the cursor exactly as they were when m or r was pressed, and
// Enter leaves a drawing that is still sound.
func TestEscPutsBackWhateverMoveAndResizeDid(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	drawing := func(doc *diagram.Document) string {
		r := diagram.NewRaster(doc.Bounds())
		r.DrawAll(doc)
		return r.Text()
	}
	arrows := []string{"<Up>", "<Down>", "<Left>", "<Right>", "<S-Up>", "<S-Down>", "<S-Left>", "<S-Right>", "<Tab>"}
	changed := 0
	for round := 0; round < 25; round++ {
		doc := diagram.New(30+rng.Intn(30), 12+rng.Intn(10))
		w, h := doc.Bounds().W, doc.Bounds().H
		for i := 0; i < 8; i++ {
			x, y := rng.Intn(w-8), rng.Intn(h-6)
			switch rng.Intn(4) {
			case 0, 1:
				doc.AddBox(diagram.Rect{X: x, Y: y, W: 2 + rng.Intn(7), H: 2 + rng.Intn(5)})
			case 2:
				turn := diagram.Point{X: x + 1 + rng.Intn(7), Y: y}
				doc.AddLine(diagram.Point{X: x, Y: y}, turn, diagram.Point{X: turn.X, Y: y + 1 + rng.Intn(5)})
			case 3:
				doc.AddText(diagram.Point{X: x, Y: y}, "text")
			}
		}
		s := startOn(t, doc, 40, 12)
		var script strings.Builder
		play := func(keys string) {
			script.WriteString(keys)
			s.play(keys)
		}
		for try := 0; try < 12; try++ {
			// Go to a shape and select it, sometimes with its neighbours.
			sh := doc.Shapes()[rng.Intn(len(doc.Shapes()))]
			at := sh.Bounds()
			play(fmt.Sprintf("<Esc><Left*%d><Up*%d>", w, h))
			if at.X > 0 {
				play(fmt.Sprintf("<Right*%d>", at.X))
			}
			if at.Y > 0 {
				play(fmt.Sprintf("<Down*%d>", at.Y))
			}
			play("s")
			if rng.Intn(2) == 0 {
				play("v<S-Right*2><S-Down*2><Enter><Esc>")
			}
			before, cursor := drawing(doc), s.Editor.Cursor()
			play([]string{"m", "r"}[rng.Intn(2)])
			if s.Editor.Mode() == editor.Normal {
				continue // nothing here that can be resized
			}
			for n := 1 + rng.Intn(12); n > 0; n-- {
				play(arrows[rng.Intn(len(arrows))])
			}
			if drawing(doc) != before {
				changed++
			}
			if rng.Intn(3) == 0 {
				play("<Enter>")
				for _, sh := range doc.Shapes() {
					if why := malformed(sh); why != "" || !doc.Bounds().ContainsRect(sh.Bounds()) {
						t.Fatalf("round %d: shape %#v %s or left the canvas\nscript: %s", round, sh, why, script.String())
					}
				}
				continue
			}
			play("<Esc>")
			if got := drawing(doc); got != before {
				t.Fatalf("round %d: after Esc the drawing is\n%s\nwant it as it was:\n%s\nscript: %s", round, got, before, script.String())
			}
			if got := s.Editor.Cursor(); got != cursor {
				t.Fatalf("round %d: after Esc the cursor is on %v, want %v\nscript: %s", round, got, cursor, script.String())
			}
		}
	}
	if changed < 80 {
		t.Errorf("only %d of the moves and resizes changed the drawing: the test is not trying much", changed)
	}
}
