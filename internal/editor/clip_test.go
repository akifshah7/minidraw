package editor_test

import (
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// selectPair selects the two boxes of the scene and the line between them
// by marking an area, which leaves the cursor at 32,6.
const selectPair = "<Up*7><Left*4>v<Right*32><Down*6><Enter>"

func TestCopyAndPasteAPair(t *testing.T) {
	s, api, db, line, _ := startSceneOn(t, 80, 20)
	s.play(selectPair)
	s.wantSelected(api, line, db)

	// Copying changes nothing that can be seen but the message.
	s.play("c")
	s.wantStatus(" NORMAL  32,6  3 selected │ Copied 3 shapes: p pastes at the cursor")
	s.wantShapes(4)
	s.wantSelected(api, line, db)

	// Pasted, the copies have their top left corner at the cursor and are
	// the selection; the originals are let go of.
	s.play("<Down*3><Left*27>p")
	s.wantCursorOn(5, 9)
	s.wantMode(editor.Normal)
	s.wantShapes(7)
	copies := s.Editor.Doc().Shapes()[4:]
	s.wantSelected(copies...)
	s.wantStatus(" NORMAL  5,9  3 selected │ m move")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘

    notes

     ┌────◆────┐       ┌────◆────┐
     │         │       │         │
     ◆   api   ◆───◆───◆   db    ◆
     │         │       │         │
     └────◆────┘       └────◆────┘
`)
	api2, line2, db2 := copies[0].(*diagram.Box), copies[1].(*diagram.Line), copies[2].(*diagram.Box)
	if api2.Rect != (diagram.Rect{X: 5, Y: 9, W: 11, H: 5}) || api2.Label != "api" ||
		db2.Rect != (diagram.Rect{X: 23, Y: 9, W: 11, H: 5}) || db2.Label != "db" {
		t.Errorf("pasted boxes: %+v and %+v", api2, db2)
	}
	joined := func(when string) {
		t.Helper()
		if len(line2.Points) != 2 || !api2.OnEdge(line2.Points[0]) || !db2.OnEdge(line2.Points[1]) {
			t.Errorf("%s: the pasted line %v does not end on the pasted boxes %+v and %+v", when, line2.Points, api2.Rect, db2.Rect)
		}
	}
	joined("after pasting")
	for i, c := range copies {
		if c.ID() != diagram.ID(5+i) {
			t.Errorf("pasted shape %d has ID %d, want %d", i, c.ID(), 5+i)
		}
	}
	if api.Rect != (diagram.Rect{X: 2, Y: 1, W: 11, H: 5}) || line.Points[0] != (diagram.Point{X: 12, Y: 3}) {
		t.Errorf("the originals changed: %+v, %v", api.Rect, line.Points)
	}

	// It can be moved right away, all of it together and nothing else.
	s.play("m<Right*30><Up*2><Enter>")
	joined("after moving")
	if api2.Rect.X != 35 || api2.Rect.Y != 7 || db2.Rect.X != 53 || api.Rect.X != 2 || db.Rect.X != 20 {
		t.Errorf("after moving the copies: copies at %+v and %+v, originals at %+v and %+v", api2.Rect, db2.Rect, api.Rect, db.Rect)
	}

	// What was copied can be pasted again, and is what it was when it was
	// copied: relabelling one original and deleting the other since then
	// makes no difference.
	s.play("<Esc><Left*31><Up*4>e!<Esc><Right*18>sd")
	if api.Label != "api!" {
		t.Fatalf("label is %q", api.Label)
	}
	s.wantShapes(6)
	s.play("<Down*7><Left*18>p")
	s.wantCursorOn(4, 10)
	s.wantShapes(9)
	again := s.Editor.Doc().Shapes()[6:]
	s.wantSelected(again...)
	if b := again[0].(*diagram.Box); b.Label != "api" || b.Rect.X != 4 || b.Rect.Y != 10 {
		t.Errorf("second paste: first box is %+v", b)
	}
	if b := again[2].(*diagram.Box); b.Label != "db" || b.Rect.X != 22 {
		t.Errorf("second paste: second box is %+v", b)
	}
}

// Pasting before anything was copied or cut says so and changes nothing.
func TestPasteWithNothingCopied(t *testing.T) {
	s := start(t, 80, 14).play("p")
	s.wantMode(editor.Normal)
	s.wantShapes(0)
	s.wantSelected()
	s.wantCanvas("")
	s.wantStatus(" NORMAL  0,0 │ Nothing to paste: c copies the selection, x cuts it")
	s.play("pp<Right>")
	s.wantShapes(0)
	s.wantStatus(" NORMAL  1,0 │ b box")

	// A selection is not disturbed by it, and neither is the drawing.
	s, _, _, _, notes := startScene(t)
	before := s.play("s").Screen()
	s.play("p")
	s.wantSelected(notes)
	s.wantShapes(4)
	s.wantStatus(" NORMAL  4,7  1 selected │ Nothing to paste")
	if after := s.play("<Left><Right>").Screen(); after != before {
		t.Errorf("screen after pasting nothing:\n%s\nwas:\n%s", after, before)
	}

	// Copying or cutting nothing leaves nothing to paste either.
	s.play("<Esc><Down*3>c")
	s.wantStatus(" NORMAL  4,10 │ Nothing selected")
	s.play("x")
	s.wantStatus(" NORMAL  4,10 │ Nothing selected")
	s.play("+")
	s.wantStatus(" NORMAL  4,10 │ Nothing selected")
	s.play("p")
	s.wantStatus(" NORMAL  4,10 │ Nothing to paste")
	s.wantShapes(4)
	s.wantSelected()
}

func TestCut(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.play("<Up*4>a<Right*10>a") // the api box and the line
	s.wantSelected(api, line)
	s.play("x")
	s.wantStatus(" NORMAL  14,3 │ Cut 2 shapes: p pastes at the cursor")
	s.wantSelected()
	s.wantShapes(2)
	s.wantCanvas(`

                    ┌─────────┐
                    │         │
                    │   db    │
                    │         │
                    └─────────┘

    notes
`)

	// Pasted back where the box was, the line is on the db box again.
	s.play("<Left*12><Up*2>p")
	s.wantCursorOn(2, 1)
	s.wantShapes(4)
	shapes := s.Editor.Doc().Shapes()
	if shapes[0] != diagram.Shape(db) || shapes[1] != diagram.Shape(notes) {
		t.Errorf("the shapes that were not cut are no longer first: %s", ids(shapes))
	}
	s.wantSelected(shapes[2], shapes[3])
	if id := shapes[2].ID(); id != 5 {
		t.Errorf("pasted box has ID %d, want a new one, 5", id)
	}
	s.wantCanvas(`

  ┌────◆────┐       ┌─────────┐
  │         │       │         │
  ◆   api   ◆───◆───┤   db    │
  │         │       │         │
  └────◆────┘       └─────────┘

    notes
`)

	// One shape is named. Cutting with nothing selected takes nothing, not
	// even the shape under the cursor, and leaves the clipboard alone.
	s.play("<Esc><Down*6><Right*2>sx")
	s.wantStatus(" NORMAL  4,7 │ Cut text \"notes\": p pastes at the cursor")
	s.wantShapes(3)
	s.play("<Up*4>x") // inside the api box
	s.wantStatus(" NORMAL  4,3 │ Nothing selected")
	s.wantShapes(3)
	s.play("<Down*6>p")
	s.wantShapes(4)
	if text, ok := s.Editor.Doc().Shapes()[3].(*diagram.Text); !ok || text.Content != "notes" || text.At != (diagram.Point{X: 4, Y: 9}) {
		t.Errorf("pasted after a cut that took nothing: %#v", s.Editor.Doc().Shapes()[3])
	}
}

// Copy and duplicate do no harm, so with nothing selected they take the
// shape under the cursor, as m and r do.
func TestCopyTakesTheShapeUnderTheCursor(t *testing.T) {
	s, api, _, _, notes := startScene(t)
	s.play("c")
	s.wantSelected(notes)
	s.wantStatus(" NORMAL  4,7  1 selected │ Copied text \"notes\": p pastes at the cursor")
	s.play("<Down*2>p")
	s.wantShapes(5)
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘

    notes

   ◆notes◆
`)

	// With a selection, it is the selection that is copied, wherever the
	// cursor is.
	s.play("<Esc><Up*6>s<Down*4>c")
	s.wantSelected(api)
	s.wantStatus(" NORMAL  4,7  1 selected │ Copied box \"api\": p pastes at the cursor")
}

func TestDuplicate(t *testing.T) {
	s, api, _, _, notes := startScene(t)
	s.play("c") // the text, to see that duplicating leaves the clipboard alone
	s.wantSelected(notes)

	s.play("<Esc><Up*4>+") // inside the api box, nothing selected
	s.wantShapes(5)
	copy1 := s.Editor.Doc().Shapes()[4].(*diagram.Box)
	s.wantSelected(copy1)
	if copy1.Rect != (diagram.Rect{X: 4, Y: 2, W: 11, H: 5}) || copy1.Label != "api" || copy1.ID() != 5 {
		t.Errorf("duplicate is %+v with ID %d, want it a step down and right of the original", copy1, copy1.ID())
	}
	if api.Rect != (diagram.Rect{X: 2, Y: 1, W: 11, H: 5}) {
		t.Errorf("the original moved to %+v", api.Rect)
	}
	// The cursor is on the copy where it was on the original.
	s.wantCursorOn(6, 4)
	s.wantStatus(" NORMAL  6,4  1 selected │ m move")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │ ┌────◆──┴─┐     │         │
  │ │       ──┼─────┤   db    │
  │ ◆   api   ◆     │         │
  └─┤         │     └─────────┘
    └────◆────┘
    notes
`)

	// Again: a copy of the copy, another step on. Then both are moved off.
	s.play("+")
	s.wantShapes(6)
	copy2 := s.Editor.Doc().Shapes()[5].(*diagram.Box)
	s.wantSelected(copy2)
	s.wantCursorOn(8, 5)
	if copy2.Rect != (diagram.Rect{X: 6, Y: 3, W: 11, H: 5}) {
		t.Errorf("second duplicate is %+v", copy2.Rect)
	}

	// Several shapes are duplicated together. One step on, the copy of the
	// first box would lie exactly on the second, so they go two steps.
	s.play("<Left*4><Up*2>a+") // adds the first copy
	s.wantShapes(8)
	both := s.Editor.Doc().Shapes()[6:]
	s.wantSelected(both...)
	s.wantCursorOn(8, 5)
	if a, b := both[0].(*diagram.Box).Rect, both[1].(*diagram.Box).Rect; a.X != 8 || a.Y != 4 || b.X != 10 || b.Y != 5 {
		t.Errorf("two boxes duplicated together are at %+v and %+v", a, b)
	}

	// p still pastes the text that was copied at the start.
	s.play("<Down*8>p")
	s.wantShapes(9)
	if text, ok := s.Editor.Doc().Shapes()[8].(*diagram.Text); !ok || text.Content != "notes" {
		t.Errorf("after duplicating, p pasted %#v, want the text copied before", s.Editor.Doc().Shapes()[8])
	}
}

// A paste that would land exactly on what it is a copy of, or off the
// canvas, goes next to where it was asked for and says why.
func TestPasteThatCannotLandAtTheCursor(t *testing.T) {
	s, api, _, _, _ := startScene(t)
	s.play("<Up*6><Left*2>c") // on the top left corner of the api box
	s.wantSelected(api)
	s.play("p")
	s.wantStatus(" NORMAL  2,1  1 selected │ Pasted a step aside: the same is already here")
	s.wantShapes(5)
	first := s.Editor.Doc().Shapes()[4].(*diagram.Box)
	s.wantSelected(first)
	if first.Rect != (diagram.Rect{X: 4, Y: 2, W: 11, H: 5}) {
		t.Errorf("pasted on its original: %+v, want it at 4,2", first.Rect)
	}
	s.play("p")
	if second := s.Editor.Doc().Shapes()[5].(*diagram.Box); second.Rect.X != 6 || second.Rect.Y != 3 {
		t.Errorf("pasted there again: %+v, want it at 6,3", second.Rect)
	}

	// In the far corner of the canvas the box does not fit at the cursor.
	s.play("<S-Right*60><S-Down*60>p")
	s.wantCursorOn(399, 199)
	s.wantStatus(" NORMAL ", "Pasted as near the cursor as there is room on the canvas")
	last := s.Editor.Doc().Shapes()[6].(*diagram.Box)
	s.wantSelected(last)
	if last.Rect != (diagram.Rect{X: 389, Y: 195, W: 11, H: 5}) {
		t.Errorf("pasted in the canvas corner: %+v", last.Rect)
	}
}
