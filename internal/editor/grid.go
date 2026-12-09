package editor

import (
	"fmt"
	"strconv"
	"strings"

	"minidraw/internal/diagram"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

// The grid, the guides and the rulers.
//
// The drawing says where the lines of its grid and its guides are. While
// the grid is on, the editor makes what an arrow key moves go from one of
// them to the next instead of from cell to cell: the other corner of a box
// being placed, the end of a line being placed, the selection in Move, the
// corner or the point in Resize. The cursor in Normal mode moves as it
// always does, so every cell can still be reached and picked.

const (
	// gridPoint is shown where a column and a row of the grid cross, and
	// the guide characters along a guide, in cells where nothing is drawn.
	gridPoint   = '·'
	guideDown   = '┊'
	guideAcross = '┈'
	guideCross  = '┼'
	// guideAtTop and guideAtLeft mark a guide on the rulers, and rulerTick
	// every fifth column between the numbers.
	guideAtTop  = '▼'
	guideAtLeft = '▶'
	rulerTick   = '╷'

	// The rulers are left out on a screen that would have less canvas
	// than this left to show.
	minRuledW = 16
	minRuledH = 4

	// noLine is for an arrow key with no line left to go to, and pastLine
	// for one whose line is further than the shapes can go.
	noLine   = "No grid line or guide further that way: # g turns the grid off"
	pastLine = "No room: the next grid line or guide is further than this can go"
)

// snapping reports whether shapes land on the grid and the guides.
func (e *Editor) snapping() bool { return e.doc.Grid().On }

// gridKey does what the key says about the grid. Any other key does
// nothing. Either way that is the end of Grid mode, except that the
// spacing is typed next.
func (e *Editor) gridKey(k input.Key) {
	e.mode = Normal
	g := e.doc.Grid()
	switch {
	case k.Is('g', 0):
		g.On = !g.On
		e.doc.SetGrid(g)
		if g.On {
			e.did("grid on")
			e.msg = fmt.Sprintf("Grid on, %dx%d: what is drawn, moved or resized lands on it%s", g.X, g.Y, e.andGuides())
		} else {
			e.did("grid off")
			e.msg = "Grid off: shapes go to any cell"
			if e.guideCount() > 0 {
				e.msg += ", and the guides only show"
			}
		}
	case k.Is('s', 0):
		e.askName(Spacing, fmt.Sprintf("%dx%d", g.X, g.Y))
	case k.Is('c', 0):
		e.toggleGuide(diagram.Across, e.cursor.X, "column")
	case k.Is('r', 0):
		e.toggleGuide(diagram.Down, e.cursor.Y, "row")
	case k.Is('u', 0):
		g.Ruler = !g.Ruler
		e.doc.SetGrid(g)
		switch left, _ := e.rulers(); {
		case !g.Ruler:
			e.did("ruler off")
			e.msg = "Rulers off"
		case left == 0:
			e.did("ruler on")
			e.msg = "Rulers on, but this screen is too small to show them"
		default:
			e.did("ruler on")
			e.msg = "Rulers on: columns along the top, rows down the left"
		}
	}
}

func (e *Editor) guideCount() int {
	return len(e.doc.Guides(diagram.Across)) + len(e.doc.Guides(diagram.Down))
}

// andGuides ends a message about what lands on the grid, if there are
// guides to land on as well.
func (e *Editor) andGuides() string {
	switch e.guideCount() {
	case 0:
		return ""
	case 1:
		return " and on the guide"
	}
	return " and on the guides"
}

// toggleGuide puts a guide on the column or row, or takes away the one
// that is there.
func (e *Editor) toggleGuide(a diagram.Axis, at int, what string) {
	if e.doc.RemoveGuide(a, at) {
		e.did("remove guide")
		e.msg = fmt.Sprintf("Removed the guide on %s %d", what, at)
		return
	}
	if _, err := e.doc.AddGuide(a, at); err != nil {
		e.msg = sentence(err)
		return
	}
	e.did("add guide")
	e.msg = fmt.Sprintf("Guide on %s %d: # %c here again removes it", what, at, what[0])
	if !e.snapping() {
		e.msg = fmt.Sprintf("Guide on %s %d: shapes land on it while the grid is on, # g", what, at)
	}
}

// setSpacing makes the spacing of the grid what was typed: columns x rows,
// or one number for both.
func (e *Editor) setSpacing(typed string) {
	g := e.doc.Grid()
	across, down, both := strings.Cut(strings.ToLower(typed), "x")
	x, err := strconv.Atoi(strings.TrimSpace(across))
	y := x
	if both && err == nil {
		y, err = strconv.Atoi(strings.TrimSpace(down))
	}
	if err == nil {
		g.X, g.Y = x, y
		err = e.doc.SetGrid(g)
	}
	if err != nil {
		e.msg = fmt.Sprintf("Not a spacing: type columns x rows, such as 8x4, each from 1 to %d", diagram.MaxSpacing)
		return
	}
	e.did("grid spacing")
	e.msg = fmt.Sprintf("Grid spacing %dx%d: a line every %s and every %s", g.X, g.Y, every(g.X, "column"), every(g.Y, "row"))
	if !g.On {
		e.msg = fmt.Sprintf("Grid spacing %dx%d: the grid is off, # g turns it on", g.X, g.Y)
	}
}

// every says how far apart lines are for a message: "column", "2 columns".
func every(n int, what string) string {
	if n == 1 {
		return what
	}
	return plural(n, what)
}

// startOnGrid puts the cursor on the grid point nearest to it, for a shape
// that is about to be started there, if shapes land on the grid.
func (e *Editor) startOnGrid() {
	if !e.snapping() {
		return
	}
	to := diagram.Point{X: e.doc.Nearest(diagram.Across, e.cursor.X), Y: e.doc.Nearest(diagram.Down, e.cursor.Y)}
	if to != e.cursor {
		e.cursor = to
		e.msg = "Starts on the grid: # g turns the grid off"
	}
}

// byBox reports whether p is on a box or in the cell next to one.
func (e *Editor) byBox(p diagram.Point) bool {
	for _, b := range e.doc.Boxes() {
		r := b.Rect
		if (diagram.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}).Contains(p) {
			return true
		}
	}
	return false
}

// step handles the arrow keys while a shape is being placed and reports
// whether k was one. The corner or the end that the cursor is on goes to
// the next grid line or guide, if shapes land on those, and to the next
// cell otherwise. Only the way the key points is changed: an end that is
// level with a place on a box stays level with it.
func (e *Editor) step(k input.Key) bool {
	dx, dy, ok := arrow(k)
	if !ok || !e.snapping() {
		return e.move(k)
	}
	to, found := e.cursor, false
	if dx != 0 {
		to.X, found = e.doc.Beyond(diagram.Across, e.cursor.X, dx)
	} else {
		to.Y, found = e.doc.Beyond(diagram.Down, e.cursor.Y, dy)
	}
	if !found {
		e.msg = noLine
		return true
	}
	e.cursor = to
	return true
}

// moveToLine moves the selection the way an arrow key points until its
// left edge is on a grid line or either of its edges is on a guide, going
// across, and likewise with its top and its bottom, going down. It goes
// all the way or not at all, and returns how far it went.
func (e *Editor) moveToLine(dx, dy int) (int, int) {
	g := &e.grab
	body, found := e.doc.Body(g.shapes), false
	if dx != 0 {
		dx, found = e.doc.BeyondSpan(diagram.Across, body.X, body.Right(), dx)
	} else {
		dy, found = e.doc.BeyondSpan(diagram.Down, body.Y, body.Bottom(), dy)
	}
	if !found {
		e.msg = noLine
		return 0, 0
	}
	if !e.moveInFull(dx, dy) {
		return 0, 0
	}
	return dx, dy
}

// moveInFull moves the selection by dx columns and dy rows and reports
// whether it did. If it cannot go all the way, it does not move, and the
// status line says why.
func (e *Editor) moveInFull(dx, dy int) bool {
	g := &e.grab
	body := e.doc.Body(g.shapes)
	// A move that is cut short is not made at all: part of the way to a
	// line is on no line. Nor is one that leaves an edge short of where
	// it was going, which the free end of a line does when the box that
	// holds the line is in its way and pushes it back out.
	asWas := g.drag.Mark()
	mx, my := g.drag.Move(dx, dy)
	body.X, body.Y = body.X+dx, body.Y+dy
	if mx == dx && my == dy && e.doc.Body(g.shapes) == body {
		e.msg = behindNote(g.drag)
		return true
	}
	squeezed, tied := g.drag.Squeezed, g.drag.Tied
	asWas()
	switch {
	case tied:
		e.msg = tiedNote
	case squeezed:
		e.msg = "No room: a line attached to the box needs a cell beside it"
	default:
		e.msg = pastLine
	}
	return false
}

// resizeToLine moves the corner that Resize has hold of the way an arrow
// key points, to the next grid line or guide: the corner of the box the
// cursor is on, the other boxes changing by as much, or the corner of the
// area that shapes resized as one take up. It goes all the way or not at
// all.
func (e *Editor) resizeToLine(dx, dy int) {
	g := &e.grab
	at, found := e.handle(), false
	if dx != 0 {
		to, ok := e.doc.Beyond(diagram.Across, at.X, dx)
		dx, found = to-at.X, ok
	} else {
		to, ok := e.doc.Beyond(diagram.Down, at.Y, dy)
		dy, found = to-at.Y, ok
	}
	if !found {
		e.msg = noLine
		return
	}
	change := func(dx, dy int) (int, int) {
		if g.frame {
			return g.drag.Scale(g.corner, dx, dy)
		}
		return g.drag.Resize(g.boxes, g.corner, dx, dy)
	}
	asWas := g.drag.Mark()
	rx, ry := change(dx, dy)
	if rx == dx && ry == dy {
		e.msg = behindNote(g.drag)
		return
	}
	squeezed, tied := g.drag.Squeezed, g.drag.Tied
	asWas()
	switch {
	case tied:
		e.msg = tiedNote
	case squeezed:
		e.msg = "No room: a line attached to the box needs a cell beside it"
	default:
		e.msg = pastLine
	}
}

// slides reports whether moving point i of the line by dx, dy slides an
// end along the side of the box it is attached to. Such an end is on the
// box and not on the grid, and goes from cell to cell.
func (e *Editor) slides(l *diagram.Line, i, dx, dy int) bool {
	end := 0
	switch i {
	case 0:
	case len(l.Points) - 1:
		end = 1
	default:
		return false
	}
	a := l.Ends[end].Attach
	if e.doc.Box(a.Box) == nil {
		return false
	}
	if a.Side == diagram.East || a.Side == diagram.West {
		return dx == 0
	}
	return dy == 0
}

// pointToLine is how far an arrow key takes the point of the line that
// Resize has hold of when it lands on the grid: to the next grid line or
// guide the way the key points. ok is false if there is none.
func (e *Editor) pointToLine(dx, dy int) (to diagram.Point, ok bool) {
	to = e.grab.line.Points[e.grab.point]
	if dx != 0 {
		to.X, ok = e.doc.Beyond(diagram.Across, to.X, dx)
	} else {
		to.Y, ok = e.doc.Beyond(diagram.Down, to.Y, dy)
	}
	return to, ok
}

// rulers returns how many columns of the screen the ruler down the left
// takes and how many rows the one along the top: none if the rulers are
// off or the screen is too small for them.
func (e *Editor) rulers() (left, top int) {
	if !e.doc.Grid().Ruler {
		return 0, 0
	}
	// The number of the last row, and a column that keeps the numbers
	// apart from the canvas and marks the rows that have a guide.
	left = len(strconv.Itoa(e.doc.Bounds().H-1)) + 1
	rows := e.h - 1
	if e.hasStatus() {
		rows--
	}
	if e.w-left < minRuledW || rows < minRuledH {
		return 0, 0
	}
	return left, 1
}

// drawRulers draws the rulers round the vw by vh cells of the canvas that
// are in view: along the top the number of every tenth column, written
// from that column on, and a tick on every fifth; down the left the number
// of every row. A guide is marked on the ruler it crosses, and the column
// and the row of the cursor are picked out.
func (e *Editor) drawRulers(s *term.Screen, left, top, vw, vh int) {
	if top == 0 {
		return
	}
	b, c := e.doc.Bounds(), e.caret()
	for x := 0; x < vw && e.view.X+x < b.W; x++ {
		col := e.view.X + x
		// The number this column is part of, if it is: the columns after
		// a tenth one hold its digits, unless a guide is in the way.
		first := col - col%10
		label := strconv.Itoa(first)
		clear := true
		for i := range label {
			clear = clear && !e.doc.HasGuide(diagram.Across, first+i)
		}
		ch := ' '
		switch {
		case e.doc.HasGuide(diagram.Across, col):
			ch = guideAtTop
		case col-first < len(label) && clear:
			ch = rune(label[col-first])
		case col-first >= len(label) && col%5 == 0:
			ch = rulerTick
		}
		style := term.Dim
		if col == c.X {
			style = term.Reverse
		}
		s.Set(left+x, 0, ch, style)
	}
	for y := 0; y < vh && e.view.Y+y < b.H; y++ {
		row := e.view.Y + y
		style := term.Dim
		if row == c.Y {
			style = term.Reverse
		}
		s.Put(0, top+y, fmt.Sprintf("%*d", left-1, row), style)
		if e.doc.HasGuide(diagram.Down, row) {
			s.Set(left-1, top+y, guideAtLeft, term.Dim)
		}
	}
}

// backdrop is what shows in the cells of the canvas in view where nothing
// is drawn: the guides, and the points of the grid while it is on. It is
// one character for each of the vw by vh cells, row by row, 0 where there
// is none, or nil if there is none anywhere. A box hides what is behind
// it, the grid and the guides included.
func (e *Editor) backdrop(shapes []diagram.Shape, vw, vh int) []rune {
	g := e.doc.Grid()
	// A grid with a line on every column and every row has a point in
	// every cell, which would show nothing but itself.
	points := g.On && (g.X > 1 || g.Y > 1)
	if !points && e.guideCount() == 0 {
		return nil
	}
	out := make([]rune, vw*vh)
	for y := 0; y < vh; y++ {
		row := e.view.Y + y
		across := e.doc.HasGuide(diagram.Down, row)
		for x := 0; x < vw; x++ {
			col := e.view.X + x
			down := e.doc.HasGuide(diagram.Across, col)
			switch {
			case across && down:
				out[y*vw+x] = guideCross
			case across:
				out[y*vw+x] = guideAcross
			case down:
				out[y*vw+x] = guideDown
			case points && col%g.X == 0 && row%g.Y == 0:
				out[y*vw+x] = gridPoint
			}
		}
	}
	view := diagram.Rect{X: e.view.X, Y: e.view.Y, W: vw, H: vh}
	for _, s := range shapes {
		b, ok := s.(*diagram.Box)
		if !ok {
			continue
		}
		for y := max(b.Rect.Y, view.Y); y <= min(b.Rect.Bottom(), view.Bottom()); y++ {
			for x := max(b.Rect.X, view.X); x <= min(b.Rect.Right(), view.Right()); x++ {
				out[(y-view.Y)*vw+x-view.X] = 0
			}
		}
	}
	return out
}
