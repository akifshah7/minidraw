package editor

import (
	"errors"
	"fmt"
	"strings"

	"minidraw/internal/diagram"
	"minidraw/internal/input"
)

// grab is the state of Move and Resize. The shapes are changed in the
// document as the keys come in, so they are drawn exactly as they will be
// left; restore undoes all of it if the change is cancelled.
type grab struct {
	shapes  []diagram.Shape
	restore func()
	cursor  diagram.Point // where the cursor was at the start
	dx, dy  int           // how far a Move has taken the shapes

	// Resize changes either boxes, all by the same corner, with the cursor
	// on that corner of lead, or one line, with the cursor on its point.
	boxes  []*diagram.Box
	lead   *diagram.Box
	corner diagram.Corner
	line   *diagram.Line
	point  int
}

// Selected returns the selected shapes, bottom first.
func (e *Editor) Selected() []diagram.Shape {
	var out []diagram.Shape
	for _, s := range e.doc.Shapes() {
		if e.sel[s.ID()] {
			out = append(out, s)
		}
	}
	return out
}

func (e *Editor) deselect() {
	clear(e.sel)
	e.pickedAt = nowhere
}

// nowhere is not a canvas cell. It is what pickedAt holds when the selection
// was last changed by something other than s.
var nowhere = diagram.Point{X: -1, Y: -1}

// selectUnderCursor makes the shape under the cursor the selection. Where
// several are under it, the first press takes the one diagram.Pick puts
// first and each further press in the same cell the next, round and round,
// so that every one of them can be reached.
func (e *Editor) selectUnderCursor() {
	here := e.doc.Pick(e.cursor)
	if len(here) == 0 {
		e.msg = "Nothing here to select: put the cursor on a shape"
		return
	}
	next := 0
	if len(e.sel) == 1 && e.pickedAt == e.cursor {
		for i, s := range here {
			if e.sel[s.ID()] {
				next = (i + 1) % len(here)
			}
		}
	}
	clear(e.sel)
	e.sel[here[next].ID()] = true
	e.pickedAt = e.cursor
	if len(here) > 1 {
		e.msg = fmt.Sprintf("%s: %d of %d here, s again for the next", describe(here[next]), next+1, len(here))
	} else if b, ok := here[next].(*diagram.Box); ok {
		e.msg = e.cutNote(b, false)
	}
}

// addUnderCursor adds the shape under the cursor to the selection, or takes
// it out if it is in it already.
func (e *Editor) addUnderCursor() {
	here := e.doc.Pick(e.cursor)
	if len(here) == 0 {
		e.msg = "Nothing here to add: put the cursor on a shape"
		return
	}
	if id := here[0].ID(); e.sel[id] {
		delete(e.sel, id)
	} else {
		e.sel[id] = true
	}
	e.pickedAt = nowhere
}

// describe names a shape for a message.
func describe(s diagram.Shape) string {
	quote := func(text string) string {
		line, _, more := strings.Cut(text, "\n")
		rs := []rune(line)
		if len(rs) > 16 {
			rs, more = rs[:16], true
		}
		if more {
			rs = append(rs, '…')
		}
		return ` "` + string(rs) + `"`
	}
	switch s := s.(type) {
	case *diagram.Box:
		if s.Label == "" {
			return "Box"
		}
		return "Box" + quote(s.Label)
	case *diagram.Text:
		return "Text" + quote(s.Content)
	}
	return "Line"
}

func (e *Editor) areaKey(k input.Key) {
	switch {
	case e.move(k):
	case k.Code == input.Esc, isInterrupt(k):
		e.mode = Normal
	case isEnter(k), k.Is('v', 0):
		inside := e.doc.Within(diagram.RectFromCorners(e.anchor, e.cursor))
		if len(inside) == 0 {
			e.msg = "Nothing lies wholly inside this area"
			return
		}
		for _, s := range inside {
			e.sel[s.ID()] = true
		}
		e.pickedAt, e.mode = nowhere, Normal
	}
}

// shownSelected returns the IDs of the shapes to draw as selected: the
// selection, and while an area is being marked the shapes it would add.
func (e *Editor) shownSelected() map[diagram.ID]bool {
	if e.mode != MarkArea {
		return e.sel
	}
	shown := map[diagram.ID]bool{}
	for id := range e.sel {
		shown[id] = true
	}
	for _, s := range e.doc.Within(diagram.RectFromCorners(e.anchor, e.cursor)) {
		shown[s.ID()] = true
	}
	return shown
}

// selectionMarks returns the cells where a selected shape carries its marks:
// the middle of each side of a box and of each part of a line, which leaves
// the corners and ends, and with them the box's style, in plain sight. A
// text has nothing to carry them, so it gets one either side of each line.
func (e *Editor) selectionMarks(s diagram.Shape) []diagram.Point {
	t, ok := s.(*diagram.Text)
	if !ok {
		return e.doc.Midpoints(s)
	}
	var out []diagram.Point
	for i, line := range t.Lines() {
		if n := len([]rune(line)); n > 0 {
			out = append(out, diagram.Point{X: t.At.X - 1, Y: t.At.Y + i}, diagram.Point{X: t.At.X + n, Y: t.At.Y + i})
		}
	}
	return out
}

// styleKeys are the styles that the keys 1, 2, 3... give the selected boxes.
var styleKeys = [...]diagram.Style{diagram.Single, diagram.Double, diagram.Rounded, diagram.Heavy, diagram.Dashed}

// setStyle gives every selected box the style. Lines and texts selected
// along with them have no style to change.
func (e *Editor) setStyle(style diagram.Style) {
	if !e.haveSelection() {
		return
	}
	boxes := 0
	for _, s := range e.Selected() {
		if b, ok := s.(*diagram.Box); ok {
			b.Style = style
			boxes++
		}
	}
	if boxes == 0 {
		e.msg = "Only boxes have a style: select a box"
		return
	}
	var keys []string
	for i, s := range styleKeys {
		keys = append(keys, fmt.Sprintf("%d %s", i+1, s))
	}
	name := style.String()
	e.msg = strings.ToUpper(name[:1]) + name[1:] + ": " + strings.Join(keys, "  ")
}

// drawAreaFrame outlines the area being marked. Only blank cells get the
// outline, so that it never hides the drawing.
func (e *Editor) drawAreaFrame(r *diagram.Raster) {
	area := diagram.RectFromCorners(e.anchor, e.cursor)
	dot := func(p diagram.Point) {
		if r.At(p).Rune() == ' ' {
			r.Mark(p, areaFrame, tagActive)
		}
	}
	for x := area.X; x <= area.Right(); x++ {
		dot(diagram.Point{X: x, Y: area.Y})
		dot(diagram.Point{X: x, Y: area.Bottom()})
	}
	for y := area.Y; y <= area.Bottom(); y++ {
		dot(diagram.Point{X: area.X, Y: y})
		dot(diagram.Point{X: area.Right(), Y: y})
	}
}

const nothingSelected = "Nothing selected: s selects the shape under the cursor"

// haveSelection makes sure something is selected, for the commands that do
// no harm: with nothing selected it takes the shape under the cursor, so
// that one key is enough to pick a shape up. It reports whether anything is
// selected now.
func (e *Editor) haveSelection() bool {
	if len(e.sel) == 0 {
		here := e.doc.Pick(e.cursor)
		if len(here) == 0 {
			e.msg = nothingSelected
			return false
		}
		e.sel[here[0].ID()] = true
		e.pickedAt = nowhere
	}
	return true
}

// grabSelection starts a change to the selection that can be cancelled. It
// reports whether there is anything to change.
func (e *Editor) grabSelection() bool {
	if !e.haveSelection() {
		return false
	}
	shapes := e.Selected()
	e.grab = grab{shapes: shapes, restore: diagram.Remember(shapes), cursor: e.cursor}
	return true
}

// release ends Move or Resize. If keep is false everything goes back to how
// it was when the mode was entered, the cursor included.
func (e *Editor) release(keep bool) {
	if !keep {
		e.grab.restore()
		e.cursor = e.grab.cursor
	} else if e.mode == Resize {
		e.msg = e.cutNotes(e.grab.boxes)
	}
	e.grab, e.mode = grab{}, Normal
}

func (e *Editor) startMove() {
	if e.grabSelection() {
		e.mode = Move
	}
}

func (e *Editor) moveKey(k input.Key) {
	g := &e.grab
	dx, dy, isArrow := arrow(k)
	switch {
	case isArrow:
		dx, dy = e.doc.MoveShapes(g.shapes, dx, dy)
		if dx == 0 && dy == 0 {
			e.msg = "No room: the selection has reached the edge of the canvas"
		}
		g.dx, g.dy = g.dx+dx, g.dy+dy
		// The cursor goes along, so the view follows the selection.
		e.cursor = e.onCanvas(diagram.Point{X: g.cursor.X + g.dx, Y: g.cursor.Y + g.dy})
	case isEnter(k), k.Is('m', 0):
		e.release(true)
	case k.Code == input.Esc, isInterrupt(k):
		e.release(false)
	}
}

// startResize picks what the arrow keys will move. With boxes selected it is
// one corner of every box, starting with the corner nearest the cursor;
// lines and texts selected along with them keep their shape. With a single
// line it is one of its points, starting with the nearest.
func (e *Editor) startResize() {
	if !e.grabSelection() {
		return
	}
	g := &e.grab
	var lines []*diagram.Line
	for _, s := range g.shapes {
		switch s := s.(type) {
		case *diagram.Box:
			g.boxes = append(g.boxes, s)
		case *diagram.Line:
			lines = append(lines, s)
		}
	}
	distance := func(p diagram.Point) int {
		return max(p.X-e.cursor.X, e.cursor.X-p.X) + max(p.Y-e.cursor.Y, e.cursor.Y-p.Y)
	}
	switch {
	case len(g.boxes) > 0:
		// Ties go to the bottom right corner, the one a box is usually
		// stretched by.
		corners := []diagram.Corner{diagram.BottomRight, diagram.BottomLeft, diagram.TopRight, diagram.TopLeft}
		for _, b := range g.boxes {
			for _, c := range corners {
				if g.lead == nil || distance(b.Corner(c)) < distance(g.lead.Corner(g.corner)) {
					g.lead, g.corner = b, c
				}
			}
		}
	case len(lines) == 1:
		g.line = lines[0]
		for i, p := range g.line.Points {
			if distance(p) <= distance(g.line.Points[g.point]) {
				g.point = i
			}
		}
	case len(lines) > 1:
		e.grab = grab{}
		e.msg = "Resize one line at a time: select just the line to change"
		return
	default:
		e.grab = grab{}
		e.msg = "A text has no size to change: e changes what it says"
		return
	}
	e.mode = Resize
	e.cursor = e.handle()
}

// handle is the cell of the corner or point that Resize is moving.
func (e *Editor) handle() diagram.Point {
	if g := &e.grab; g.line != nil {
		return g.line.Points[g.point]
	}
	return e.grab.lead.Corner(e.grab.corner)
}

func (e *Editor) resizeKey(k input.Key) {
	g := &e.grab
	dx, dy, isArrow := arrow(k)
	switch {
	case isArrow && g.line != nil:
		at, err := e.doc.MoveLinePoint(g.line, g.point, dx, dy)
		switch {
		case errors.Is(err, diagram.ErrOutside):
			e.msg = "No room: the line would leave the canvas"
		case err != nil:
			e.msg = "No room: a line cannot end where it starts"
		}
		g.point = at
	case isArrow:
		if dx, dy = e.doc.ResizeBoxes(g.boxes, g.corner, dx, dy); dx == 0 && dy == 0 {
			e.msg = "No room: a box stays on the canvas and at least 2 by 2"
		}
	case k.Code == input.Tab && g.line != nil:
		g.point = (g.point + 1) % len(g.line.Points)
	case k.Code == input.Tab:
		g.corner = g.corner.Next()
	case isEnter(k), k.Is('r', 0):
		e.release(true)
		return
	case k.Code == input.Esc, isInterrupt(k):
		e.release(false)
		return
	default:
		return
	}
	e.cursor = e.handle()
	if e.msg == "" {
		// A box made smaller may no longer have room for its label.
		e.msg = e.cutNotes(g.boxes)
	}
}

// removeSelection takes the selected shapes out of the document and returns
// them. Unlike the commands that do no harm it never reaches for the shape
// under the cursor: what goes must have been selected, and seen to be.
func (e *Editor) removeSelection() []diagram.Shape {
	shapes := e.Selected()
	if len(shapes) == 0 {
		e.msg = nothingSelected
	}
	for _, s := range shapes {
		e.doc.Remove(s.ID())
	}
	e.deselect()
	return shapes
}

func (e *Editor) deleteSelection() {
	if shapes := e.removeSelection(); len(shapes) > 0 {
		e.msg = "Deleted " + count(shapes)
	}
}

// count says what the shapes are for a message: the one by name, several by
// their number.
func count(shapes []diagram.Shape) string {
	if len(shapes) == 1 {
		name := describe(shapes[0])
		return strings.ToLower(name[:1]) + name[1:]
	}
	return fmt.Sprintf("%d shapes", len(shapes))
}

// copySelection puts copies of the selected shapes on the clipboard. They
// are copies as of now: changing or deleting the shapes afterwards does not
// change what is pasted.
func (e *Editor) copySelection() {
	if !e.haveSelection() {
		return
	}
	e.clip = clones(e.Selected())
	e.msg = "Copied " + count(e.clip) + ": p pastes at the cursor"
}

func (e *Editor) cutSelection() {
	if shapes := e.removeSelection(); len(shapes) > 0 {
		e.clip = clones(shapes)
		e.msg = "Cut " + count(e.clip) + ": p pastes at the cursor"
	}
}

func clones(shapes []diagram.Shape) []diagram.Shape {
	out := make([]diagram.Shape, len(shapes))
	for i, s := range shapes {
		out[i] = diagram.Clone(s)
	}
	return out
}

// paste adds what is on the clipboard with its top left corner at the
// cursor and selects it, ready to be moved. The clipboard keeps its
// contents, so it can be pasted again.
func (e *Editor) paste() {
	if len(e.clip) == 0 {
		e.msg = "Nothing to paste: c copies the selection, x cuts it"
		return
	}
	wanted := diagram.Extent(e.clip)
	wanted.X, wanted.Y = e.cursor.X, e.cursor.Y
	landed, ok := e.addCopies(e.clip, e.cursor)
	switch {
	case !ok || landed == e.cursor:
	case !e.doc.Bounds().ContainsRect(wanted):
		e.msg = "Pasted as near the cursor as there is room on the canvas"
	default:
		e.msg = "Pasted a step aside: the same is already here"
	}
}

// duplicate adds a copy of the selection a step away from it and selects
// the copy instead. The clipboard is not used, so what was copied earlier
// can still be pasted.
func (e *Editor) duplicate() {
	if !e.haveSelection() {
		return
	}
	shapes := e.Selected()
	from := diagram.Extent(shapes)
	// Pasted where the originals are, the copies step aside by themselves.
	landed, ok := e.addCopies(shapes, diagram.Point{X: from.X, Y: from.Y})
	if ok {
		// The cursor goes along, to be on the copy where it was on the
		// original.
		e.cursor = e.onCanvas(diagram.Point{X: e.cursor.X + landed.X - from.X, Y: e.cursor.Y + landed.Y - from.Y})
	}
}

// addCopies pastes copies of the shapes into the document at the given cell
// and makes them the selection. It returns where their top left corner
// ended up.
func (e *Editor) addCopies(shapes []diagram.Shape, at diagram.Point) (landed diagram.Point, ok bool) {
	copies, err := e.doc.Paste(shapes, at)
	if err != nil {
		e.msg = sentence(err)
		return at, false
	}
	e.deselect()
	for _, s := range copies {
		e.sel[s.ID()] = true
	}
	all := diagram.Extent(copies)
	return diagram.Point{X: all.X, Y: all.Y}, true
}
