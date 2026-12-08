package editor_test

import (
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
)

// longLabel draws a box from 2,1 to 19,6, sixteen columns by four rows
// inside, and types a label too long for one row into it.
const longLabel = "<Right*2><Down>b<Right*17><Down*5><Enter>Load balancer for the east region"

// theBox returns the only box of the drawing.
func (s *session) theBox() *diagram.Box {
	s.t.Helper()
	boxes := s.Editor.Doc().Boxes()
	if len(boxes) != 1 {
		s.t.Fatalf("the drawing has %d boxes, want 1", len(boxes))
	}
	return boxes[0]
}

func (s *session) wantLabel(want string) {
	s.t.Helper()
	if got := s.theBox().Label; got != want {
		s.t.Errorf("label is %q, want %q", got, want)
	}
}

// wantNoNote checks that the status line has the usual reminders and no
// message.
func (s *session) wantNoNote() {
	s.t.Helper()
	scr := s.Term.Screen()
	if got := scr.Row(scr.H - 1); strings.Contains(got, "fit") || strings.Contains(got, "ut:") {
		s.t.Errorf("status line %q, want no word about a cut label", got)
	}
}

func TestLabelWrapsAsItIsTyped(t *testing.T) {
	s := start(t, 60, 10).play("<Right*2><Down>b<Right*17><Down*5><Enter>Load balancer")
	s.wantCanvas(`

  ┌────────────────┐
  │                │
  │ Load balancer  │
  │                │
  │                │
  └────────────────┘
`)
	// The word that no longer fits goes to the next row, and both rows are
	// centred.
	s.play(" for")
	s.wantCanvas(`

  ┌────────────────┐
  │                │
  │ Load balancer  │
  │      for       │
  │                │
  └────────────────┘
`)
	s.wantCursor(12, 4)
	s.play(" the east region")
	s.wantCanvas(`

  ┌────────────────┐
  │ Load balancer  │
  │  for the east  │
  │     region     │
  │                │
  └────────────────┘
`)
	s.wantCursor(14, 4)
	s.wantNoNote()

	// The label is kept as typed: the rows are made when it is drawn.
	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantLabel("Load balancer for the east region")
	s.wantNoNote()
}

func TestEnterStartsANewLineInALabel(t *testing.T) {
	s := start(t, 60, 10).play("<Right*2><Down>b<Right*17><Down*5><Enter>one<Enter>")
	s.wantMode(editor.TypeLabel)
	s.wantCursor(11, 4)
	s.play("two three<Enter><Enter>")
	s.wantMode(editor.TypeLabel)
	s.wantCanvas(`

  ┌────────────────┐
  │      one       │
  │   two three    │
  │                │
  │                │
  └────────────────┘
`)
	s.wantCursor(11, 5)
	// Lines started and left empty at the end are dropped.
	s.play("<Esc>")
	s.wantLabel("one\ntwo three")
	s.wantCanvas(`

  ┌────────────────┐
  │                │
  │      one       │
  │   two three    │
  │                │
  └────────────────┘
`)
}

func TestResizeRewrapsTheLabel(t *testing.T) {
	const label = "Load balancer for the east region"
	s := start(t, 80, 10).play(longLabel + "<Esc>")

	// Wider: fewer, longer rows, still centred.
	s.play("r<Right*8>")
	s.wantCanvas(`

  ┌───────────◆────────────┐
  │                        │
  ◆ Load balancer for the  ◆
  │      east region       │
  │                        │
  └───────────◆────────────┘
`)
	s.wantStatus(" RESIZE  27,6  26x6 │ Enter done")

	// Narrower than it needs: the rows that fit, and word of what does not.
	s.play("<Left*14>")
	s.wantCanvas(`

  ┌────◆─────┐
  │   Load   │
  ◆ balancer ◆
  │ for the  │
  │   east…  │
  └────◆─────┘
`)
	s.wantStatus(` RESIZE  13,6  12x6 │ Label does not fit the box. Cut: "region"`)
	s.play("<Up*2>")
	s.wantCanvas(`

  ┌────◆─────┐
  ◆   Load   ◆
  │ balancer…│
  └────◆─────┘
`)
	s.wantStatus(` RESIZE  13,4  12x4 │ Label does not fit the box. Cut: "for the east region"`)
	s.play("<Enter>")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL ", `Label does not fit the box. Cut: "for the east region"`)
	s.wantLabel(label)

	// Nothing was lost: a box large enough shows all of it again.
	s.play("r<Right*30>")
	s.wantCanvas(`

  ┌───────────────────◆────────────────────┐
  ◆   Load balancer for the east region    ◆
  │                                        │
  └───────────────────◆────────────────────┘
`)
	s.wantNoNote()

	// Esc puts the size back, and with it the rows.
	s.play("<Esc>")
	s.wantCanvas(`

  ┌────◆─────┐
  ◆   Load   ◆
  │ balancer…│
  └────◆─────┘
`)
	s.wantLabel(label)
}

func TestLabelTooLongForItsBox(t *testing.T) {
	s := start(t, 70, 6).play("b<Right*7><Down*2><Enter>web")
	s.wantNoNote()

	// While it is typed the row being typed shows, and the status line says
	// what will not.
	s.play(" server")
	s.wantCanvas(`
┌──────┐
│…erver│
└──────┘
`)
	s.wantCursor(6, 1)
	s.wantStatus(` LABEL  6,1 │ Does not fit the box. Will be cut: "server"`)

	// Afterwards the box shows the start, with the cut marked.
	s.play("<Esc>")
	s.wantCanvas(`
┌──────┐
│ web… │
└──────┘
`)
	s.wantStatus(` NORMAL  7,2 │ Label does not fit the box. Cut: "server"`)
	s.wantLabel("web server")

	// The note goes with the next key and comes back when the box is
	// selected or edited.
	s.play("<Left*3>")
	s.wantNoNote()
	s.play("s")
	s.wantStatus(` NORMAL  4,2  1 selected │ Label does not fit the box. Cut: "server"`)
	s.play("<Esc>e")
	s.wantStatus(` LABEL  6,1 │ Does not fit the box. Will be cut: "server"`)

	// Shortened until it fits, the note goes.
	s.play("<BS*4>")
	s.wantCanvas(`
┌──────┐
│web se│
└──────┘
`)
	s.wantNoNote()
	s.play("<Esc>")
	s.wantNoNote()
}

func TestLabelInABoxWithNoInside(t *testing.T) {
	s := start(t, 70, 5).play("b<Right><Down><Enter>x")
	s.wantCanvas(`
┌┐
└┘
`)
	s.wantStatus(` LABEL  0,0 │ Does not fit the box. Will be cut: "x"`)
	// The keys that move the caret have nothing to go wrong on.
	s.play("<Up><Down><Home><End><Left><Right><Del><BS>yz<Enter>")
	s.play("<Esc>")
	s.wantStatus(` NORMAL  1,1 │ Label does not fit the box. Cut: "yz"`)
	s.wantLabel("yz")

	// Made large enough, it shows.
	s.play("r<Right*3><Down>")
	s.wantCanvas(`
┌─◆─┐
◆yz ◆
└─◆─┘
`)
	s.wantNoNote()
}

// A label with more rows than its box shows is scrolled through with the
// caret, the cut marked at whichever end has more.
func TestLongLabelScrollsWithTheCaret(t *testing.T) {
	s := start(t, 70, 10).play(longLabel + " and the west one too, both of them")
	s.wantCanvas(`

  ┌────────────────┐
  │ …for the east  │
  │ region and the │
  │ west one too,  │
  │  both of them  │
  └────────────────┘
`)
	s.wantCursor(17, 5)
	s.wantStatus(` LABEL  17,5 │ Does not fit the box. Will be cut: "both of them"`)

	// Up to the first row that shows, without scrolling.
	s.play("<Up*3>")
	s.wantCursor(17, 2)
	s.wantCanvas(`

  ┌────────────────┐
  │ …for the east  │
  │ region and the │
  │ west one too,  │
  │  both of them  │
  └────────────────┘
`)
	// One more scrolls a row.
	s.play("<Up>")
	s.wantCursor(17, 2)
	s.wantCanvas(`

  ┌────────────────┐
  │ Load balancer  │
  │  for the east  │
  │ region and the │
  │ west one too,… │
  └────────────────┘
`)
	// From the first row Up goes to the start, and from the last Down to
	// the end.
	s.play("<Up>")
	s.wantCursor(4, 2)
	s.play("<Down*3>")
	s.wantCursor(5, 5)
	s.play("<Down>") // scrolls again
	s.wantCursor(5, 5)
	s.play("<Down>")
	s.wantCursor(17, 5)
	s.wantCanvas(`

  ┌────────────────┐
  │ …for the east  │
  │ region and the │
  │ west one too,  │
  │  both of them  │
  └────────────────┘
`)

	s.play("<Esc>")
	s.wantCanvas(`

  ┌────────────────┐
  │ Load balancer  │
  │  for the east  │
  │ region and the │
  │ west one too,… │
  └────────────────┘
`)
	s.wantStatus(" NORMAL ", `Label does not fit the box. Cut: "both of them"`)
}

func TestCaretMovesInALabel(t *testing.T) {
	const label = "Load balancer for the east region"
	s := start(t, 70, 10).play(longLabel + "<Esc>")
	s.wantLabel(label)

	// e opens the label with the caret at its end.
	s.play("e")
	s.wantMode(editor.TypeLabel)
	s.wantCursor(14, 4)
	s.play("<Right>")
	s.wantCursor(14, 4)

	// Home and End are the ends of the row, Ctrl+A and Ctrl+E too.
	s.play("<Home>")
	s.wantCursor(8, 4)
	s.play("<End>")
	s.wantCursor(14, 4)
	s.play("<C-a>")
	s.wantCursor(8, 4)
	s.play("<C-e>")
	s.wantCursor(14, 4)

	// Left goes back over the break between two rows.
	s.play("<Home><Left>")
	s.wantCursor(17, 3)
	s.play("<Right>")
	s.wantCursor(8, 4)

	// Up and Down keep to the column as far as the rows allow.
	s.play("<Up>")
	s.wantCursor(8, 3)
	s.play("<Up>")
	s.wantCursor(8, 2)
	s.play("<Down*2><End><Up>")
	s.wantCursor(14, 3)

	// Characters go in where the caret is, and the rows are made again.
	s.play("<Home>only ")
	s.wantCanvas(`

  ┌────────────────┐
  │ Load balancer  │
  │  only for the  │
  │  east region   │
  │                │
  └────────────────┘
`)
	s.wantCursor(10, 3)

	// Backspace takes the character before the caret and Delete the one on
	// it.
	s.play("<BS*5><Del*4>")
	s.wantCanvas(`

  ┌────────────────┐
  │                │
  │ Load balancer  │
  │the east region │
  │                │
  └────────────────┘
`)
	s.wantCursor(3, 4)
	s.wantLabel("Load balancer the east region")

	// Enter breaks the line at the caret.
	s.play("<Right*3><Enter>")
	s.wantCanvas(`

  ┌────────────────┐
  │ Load balancer  │
  │      the       │
  │   east region  │
  │                │
  └────────────────┘
`)
	s.wantCursor(5, 4)
	s.wantLabel("Load balancer the\n east region")

	// Text pasted into the terminal goes in at the caret as well.
	s.press(input.Key{Code: input.Paste, Text: "far"})
	s.wantLabel("Load balancer the\nfar east region")

	// At the very start and the very end the keys have nothing to do.
	s.play("<Up*5><Left><BS>")
	s.wantCursor(4, 2)
	s.play("<Down*5><Right><Del>")
	s.wantCursor(18, 4)
	s.wantLabel("Load balancer the\nfar east region")

	// Ctrl+C puts back what was there when e was pressed.
	s.play("<C-c>")
	s.wantMode(editor.Normal)
	s.wantLabel(label)
}

func TestCaretMovesInAText(t *testing.T) {
	s := start(t, 40, 8).play("<Right*2><Down>tone<Enter>three")
	s.wantCursor(7, 2)

	// Up keeps to the column as far as the line above reaches.
	s.play("<Up>")
	s.wantCursor(5, 1)
	s.play("!")
	s.play("<Home>")
	s.wantCursor(2, 1)
	s.play("<BS><Left><Up>") // nothing before the start
	s.wantCursor(2, 1)
	s.play("<Down><Right*2>")
	s.wantCursor(4, 2)
	s.play("<Del>x<End>")
	s.wantCanvas(`

  one!
  thxee
`)
	s.wantCursor(7, 2)

	// Backspace at the start of a line joins it to the one above.
	s.play("<Home><BS>")
	s.wantCanvas(`

  one!thxee
`)
	s.wantCursor(6, 1)
	// Enter breaks it there again.
	s.play("<Enter>")
	s.wantCursor(2, 2)
	s.play("<Down><Down>") // from the last line Down goes to the end
	s.wantCursor(7, 2)

	s.play("<Esc>")
	text := s.Editor.Doc().Shapes()[0].(*diagram.Text)
	if text.Content != "one!\nthxee" {
		t.Errorf("text is %q", text.Content)
	}

	// Editing it again starts at the end, and Ctrl+C puts it back.
	s.play("e")
	s.wantCursor(7, 2)
	s.play("<Up><BS*9>gone<C-c>")
	if text.Content != "one!\nthxee" {
		t.Errorf("text after Ctrl+C is %q", text.Content)
	}
}

// Two lines of a text are not joined if the result would leave the canvas.
func TestJoiningLinesKeepsTheTextOnTheCanvas(t *testing.T) {
	s := startOn(t, diagram.New(12, 6), 80, 8).play("tabcdefgh<Enter>ijklmnop")
	s.play("<Home><BS>")
	s.wantStatus(" TEXT  0,1 │ No room: the two lines as one would run off the canvas")
	scr := s.Term.Screen()
	if a, b := scr.Row(0), scr.Row(1); !strings.HasPrefix(a, "abcdefgh  ") || !strings.HasPrefix(b, "ijklmnop  ") {
		t.Errorf("the lines show as %q and %q", a, b)
	}
	s.wantCursor(0, 1)
	// Shortened first, they fit.
	s.play("<Del*6><BS>")
	s.wantCursor(8, 0)
	s.play("<Esc>")
	if text := s.Editor.Doc().Shapes()[0].(*diagram.Text); text.Content != "abcdefghop" {
		t.Errorf("text is %q", text.Content)
	}
}

// A title wraps too, on the rows above the boxes inside.
func TestTitleWrapsAboveTheBoxesInside(t *testing.T) {
	s := start(t, 60, 12)
	s.play("<Right*4><Down*4>b<Right*6><Down*2><Enter>a<Esc>")   // 4,4 to 10,6
	s.play("<Left*8><Up*5>b<Right*14><Down*6><Enter>production") // 2,1 to 16,7
	s.wantCanvas(`

  ┌─────────────┐
  │ production  │
  │             │
  │ ┌─────┐     │
  │ │  a  │     │
  │ └─────┘     │
  └─────────────┘
`)
	s.play(" and test")
	s.wantCanvas(`

  ┌─────────────┐
  │ production  │
  │ and test    │
  │ ┌─────┐     │
  │ │  a  │     │
  │ └─────┘     │
  └─────────────┘
`)
	s.wantCursor(12, 3)
	s.wantNoNote()

	// A third row would run into the box inside, so it is cut instead.
	s.play(" clusters")
	s.wantStatus(" LABEL ", `Does not fit the box. Will be cut: "clusters"`)
	s.play("<Esc>")
	s.wantCanvas(`

  ┌─────────────┐
  │ production  │
  │ and test…   │
  │ ┌─────┐     │
  │ │  a  │     │
  │ └─────┘     │
  └─────────────┘
`)
	s.wantStatus(" NORMAL ", `Label does not fit the box. Cut: "clusters"`)
}

// Resizing several boxes says how many of their labels no longer fit.
func TestResizeSeveralBoxesWithLabels(t *testing.T) {
	s := start(t, 70, 8)
	s.play("b<Right*9><Down*3><Enter>first one<Esc>")
	s.play("<Right*3><Up*3>b<Right*9><Down*3><Enter>second<Esc>")
	s.play("s<Left*13>ar<Up>")
	s.wantCanvas(`
┌───◆────┐  ┌───◆────┐
◆ first… ◆  ◆ second ◆
└───◆────┘  └───◆────┘
`)
	s.wantStatus(" RESIZE ", `Label does not fit the box. Cut: "one"`)
	s.play("<Left*4>")
	s.wantCanvas(`
┌─◆──┐      ┌─◆──┐
◆fir…◆      ◆sec…◆
└─◆──┘      └─◆──┘
`)
	s.wantStatus(" RESIZE ", "2 labels do not fit their boxes and are cut")
	s.play("<Enter>")
	s.wantStatus(" NORMAL ", "2 labels do not fit their boxes and are cut")
}
