package editor

import (
	"minidraw/internal/diagram"
	"minidraw/internal/input"
)

// held is what the mouse is in the middle of, from its left button going
// down on a shape until the button is let go or a key is pressed.
type held struct {
	// on is whether the button is down on something that is selected,
	// and so can be dragged.
	on bool
	// at is the cell of the canvas where the button went down. A drag
	// moves the selection, or the corner that is in the cell, as far as
	// the mouse is from it.
	at diagram.Point
	// pick is whether the click has yet to pick: something in its cell
	// was selected already when the button went down, and stays selected
	// in case it is dragged. If it is not, the click picks when the
	// button is let go.
	pick bool
	// home puts what is being dragged back the way it was when the drag
	// began, without ending the drag, and body is the area it took up
	// there (see Document.Body).
	home func()
	body diagram.Rect
}

// mouseDoes returns what the mouse has just done means, as something to
// carry out, or nil if it means nothing:
//
//   - the button going down anywhere but on a cell of the canvas, with a
//     modifier key held, or in any mode but NORMAL, where it must not
//     answer a question, place a corner or end the typing;
//   - the mouse moving, or the button let go, when the button did not go
//     down on a shape, or a key has been pressed since;
//   - the mouse reported on the cell it is on already before it has left
//     that cell, which some terminals do.
func (e *Editor) mouseDoes(k input.Key) func() {
	if k.Code == input.Press {
		p, ok := e.cellAt(k.X, k.Y)
		if !ok || k.Mod != 0 || e.mode != Normal {
			if e.mode == Normal {
				e.held = held{}
			}
			return nil
		}
		return func() { e.press(p) }
	}
	dragging := e.mode == Move || e.mode == Resize
	if !e.held.on || (e.mode != Normal && !dragging) {
		e.held = held{}
		return nil
	}
	p := e.cellNear(k.X, k.Y)
	switch {
	case dragging || p != e.held.at:
		if k.Code == input.Release {
			return func() { e.drop(p) }
		}
		return func() { e.dragTo(p) }
	case k.Code == input.Release && e.held.pick:
		return func() {
			e.held = held{}
			e.selectUnderCursor()
		}
	case k.Code == input.Release:
		e.held = held{}
	}
	return nil
}

// cellAt returns the cell of the canvas that is shown on column x, row y
// of the screen. There is none on the status line, on the rulers, or
// where the screen shows the outside of the canvas.
func (e *Editor) cellAt(x, y int) (p diagram.Point, ok bool) {
	left, top := e.rulers()
	vw, vh := e.viewSize()
	x, y = x-left, y-top
	if x < 0 || y < 0 || x >= vw || y >= vh {
		return diagram.Point{}, false
	}
	p = diagram.Point{X: e.view.X + x, Y: e.view.Y + y}
	return p, e.doc.Bounds().Contains(p)
}

// cellNear returns the cell of the canvas in view that is nearest to
// column x, row y of the screen: the one shown there, or the last one
// before the status line, the rulers or the edge of the canvas. It is for
// a drag, which goes on when the mouse leaves the canvas.
func (e *Editor) cellNear(x, y int) diagram.Point {
	left, top := e.rulers()
	vw, vh := e.viewSize()
	x, y = max(min(x-left, vw-1), 0), max(min(y-top, vh-1), 0)
	return e.onCanvas(diagram.Point{X: e.view.X + x, Y: e.view.Y + y})
}

// press acts on the left mouse button going down on cell p of the canvas.
// The cursor goes there, and what is there is selected as s selects it
// (see selectUnderCursor). Where there is nothing, the cursor moves and
// that is all.
//
// If something in the cell is selected already, it stays selected for
// now, and so does everything selected with it: the mouse may be about to
// drag it. What s would do there, which is to pick what shows in the cell
// or, after a pick in the same cell, the next shape under it, is done
// when the button is let go without a drag. So a click is s, and a drag
// takes what is selected and not the shape underneath.
//
// The view does not move. The cell is in view already, and if the view
// went on to show the usual margin beyond it, the shape would slide from
// under the mouse, and the next click in the same place would be on
// another cell.
func (e *Editor) press(p diagram.Point) {
	e.held = held{}
	e.cursor = p
	e.keep = e.room()
	units, locked := e.unitsAt(p)
	if len(units) == 0 {
		if locked != nil {
			e.selectUnderCursor() // which says that it is locked
		}
		return
	}
	e.held = held{on: true, at: p}
	for _, unit := range units {
		// The selection is whole groups, so one shape stands for its unit.
		e.held.pick = e.held.pick || e.sel[unit[0].ID()]
	}
	if !e.held.pick {
		e.selectUnderCursor()
	}
}

// dragTo acts on the mouse moving to cell p with the button held down on
// a shape. The first move away from the cell where the button went down
// begins the change, which Esc undoes as it does one begun with a key:
//
//   - If the button went down on a corner that r could have hold of (see
//     grabCorner), the corner goes with the mouse, in RESIZE mode
//     (cornerTo).
//   - Anywhere else on a shape, the selection moves as m moves it, as far
//     as p is from the cell where the button went down, in MOVE mode.
//
// How far is worked out from where the mouse is, not from how it got
// there: each time, the selection is changed from the way it was when the
// drag began to what the mouse would have, and not on from what the last
// report left. So it does not matter that a terminal leaves out cells
// when the mouse is fast or reports one twice. Where the selection cannot
// go all the way, because of the edge of the canvas or a line that needs
// its cell beside a box, it stops on the straight way from where it began
// to the mouse, and it comes away again as soon as the mouse is back where
// it can follow.
//
// The cursor is under the mouse and the view stays where it is, as with a
// click. So a drag ends in the part of the canvas that is on screen.
func (e *Editor) dragTo(p diagram.Point) {
	if e.mode == Normal {
		if !e.grabSelection() {
			e.held = held{}
			return
		}
		e.mode = Move
		if e.grabCorner(e.held.at) {
			e.mode = Resize
		}
		e.held.home, e.held.body = e.grab.drag.Mark(), e.doc.Body(e.grab.shapes)
	}
	g := &e.grab
	wantX, wantY := p.X-e.held.at.X, p.Y-e.held.at.Y
	switch {
	case e.mode == Resize:
		e.cornerTo(wantX, wantY)
	case e.snapping():
		e.dragToLine(wantX, wantY)
	default:
		if wantX != g.dx || wantY != g.dy {
			e.held.home()
			g.dx, g.dy = 0, 0
			if wantX != 0 || wantY != 0 {
				g.dx, g.dy = g.drag.Move(wantX, wantY)
			}
		}
		switch {
		case g.dx == wantX && g.dy == wantY:
			e.msg = behindNote(g.drag)
		case g.drag.Squeezed:
			e.msg = "No room: a line attached to the box needs a cell beside it"
		case g.drag.Tied:
			e.msg = tiedNote
		default:
			e.msg = "No room: the selection has reached the edge of the canvas"
		}
	}
	e.cursor = p
	e.keep = e.room()
}

// grabCorner makes what has just been grabbed ready for RESIZE mode, if
// cell p is a corner that r could have hold of, and reports whether it is:
//
//   - a corner of a box that is selected. That corner of every selected
//     box moves, as with r and Tab. Of two selected boxes with a corner
//     in the cell, it is the corner of the one that s would pick first.
//   - with a group in the selection, which is resized as one (see asOne),
//     a corner of a selected box that is also that corner of the area the
//     selection takes up. The other corners of its boxes are no corner of
//     anything that r changes, and a drag by one of them is a move.
//
// The end of a line is not one: a line is dragged whole.
func (e *Editor) grabCorner(p diagram.Point) bool {
	g := &e.grab
	var boxes []*diagram.Box
	for _, s := range g.shapes {
		if b, ok := s.(*diagram.Box); ok {
			boxes = append(boxes, b)
		}
	}
	corners := []diagram.Corner{diagram.TopLeft, diagram.TopRight, diagram.BottomRight, diagram.BottomLeft}
	frame := diagram.Extent(g.shapes)
	for _, s := range e.doc.Pick(p) {
		b, ok := s.(*diagram.Box)
		if !ok || !e.sel[b.ID()] {
			continue
		}
		for _, c := range corners {
			switch {
			case b.Corner(c) != p:
			case !asOne(g.shapes):
				g.boxes, g.lead, g.corner = boxes, b, c
				return true
			case corner(frame, c) == p:
				g.boxes, g.frame, g.corner = boxes, true, c
				return true
			}
		}
	}
	return false
}

// cornerTo is dragTo for a corner: the corner that the button went down on
// goes wantX columns and wantY rows from where it was then, as the arrow
// keys take it in RESIZE mode, the opposite corner staying where it is.
// It stops where the keys would stop it: a box stays at least 2 by 2 and
// on the canvas, so the mouse going past the opposite corner leaves the
// box as small as it gets and does not turn it over. Shapes resized as
// one may take the corner on past the mouse to the next size they can
// have (see Drag.Scale).
func (e *Editor) cornerTo(wantX, wantY int) {
	g := &e.grab
	if e.snapping() {
		e.cornerToLine(wantX, wantY)
	} else {
		if gx, gy := e.cornerGone(); gx != wantX || gy != wantY {
			e.held.home()
			if wantX != 0 || wantY != 0 {
				e.pullCorner(wantX, wantY)
			}
		}
		size := func(n int) int { return max(n, -n) }
		switch gx, gy := e.cornerGone(); {
		case size(gx) >= size(wantX) && size(gy) >= size(wantY):
			e.msg = behindNote(g.drag)
		case g.drag.Squeezed && g.frame:
			e.msg = "No room: a line attached to a box needs a cell beside it"
		case g.drag.Squeezed:
			e.msg = "No room: a line attached to the box needs a cell beside it"
		case g.drag.Tied:
			e.msg = tiedNote
		case g.frame:
			e.msg = "No room: this is as small or as far as the shapes go"
		default:
			e.msg = "No room: a box stays on the canvas and at least 2 by 2"
		}
	}
	if e.msg == "" {
		// A box made smaller may no longer have room for its label.
		e.msg = e.cutNotes(g.boxes)
	}
}

// pullCorner moves the corner that the mouse has hold of by dx columns
// and dy rows, or as far that way as it goes: that corner of the boxes,
// or of the area that shapes resized as one take up.
func (e *Editor) pullCorner(dx, dy int) {
	if g := &e.grab; g.frame {
		g.drag.Scale(g.corner, dx, dy)
	} else {
		g.drag.Resize(g.boxes, g.corner, dx, dy)
	}
}

// cornerGone is how far the corner that the mouse has hold of is from
// the cell where the button went down on it.
func (e *Editor) cornerGone() (dx, dy int) {
	at := e.handle()
	return at.X - e.held.at.X, at.Y - e.held.at.Y
}

// cornerToLine is cornerTo with the grid on. The corner lands where the
// arrow keys would take it in RESIZE mode (see resizeToLine): on the grid
// line or guide nearest to where the mouse would have it, counted from
// where it began, and half way between two on the one further right or
// down. With the mouse in the column or the row it set out from, the
// corner is in its own, on a line or not.
//
// It goes there in one step from where it began. If there is no room for
// that, it goes from line to line towards the place for as far as there
// is room, as the keys would take it, and the status line says what
// stopped it.
func (e *Editor) cornerToLine(wantX, wantY int) {
	from := e.held.at
	toX, endX := nearest(wantX, func(to, way int) (int, bool) {
		line, ok := e.doc.Beyond(diagram.Across, from.X+to, way)
		return line - from.X - to, ok
	})
	toY, endY := nearest(wantY, func(to, way int) (int, bool) {
		line, ok := e.doc.Beyond(diagram.Down, from.Y+to, way)
		return line - from.Y - to, ok
	})
	there := func() bool {
		gx, gy := e.cornerGone()
		return gx == toX && gy == toY
	}
	note := ""
	if !there() {
		e.held.home()
		if toX != 0 || toY != 0 {
			e.pullCorner(toX, toY)
		}
	}
	if !there() {
		e.held.home()
		for _, across := range [2]bool{true, false} {
			// way is which way the corner has to go, for as long as it
			// has not got there.
			way := 0
			for {
				gx, gy := e.cornerGone()
				rest := toY - gy
				if across {
					rest = toX - gx
				}
				if way == 0 && rest != 0 {
					way = rest / max(rest, -rest)
				}
				if rest*way <= 0 {
					break
				}
				dx, dy := 0, way
				if across {
					dx, dy = dy, 0
				}
				e.resizeToLine(dx, dy)
				if nx, ny := e.cornerGone(); nx == gx && ny == gy {
					if note == "" {
						note = e.msg
					}
					break
				}
			}
		}
	}
	switch {
	case note != "":
		e.msg = note
	case endX || endY:
		e.msg = noLine
	default:
		e.msg = behindNote(e.grab.drag)
	}
}

// dragToLine is dragTo with the grid on. The selection lands where the
// arrow keys would take it in MOVE mode (see moveToLine): with its left
// edge on a grid line or either edge on a guide, and likewise its top and
// bottom. Of those places it goes to the one nearest to where the mouse
// would have it, counted from where it began, and half way between two
// to the one further right or down. With the mouse in the column or the
// row it set out from, the selection is in its own, on a line or not.
//
// It goes there in one move from where it began. If there is no room for
// that, it goes from line to line towards the place for as far as there
// is room, as the keys would take it, and the status line says what
// stopped it.
func (e *Editor) dragToLine(wantX, wantY int) {
	g, body := &e.grab, e.held.body
	toX, endX := e.lineNear(diagram.Across, body.X, body.Right(), wantX)
	toY, endY := e.lineNear(diagram.Down, body.Y, body.Bottom(), wantY)
	note := ""
	if toX != g.dx || toY != g.dy {
		e.held.home()
		g.dx, g.dy = 0, 0
		switch {
		case toX == 0 && toY == 0:
		case e.moveInFull(toX, toY):
			g.dx, g.dy = toX, toY
		default:
			for _, across := range [2]bool{true, false} {
				for {
					rest := toY - g.dy
					if across {
						rest = toX - g.dx
					}
					if rest == 0 {
						break
					}
					dx, dy := 0, rest/max(rest, -rest)
					if across {
						dx, dy = dy, 0
					}
					if dx, dy = e.moveToLine(dx, dy); dx == 0 && dy == 0 {
						if note == "" {
							note = e.msg
						}
						break
					}
					g.dx, g.dy = g.dx+dx, g.dy+dy
				}
			}
		}
	}
	switch {
	case note != "":
		e.msg = note
	case endX || endY:
		e.msg = noLine
	default:
		e.msg = behindNote(g.drag)
	}
}

// lineNear is how far something with its edges at lo and hi, columns or
// rows, goes to land nearest to want cells on from where it is: on the
// places that Document.BeyondSpan takes it to one after the other, the
// way want points. end is whether it would have gone further if the
// canvas had another line that way.
func (e *Editor) lineNear(a diagram.Axis, lo, hi, want int) (to int, end bool) {
	return nearest(want, func(to, way int) (int, bool) {
		return e.doc.BeyondSpan(a, lo+to, hi+to, way)
	})
}

// nearest is how far to go to land nearest to want cells on, on the places
// that next gives one after the other: next says how far it is from to
// cells on to the place after that, the way that way points, or that
// there is none. Half way between two places is the one further right or
// down. end is whether it would have gone further if there had been
// another place that way.
func nearest(want int, next func(to, way int) (step int, ok bool)) (to int, end bool) {
	for to != want {
		rest := want - to
		step, found := next(to, rest/max(rest, -rest))
		if !found {
			return to, true
		}
		if 2*max(rest, -rest) < max(step, -step) || (2*rest == step && step < 0) {
			break
		}
		to += step
	}
	return to, false
}

// drop acts on the button let go at cell p after a drag: the selection
// goes where that takes it, and the move or the resize is finished as
// Enter finishes it. A terminal that reports no movement gets here with
// the button let go in another cell than it went down in, which is a drag
// all the same.
func (e *Editor) drop(p diagram.Point) {
	e.dragTo(p)
	e.held = held{}
	if e.mode == Move || e.mode == Resize {
		e.release(true)
	}
}
