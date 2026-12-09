package editor_test

import (
	"slices"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// twoBoxes draws two boxes side by side and leaves the cursor on the right
// side of the first, at 12,3:
//
//	┌─────────┐       ┌─────────┐
//	│         │       │         │
//	│   api   │       │   db    │
//	│         │       │         │
//	└─────────┘       └─────────┘
const twoBoxes = "<Right*2><Down>b<Right*10><Down*4><Enter>api<Esc>" +
	"<Right*8><Up*4>b<Right*10><Down*4><Enter>db<Esc><Left*18><Up*2>"

// theLine returns the only line of the drawing.
func (s *session) theLine() *diagram.Line {
	s.t.Helper()
	var line *diagram.Line
	for _, sh := range s.Editor.Doc().Shapes() {
		if l, ok := sh.(*diagram.Line); ok {
			if line != nil {
				s.t.Fatal("the drawing has more than one line")
			}
			line = l
		}
	}
	if line == nil {
		s.t.Fatal("the drawing has no line")
	}
	return line
}

// wantLine checks the route of the only line of the drawing, given as x, y
// pairs.
func (s *session) wantLine(xy ...int) {
	s.t.Helper()
	var want []diagram.Point
	for i := 0; i < len(xy); i += 2 {
		want = append(want, diagram.Point{X: xy[i], Y: xy[i+1]})
	}
	if got := s.theLine().Points; !slices.Equal(got, want) {
		s.t.Errorf("line %v, want %v", got, want)
	}
}

// wantAttached checks which boxes the two ends of the only line are
// attached to, by their labels; "" is a free end.
func (s *session) wantAttached(start, end string) {
	s.t.Helper()
	var got [2]string
	for i, e := range s.theLine().Ends {
		if b := s.Editor.Doc().Box(e.Attach.Box); b != nil {
			got[i] = b.Label
		}
	}
	if got != [2]string{start, end} {
		s.t.Errorf("line is attached to %q, want %q", got, [2]string{start, end})
	}
}

// A line drawn from one box to another is attached to both, and stays on
// them when either is moved.
func TestLineBetweenBoxesFollowsThem(t *testing.T) {
	s := start(t, 70, 16).play(twoBoxes + "l<Right*8><Enter>")
	s.wantStatus(" NORMAL  20,3 │ Attached to box \"api\" and box \"db\"")
	s.wantAttached("api", "db")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘
`)

	// The db box, picked up by its far side, goes down and left.
	s.play("<Right*10>m<Down*2><Left*3>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├─┐  ┌────◆────┐
  │         │ │  │         │
  └─────────┘ └──◆   db    ◆
                 │         │
                 └────◆────┘
`)
	s.wantLine(12, 3, 14, 3, 14, 5, 17, 5)
	// Esc puts the line back with the box.
	s.play("<Esc>")
	s.wantLine(12, 3, 20, 3)
	s.wantAttached("api", "db")

	// The other box, the other way, and kept.
	s.play("<Esc><Left*24>m<Up><Left><Enter>")
	s.wantCanvas(`
 ┌────◆────┐
 │         │        ┌─────────┐
 ◆   api   ◆───┐    │         │
 │         │   └────┤   db    │
 └────◆────┘        │         │
                    └─────────┘
`)
	s.wantLine(11, 2, 15, 2, 15, 3, 20, 3)
	s.wantAttached("api", "db")

	// Both boxes at once: the line goes along as it is.
	s.play("<Esc>s<Right*19><Down>am<Right*3><Down><Enter><Esc>")
	s.wantLine(14, 3, 18, 3, 18, 4, 23, 4)
	s.wantCanvas(`

    ┌─────────┐
    │         │        ┌─────────┐
    │   api   ├───┐    │         │
    │         │   └────┤   db    │
    └─────────┘        │         │
                       └─────────┘
`)

	// Below the other box, where the line changes to the sides that face
	// each other, and back to be level with it, where it changes back
	// and is straight again.
	s.play("m<Down*6><Left*22><Enter>")
	s.wantCanvas(`

    ┌─────────┐
    │         │
    │   api   │
    │         │
    └──┬──────┘
       │
       │
 ┌────◆┴───┐
 │         │
 ◆   db    ◆
 │         │
 └────◆────┘
`)
	s.play("m<Up*7><Right*22><Enter><Esc>")
	s.wantLine(14, 3, 23, 3)
	s.wantCanvas(`

    ┌─────────┐        ┌─────────┐
    │         │        │         │
    │   api   ├────────┤   db    │
    │         │        │         │
    └─────────┘        └─────────┘
`)
	s.wantAttached("api", "db")
}

// It makes no difference where on the boxes the line was begun and ended:
// a line into a box is hidden in there, so it ends where it goes in.
func TestLineDrawnFromInsideOneBoxIntoAnother(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "<Left*4>l<Right*17><Down>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘
`)
	s.play("<Enter>")
	s.wantStatus(" NORMAL  25,4 │ Attached to box \"api\" and box \"db\"")
	s.wantLine(12, 3, 20, 3) // from the side of the one to the side of the other
	s.wantAttached("api", "db")
	s.play("m<Down*3><Left*2><Enter><Esc>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├──┐
  │         │  │  ┌─────────┐
  └─────────┘  │  │         │
               └──┤   db    │
                  │         │
                  └─────────┘
`)

	// A line begun inside a box and ended inside the same box is a line
	// in that box, attached to nothing.
	s = start(t, 70, 12).play(twoBoxes + "<Left*8>l<Right*6><Enter>")
	s.wantAttached("", "")
	s.wantLine(4, 3, 10, 3)
	s.wantStatus(" NORMAL  10,3 │ b box")
}

func TestArrowHeadsWhilePlacingALine(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "l<Right*8>")
	s.wantStatus(" LINE  20,3 │ ", "> < arrow heads")
	s.play("<gt>")
	// The preview shows the head where placing will leave it.
	withHead := `

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├──────►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘
`
	s.wantCanvas(withHead)
	s.wantMode(editor.PlaceLine)
	s.play("<lt>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   │◄─────►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘
`)
	s.play("<gt>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   │◄──────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘
`)
	s.play("<gt><lt><Enter>")
	s.wantCanvas(withHead)
	if ends := s.theLine().Ends; ends[0].Arrow || !ends[1].Arrow {
		t.Errorf("ends %+v, want a head on the second only", ends)
	}

	// The next line starts without heads, and a free end has its head on
	// its last cell.
	s.play("<Down*4>l<Right*6>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├──────►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘

                    ───────
`)
	s.play("<lt><Down><Tab><gt><Enter>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├──────►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘

                    ▲
                    └─────►
`)
}

func TestArrowHeadsOnSelectedLines(t *testing.T) {
	s := start(t, 80, 12).play(twoBoxes + "l<Right*8><Enter><Down*4><Left*4>l<Left*8><Enter>")
	s.wantShapes(4)
	shapes := s.Editor.Doc().Shapes()
	api, upper, lower := shapes[0], shapes[2].(*diagram.Line), shapes[3].(*diagram.Line)

	// The lower line was drawn from right to left: its end is on the left.
	s.play("s")
	s.wantSelected(lower)
	s.wantStatus(" NORMAL  8,7  1 selected │ ", "> < arrows")
	s.play("<gt>")
	s.wantStatus(" NORMAL  8,7  1 selected │ Arrow head on at 8,7: > end  < start")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘

        ◄───◆────
`)
	s.play("<lt>")
	s.wantStatus(" NORMAL  8,7  1 selected │ Arrow head on at 16,7: ")
	s.play("<gt>")
	s.wantStatus(" NORMAL  8,7  1 selected │ Arrow head off at 8,7: ")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───────┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘

        ────◆───►
`)

	// With several lines selected a key puts the head on all of them, or
	// takes it off if they all have it.
	s.play("<Up*4><Right*8>a")
	s.wantSelected(upper, lower)
	s.play("<lt>")
	s.wantStatus(" NORMAL │ Arrow head on at the start of 2 lines: > end  < start")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   │◄──◆───┤   db    │
  │         │       │         │
  └─────────┘       └─────────┘

        ────◆───►
`)
	s.play("<lt>")
	s.wantStatus(" NORMAL │ Arrow head off at the start of 2 lines: ")
	s.play("<gt>")
	s.wantStatus(" NORMAL  16,3  2 selected │ Arrow head on at the end of 2 lines: ")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├───◆──►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘

        ◄───◆────
`)
	if !upper.Ends[1].Arrow || !lower.Ends[1].Arrow || upper.Ends[0].Arrow || lower.Ends[0].Arrow {
		t.Errorf("ends %+v and %+v, want a head on the second end of both", upper.Ends, lower.Ends)
	}

	// A box has no ends. With a box and a line selected the line gets the
	// head.
	s.play("<Esc><Left*10>s<gt>")
	s.wantSelected(api)
	s.wantStatus(" NORMAL  6,3  1 selected │ Only lines have arrow heads: select a line")
	s.play("<Right*10>a<gt>")
	s.wantSelected(api, upper)
	if upper.Ends[1].Arrow {
		t.Errorf("ends %+v, want the head taken off", upper.Ends)
	}

	// With nothing selected the keys take the line under the cursor, and
	// say so if there is none.
	s.play("<Esc><lt>")
	s.wantSelected(upper)
	if !upper.Ends[0].Arrow {
		t.Errorf("ends %+v, want a head on the first end", upper.Ends)
	}
	s.play("<Esc><Down*6><gt>")
	s.wantStatus(" NORMAL  16,9 │ Nothing selected: ")
}

// Resizing a box leaves its lines where they are as far as it can.
func TestResizedBoxKeepsItsLines(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "l<Right*8><gt><Enter><Right*8>")
	s.play("r<Right*3><Down*2>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────◆──────┐
  │         │       │            │
  │   api   ├──────►│            │
  │         │       ◆     db     ◆
  └─────────┘       │            │
                    │            │
                    └─────◆──────┘
`)
	s.wantLine(12, 3, 20, 3)
	// The top left corner, down past the row the line is in: the line is
	// pushed along. Back up, it is where it was.
	s.play("<Tab*2><Down*3>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├───┐
  │         │   │   ┌─────◆──────┐
  └─────────┘   └──►◆     db     ◆
                    │            │
                    └─────◆──────┘
`)
	s.play("<Up*4>")
	s.wantLine(12, 3, 20, 3)
	s.play("<Down*4><Esc>")
	s.wantLine(12, 3, 20, 3)
	s.wantCanvas(`

  ┌─────────┐       ┌────◆────┐
  │         │       │         │
  │   api   ├──────►◆   db    ◆
  │         │       │         │
  └─────────┘       └────◆────┘
`)
}

// The end of a line slides along the side of the box it is on. Taken off
// the box it is free, and put on a box it is attached again.
func TestMovingTheEndOfAnAttachedLine(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "l<Right*8><gt><Enter><Left*2>")
	s.play("r")
	s.wantCursorOn(20, 3) // the end nearest the cursor
	s.play("<Down>")
	s.wantCursorOn(20, 4)
	s.wantAttached("api", "db")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├─◆─◆   │   db    │
  │         │   └─◆►│         │
  └─────────┘       └─────────┘
`)
	s.play("<Down>")
	s.wantStatus(" RESIZE │ No room: the end stays between the corners of this side")
	s.wantCursorOn(20, 4)

	// Away from the box.
	s.play("<Left>")
	s.wantStatus(" RESIZE │ Came off box \"db\": an end put on a box is attached to it")
	s.wantAttached("api", "")
	s.play("<Left>")
	s.wantCursorOn(18, 4)
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├─◆─◆   │   db    │
  │         │   └◆► │         │
  └─────────┘       └─────────┘
`)
	// And back to the cell next to it: when the change is finished the end
	// is brought onto the box and attached again.
	s.play("<Right>")
	s.wantAttached("api", "")
	s.play("<Enter>")
	s.wantStatus(" NORMAL  19,4  1 selected │ Attached to box \"api\" and box \"db\"")
	s.wantAttached("api", "db")
	s.wantLine(12, 3, 16, 3, 16, 4, 20, 4)

	// Esc puts the attachment back with the line.
	s.play("r<Left*3><Up>")
	s.wantAttached("api", "")
	s.play("<Esc>")
	s.wantAttached("api", "db")
	s.wantLine(12, 3, 16, 3, 16, 4, 20, 4)

	// Left free, the line stays behind when the box moves.
	s.play("r<Left*3><Enter>")
	s.wantStatus(" NORMAL  17,4  1 selected │ Attached to box \"api\"")
	s.play("<Esc><Right*8>m<Down*3><Enter><Esc>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├───┐
  │         │   └►  ┌─────────┐
  └─────────┘       │         │
                    │   db    │
                    │         │
                    └─────────┘
`)
}

// A box placed on the end of a line, or next to it, takes the line.
func TestBoxPlacedOnALineEndIsAttachedToIt(t *testing.T) {
	s := start(t, 70, 12).play("<Right*4><Down*3>l<Right*10><gt><Enter>")
	s.wantStatus(" NORMAL  14,3 │ b box")
	// One cell beyond the end: the preview shows the line pulled in, with
	// its head before the border.
	s.play("<Right><Up*2>b<Right*8><Down*4>")
	s.wantCanvas(`

               ┌───────┐
               │       │
    ──────────►│       │
               │       │
               └───────┘
`)
	s.play("<Enter>db<Esc>")
	s.wantAttached("", "db")
	s.wantLine(4, 3, 15, 3)

	// Around the other end: the line is cut back to the border, already
	// in the preview.
	s.play("<Left*23><Up*4>b<Right*6><Down*4>")
	s.wantCanvas(`

┌─────┐        ┌───────┐
│     │        │       │
│     ├───────►│  db   │
│     │        │       │
└─────┘        └───────┘
`)
	s.play("<Enter>api<Esc>")
	s.wantAttached("api", "db")
	s.wantLine(6, 3, 15, 3)

	s.play("m<Up><Left*2><Enter><Esc>")
	s.wantCanvas(`
┌─────┐
│     │        ┌───────┐
│ api ├───┐    │       │
│     │   └───►│  db   │
└─────┘        │       │
               └───────┘
`)
}

// A box moved or resized up to the end of a line takes the line, as a box
// placed there does: an end one cell short of the box is brought onto it
// when the change is finished.
func TestBoxMovedToALineEndIsAttachedToIt(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "<Down*4>l<Right*5><Enter>") // a line below the boxes, from 12,7 to 17,7
	s.wantAttached("", "")
	// The db box, down and left until the line ends one cell short of it.
	s.play("<Right*8><Up*4>m<Down*4><Left*2>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   │
  │         │
  └─────────┘     ┌────◆────┐
                  │         │
            ──────◆   db    ◆
                  │         │
                  └────◆────┘
`)
	s.play("<Enter>")
	s.wantStatus(" NORMAL │ Attached a line end to the box it is on now")
	s.wantAttached("", "db")
	s.wantLine(12, 7, 18, 7)
	s.play("<Esc>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   │
  │         │
  └─────────┘     ┌─────────┐
                  │         │
            ──────┤   db    │
                  │         │
                  └─────────┘
`)
	// The api box, made taller until its side is on the other end.
	s.play("<Left*12><Up*2>r<Down*3><Enter><Esc>")
	s.wantAttached("api", "db")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │         │
  │   api   │
  │         │     ┌─────────┐
  │         │     │         │
  │         ├─────┤   db    │
  └─────────┘     │         │
                  └─────────┘
`)
	s.play("<Right*10>m<Right*4><Up><Enter><Esc>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │         │
  │   api   │         ┌─────────┐
  │         │         │         │
  │         │    ┌────┤   db    │
  │         ├────┘    │         │
  └─────────┘         └─────────┘
`)
}

// A line stays where it is when its box is deleted, and is attached again
// to a box that is put there.
func TestDeletingAndPastingABoxWithALine(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Up*2>sx") // the db box, by its top left corner
	s.wantStatus(" NORMAL  20,1 │ Cut box \"db\"")
	s.wantAttached("api", "")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├───────►
  │         │
  └─────────┘
`)
	s.play("p")
	s.wantAttached("api", "db")
	s.play("m<Down*2><Enter><Esc>")
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├───┐   ┌─────────┐
  │         │   │   │         │
  └─────────┘   └──►│   db    │
                    │         │
                    └─────────┘
`)
	s.play("sd")
	s.wantAttached("api", "")
	s.wantLine(12, 3, 16, 3, 16, 5, 20, 5)
}

// Shapes copied together are attached to each other like the originals.
func TestCopiesOfJoinedShapesAreJoined(t *testing.T) {
	s := start(t, 70, 20).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Left*20><Up*3>v<Right*32><Down*6><Enter>c<Left*30><Down*3>p<Esc>")
	s.wantShapes(6)
	// The copy of the db box: its copy of the line follows it, and the
	// first line does not.
	s.play("<Right*20><Down*2>m<Down*2><Left*2><Enter><Esc>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├──────►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘



  ┌─────────┐
  │         │
  │   api   ├──┐  ┌─────────┐
  │         │  │  │         │
  └─────────┘  └─►│   db    │
                  │         │
                  └─────────┘
`)

	// A line copied without its boxes is attached to nothing, until it is
	// put down on a box.
	s.play("<Up*10><Left*4>sc<Down*4>p")
	s.wantShapes(7)
	copied := s.Editor.Selected()[0].(*diagram.Line)
	if copied.Ends[0].Attach.Box != 0 || copied.Ends[1].Attach.Box != 0 {
		t.Errorf("the copy is attached: %+v", copied.Ends)
	}
	s.play("m<Up*3><Left*4><Enter>")
	s.wantStatus(" NORMAL │ Attached 2 line ends to the boxes they are on now")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   ├──────►│   db    │
  │         ├───◆──►│         │
  └─────────┘       └─────────┘



  ┌─────────┐
  │         │
  │   api   ├──┐  ┌─────────┐
  │         │  │  │         │
  └─────────┘  └─►│   db    │
                  │         │
                  └─────────┘
`)
}

// A line that is moved by itself comes off its boxes.
func TestMovingALineOnItsOwn(t *testing.T) {
	s := start(t, 70, 12).play(twoBoxes + "l<Right*8><gt><Enter><Left*4>sm<Down>")
	s.wantAttached("", "")
	s.play("<Enter>")
	s.wantStatus(" NORMAL │ Attached 2 line ends to the boxes they are on now")
	s.wantAttached("api", "db")
	s.wantLine(12, 4, 20, 4)
	// Esc puts it back on its boxes.
	s.play("m<Up*5><Esc>")
	s.wantAttached("api", "db")
	// Moved away, it is a line that ends where it ends.
	s.play("m<Down*3><Right*2><Enter>")
	s.wantStatus(" NORMAL  18,7  1 selected │ m move")
	s.wantAttached("", "")
	s.play("<Esc><Up*4><Right*6>m<Up><Enter><Esc>")
	s.wantCanvas(`
                    ┌─────────┐
  ┌─────────┐       │         │
  │         │       │   db    │
  │   api   │       │         │
  │         │       └─────────┘
  └─────────┘

              ────────►
`)
}

// A line needs the cell next to the box it is on, so the box stops one
// cell short of the canvas edge on that side.
func TestBoxWithALineStopsShortOfTheCanvasEdge(t *testing.T) {
	s := startOn(t, diagram.New(36, 10), 70, 12).play(twoBoxes + "<Right*18>l<Right*3><gt><Enter>")
	s.wantAttached("db", "")
	s.play("<Left*5>m<Right*4>")
	s.wantStatus(" MOVE  32,3  +4,+0 │ ")
	s.play("<Right>")
	s.wantStatus(" MOVE │ No room: a line attached to the box needs a cell beside it")
	s.wantCanvas(`
                                    ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  ┌─────────┐           ┌────◆────┐ ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  │         │           │         │ ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  │   api   │           ◆   db    ◆►░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  │         │           │         │ ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  └─────────┘           └────◆────┘ ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
                                    ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
                                    ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
                                    ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
                                    ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
`)
	s.play("<Esc>r<Right*4>")
	s.wantStatus(" RESIZE  34,5  15x5 │ ")
	s.play("<Right>")
	s.wantStatus(" RESIZE │ No room: a line attached to the box needs a cell beside it")
	// A side without a line goes all the way to the edge.
	s.play("<Esc><Esc><Left*22>sm<Left*9>")
	s.wantStatus(" MOVE │ No room: the selection has reached the edge of the canvas")
	s.wantCursorOn(4, 3)
}

// A box moved onto the line between two others does not hide it: the line
// goes round, and goes back when the box has passed.
func TestLineGoesRoundABoxMovedOntoIt(t *testing.T) {
	s := start(t, 70, 16).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Left*5><Down*5>b<Right*2><Down*2><Enter>q<Esc>m<Up*6>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │  ┌◆┐  │         │
  │   api   ├─┐◆q◆┌►│   db    │
  │         │ │└◆┘│ │         │
  └─────────┘ │   │ └─────────┘
              └───┘
`)
	s.wantStatus(" MOVE", "Enter done")
	s.wantAttached("api", "db")
	s.play("<Up*3>")
	s.wantLine(12, 3, 20, 3)
	s.play("<Down><Enter><Esc>")
	s.wantCanvas(`

  ┌─────────┐  ┌─┐  ┌─────────┐
  │         │  │q│  │         │
  │   api   ├─┐└─┘┌►│   db    │
  │         │ │   │ │         │
  └─────────┘ └───┘ └─────────┘
`)
	s.wantAttached("api", "db")
}

// So does it round a new box drawn on it.
func TestLineGoesRoundABoxDrawnOnIt(t *testing.T) {
	s := start(t, 70, 16).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Left*5><Up>b<Right*2><Down*2><Enter>q<Esc>")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │  ┌─┐  │         │
  │   api   ├─┐│q│┌►│   db    │
  │         │ │└─┘│ │         │
  └─────────┘ │   │ └─────────┘
              └───┘
`)
	s.wantAttached("api", "db")
}

// Where boxes leave a line no way round, it passes behind one of them, the
// short way, and the status line says so.
func TestLineWithNoWayRoundSaysSo(t *testing.T) {
	s := startOn(t, diagram.New(70, 7), 70, 8).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Left*5><Up*3>b<Right*2><Down*6><Enter>q<Esc>")
	s.wantCanvas(`
               ┌─┐
  ┌─────────┐  │ │  ┌─────────┐
  │         │  │ │  │         │
  │   api   ├──┤q├─►│   db    │
  │         │  │ │  │         │
  └─────────┘  │ │  └─────────┘
               └─┘
`)
	// The db box, down a row: its line is routed again, and still has
	// nowhere to go but behind the box in the middle.
	s.play("<Right*8><Up*3>m<Down>")
	s.wantStatus(" MOVE", "No way round: a line passes behind a box")
	s.wantCanvas(`
               ┌─┐
  ┌─────────┐  │ │
  │         │  │ │  ┌────◆────┐
  │   api   ├──┤q├┐ │         │
  │         │  │ │└►◆   db    ◆
  └─────────┘  │ │  │         │
               └─┘  └────◆────┘
`)
	s.play("<Enter>")
	s.wantStatus(" NORMAL", "No way round: a line passes behind a box")
	s.wantAttached("api", "db")
}

// A box dragged right against another, over the cell where its line leaves
// it, does not send the line through the other box: the end of the line
// goes along the side to a cell that it can leave through, and the line
// goes round.
func TestLineLeavesABoxDraggedAgainstAnother(t *testing.T) {
	s := start(t, 60, 20).play("<Right*4><Down>b<Right*12><Down*2><Enter>gateway<Esc>" +
		"<Down*8>b<Left*12><Down*2><Enter>users db<Esc>" +
		"<Right*18><Up*9>b<Right*10><Down*2><Enter>cache<Esc>" +
		"<Left*22><Up*3>l<Down*8><gt><Enter>")
	s.wantCanvas(`

    ┌───────────┐
    │  gateway  │
    └─────┬─────┘
          │           ┌─────────┐
          │           │  cache  │
          │           └─────────┘
          │
          │
          │
          ▼
    ┌───────────┐
    │ users db  │
    └───────────┘
`)
	s.play("<Press 8,2><Drag 24,2>")
	s.wantStatus(" MOVE", "Enter done")
	s.play("<Release 24,2><Esc>")
	s.wantCanvas(`

                    ┌───────────┐
                    │  gateway  │
                    └┬──────────┘
                     │┌─────────┐
          ┌──────────┘│  cache  │
          │           └─────────┘
          │
          │
          │
          ▼
    ┌───────────┐
    │ users db  │
    └───────────┘
`)
	s.wantAttached("gateway", "users db")
	// The same with the keys, and back: the line is as it was drawn.
	s.play("u")
	s.play("<Click 8,2>m<Right*16>")
	s.wantStatus(" MOVE", "Enter done")
	s.wantLine(21, 3, 21, 5, 10, 5, 10, 11)
	s.play("<Left*16><Enter>")
	s.wantLine(10, 3, 10, 11)
}

// A box pasted onto a line is left on it: it has been put down to be moved
// on. The line makes way with the first step the box is moved by.
func TestLineMakesWayForAPastedBoxOnceItMoves(t *testing.T) {
	s := start(t, 70, 16).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Left*5><Down*5>b<Right*2><Down*2><Enter>q<Esc>sc<Left*2><Up*8>p")
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │  ┌◆┐  │         │
  │   api   ├──◆q◆─►│   db    │
  │         │  └◆┘  │         │
  └─────────┘       └─────────┘


               ┌─┐
               │q│
               └─┘
`)
	s.wantLine(12, 3, 20, 3)
	s.play("m<Down>")
	s.wantCanvas(`

  ┌─────────┐ ┌───┐ ┌─────────┐
  │         │ │   │ │         │
  │   api   ├─┘┌◆┐└►│   db    │
  │         │  ◆q◆  │         │
  └─────────┘  └◆┘  └─────────┘


               ┌─┐
               │q│
               └─┘
`)
	s.play("<Enter><Esc>")
	s.wantAttached("api", "db")
}

// A box moved past the box at the other end of its line has the line on
// the side that faces that box now, and so has the other box.
func TestLineChangesSidesWhenItsBoxGoesPast(t *testing.T) {
	s := start(t, 70, 16).play(twoBoxes + "l<Right*8><gt><Enter>")
	s.play("<Left*14>m<Right*33>")
	s.wantCanvas(`

                    ┌─────────┐    ┌────◆────┐
                    │         │    │         │
                    │   db    │◄───◆   api   ◆
                    │         │    │         │
                    └─────────┘    └────◆────┘
`)
	// Under it, the bottom of the one and the top of the other.
	s.play("<Down*7><Left*15>")
	s.wantCanvas(`

                    ┌─────────┐
                    │         │
                    │   db    │
                    │         │
                    └─────────┘
                         ▲
                         │
                    ┌────◆────┐
                    │         │
                    ◆   api   ◆
                    │         │
                    └────◆────┘
`)
	// Esc puts the line back on the sides it was drawn to.
	s.play("<Esc>")
	s.wantLine(12, 3, 20, 3)
	s.play("m<Right*33><Down*7><Left*15>")
	s.play("<Enter><Esc>")
	s.wantAttached("api", "db")
}

// fiveBoxes draws api in the middle of web, db, auth and log, with a line
// from web to api and one from api to each of the others, and leaves the
// cursor on api.
const fiveBoxes = "<Right*26><Down>b<Right*8><Down*4><Enter>auth<Esc>" +
	"<Left*32><Down*4>b<Right*8><Down*4><Enter>web<Esc>" +
	"<Right*16><Up*4>b<Right*8><Down*4><Enter>api<Esc>" +
	"<Right*16><Up*4>b<Right*8><Down*4><Enter>db<Esc>" +
	"<Left*32><Down*4>b<Right*8><Down*4><Enter>log<Esc>" +
	"<Left*24><Up*10>l<Right*16><gt><Enter>" +
	"<Right*8>l<Right*16><gt><Enter>" +
	"<Left*20><Up*2>l<Up*4><gt><Enter>" +
	"<Down*8>l<Down*4><gt><Enter><Up*6>"

// crossesOffBoxes reports whether a cross shows anywhere on the canvas but
// on the border of a box, with the view at the top left corner.
func (s *session) crossesOffBoxes() bool {
	scr := s.Term.Screen()
	for y := 0; y < scr.H-1; y++ {
	cells:
		for x, ch := range []rune(scr.Row(y)) {
			if ch != '┼' {
				continue
			}
			for _, b := range s.Editor.Doc().Boxes() {
				if b.OnEdge(diagram.Point{X: x, Y: y}) {
					continue cells
				}
			}
			return true
		}
	}
	return false
}

// Lines that cross are not joined: the one going down is unbroken and the
// one going across has a gap, at every step of a move. No line crosses
// another right behind its arrow head.
func TestLinesThatCrossShowAGap(t *testing.T) {
	s := start(t, 76, 26).play(fiveBoxes)
	s.wantView(0, 0)
	s.play("m")
	for n := 1; n <= 38; n++ {
		s.play("<Right>")
		if s.crossesOffBoxes() {
			t.Fatalf("api moved right by %d: lines are joined where they cross\n%s", n, s.Screen())
		}
	}
	s.play("<Enter><Esc>")
	s.wantCanvas(`

                          ┌───────┐
                          │       │
                          │ auth  │
                          │       │
                          └───────┘
                              ▲
                              │                 ┌───────────┐
                              └─────────────────│───────────│───────┐
  ┌───────┐                                     │ ┌───────┐ │   ┌───┴───┐
  │       │                                     │ │       │ │   │       │
  │  web  ├─────────────────────────────────────┘ │  db   │ └──►│  api  │
  │       │                                       │       │◄────┤       │
  └───────┘                                       └───────┘     └───┬───┘
                                                                    │
                              ┌─────────────────────────────────────┘
                              ▼
                          ┌───────┐
                          │       │
                          │  log  │
                          │       │
                          └───────┘
`)
}

// A line that ends on another is joined to it, right next to a line that
// only crosses, and stays joined when a box at the end of that line moves.
func TestJunctionNextToACrossing(t *testing.T) {
	s := start(t, 76, 28)
	s.play("<Right*32><Down>b<Right*8><Down*4><Enter>auth<Esc>")
	s.play("<Left*38><Down*3>b<Right*8><Down*4><Enter>web<Esc>")
	s.play("<Right*48><Up*4>b<Right*8><Down*4><Enter>api<Esc>")
	s.play("<Left*52><Down*2>b<Right*8><Down*4><Enter>log<Esc>")
	s.play("<Right*10><Down*2>b<Right*8><Down*4><Enter>db<Esc>")
	s.play("<Left*30><Up*14>l<Right*48><gt><Enter>")          // web to api
	s.play("<Left*22><Up*5>l<Down*15><gt><Enter>")            // auth to db, across it
	s.play("<Left><Up*10>l<Left*13><Down*6><Tab><gt><Enter>") // from that line to log
	s.wantView(0, 0)
	s.wantCanvas(`

                                ┌───────┐
                                │       │
                                │ auth  │
                                │       │
                                └───┬───┘
                                    │
                                    │
  ┌───────┐                         │                     ┌───────┐
  │       │                         │                     │       │
  │  web  ├────────────────────────┬│────────────────────►│  api  │
  │       │                        ││                     │       │
  └───────┘                        ││                     └───────┘
                                   ││
              ┌───────┐            ││
              │       │            ││
              │  log  │◄───────────┘│
              │       │             │
              └───────┘             │
                                    ▼
                                ┌───────┐
                                │       │
                                │  db   │
                                │       │
                                └───────┘
`)
	s.play("<Right*40><Up*6>sm<Up*6><Enter><Esc>") // api, up
	s.wantCanvas(`

                                ┌───────┐
                                │       │                 ┌───────┐
                                │ auth  │                 │       │
                                │       │     ┌──────────►│  api  │
                                └───┬───┘     │           │       │
                                    │         │           └───────┘
                                    │         │
  ┌───────┐                         │         │
  │       │                         │         │
  │  web  ├────────────────────────┬│─────────┘
  │       │                        ││
  └───────┘                        ││
                                   ││
              ┌───────┐            ││
              │       │            ││
              │  log  │◄───────────┘│
              │       │             │
              └───────┘             │
                                    ▼
                                ┌───────┐
                                │       │
                                │  db   │
                                │       │
                                └───────┘
`)
	s.play("<Left*26><Up*2>sm<Right*10><Enter><Esc>") // auth, to the right
	s.wantCanvas(`

                                          ┌───────┐
                                          │       │       ┌───────┐
                                          │ auth  │       │       │
                                          │       │ ┌────►│  api  │
                                          └───┬───┘ │     │       │
                                    ┌─────────┘     │     └───────┘
                                    │               │
  ┌───────┐                         │               │
  │       │                         │               │
  │  web  ├────────────────────────┬│───────────────┘
  │       │                        ││
  └───────┘                        ││
                                   ││
              ┌───────┐            ││
              │       │            ││
              │  log  │◄───────────┘│
              │       │             │
              └───────┘             │
                                    ▼
                                ┌───────┐
                                │       │
                                │  db   │
                                │       │
                                └───────┘
`)
}
