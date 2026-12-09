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

// grid says what the grid of the drawing is and where its guides are.
func (s *session) grid() string {
	doc := s.Editor.Doc()
	g := doc.Grid()
	out := fmt.Sprintf("%dx%d", g.X, g.Y)
	if g.On {
		out += " on"
	} else {
		out += " off"
	}
	if g.Ruler {
		out += " ruler"
	}
	if at := doc.Guides(diagram.Across); len(at) > 0 {
		out += fmt.Sprint(" columns ", at)
	}
	if at := doc.Guides(diagram.Down); len(at) > 0 {
		out += fmt.Sprint(" rows ", at)
	}
	return out
}

func (s *session) wantGrid(want string) {
	s.t.Helper()
	if got := s.grid(); got != want {
		s.t.Errorf("the grid is %s, want %s", got, want)
	}
}

func (s *session) wantBoxes(want string) {
	s.t.Helper()
	if got := s.boxes(); got != want {
		s.t.Errorf("the boxes are at %s, want %s", got, want)
	}
}

// # asks what to do about the grid, and one more key says it. Each thing
// done is one change, and a key that means nothing is none.
func TestGridKeys(t *testing.T) {
	s := start(t, 130, 12)
	s.goTo(5, 3).wantGrid("4x2 off")
	s.play("#").wantMode(editor.Grid)
	s.wantStatusLine(" GRID  5,3  grid 4x2 off │ g grid on/off  s spacing  c guide on this column  r guide on this row  u ruler on/off  Esc cancel")
	for _, k := range []string{"<Esc>", "x", "<Enter>", "G", "<Right>", "#"} {
		s.play(k).wantMode(editor.Normal)
		s.wantStatus(" NORMAL  5,3 │ b box")
		s.wantGrid("4x2 off")
		s.wantHistory(0, 0)
		s.play("#")
	}
	s.play("g").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  5,3 │ Grid on, 4x2: what is drawn, moved or resized lands on it")
	s.wantGrid("4x2 on")
	s.wantHistory(1, 0)
	s.play("#").wantStatus(" GRID  5,3  grid 4x2 on │ g grid on/off")
	s.play("g").wantStatusLine(" NORMAL  5,3 │ Grid off: shapes go to any cell")
	s.wantGrid("4x2 off")
	s.wantHistory(2, 0)

	// The spacing is typed, with the one there is to start from.
	s.play("#s").wantMode(editor.Spacing)
	s.wantStatusLine(" GRID │ Enter set  Esc cancel │ Grid spacing, columns x rows: 4x2")
	s.wantCursor(65, 11)
	s.play("<Esc>").wantMode(editor.Normal)
	s.wantGrid("4x2 off")
	s.play("#s<BS*3>8x4<Enter>").wantMode(editor.Normal)
	s.wantStatusLine(" NORMAL  5,3 │ Grid spacing 8x4: the grid is off, # g turns it on")
	s.wantGrid("8x4 off")
	s.wantHistory(3, 0)
	s.play("#g").wantStatusLine(" NORMAL  5,3 │ Grid on, 8x4: what is drawn, moved or resized lands on it")
	s.wantHistory(4, 0)
	for _, tt := range []struct{ typed, grid, says string }{
		{"6", "6x6 on", "Grid spacing 6x6: a line every 6 columns and every 6 rows"},
		{"<Space>3<Space>X<Space>2<Space>", "3x2 on", "Grid spacing 3x2: a line every 3 columns and every 2 rows"},
		{"1x1", "1x1 on", "Grid spacing 1x1: a line every column and every row"},
		{"1000x1", "1000x1 on", "Grid spacing 1000x1: a line every 1000 columns and every row"},
		{"0x4", "1000x1 on", "Not a spacing: type columns x rows, such as 8x4, each from 1 to 1000"},
		{"4x1001", "1000x1 on", "Not a spacing"},
		{"4x", "1000x1 on", "Not a spacing"},
		{"x4", "1000x1 on", "Not a spacing"},
		{"four", "1000x1 on", "Not a spacing"},
		{"4x2x1", "1000x1 on", "Not a spacing"},
		{"-4x2", "1000x1 on", "Not a spacing"},
		{"4x2", "4x2 on", "Grid spacing 4x2: a line every 4 columns and every 2 rows"},
	} {
		s.play("#s<C-u>" + tt.typed + "<Enter>").wantMode(editor.Normal)
		s.wantStatus(" NORMAL  5,3 │ " + tt.says)
		s.wantGrid(tt.grid)
		// The points of the grid show, except those of a grid that has
		// one in every cell.
		if got, want := strings.Contains(s.canvas(), "·"), tt.grid != "1x1 on"; got != want {
			t.Errorf("with a grid of %s, whether its points show is %v, want %v", tt.grid, got, want)
		}
	}
	s.wantHistory(9, 0)
	// Nothing typed is nothing to set: Esc is the way out.
	s.play("#s<C-u><Enter>").wantMode(editor.Spacing)
	s.play("<Esc>").wantGrid("4x2 on")

	// Guides go on the column and on the row of the cursor, and the same
	// key there takes one away again.
	s.play("#c").wantStatusLine(" NORMAL  5,3 │ Guide on column 5: # c here again removes it")
	s.play("#r").wantStatusLine(" NORMAL  5,3 │ Guide on row 3: # r here again removes it")
	s.wantGrid("4x2 on columns [5] rows [3]")
	s.goTo(20, 3).play("#c").wantGrid("4x2 on columns [5 20] rows [3]")
	s.play("#r").wantStatusLine(" NORMAL  20,3 │ Removed the guide on row 3")
	s.goTo(5, 6).play("#c").wantStatusLine(" NORMAL  5,6 │ Removed the guide on column 5")
	s.wantGrid("4x2 on columns [20]")
	s.wantHistory(14, 0)
	s.play("#g").wantStatusLine(" NORMAL  5,6 │ Grid off: shapes go to any cell, and the guides only show")
	s.play("#r").wantStatusLine(" NORMAL  5,6 │ Guide on row 6: shapes land on it while the grid is on, # g")
	s.play("#g").wantStatusLine(" NORMAL  5,6 │ Grid on, 4x2: what is drawn, moved or resized lands on it and on the guides")
	s.play("#r#g#g").wantStatusLine(" NORMAL  5,6 │ Grid on, 4x2: what is drawn, moved or resized lands on it and on the guide")

	// The rulers.
	s.play("#u").wantStatusLine(" NORMAL  5,6 │ Rulers on: columns along the top, rows down the left")
	s.wantGrid("4x2 on ruler columns [20]")
	s.play("#u").wantStatusLine(" NORMAL  5,6 │ Rulers off")
	s.wantGrid("4x2 on columns [20]")

	// With something selected the keys are the same.
	s.play("<Esc>b<Right><Down><Enter><Esc>s").wantStatus(" NORMAL  8,8  1 selected │ ")
	s.play("#").wantStatus(" GRID  8,8  grid 4x2 on │ ")
	s.play("g").wantStatus(" NORMAL  8,8  1 selected │ Grid off")
}

// The reminders of Grid mode give way as the screen narrows, the way out
// last.
func TestGridReminders(t *testing.T) {
	s := start(t, 130, 6)
	s.play("#")
	for _, tt := range []struct {
		w    int
		want string
	}{
		{130, " GRID  0,0  grid 4x2 off │ g grid on/off  s spacing  c guide on this column  r guide on this row  u ruler on/off  Esc cancel"},
		{124, " GRID  0,0  grid 4x2 off │ g grid on/off  s spacing  c guide on this column  r guide on this row  u ruler on/off  Esc cancel"},
		{123, " GRID  0,0  grid 4x2 off │ g grid on/off  s spacing  c column guide  r row guide  u ruler  Esc cancel"},
		{101, " GRID  0,0  grid 4x2 off │ g grid on/off  s spacing  c column guide  r row guide  u ruler  Esc cancel"},
		{100, " GRID  0,0  grid 4x2 off │ g grid  s spacing  c r guide  u ruler  Esc cancel"},
		{76, " GRID  0,0  grid 4x2 off │ g grid  s spacing  c r guide  u ruler  Esc cancel"},
		{75, " GRID  0,0  grid 4x2 off │ g grid  s spacing  c r guide  u ruler"},
		{64, " GRID  0,0  grid 4x2 off │ g grid  s spacing  c r guide  u ruler"},
		{63, " GRID  0,0  grid 4x2 off │ g s c r u  Esc cancel"},
		{48, " GRID  0,0  grid 4x2 off │ g s c r u  Esc cancel"},
		{47, " GRID  0,0  grid 4x2 off │ Esc cancel"},
		{37, " GRID  0,0  grid 4x2 off │ Esc cancel"},
		{36, " GRID  0,0  grid 4x2 off"},
		{24, " GRID  0,0  grid 4x2 off"},
		{23, "GRID 0,0 grid 4x2 off"},
		{21, "GRID 0,0 grid 4x2 off"},
		{20, " GRID"},
		{5, " GRID"},
		{4, "GRID"},
	} {
		s.play(fmt.Sprintf("<Resize %dx6>", tt.w)).wantStatusLine(tt.want)
	}
	// The spacing is typed in the status line, which makes room for it.
	s.play("<Resize 130x6>s")
	for _, tt := range []struct {
		w    int
		want string
		x    int
	}{
		{66, " GRID │ Enter set  Esc cancel │ Grid spacing, columns x rows: 4x2", 65},
		{65, " GRID │ Grid spacing, columns x rows: 4x2", 41},
		{42, " GRID │ Grid spacing, columns x rows: 4x2", 41},
		{41, " Grid spacing, columns x rows: 4x2", 34},
		{35, " Grid spacing, columns x rows: 4x2", 34},
		{34, " 4x2", 4},
		{5, " 4x2", 4},
		{4, "4x2", 3},
	} {
		s.play(fmt.Sprintf("<Resize %dx6>", tt.w)).wantStatusLine(tt.want)
		s.wantCursor(tt.x, 5)
	}
}

// With the grid on a box starts on the grid point nearest the cursor, and
// the arrow keys take its other corner from one grid line to the next.
func TestBoxIsDrawnOnTheGrid(t *testing.T) {
	s := start(t, 64, 12)
	s.goTo(5, 3).play("#g")
	// Column 4 is nearer than 8, and of rows 2 and 4, as near as each
	// other, it is the first.
	s.play("b").wantStatusLine(" BOX  4,2  1x1 │ Starts on the grid: # g turns the grid off")
	s.play("<Right>").wantStatus(" BOX  8,2  5x1 │ Enter place")
	s.play("<Down>").wantStatus(" BOX  8,4  5x3 │ ")
	// A jump goes as far as a jump, 8 columns or 4 rows, and on to a line.
	s.play("<S-Right>").wantStatus(" BOX  16,4  13x3 │ ")
	s.play("<Left>").wantStatus(" BOX  12,4  9x3 │ ")
	s.play("<S-Down>").wantStatus(" BOX  12,8  9x7 │ ")
	s.play("<Up*2>").wantStatus(" BOX  12,4  9x3 │ ")
	s.play("<Enter>api<Esc>").wantBoxes("4,2 9x3")
	s.wantCanvas(`
·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·

·   ┌───────┐   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
    │  api  │
·   └───────┘   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·

·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·

·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·

·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·`)

	// A cursor that is on the grid already stays where it is, and a
	// corner goes to a guide as it does to a line of the grid.
	s.goTo(22, 6).play("#c").goTo(16, 6).play("b").wantStatus(" BOX  16,6  1x1 │ Enter place")
	s.play("<Right>").wantStatus(" BOX  20,6  5x1 │ ")
	s.play("<Right>").wantStatus(" BOX  22,6  7x1 │ ")
	s.play("<Right>").wantStatus(" BOX  24,6  9x1 │ ")
	s.play("<Left*2><Down><Enter><Esc>").wantBoxes("4,2 9x3  16,6 5x3")

	// With the grid off the same keys go from cell to cell, from where
	// the cursor is.
	s.play("#g").goTo(31, 3).play("b<Right><Down><Enter><Esc>").wantBoxes("4,2 9x3  16,6 5x3  31,3 2x2")
}

func TestBoxAtTheEndOfTheGrid(t *testing.T) {
	s := startOn(t, diagram.New(30, 9), 100, 12)
	// The last lines are on column 28 and row 8, and there is nothing
	// past them to go to.
	s.goTo(27, 7).play("#gb").wantStatus(" BOX  28,6  1x1 │ Starts on the grid")
	s.play("<Right>").wantStatusLine(" BOX  28,6  1x1 │ No grid line or guide further that way: # g turns the grid off")
	s.play("<Down>").wantStatus(" BOX  28,8  1x3 │ Enter place")
	s.play("<Down>").wantStatus(" BOX  28,8  1x3 │ No grid line or guide further that way")
	s.play("<S-Left>").wantStatus(" BOX  20,8  9x3 │ ")
	s.play("<S-Up*3>").wantStatus(" BOX  20,0  9x7 │ No grid line or guide further that way")
	s.play("<Enter><Esc>").wantBoxes("20,0 9x7")
}

// A line that starts on a box, or right beside one, starts there, so that
// it is attached; anywhere else it starts on the grid. Its end goes from
// line to line the way the arrow points and stays level otherwise.
func TestLineIsDrawnOnTheGrid(t *testing.T) {
	s := start(t, 64, 12)
	s.goTo(4, 2).play("b<Right*8><Down*4><Enter>api<Esc>")
	s.goTo(24, 2).play("b<Right*8><Down*4><Enter>db<Esc>").wantBoxes("4,2 9x5  24,2 9x5")
	s.play("#g")

	// From the middle of a side, which is on no line of the grid.
	s.goTo(12, 3).play("l").wantStatus(" LINE  12,3 │ Enter place")
	s.play("<gt><Right>").wantStatus(" LINE  16,3 │ ")
	s.play("<Right*2>").wantStatus(" LINE  24,3 │ ")
	s.play("<Enter>").wantStatus(" NORMAL  24,3 │ Attached to box \"api\" and box \"db\"")
	s.wantLine(12, 3, 24, 3)
	s.wantAttached("api", "db")

	// From the cell beside a box: the end is brought onto the box.
	s.play("u").goTo(13, 5).play("l<Right><Down><Enter>")
	s.wantLine(12, 5, 16, 5, 16, 6)
	s.wantAttached("api", "")

	// From open canvas: the nearest grid point.
	s.play("u").goTo(15, 9).play("l").wantStatus(" LINE  16,8 │ Starts on the grid")
	s.play("<Right*2><Down><Enter>")
	s.wantLine(16, 8, 24, 8, 24, 10)
	s.wantAttached("", "")
}

// box57 is a box drawn with the grid off, on no line of it: columns 5 to
// 11 and rows 3 to 6. The grid is then turned on, and the box selected.
func box57(t *testing.T, w, h int) *session {
	t.Helper()
	s := start(t, w, h)
	s.goTo(5, 3).play("b<Right*6><Down*3><Enter>a<Esc>#gs")
	s.wantBoxes("5,3 7x4")
	s.wantStatus(" NORMAL  11,6  1 selected │ ")
	return s
}

// What is moved stops with its left edge, or its top, on a line of the
// grid, and with either edge on a guide.
func TestMoveLandsOnTheGrid(t *testing.T) {
	s := box57(t, 100, 14)
	before, shot := s.drawing(), s.shot()
	s.play("m<Right>").wantStatus(" MOVE  14,6  +3,+0 │ Enter done")
	s.wantBoxes("8,3 7x4")
	s.play("<Right>").wantStatus(" MOVE  18,6  +7,+0 │ ")
	s.play("<Down>").wantStatus(" MOVE  18,7  +7,+1 │ ")
	s.wantBoxes("12,4 7x4")
	s.play("<Up>").wantStatus(" MOVE  18,5  +7,-1 │ ")
	s.play("<S-Right>").wantStatus(" MOVE  26,5  +15,-1 │ ")
	s.play("<S-Down>").wantStatus(" MOVE  26,9  +15,+3 │ ")
	s.wantBoxes("20,6 7x4")
	// Esc puts it back where it was, off the grid as it was.
	s.play("<Esc>").wantBoxes("5,3 7x4")
	if got := s.drawing(); got != before || s.shot() != shot {
		t.Errorf("after Esc the drawing is\n%s\nand the screen\n%v\nwant\n%s\nand\n%v", got, s.shot(), before, shot)
	}
	s.wantHistory(3, 0)

	// To the edge of the canvas and no further.
	s.play("m<Left>").wantBoxes("4,3 7x4")
	s.play("<Left>").wantBoxes("0,3 7x4")
	s.play("<Left>").wantStatusLine(" MOVE  6,6  -5,+0 │ No grid line or guide further that way: # g turns the grid off")
	s.play("<Up*2>").wantStatus(" MOVE  6,3  -5,-3 │ ")
	s.play("<Up>").wantStatus(" MOVE  6,3  -5,-3 │ No grid line or guide further that way")
	s.play("<Enter>").wantBoxes("0,0 7x4")
	s.wantHistory(4, 0)
	s.play("u").wantStatus(" NORMAL  11,6  1 selected │ Undid move: U redoes it")
	s.wantBoxes("5,3 7x4")
	s.play("U").wantBoxes("0,0 7x4")

	// A guide on column 20 stops the left edge and the right one: the
	// box is on columns 0 to 6.
	s.goTo(20, 9).play("#c").goTo(3, 2).play("sm")
	for _, want := range []string{"4,0", "8,0", "12,0", "14,0", "16,0", "20,0", "24,0"} {
		s.play("<Right>").wantBoxes(want + " 7x4")
	}
	for _, want := range []string{"20,0", "16,0", "14,0", "12,0"} {
		s.play("<Left>").wantBoxes(want + " 7x4")
	}
	// And one on row 9 stops the top and the bottom: rows 0 to 3.
	s.play("<Enter>").goTo(30, 9).play("#r").goTo(15, 2).play("sm")
	for _, want := range []string{"12,2", "12,4", "12,6", "12,8", "12,9", "12,10"} {
		s.play("<Down>").wantBoxes(want + " 7x4")
	}
	s.play("<Up*2>").wantBoxes("12,8 7x4")
	s.play("<Esc>").wantBoxes("12,0 7x4")

	// With the grid off it goes from cell to cell again, guides or not.
	s.play("#gm<Right><Down><Enter>").wantBoxes("13,1 7x4")
}

// It is the boxes that land on the grid, not the lines on them: a line
// that reaches further out than its box does not count for where the
// selection is. It still has to stay on the canvas.
func TestMoveLandsTheBoxNotTheLineOnIt(t *testing.T) {
	s := box57(t, 100, 14)
	s.play("<Esc>#g").goTo(5, 4).play("l<Left*3><Enter>#g").wantAttached("a", "")
	s.goTo(3, 4).play("s").goTo(8, 3).play("a").wantStatus(" NORMAL  8,3  2 selected │ ")
	// The box is on columns 5 to 11 and the line reaches column 2.
	s.play("m<Right>").wantBoxes("8,3 7x4")
	s.wantLine(8, 4, 5, 4)
	s.play("<Left>").wantBoxes("4,3 7x4")
	s.wantLine(4, 4, 1, 4)
	s.play("<Left>").wantStatus(" MOVE  7,3  -1,+0 │ No room: the next grid line or guide is further than this can go")
	s.wantBoxes("4,3 7x4")
	s.wantAttached("a", "")
}

// Lines of a group that a box outside the group holds stay on that box
// when the group is moved, so it is their free ends that go to the grid,
// wherever the ends on the box are.
func TestMoveLandsTheFreeEndsOfHeldLinesOnTheGrid(t *testing.T) {
	s := box57(t, 100, 14)
	s.play("<Esc>#g").goTo(11, 4).play("l<Right*3><Enter>").goTo(11, 5).play("l<Right*6><Enter>#g")
	s.goTo(13, 4).play("s").goTo(13, 5).play("ag").wantStatus(" NORMAL  13,5  2 selected │ Grouped 2 shapes")
	lines := func() string {
		out := ""
		for _, sh := range s.Editor.Doc().Shapes() {
			if l, ok := sh.(*diagram.Line); ok {
				out += fmt.Sprintf("%v on box %d and %d; ", l.Points, l.Ends[0].Attach.Box, l.Ends[1].Attach.Box)
			}
		}
		return out
	}
	want := func(want string) {
		t.Helper()
		if got := lines(); got != want {
			t.Fatalf("the lines are %s\nwant %s", got, want)
		}
	}
	// The free ends are on columns 14 and 17; the lines begin on column
	// 11, on the box, which is on no line of the grid and does not count.
	want("[{11 4} {14 4}] on box 1 and 0; [{11 5} {17 5}] on box 1 and 0; ")
	s.play("m<Right>")
	want("[{11 4} {16 4}] on box 1 and 0; [{11 5} {19 5}] on box 1 and 0; ")
	s.play("<Left>")
	want("[{11 4} {12 4}] on box 1 and 0; [{11 5} {15 5}] on box 1 and 0; ")
	s.play("<Down><Enter>").wantBoxes("5,3 7x4")
	want("[{11 4} {12 4} {12 6}] on box 1 and 0; [{11 5} {13 5} {13 7} {15 7}] on box 1 and 0; ")
}

// A free end that would go into the box that holds its line is pushed
// back out of it, and so would not be where the step was taking it: the
// step is not made, as with any other that cannot go all the way.
func TestMoveOfHeldLinesIntoTheirBoxIsNotMade(t *testing.T) {
	s := box57(t, 100, 14)
	s.play("<Esc>#g").goTo(5, 4).play("l<Left*3><Enter>").goTo(5, 5).play("l<Left*5><Enter>#g")
	s.goTo(3, 4).play("s").goTo(3, 5).play("ag").wantStatus(" NORMAL  3,5  2 selected │ Grouped 2 shapes")
	lines := func() string {
		out := ""
		for _, sh := range s.Editor.Doc().Shapes() {
			if l, ok := sh.(*diagram.Line); ok {
				out += fmt.Sprintf("%v on box %d and %d; ", l.Points, l.Ends[0].Attach.Box, l.Ends[1].Attach.Box)
			}
		}
		return out
	}
	// The free ends are on columns 2 and 0. The next grid line is 4
	// columns on, which would put the first of them in the box, on
	// column 6.
	const before = "[{5 4} {2 4}] on box 1 and 0; [{5 5} {0 5}] on box 1 and 0; "
	if got := lines(); got != before {
		t.Fatalf("the lines are %s\nwant %s", got, before)
	}
	drawing := s.drawing()
	s.play("m<Right>").wantStatus(" MOVE  3,5  +0,+0 │ No room: the next grid line or guide is further than this can go")
	if got := s.drawing(); got != drawing {
		t.Errorf("the drawing is\n%s\nwant it as it was\n%s", got, drawing)
	}
	// From cell to cell, with the grid off, they go.
	s.play("<Esc>#gm<Right><Enter>")
	if got, want := lines(), "[{5 4} {3 4}] on box 1 and 0; [{5 5} {1 5}] on box 1 and 0; "; got != want {
		t.Errorf("with the grid off the lines are %s\nwant %s", got, want)
	}
}

// A text is moved like any other shape: its first column and its row go
// to the grid, and its last column stops at a guide as well.
func TestTextIsMovedOnTheGrid(t *testing.T) {
	s := start(t, 100, 12)
	s.goTo(18, 5).play("#c").goTo(5, 3).play("tnote<Esc>#g")
	text := s.Editor.Doc().Shapes()[0].(*diagram.Text)
	if text.At != (diagram.Point{X: 5, Y: 3}) {
		t.Fatalf("the text starts at %v, want 5,3: a text is typed where the cursor is", text.At)
	}
	s.goTo(5, 3).play("sm")
	for _, want := range []diagram.Point{{X: 8, Y: 3}, {X: 12, Y: 3}, {X: 15, Y: 3}, {X: 16, Y: 3}, {X: 18, Y: 3}, {X: 20, Y: 3}} {
		s.play("<Right>")
		if text.At != want {
			t.Fatalf("the text is at %v, want %v", text.At, want)
		}
	}
	s.play("<Down><Enter>")
	if want := (diagram.Point{X: 20, Y: 4}); text.At != want {
		t.Errorf("the text is at %v, want %v", text.At, want)
	}
}

// A move goes all the way to the next line or not at all: one that is cut
// short would leave the shapes off the grid.
func TestMoveToTheGridIsAllOrNothing(t *testing.T) {
	// The db box, on columns 20 to 30, has a line on its right, which
	// needs a cell beside the box: the box can go 4 columns to the right
	// on this canvas and not 5.
	s := startOn(t, diagram.New(36, 10), 100, 12).play(twoBoxes + "<Right*18>l<Right*3><gt><Enter>")
	s.wantAttached("db", "")
	s.play("#s<C-u>30x2<Enter>#g").goTo(25, 8).play("#c").goTo(28, 3).play("s")
	s.wantBoxes("2,1 11x5  20,1 11x5")
	before := s.drawing()
	// The next line is the guide on column 25, 5 columns on.
	s.play("m<Right>").wantStatusLine(" MOVE  28,3  +0,+0 │ No room: a line attached to the box needs a cell beside it")
	if got := s.drawing(); got != before {
		t.Errorf("the move that had no room left the drawing as\n%s\nwant\n%s", got, before)
	}
	// With the guide one column nearer there is room.
	s.play("<Esc>").goTo(25, 8).play("#c").goTo(24, 8).play("#c").goTo(28, 3).play("sm<Right>")
	s.wantStatus(" MOVE  32,3  +4,+0 │ ")
	s.wantBoxes("2,1 11x5  24,1 11x5")
	s.play("<Right>").wantStatus(" MOVE  32,3  +4,+0 │ No grid line or guide further that way")
}

// A line that is moved by itself comes off the boxes it is on. If the move
// is then not made after all, because what is moved with it had no room
// to go all the way, the line is on its boxes as before.
func TestMoveCutShortLeavesALineOnItsBox(t *testing.T) {
	s := startOn(t, diagram.New(36, 10), 100, 12).play(twoBoxes + "<Right*18>l<Right*3><gt><Enter>")
	// A line down from the api box, which will be moved along with the
	// db box and so come off the api box.
	s.goTo(7, 5).play("l<Down*3><Enter>").wantStatus(" NORMAL  7,8 │ Attached to box \"api\"")
	s.play("#s<C-u>30x2<Enter>#g").goTo(12, 8).play("#c")
	s.goTo(7, 7).play("s").goTo(28, 3).play("a").wantStatus(" NORMAL  28,3  2 selected │ ")
	before, lines := s.drawing(), s.attachments()
	changes, _ := s.Editor.History()
	// The line is on column 7, and the next line for it is the guide on
	// column 12, 5 columns on, where the db box has no room to go.
	s.play("m<Right>").wantStatusLine(" MOVE  28,3  +0,+0 │ No room: a line attached to the box needs a cell beside it")
	if got := s.drawing(); got != before {
		t.Errorf("the move that had no room left the drawing as\n%s\nwant\n%s", got, before)
	}
	s.play("<Enter>")
	if got := s.attachments(); got != lines {
		t.Errorf("after it the lines are\n%s\nwant\n%s", got, lines)
	}
	s.wantHistory(changes, 0) // a move that moved nothing is no change
	// With the guide a column nearer both go, and the line comes off.
	s.goTo(12, 8).play("#c").goTo(11, 8).play("#c").goTo(7, 7).play("s").goTo(28, 3).play("am<Right><Enter>")
	s.wantBoxes("2,1 11x5  24,1 11x5")
	if got := s.attachments(); got == lines || !strings.Contains(got, "[{11 5} {11 8}]") {
		t.Errorf("after a move of 4 columns the lines are\n%s\nand the one from the api box should be on column 11 and off the box", got)
	}
}

// The corner that is moved goes from line to line, and a box that would
// have to be smaller than it can be to reach the next one stays as it is.
func TestResizeLandsOnTheGrid(t *testing.T) {
	s := box57(t, 100, 14)
	s.play("r<Right>").wantStatus(" RESIZE  12,6  8x4 │ Enter done")
	s.play("<Down>").wantStatus(" RESIZE  12,8  8x6 │ ")
	s.play("<Left>").wantStatus(" RESIZE  8,8  4x6 │ ")
	// The next line is on column 4, left of the box.
	s.play("<Left>").wantStatusLine(" RESIZE  8,8  4x6 │ No room: the next grid line or guide is further than this can go")
	s.wantBoxes("5,3 4x6")
	s.play("<S-Right>").wantStatus(" RESIZE  16,8  12x6 │ ")
	s.play("<Up*2>").wantStatus(" RESIZE  16,4  12x2 │ ")
	s.play("<Up>").wantStatus(" RESIZE  16,4  12x2 │ No room: the next grid line or guide")
	// The corner opposite, which is still where it was drawn.
	s.play("<Tab*2>").wantStatus(" RESIZE  5,3  12x2 │ ")
	s.play("<Left><Up>").wantStatus(" RESIZE  4,2  13x3 │ ")
	s.play("<Enter>").wantBoxes("4,2 13x3")
	s.wantHistory(4, 0)
	s.play("u").wantBoxes("5,3 7x4")

	// A guide is a line to go to as well.
	s.goTo(14, 9).play("#c#r").goTo(11, 6).play("sr<Right*2>").wantStatus(" RESIZE  14,6  10x4 │ ")
	s.play("<Down*2>").wantStatus(" RESIZE  14,9  10x7 │ ")
	s.play("<Esc>").wantBoxes("5,3 7x4")

	// With the grid off, cell by cell.
	s.play("#gr<Right><Down><Enter>").wantBoxes("5,3 8x5")
}

// Boxes resized together change by the same amount, which is what takes
// the corner of the one the cursor is on to the next line.
func TestResizeOfSeveralBoxesLandsOneOfThemOnTheGrid(t *testing.T) {
	s := start(t, 100, 14)
	s.goTo(5, 3).play("b<Right*6><Down*3><Enter>a<Esc>")
	s.goTo(21, 2).play("b<Right*5><Down*2><Enter>b<Esc>")
	s.wantBoxes("5,3 7x4  21,2 6x3")
	s.play("#gs").goTo(11, 6).play("ar")
	s.wantStatus(" RESIZE  11,6  7x4 │ ")
	s.play("<Right><Down>").wantStatus(" RESIZE  12,8  8x6 │ ")
	s.play("<Enter>").wantBoxes("5,3 8x6  21,2 7x5")
}

// A group is resized by the corners of the area it takes up, and it is
// that corner which lands on the grid.
func TestResizeOfAGroupLandsItsFrameOnTheGrid(t *testing.T) {
	s := start(t, 100, 14)
	s.goTo(5, 3).play("b<Right*6><Down*3><Enter>a<Esc>")
	s.goTo(15, 3).play("b<Right*5><Down*3><Enter>b<Esc>")
	s.play("s").goTo(11, 6).play("ag#g").goTo(20, 6).play("r")
	s.wantStatus(" RESIZE  20,6  16x4 │ ")
	s.play("<Right>").wantStatus(" RESIZE  24,6  20x4 │ ")
	s.play("<Down>").wantStatus(" RESIZE  24,8  20x6 │ ")
	s.play("<Enter>")
	frame := diagram.Extent(s.Editor.Doc().Shapes())
	if want := (diagram.Rect{X: 5, Y: 3, W: 20, H: 6}); frame != want {
		t.Errorf("the group takes up %+v, want %+v", frame, want)
	}
}

// The free points of a line go from line to line; an end that is on a box
// slides along its side from cell to cell.
func TestLinePointLandsOnTheGrid(t *testing.T) {
	s := start(t, 100, 14)
	s.goTo(4, 2).play("b<Right*8><Down*4><Enter>api<Esc>")
	s.goTo(12, 4).play("l<Right*7><Enter>").wantLine(12, 4, 19, 4)
	s.wantAttached("api", "")
	s.play("#g").goTo(19, 4).play("sr").wantStatus(" RESIZE  19,4 │ ")
	s.play("<Right>").wantStatus(" RESIZE  20,4 │ ")
	s.play("<Right>").wantStatus(" RESIZE  24,4 │ ")
	s.play("<Down>").wantStatus(" RESIZE  24,6 │ ")
	s.wantLine(12, 4, 24, 4, 24, 6)
	s.play("<S-Left>").wantStatus(" RESIZE  16,6 │ ")
	s.wantLine(12, 4, 16, 4, 16, 6)
	// The end on the box: one cell up its side, not two to the corner.
	s.play("<Tab>").wantStatus(" RESIZE  12,4 │ ")
	s.play("<Up>").wantStatus(" RESIZE  12,3 │ ")
	s.wantAttached("api", "")
	s.play("<Up>").wantStatus(" RESIZE  12,3 │ No room: the end stays between the corners of this side")
	s.play("<Enter>").wantHistory(5, 0)

	// A point that cannot go all the way to the next line stays: the
	// next one for either end of this line, on columns 40 to 43, is where
	// its other end is, and a line has to have some length.
	s.play("<Esc>").goTo(40, 9).play("#g").play("l<Right*3><Enter>#gsr").wantStatus(" RESIZE  43,9 │ ")
	before := s.drawing()
	s.play("<Left>").wantStatusLine(" RESIZE  43,9 │ No room: the next grid line or guide is further than this can go")
	if got := s.drawing(); got != before {
		t.Errorf("the point that had no room left the drawing as\n%s\nwant\n%s", got, before)
	}
	s.play("<Right>").wantStatus(" RESIZE  44,9 │ Enter done")
	s.play("<Tab><Right>").wantStatus(" RESIZE  40,9 │ No room: the next grid line or guide")
	shapes := s.Editor.Doc().Shapes()
	if got, want := fmt.Sprint(shapes[len(shapes)-1].(*diagram.Line).Points), "[{40 9} {44 9}]"; got != want {
		t.Errorf("the line is %s, want %s", got, want)
	}
}

// Guides show where nothing is drawn, a box hides the part behind it, and
// putting one down or taking one away is a change like any other: undo
// takes it back and redo makes it again.
func TestGuidesAreShownAndUndone(t *testing.T) {
	s := start(t, 60, 10)
	s.goTo(4, 2).play("b<Right*8><Down*2><Enter>api<Esc>")
	s.wantHistory(2, 0)
	plain := s.canvas()
	s.goTo(10, 1).play("#c")
	column := s.canvas()
	s.play("#r")
	both := s.canvas()
	s.goTo(30, 3).play("#r")
	three := s.canvas()
	s.wantGrid("4x2 off columns [10] rows [1 3]")
	s.wantHistory(5, 0)
	s.wantCanvas(`
          ┊
┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈
    ┌───────┐
┈┈┈┈│  api  │┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈
    └───────┘
          ┊
          ┊
          ┊
          ┊`)
	// The one on row 1 goes again, by the key that put it there.
	s.goTo(30, 1).play("#r").wantGrid("4x2 off columns [10] rows [3]")
	s.wantHistory(6, 0)
	s.wantCanvas(`
          ┊
          ┊
    ┌───────┐
┈┈┈┈│  api  │┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈
    └───────┘
          ┊
          ┊
          ┊
          ┊`)
	last := s.canvas()

	for _, tt := range []struct {
		says, grid, canvas string
	}{
		{"Undid remove guide: U redoes it", "4x2 off columns [10] rows [1 3]", three},
		{"Undid add guide: U redoes it", "4x2 off columns [10] rows [1]", both},
		{"Undid add guide: U redoes it", "4x2 off columns [10]", column},
		{"Undid add guide: U redoes it", "4x2 off", plain},
	} {
		s.play("u").wantStatus(" NORMAL ", tt.says)
		s.wantGrid(tt.grid)
		if got := s.canvas(); got != tt.canvas {
			t.Errorf("after %q the screen is\n%v\nwant\n%v", tt.says, got, tt.canvas)
		}
	}
	s.wantHistory(2, 4)
	for _, tt := range []struct {
		says, grid, canvas string
	}{
		{"Redid add guide: u undoes it", "4x2 off columns [10]", column},
		{"Redid add guide: u undoes it", "4x2 off columns [10] rows [1]", both},
		{"Redid add guide: u undoes it", "4x2 off columns [10] rows [1 3]", three},
		{"Redid remove guide: u undoes it", "4x2 off columns [10] rows [3]", last},
	} {
		s.play("U").wantStatus(" NORMAL ", tt.says)
		s.wantGrid(tt.grid)
		if got := s.canvas(); got != tt.canvas {
			t.Errorf("after %q the screen is\n%v\nwant\n%v", tt.says, got, tt.canvas)
		}
	}
	s.wantHistory(6, 0)

	// The grid is undone the same way: on, its spacing, the rulers.
	s.play("#g#s<C-u>8x4<Enter>#u").wantGrid("8x4 on ruler columns [10] rows [3]")
	s.wantHistory(9, 0)
	s.play("u").wantStatus(" NORMAL ", "Undid ruler on: U redoes it")
	s.play("u").wantStatus(" NORMAL ", "Undid grid spacing: U redoes it")
	s.wantGrid("4x2 on columns [10] rows [3]")
	s.play("u").wantStatus(" NORMAL ", "Undid grid on: U redoes it")
	s.wantGrid("4x2 off columns [10] rows [3]")
	s.play("UUU").wantGrid("8x4 on ruler columns [10] rows [3]")
	s.play("#g#u").wantGrid("8x4 off columns [10] rows [3]")
	s.play("uu").wantStatus(" NORMAL ", "Undid grid off: U redoes it")

	// A guide on the last column and the last row of the canvas, and none
	// past them: the cursor cannot be there.
	e := startOn(t, diagram.New(12, 5), 30, 8)
	e.play("<S-Right*3><S-Down*3>#c#r").wantGrid("4x2 off columns [11] rows [4]")
	e.wantCanvas(`
           ┊░░░░░░░░░░░░░░░░░░
           ┊░░░░░░░░░░░░░░░░░░
           ┊░░░░░░░░░░░░░░░░░░
           ┊░░░░░░░░░░░░░░░░░░
┈┈┈┈┈┈┈┈┈┈┈┼░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░`)
}

// The rulers: the numbers of the columns along the top and of the rows
// down the left, with the guides marked on them. They take a row and a
// few columns of the screen, and the canvas has the rest.
func TestRulers(t *testing.T) {
	s := start(t, 44, 10)
	s.goTo(4, 2).play("b<Right*8><Down*2><Enter>api<Esc>")
	s.wantCursor(12, 4)
	s.play("#u").wantCanvas(`
    0    ╷    10   ╷    20   ╷    30   ╷
  0
  1
  2     ┌───────┐
  3     │  api  │
  4     └───────┘
  5
  6
  7`)
	// The cursor is on the same cell of the canvas, which is now further
	// right and down on the screen.
	s.wantCursor(16, 5)
	s.wantStatus(" ", "Rulers on: columns along the top, rows")

	// A guide is marked on the ruler it crosses, in place of the number
	// if it is where one is written.
	s.goTo(20, 6).play("#c#r").goTo(33, 1).play("#c")
	s.wantCanvas(`
    0    ╷    10   ╷    ▼    ╷    30 ▼ ╷
  0                     ┊            ┊
  1                     ┊            ┊
  2     ┌───────┐       ┊            ┊
  3     │  api  │       ┊            ┊
  4     └───────┘       ┊            ┊
  5                     ┊            ┊
  6▶┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈
  7                     ┊            ┊`)
	s.goTo(31, 1).play("#c").wantCanvas(`
    0    ╷    10   ╷    ▼    ╷     ▼ ▼ ╷
  0                     ┊          ┊ ┊
  1                     ┊          ┊ ┊
  2     ┌───────┐       ┊          ┊ ┊
  3     │  api  │       ┊          ┊ ┊
  4     └───────┘       ┊          ┊ ┊
  5                     ┊          ┊ ┊
  6▶┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┼┈┼┈┈┈┈┈┈
  7                     ┊          ┊ ┊`)
	s.play("#c").goTo(33, 1).play("#c").goTo(20, 6).play("#c#r")

	// Scrolled: the rulers go along, and a number that is partly outside
	// the view, on the left or on the right, shows the digits that are in
	// it. With the grid on its points show too.
	s.play("#g").goTo(47, 12)
	s.wantView(12, 7)
	s.wantCanvas(`
       ╷    20   ╷    30   ╷    40   ╷    50
  7
  8 ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
  9
 10 ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 11
 12 ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 13
 14 ·   ·   ·   ·   ·   ·   ·   ·   ·   ·`)
	s.play("<Left*32>").wantView(11, 7)
	s.wantCanvas(`
    0   ╷    20   ╷    30   ╷    40   ╷    5
  7
  8  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
  9
 10  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 11
 12  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 13
 14  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·`)

	// On a screen with too little room left for the canvas they are left
	// out, and they are back when there is room again.
	s.play("#g")
	ruled := func(when string, want bool) {
		t.Helper()
		// Without the rulers the first row of the screen is blank canvas.
		if got := s.Term.Screen().Row(0); (got != "") != want {
			t.Errorf("%s the first row is %q, and whether the rulers show should be %v", when, got, want)
		}
	}
	s.play("<Resize 19x10>")
	ruled("on a screen of 19 columns", false)
	s.play("<Resize 20x10>")
	ruled("on a screen of 20 columns", true)
	s.play("<Resize 44x5>")
	ruled("on a screen of 5 rows", false)
	s.play("#u").wantStatus(" NORMAL  15,12 │ Rulers off")
	s.play("#u").wantStatus(" ", "Rulers on, but this screen is too small")
	s.play("<Resize 44x6>")
	ruled("on a screen of 6 rows", true)

	// The rulers end where the canvas does.
	e := startOn(t, diagram.New(12, 3), 30, 8)
	e.play("#u").wantCanvas(`
  0    ╷    10
0             ░░░░░░░░░░░░░░░░
1             ░░░░░░░░░░░░░░░░
2             ░░░░░░░░░░░░░░░░
  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░
  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░`)
	e.wantCursor(2, 1)

	// The spacing is typed in the status line, rulers or not.
	e.play("<Resize 40x8>#s").wantStatusLine(" Grid spacing, columns x rows: 4x2")
	e.wantCursor(34, 7)
}

// The grid and the guides are part of the drawing: they are in its file,
// a change to them is a change that has not been saved, and they are back
// when the file is opened.
func TestGridIsSavedWithTheDrawing(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 100, 14)
	s.goTo(4, 2).play("b<Right*8><Down*2><Enter>api<Esc>")
	s.play("W<C-u>plan.mdr<Enter>").wantFile("plan.mdr", false)
	const plain = "minidraw 1\ncanvas 400x200\n\nbox 1 at 4,2 size 9x3 label \"api\"\nend\n"
	if got := files.files["plan.mdr"]; got != plain {
		t.Fatalf("saved with the grid of a new drawing:\n%s\nwant:\n%s", got, plain)
	}

	// Each of them is a change to save, and undoing it leaves none.
	for _, keys := range []string{"#g", "#u", "#c", "#r", "#s<C-u>8x4<Enter>"} {
		s.play(keys).wantFile("plan.mdr", true)
		s.play("u").wantFile("plan.mdr", false)
		s.play("U").wantFile("plan.mdr", true)
		s.play("u")
	}
	s.goTo(20, 7).play("#g#s<C-u>8x4<Enter>#c#r#u").goTo(33, 1).play("#c")
	s.wantGrid("8x4 on ruler columns [20 33] rows [7]")
	s.play("w").wantFile("plan.mdr", false)
	s.wantStatus(" NORMAL  33,1  plan.mdr │ Saved plan.mdr: 1 shape")
	const saved = `minidraw 3
canvas 400x200
grid 8x4 on
ruler on
guide column 20
guide column 33
guide row 7

box 1 at 4,2 size 9x3 label "api"
end
`
	if got := files.files["plan.mdr"]; got != saved {
		t.Fatalf("saved:\n%s\nwant:\n%s", got, saved)
	}
	screen := s.canvas()

	// Another editor opens it with the grid on, the guides and the rulers.
	o := startOnShelf(t, files, 100, 14)
	o.play("o<C-u>plan.mdr<Enter>").wantFile("plan.mdr", false)
	o.wantGrid("8x4 on ruler columns [20 33] rows [7]")
	if got := o.canvas(); got != screen {
		t.Errorf("opened, the screen is\n%s\nwant\n%s", got, screen)
	}
	// A box drawn there lands on the grid and on the guides: the next
	// lines after column 16 and row 4 are the guides on column 20 and on
	// row 7.
	o.goTo(13, 5).play("b").wantStatus(" BOX  16,4  1x1  plan.mdr │ Starts on the grid")
	o.play("<Right><Down><Enter><Esc>").wantBoxes("4,2 9x3  16,4 5x4")

	// Opening is undone like any change, and with it the grid goes back
	// to the one of the drawing that was there before, which had none.
	o.play("uu").wantStatus(" NORMAL ", "Undid opening plan.mdr")
	o.wantGrid("4x2 off")
	o.play("U").wantGrid("8x4 on ruler columns [20 33] rows [7]")

	// Turned off and taken away again, it is the plain file it was.
	s.play("#g#u#s<C-u>4x2<Enter>#c").goTo(20, 7).play("#c#rw")
	if got := files.files["plan.mdr"]; got != plain {
		t.Errorf("saved with the grid off and no guides:\n%s\nwant:\n%s", got, plain)
	}
}

// gridMoves is one script of moves for the ragged row of startRow, the
// same keys whether the grid is on or off: each of the four boxes is moved
// a step left and a step up, the last two are made a step wider and a
// step taller by their bottom right corners, a guide is put on column 35,
// a box is drawn with a jump across and a jump down from 21,9, and that
// box is moved two steps to the right.
//
// The cursor is taken to the top left corner of the canvas before each
// part, so that the keys which follow reach the same cell either way: the
// cursor itself goes from cell to cell whether the grid is on or not.
var gridMoves = func() string {
	const home = "<S-Left*8><S-Up*5>"
	at := func(x, y int, keys string) string {
		return fmt.Sprintf("%s<Right*%d><Down*%d>%s<Esc>", home, x, y, keys)
	}
	const nudge, grow = "sm<Left><Up><Enter>", "sr<Right><Down><Enter>"
	return at(6, 3, nudge) + at(20, 5, nudge) + at(37, 3, nudge) + at(53, 4, nudge) +
		at(37, 3, grow) + at(53, 4, grow) +
		at(35, 9, "#c") +
		at(21, 9, "b<S-Right><S-Down><Enter>cache<Esc>sm<Right*2><Enter>")
}()

func isArrowKey(arrows map[string]diagram.Axis, k string) bool {
	_, ok := arrows[k]
	return ok
}

// The run: the same moves are made in the same ragged row twice, with the
// grid on and with it off. On, every box ends with its top left corner on
// a line of the grid, the corners that were moved are on lines too, the
// new box starts on the grid and stops with its right edge on the guide.
// Off, everything goes one cell for each key, from where it was. The
// connectors stay on their boxes either way.
//
// Run it with -v to see the screens.
func TestSameMovesWithTheGridOnAndOff(t *testing.T) {
	run := func(grid string) *session {
		t.Helper()
		s, _ := startRow(t)
		s.play("<Resize 80x20>#u" + grid)
		return s
	}
	on, off := run("#g"), run("")
	t.Logf("the row as it was drawn, with the rulers on and the grid on:\n%v", on.shot())
	start, _ := on.Editor.History()
	before := on.drawing()
	on.play(gridMoves)
	off.play(gridMoves)
	t.Logf("the moves with the grid on:\n%v", on.shot())
	t.Logf("the same moves with the grid off:\n%v", off.shot())

	// web, api, queue, db, then the new box.
	on.wantBoxes("0,0 9x4  12,2 11x5  32,0 13x7  48,2 9x5  27,8 9x5")
	off.wantBoxes("1,1 9x4  14,2 11x5  32,0 10x6  49,2 9x5  23,9 9x5")
	on.wantGrid("4x2 on ruler columns [35]")
	off.wantGrid("4x2 off ruler columns [35]")
	for _, s := range []*session{on, off} {
		s.attachments() // fails the test for a line that is off its boxes
	}
	doc := on.Editor.Doc()
	for i, b := range doc.Boxes() {
		// The last box was brought up to the guide by its right edge.
		left := b.Rect.X
		if i == 4 {
			left = b.Rect.Right()
		}
		if !doc.OnLine(diagram.Across, left) || !doc.OnLine(diagram.Down, b.Rect.Y) {
			t.Errorf("with the grid on, box %d is at %+v, which is not on the grid", i+1, b.Rect)
		}
	}
	// The line from web to api has a step in it now: web went up two
	// rows to its line of the grid and api one, and each end of a line
	// stays where it was on the side of its box.
	on.wantCanvas(`
    0    ╷    10   ╷    20   ╷    30   ▼    40   ╷    50   ╷    60   ╷    70   ╷
  0 ┌───────┐   ·   ·   ·   ·   ·   ┌───────────┐   ·   ·   ·   ·   ·   ·   ·
  1 │  web  │                       │           │
  2 │       ├─┐ ┌─────────┐ ·   ·   │           │   ┌───────┐   ·   ·   ·   ·
  3 └───────┘ └►│         ├────────►│   queue   ├──►│       │
  4 ·   ·   ·   │   api   │ ·   ·   │           │   │  db   │   ·   ·   ·   ·
  5             │         │         │           │   │       │
  6 ·   ·   ·   └─────────┘ ·   ·   └───────────┘   └───────┘   ·   ·   ·   ·
  7                                    ┊
  8 ·   ·   ·   ·   ·   ·   ·  ┌───────┐·   ·   ·   ·   ·   ·   ·   ·   ·   ·
  9                            │       │
 10 ·   ·   ·   ·   ·   ·   ·  │ cache │·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 11                            │       │
 12 ·   ·   ·   ·   ·   ·   ·  └───────┘·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 13                                    ┊
 14 ·   ·   ·   ·   ·   ·   ·   ·   ·  ┊·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 15                                    ┊
 16 ·   ·   ·   ·   ·   ·   ·   ·   ·  ┊·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 17                                    ┊`)
	off.wantCanvas(`
    0    ╷    10   ╷    20   ╷    30   ▼    40   ╷    50   ╷    60   ╷    70   ╷
  0                                 ┌────────┐
  1  ┌───────┐                      │        │
  2  │  web  │    ┌─────────┐       │ queue  │       ┌───────┐
  3  │       ├───►│         ├──────►│        ├──────►│       │
  4  └───────┘    │   api   │       │        │       │  db   │
  5               │         │       └────────┘       │       │
  6               └─────────┘          ┊             └───────┘
  7                                    ┊
  8                                    ┊
  9                        ┌───────┐   ┊
 10                        │       │   ┊
 11                        │ cache │   ┊
 12                        │       │   ┊
 13                        └───────┘   ┊
 14                                    ┊
 15                                    ┊
 16                                    ┊
 17                                    ┊`)

	// Every one of the moves is a change that undo takes back: the four
	// moves, the two resizes, the guide, the new box, its label and its
	// move. Back at the start the row is as it was drawn.
	on.wantHistory(start+10, 0)
	for i := 0; i < 10; i++ {
		on.play("u")
	}
	if got := on.drawing(); got != before {
		t.Errorf("with the moves undone the drawing is\n%s\nwant\n%s", got, before)
	}
	on.wantHistory(start, 10)
}

// Random keys in a drawing with connectors, many of them the keys of the
// grid, with the grid on most of the time, guides coming and going, the
// rulers on and off, and the screen changing size. At every step every
// shape is on the canvas, every line is on its boxes, and the drawing is
// the one the history has for the place it is at and opens again as it
// is, grid and guides included. While the grid is on, an arrow key that
// changes anything in a drawing mode leaves what it moved on a line: the
// corner or the end being placed, the corner or the point being resized,
// an edge of what is being moved; and one that cannot leaves the drawing
// exactly as it was.
//
// Every round begins with a group of two things chosen at random, and
// another is made now and then when there is none, so that there are
// shapes to resize as one on every seed.
func TestRandomKeysWithGrid(t *testing.T) { seeds.Each(t, 1, randomKeysWithGrid) }

func randomKeysWithGrid(t *testing.T, rng *rand.Rand) {
	keys := []string{
		"<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>",
		"<S-Up>", "<S-Down>", "<S-Left>", "<S-Right>",
		"s", "s", "a", "a", "v", "<Enter>", "<Enter>", "<Enter>", "<Esc>",
		"m", "m", "m", "r", "r", "r", "b", "b", "l", "l", "<Tab>", "<gt>",
		"g", "g", "G", "d", "p", "+", "c", "u", "u", "U", "t",
		"#", "#", "#", "#", "#", "#",
		"<Resize 60x24>", "<Resize 60x24>", "<Resize 24x9>", "<Resize 44x14>", "<Resize 19x6>", "<Resize 3x2>",
	}
	// An area round the whole canvas, so that there is often enough
	// selected to group and to resize as one.
	const everything = "<S-Left*7><S-Up*6>v<S-Right*7><S-Down*6><Enter>"
	gridKeys := []string{"g", "c", "r", "u", "s", "c", "r"}
	spacings := []string{"<C-u>4x2<Enter>", "<C-u>8x4<Enter>", "<C-u>3<Enter>", "<C-u>5x1<Enter>", "<C-u>1x1<Enter>", "<C-u>0x9<Enter>", "<Esc>"}
	arrows := map[string]diagram.Axis{
		"<Left>": diagram.Across, "<Right>": diagram.Across, "<S-Left>": diagram.Across, "<S-Right>": diagram.Across,
		"<Up>": diagram.Down, "<Down>": diagram.Down, "<S-Up>": diagram.Down, "<S-Down>": diagram.Down,
	}
	coord := func(p diagram.Point, a diagram.Axis) int {
		if a == diagram.Across {
			return p.X
		}
		return p.Y
	}
	const rounds = 24
	built, placed, moved, resized, framed, stuck, guides, ruled, undone := 0, 0, 0, 0, 0, 0, 0, 0, 0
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
			case mode == editor.Grid:
				k = gridKeys[rng.Intn(len(gridKeys))]
			case mode == editor.Spacing:
				k = spacings[rng.Intn(len(spacings))]
			case mode == editor.Normal && !anyGrouped(doc) && (i == 0 || rng.Intn(20) == 0):
				// A group of two things, or there would seldom be one
				// to resize as one. Every round begins with one.
				if made := groupKeys(doc, s.Editor.Cursor(), rng, 1); made != nil {
					k, grouping = made[0], true
				} else if i == 0 {
					t.Fatalf("round %d: there are not two things to pick in the drawing it begins with\n%s", round, doc.Encode())
				}
			case mode == editor.Normal && !doc.Grid().On && rng.Intn(4) == 0:
				k = "#g" // the grid is on most of the time
			case mode == editor.Normal && rng.Intn(25) == 0:
				k = everything
			case mode == editor.TypeText && rng.Intn(3) == 0:
				k = "<Esc>"
			case (mode == editor.Move || mode == editor.Resize || mode == editor.PlaceBox || mode == editor.PlaceLine) && rng.Intn(3) > 0:
				k = []string{"<Up>", "<Down>", "<Left>", "<Right>", "<S-Left>", "<S-Right>", "<S-Up>", "<S-Down>"}[rng.Intn(8)]
			}
			undo, redo := s.Editor.History()
			on := doc.Grid().On
			was, cursor := s.drawing(), s.Editor.Cursor()
			// A line end that is on a box slides along its side from cell
			// to cell, grid or no grid.
			slides, asOne := false, false
			for _, sh := range s.Editor.Selected() {
				asOne = asOne || (sh.Group() != 0 && len(s.Editor.Selected()) > 1)
			}
			if sel := s.Editor.Selected(); mode == editor.Resize && len(sel) == 1 {
				if l, ok := sel[0].(*diagram.Line); ok {
					for e, at := range []diagram.Point{l.Points[0], l.Points[len(l.Points)-1]} {
						slides = slides || (at == cursor && l.Ends[e].Attach.Box != 0)
					}
				}
			}
			script.WriteString(k)
			s.play(k)
			fail := func(format string, a ...any) {
				t.Helper()
				t.Fatalf("round %d: %s\n%s\nscript: %s", round, fmt.Sprintf(format, a...), doc.Encode(), script.String())
			}

			if grouping {
				if sel := s.Editor.Selected(); diagram.Units(sel) != 1 || len(sel) < 2 || !anyGrouped(doc) {
					fail("the keys that make a group left %s selected", ids(sel))
				}
				built++
			}
			now, at := s.drawing(), s.Editor.Cursor()
			if axis, isArrow := arrows[k]; isArrow && on {
				switch {
				case mode == editor.PlaceBox || mode == editor.PlaceLine:
					if at != cursor {
						placed++
						if !doc.OnLine(axis, coord(at, axis)) {
							fail("%s took the corner or end being placed from %v to %v, which is on no grid line or guide", k, cursor, at)
						}
					}
				case mode == editor.Move && now != was:
					moved++
					body := doc.Body(s.Editor.Selected())
					lo, hi := body.X, body.Right()
					if axis == diagram.Down {
						lo, hi = body.Y, body.Bottom()
					}
					if !doc.OnLine(axis, lo) && !doc.HasGuide(axis, hi) {
						fail("%s moved the selection to %+v, with no edge on a grid line or guide", k, body)
					}
				case mode == editor.Resize && now != was && !slides:
					resized++
					if asOne {
						framed++
					}
					if !doc.OnLine(axis, coord(at, axis)) {
						fail("%s took the corner or point being resized from %v to %v, which is on no grid line or guide", k, cursor, at)
					}
				case mode == editor.Move || mode == editor.Resize:
					stuck++
				}
			}
			if status := s.Term.Screen().Row(s.Term.Screen().H - 1); isArrowKey(arrows, k) && on && (mode == editor.Move || mode == editor.Resize) &&
				(strings.Contains(status, "No room") || strings.Contains(status, "No grid line")) && now != was {
				fail("%s said %q and changed the drawing from\n%s\nto\n%s", k, status, was, now)
			}
			if mode == editor.Grid && (k == "c" || k == "r") {
				guides++
			}
			if scr := s.Term.Screen(); doc.Grid().Ruler && scr.W >= 44 && scr.Row(0) != "" {
				ruled++
			}

			nowUndo, nowRedo := s.Editor.History()
			if why := misgrouped(doc); why != "" {
				fail("%s", why)
			}
			for _, sh := range doc.Shapes() {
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
			for _, a := range []diagram.Axis{diagram.Across, diagram.Down} {
				size := doc.Bounds().W
				if a == diagram.Down {
					size = doc.Bounds().H
				}
				for i, g := range doc.Guides(a) {
					if g < 0 || g >= size || (i > 0 && g <= doc.Guides(a)[i-1]) {
						fail("the guides are %v, which are not in order, each once and on the canvas", doc.Guides(a))
					}
				}
			}
			switch {
			case mode == editor.Normal && k == "u":
				undone += undo - nowUndo
			case mode == editor.Normal && k == "U":
			case nowUndo == undo+1 && nowRedo == 0:
				history = append(history[:nowUndo], now)
			case nowUndo == undo+2 && nowRedo == 0 && s.Editor.Mode() == editor.TypeLabel:
				// A box placed is a change, and so is what was begun
				// before it in the same keys.
				history = append(history[:undo+1], now, now)
			case nowUndo != undo || nowRedo != redo:
				fail("%s left %d changes to undo and %d to redo, of %d and %d", k, nowUndo, nowRedo, undo, redo)
			}
			if s.Editor.Mode() == editor.TypeLabel {
				s.play("<Esc>") // no label: the box is what matters here
				script.WriteString("<Esc>")
			}
			if s.Editor.Mode() != editor.Normal {
				continue
			}
			if got := s.drawing(); got != history[nowUndo] {
				fail("with %d changes to undo and %d to redo the drawing is\n%s\nand was, at that point\n%s", nowUndo, nowRedo, got, history[nowUndo])
			}
			back, err := diagram.Decode(doc.Encode())
			switch {
			case err != nil:
				fail("the drawing would not open again: %v", err)
			case !sameShapes(back.Shapes(), doc.Shapes()) || string(back.Encode()) != string(doc.Encode()):
				fail("the drawing would open again as\n%s", back.Encode())
			case back.Grid() != doc.Grid() || fmt.Sprint(back.Guides(diagram.Across), back.Guides(diagram.Down)) != fmt.Sprint(doc.Guides(diagram.Across), doc.Guides(diagram.Down)):
				fail("the drawing would open again with grid %+v and guides %v %v", back.Grid(), back.Guides(diagram.Across), back.Guides(diagram.Down))
			}
		}
	}
	if built < rounds || placed < 150 || moved < 150 || resized < 150 || framed < 100 || stuck < 25 {
		t.Errorf("%d groups were made; on the grid, %d steps of placing, %d of moving and %d of resizing landed, %d of those of shapes resized as one, and %d had nowhere to go, so those were hardly tried", built, placed, moved, resized, framed, stuck)
	}
	if guides < 40 || ruled < 500 || undone < 20 {
		t.Errorf("%d guides were put down or taken away, the rulers showed %d times and %d changes were undone, so those were hardly tried", guides, ruled, undone)
	}
	t.Logf("%d groups made; on the grid: %d steps of placing, %d of moving, %d of resizing (%d as one), %d with nowhere to go; %d guides, rulers shown %d times, %d changes undone", built, placed, moved, resized, framed, stuck, guides, ruled, undone)
}
