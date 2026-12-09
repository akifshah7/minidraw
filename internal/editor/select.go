package editor

import (
	"errors"
	"fmt"
	"strings"

	"minidraw/internal/cells"
	"minidraw/internal/diagram"
	"minidraw/internal/input"
)

// grab is the state of Move and Resize. The shapes are changed in the
// document as the keys come in, so they are drawn exactly as they will be
// left, the lines attached to them included; drag undoes all of it if the
// change is cancelled.
type grab struct {
	shapes []diagram.Shape
	drag   *diagram.Drag
	cursor diagram.Point // where the cursor was at the start
	keep   margins       // and what the view kept in sight beyond it
	dx, dy int           // how far a Move has taken the shapes

	// Resize changes either boxes, all by the same corner, with the cursor
	// on that corner of lead, or one line, with the cursor on its point,
	// or, if frame is set, all the shapes as one, with the cursor on that
	// corner of the area they take up together.
	boxes  []*diagram.Box
	lead   *diagram.Box
	corner diagram.Corner
	line   *diagram.Line
	point  int
	frame  bool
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
//
// A shape that is in a group is picked with all of its group, so the
// selection is always whole groups, and what is locked is passed over.
func (e *Editor) selectUnderCursor() {
	here, locked := e.unitsAt(e.cursor)
	if len(here) == 0 {
		e.msg = "Nothing here to select: put the cursor on a shape"
		if locked != nil {
			e.msg = e.lockedNote(locked)
		}
		return
	}
	next := 0
	if e.pickedAt == e.cursor {
		for i, unit := range here {
			if len(unit) == len(e.sel) && e.sel[unit[0].ID()] {
				next = (i + 1) % len(here)
			}
		}
	}
	clear(e.sel)
	e.take(here[next])
	e.pickedAt = e.cursor
	if len(here) > 1 {
		e.msg = fmt.Sprintf("%s: %d of %d here, s again for the next", describeUnit(here[next]), next+1, len(here))
	} else if b, ok := here[next][0].(*diagram.Box); ok && len(here[next]) == 1 {
		e.msg = e.cutNote(b, false)
	} else if len(here[next]) > 1 {
		e.msg = describeUnit(here[next]) + ": G ungroups it"
	}
}

// unitsAt returns what can be picked at p, the one to pick first at the
// front (see diagram.Pick). Each is a shape in no group, or all the shapes
// of a group, bottom first: the group is picked wherever one of its shapes
// is. What is locked is not among them; locked is the first shape at p
// that is, or nil.
func (e *Editor) unitsAt(p diagram.Point) (units [][]diagram.Shape, locked diagram.Shape) {
	seen := map[diagram.ID]bool{}
	for _, s := range e.doc.Pick(p) {
		key := s.Group()
		if key == 0 {
			key = s.ID()
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		if e.doc.Locked(s) {
			if locked == nil {
				locked = s
			}
			continue
		}
		units = append(units, e.doc.Together(s))
	}
	return units, locked
}

// take adds the shapes to the selection.
func (e *Editor) take(shapes []diagram.Shape) {
	for _, s := range shapes {
		e.sel[s.ID()] = true
	}
}

// lockedNote says that s cannot be picked because it is locked.
func (e *Editor) lockedNote(s diagram.Shape) string {
	if s.Group() != 0 {
		return describe(s) + " is in a group that is locked: K unlocks it"
	}
	return describe(s) + " is locked: K unlocks it"
}

// describeUnit names what is picked as one for a message: a shape, or a
// group by the number of its shapes.
func describeUnit(shapes []diagram.Shape) string {
	if len(shapes) == 1 && shapes[0].Group() == 0 {
		return describe(shapes[0])
	}
	return fmt.Sprintf("Group of %d shapes", len(shapes))
}

// addUnderCursor adds the shape under the cursor to the selection, with
// its group if it is in one, or takes it out if it is in it already.
func (e *Editor) addUnderCursor() {
	here, locked := e.unitsAt(e.cursor)
	if len(here) == 0 {
		e.msg = "Nothing here to add: put the cursor on a shape"
		if locked != nil {
			e.msg = e.lockedNote(locked)
		}
		return
	}
	if e.sel[here[0][0].ID()] {
		for _, s := range here[0] {
			delete(e.sel, s.ID())
		}
	} else {
		e.take(here[0])
	}
	e.pickedAt = nowhere
}

// describe names a shape for a message.
func describe(s diagram.Shape) string {
	quote := func(text string) string {
		line, _, more := strings.Cut(text, "\n")
		rs := []rune(line)
		if cells.Width(rs) > 16 {
			rs, more = cells.Clip(rs, 16), true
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
		inside := e.within(diagram.RectFromCorners(e.anchor, e.cursor))
		if len(inside) == 0 {
			e.msg = "Nothing lies wholly inside this area"
			if len(e.doc.Within(diagram.RectFromCorners(e.anchor, e.cursor))) > 0 {
				e.msg = "Only locked shapes or parts of groups lie inside this area"
			}
			return
		}
		e.take(inside)
		e.pickedAt, e.mode = nowhere, Normal
	}
}

// within returns what an area takes: the shapes that lie wholly inside it,
// bottom first, but of a group either all of its shapes or none, and
// nothing that is locked.
func (e *Editor) within(area diagram.Rect) []diagram.Shape {
	inside := e.doc.Within(area)
	in := map[diagram.ID]bool{}
	for _, s := range inside {
		in[s.ID()] = true
	}
	whole := map[diagram.ID]bool{} // by group: whether all of it is inside and none of it locked
	var out []diagram.Shape
	for _, s := range inside {
		g := s.Group()
		if g == 0 {
			if !s.Locked() {
				out = append(out, s)
			}
			continue
		}
		ok, known := whole[g]
		if !known {
			ok = true
			for _, o := range e.doc.Together(s) {
				ok = ok && in[o.ID()] && !o.Locked()
			}
			whole[g] = ok
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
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
	for _, s := range e.within(diagram.RectFromCorners(e.anchor, e.cursor)) {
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
		if n := cells.StringWidth(line); n > 0 {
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
	e.did("style change")
	var keys []string
	for i, s := range styleKeys {
		keys = append(keys, fmt.Sprintf("%d %s", i+1, s))
	}
	name := style.String()
	e.msg = strings.ToUpper(name[:1]) + name[1:] + ": " + strings.Join(keys, "  ")
}

// onlyLinesSelected reports whether the selection is lines and nothing
// else.
func (e *Editor) onlyLinesSelected() bool {
	shapes := e.Selected()
	for _, s := range shapes {
		if _, ok := s.(*diagram.Line); !ok {
			return false
		}
	}
	return len(shapes) > 0
}

// toggleArrows puts an arrow head on one end of every selected line, the
// start (0) or the end (1), or takes the heads off if they all have one
// there. Boxes and texts selected along with them have no ends.
func (e *Editor) toggleArrows(end int) {
	if !e.haveSelection() {
		return
	}
	var lines []*diagram.Line
	on := false
	for _, s := range e.Selected() {
		if l, ok := s.(*diagram.Line); ok {
			lines = append(lines, l)
			on = on || !l.Ends[end].Arrow
		}
	}
	if len(lines) == 0 {
		e.msg = "Only lines have arrow heads: select a line"
		return
	}
	for _, l := range lines {
		l.Ends[end].Arrow = on
	}
	e.did("arrow head change")
	state := "off"
	if on {
		state = "on"
	}
	which := fmt.Sprintf("at the %s of %d lines", [2]string{"start", "end"}[end], len(lines))
	if len(lines) == 1 {
		pts := lines[0].Points
		at := pts[end*(len(pts)-1)]
		which = fmt.Sprintf("at %d,%d", at.X, at.Y)
	}
	e.msg = "Arrow head " + state + " " + which + ": > end  < start"
}

// drawAreaFrame outlines the area being marked. Only blank cells get the
// outline, so that it never hides the drawing.
func (e *Editor) drawAreaFrame(r *diagram.Raster, area diagram.Rect) {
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
		here, locked := e.unitsAt(e.cursor)
		if len(here) == 0 {
			e.msg = nothingSelected
			if locked != nil {
				e.msg = e.lockedNote(locked)
			}
			return false
		}
		e.take(here[0])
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
	e.grab = grab{shapes: shapes, drag: e.doc.Drag(shapes), cursor: e.cursor, keep: e.keep}
	return true
}

// release ends Move or Resize. If keep is false everything goes back to how
// it was when the mode was entered, the cursor included. If it is true, the
// line ends that the change has left on a box, or one cell short of it, are
// joined to the box as they are when a line or a box is placed.
func (e *Editor) release(keep bool) {
	g, was := e.grab, e.mode
	e.grab, e.mode = grab{}, Normal
	if !keep {
		g.drag.Cancel()
		e.cursor, e.keep = g.cursor, g.keep
		return
	}
	e.did("move")
	if was == Resize {
		e.did("resize")
	}
	e.msg = e.cutNotes(g.boxes)
	attached := e.join()
	if e.msg == "" && g.drag != nil {
		e.msg = behindNote(g.drag)
	}
	switch {
	case e.msg != "":
	case g.line != nil:
		e.msg = e.attachedNote(g.line)
	case attached == 1:
		e.msg = "Attached a line end to the box it is on now"
	case attached > 1:
		e.msg = fmt.Sprintf("Attached %d line ends to the boxes they are on now", attached)
	}
}

// join brings the free ends of lines onto the box edges they stop just
// short of and attaches every free end that is on a box. It is for when a
// change to the drawing is finished. It returns how many ends it attached.
func (e *Editor) join() int {
	e.doc.SnapLines()
	return e.doc.AttachLines()
}

// behindNote says that a change has left lines passing behind boxes, which
// they do only where they have no way round, or nothing if it has not.
func behindNote(drag *diagram.Drag) string {
	switch drag.Behind {
	case 0:
		return ""
	case 1:
		return "No way round: a line passes behind a box"
	}
	return fmt.Sprintf("No way round: %d lines pass behind boxes", drag.Behind)
}

// attachedNote says which boxes a line is attached to, or nothing if it is
// attached to none.
func (e *Editor) attachedNote(l *diagram.Line) string {
	var names []string
	for i, end := range l.Ends {
		b := e.doc.Box(end.Attach.Box)
		if b == nil || (i == 1 && end.Attach.Box == l.Ends[0].Attach.Box) {
			continue // free, or on the same box as the other end
		}
		names = append(names, count([]diagram.Shape{b}))
	}
	if len(names) == 0 {
		return ""
	}
	return "Attached to " + strings.Join(names, " and ")
}

// tiedNote is for a group that is nothing but lines between boxes that are
// not in it: they stay on their boxes, so there is nothing to move.
const tiedNote = "Nothing to move: these lines are attached to boxes at both ends"

func (e *Editor) startMove() {
	if e.grabSelection() {
		e.mode = Move
	}
}

func (e *Editor) moveKey(k input.Key) {
	g := &e.grab
	dx, dy, isArrow := arrow(k)
	switch {
	case isArrow && e.snapping():
		dx, dy = e.moveToLine(dx, dy)
		g.dx, g.dy = g.dx+dx, g.dy+dy
		e.cursor = e.onCanvas(diagram.Point{X: g.cursor.X + g.dx, Y: g.cursor.Y + g.dy})
	case isArrow:
		dx, dy = g.drag.Move(dx, dy)
		switch {
		case dx != 0 || dy != 0:
			e.msg = behindNote(g.drag)
		case g.drag.Squeezed:
			e.msg = "No room: a line attached to the box needs a cell beside it"
		case g.drag.Tied:
			e.msg = tiedNote
		default:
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
	// Ties go to the bottom right corner, the one a box is usually
	// stretched by.
	corners := []diagram.Corner{diagram.BottomRight, diagram.BottomLeft, diagram.TopRight, diagram.TopLeft}
	switch {
	case asOne(g.shapes):
		g.frame = true
		frame := g.drag.Frame()
		for i, c := range corners {
			if i == 0 || distance(corner(frame, c)) < distance(corner(frame, g.corner)) {
				g.corner = c
			}
		}
	case len(g.boxes) > 0:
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

// asOne reports whether the shapes are resized as one, by the corners of
// the area they take up together: several shapes with a group among them.
// Boxes that are in no group each change by the same amount instead.
func asOne(shapes []diagram.Shape) bool {
	if len(shapes) < 2 {
		return false
	}
	for _, s := range shapes {
		if s.Group() != 0 {
			return true
		}
	}
	return false
}

// corner returns the cell of the given corner of r.
func corner(r diagram.Rect, c diagram.Corner) diagram.Point {
	return (&diagram.Box{Rect: r}).Corner(c)
}

// handle is the cell of the corner or point that Resize is moving.
func (e *Editor) handle() diagram.Point {
	switch g := &e.grab; {
	case g.line != nil:
		return g.line.Points[g.point]
	case g.frame:
		return corner(g.drag.Frame(), g.corner)
	}
	return e.grab.lead.Corner(e.grab.corner)
}

func (e *Editor) resizeKey(k input.Key) {
	g := &e.grab
	dx, dy, isArrow := arrow(k)
	switch {
	case isArrow && g.line != nil:
		// A point lands on the grid, if shapes do, but not an end that
		// slides along the side of its box.
		var landing *diagram.Point
		var putBack func()
		if e.snapping() && !e.slides(g.line, g.point, dx, dy) {
			to, ok := e.pointToLine(dx, dy)
			if !ok {
				e.msg = noLine
				break
			}
			from := g.line.Points[g.point]
			dx, dy, landing = to.X-from.X, to.Y-from.Y, &to
			putBack = diagram.Remember([]diagram.Shape{g.line})
		}
		was := g.line.Ends
		at, err := e.doc.MoveLinePoint(g.line, g.point, dx, dy)
		if landing != nil && err == nil && g.line.Points[at] != *landing {
			// It went part of the way, which is not on the grid.
			putBack()
			e.msg = pastLine
			break
		}
		switch {
		case errors.Is(err, diagram.ErrOutside):
			e.msg = "No room: the line would leave the canvas"
		case errors.Is(err, diagram.ErrSideEnd):
			e.msg = "No room: the end stays between the corners of this side"
		case err != nil:
			e.msg = "No room: a line cannot end where it starts"
		}
		g.point = at
		for i, end := range g.line.Ends {
			if b := e.doc.Box(was[i].Attach.Box); b != nil && end.Attach.Box == 0 {
				e.msg = "Came off " + count([]diagram.Shape{b}) + ": an end put on a box is attached to it"
			}
		}
	case isArrow && e.snapping():
		e.resizeToLine(dx, dy)
	case isArrow && g.frame:
		dx, dy = g.drag.Scale(g.corner, dx, dy)
		switch {
		case dx != 0 || dy != 0:
			e.msg = behindNote(g.drag)
		case g.drag.Squeezed:
			e.msg = "No room: a line attached to a box needs a cell beside it"
		case g.drag.Tied:
			e.msg = tiedNote
		default:
			e.msg = "No room: this is as small or as far as the shapes go"
		}
	case isArrow:
		dx, dy = g.drag.Resize(g.boxes, g.corner, dx, dy)
		switch {
		case dx != 0 || dy != 0:
			e.msg = behindNote(g.drag)
		case g.drag.Squeezed:
			e.msg = "No room: a line attached to the box needs a cell beside it"
		default:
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
		e.did("delete")
		e.msg = "Deleted " + count(shapes) + ": u undoes it"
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
	// Copied while they are still in the drawing: a group is nothing but
	// what its shapes say, and they stop saying it as they go.
	clip := clones(e.Selected())
	if shapes := e.removeSelection(); len(shapes) > 0 {
		e.clip = clip
		e.did("cut")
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
	e.did("paste")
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
	e.did("duplicate")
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
	// A copy that lands with a line end on a box, or a box on a line end,
	// is joined to it like anything placed there.
	e.join()
	e.deselect()
	for _, s := range copies {
		e.sel[s.ID()] = true
	}
	all := diagram.Extent(copies)
	return diagram.Point{X: all.X, Y: all.Y}, true
}

// group makes one group of what is selected: shapes, and groups, which
// stay groups inside the new one.
func (e *Editor) group() {
	shapes := e.Selected()
	switch {
	case len(shapes) == 0:
		e.msg = "Nothing selected: select the shapes to group with s and a, or with v"
	case diagram.Units(shapes) < 2 && shapes[0].Group() != 0:
		e.msg = "That is one group already: a adds more to group it with, G ungroups it"
	case diagram.Units(shapes) < 2:
		e.msg = "A group needs two or more shapes: a adds the shape under the cursor"
	default:
		if _, err := e.doc.Group(shapes); err != nil {
			e.msg = sentence(err)
			return
		}
		e.did("group")
		e.msg = fmt.Sprintf("Grouped %d shapes: s picks them as one, G ungroups", len(shapes))
	}
}

// ungroup takes apart each group that is selected, by one level: what was
// in it is on its own again, and the groups that were in it are still
// groups. It all stays selected, so doing it again takes those apart.
func (e *Editor) ungroup() {
	if !e.haveSelection() {
		return
	}
	shapes := e.Selected()
	if e.doc.Ungroup(shapes) == 0 {
		e.msg = "No group here to ungroup: g groups what is selected"
		return
	}
	e.did("ungroup")
	groups := map[diagram.ID]bool{}
	for _, s := range shapes {
		if g := s.Group(); g != 0 {
			groups[g] = true
		}
	}
	// What is selected now, which is what G takes apart next.
	var parts []string
	if n := diagram.Units(shapes) - len(groups); n > 0 {
		parts = append(parts, plural(n, "shape"))
	}
	if n := len(groups); n > 0 {
		parts = append(parts, plural(n, "group"))
	}
	e.msg = "Ungrouped: " + strings.Join(parts, " and ") + ", each on its own now"
}

// plural counts things for a message: 1 shape, 2 shapes.
func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// lock locks what is selected, which is then no longer selected: nothing
// that is locked can be.
func (e *Editor) lock() {
	if !e.haveSelection() {
		return
	}
	shapes := e.Selected()
	e.doc.Lock(shapes, true)
	e.deselect()
	e.did("lock")
	e.msg = "Locked " + count(shapes) + ": K with the cursor on it unlocks it"
}

// unlock unlocks the locked shape under the cursor, with its group, and
// selects it, since it is likely to be changed next.
func (e *Editor) unlock() {
	for _, s := range e.doc.Pick(e.cursor) {
		if !e.doc.Locked(s) {
			continue
		}
		shapes := e.doc.Together(s)
		e.doc.Lock(shapes, false)
		e.deselect()
		e.take(shapes)
		e.did("unlock")
		e.msg = "Unlocked " + count(shapes)
		return
	}
	locked := 0
	for _, s := range e.doc.Shapes() {
		if e.doc.Locked(s) {
			locked++
		}
	}
	switch locked {
	case 0:
		e.msg = "Nothing is locked: k locks what is selected"
	case 1:
		e.msg = "Nothing locked here: put the cursor on the locked shape"
	default:
		e.msg = fmt.Sprintf("Nothing locked here: put the cursor on one of the %d locked shapes", locked)
	}
}
