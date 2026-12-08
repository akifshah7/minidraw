// Package editor is the editor itself, with no terminal attached: it takes
// key presses, changes the drawing, and says what the screen should show.
package editor

import (
	"fmt"
	"strings"
	"unicode"

	"minidraw/internal/diagram"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

// Mode is what the editor is in the middle of, which decides what keys do.
type Mode int

const (
	// Normal is moving around; letters are commands.
	Normal Mode = iota
	// PlaceBox has one corner of a new box marked and waits for the other.
	PlaceBox
	// PlaceLine has the start of a new line marked and waits for its end.
	PlaceLine
	// TypeText is typing free text.
	TypeText
	// TypeLabel is typing the label of a box.
	TypeLabel
	// ConfirmQuit is asking whether to throw the drawing away.
	ConfirmQuit
)

func (m Mode) String() string {
	return [...]string{"NORMAL", "BOX", "LINE", "TEXT", "LABEL", "QUIT"}[m]
}

// hints are the reminders shown in the status line for each mode, from the
// fullest wording to the barest. The status line uses the first that fits,
// so on a narrow screen the least needed reminders go first and the way out
// of the mode stays to the end.
var hints = [...][]string{
	Normal: {
		"b box  l line  t text  e edit  q quit  Shift+arrows jump",
		"b box  l line  t text  e edit  q quit",
		"b box  l line  t text  q quit",
		"b l t e  q quit",
		"q quit",
	},
	PlaceBox: {
		"Enter place  Esc cancel  arrows move the other corner",
		"Enter place  Esc cancel",
		"Enter  Esc",
	},
	PlaceLine: {
		"Enter place  Esc cancel  Tab other bend  arrows move the end",
		"Enter place  Esc cancel  Tab other bend",
		"Enter place  Esc cancel",
		"Enter  Esc",
	},
	TypeText: {
		"Enter done  Esc cancel  Alt+Enter new line",
		"Enter done  Esc cancel",
		"Enter  Esc",
	},
	TypeLabel: {
		"Enter done  Esc cancel  Alt+Enter new line",
		"Enter done  Esc cancel",
		"Enter  Esc",
	},
	ConfirmQuit: {
		"Nothing is saved. Quit anyway?  y quit  other keys stay",
		"Nothing is saved. Quit anyway?  y quit",
		"Not saved. Quit?  y quit",
		"Quit? y",
	},
}

const (
	// A jump covers about the same distance on screen either way, since
	// cells are roughly twice as tall as they are wide.
	jumpX = 8
	jumpY = 4

	// Rows and columns kept visible beyond the cursor when scrolling.
	marginX = 4
	marginY = 2

	// tagActive marks the shape being placed or typed into.
	tagActive diagram.Tag = 1

	outsideCanvas = '░'
)

// Editor is one editing session on a document.
type Editor struct {
	doc  *diagram.Document
	w, h int // screen size; the last row is the status line

	cursor diagram.Point // canvas cell the cursor is on
	view   diagram.Point // canvas cell shown in the screen's top left corner
	// home is the view the user last scrolled to. A change of screen size
	// may force the view away from it to keep the cursor in sight, and the
	// view goes back as near to it as it can when the size changes again,
	// so that shrinking a window and enlarging it ends where it started.
	home diagram.Point

	mode   Mode
	anchor diagram.Point // first corner or start point while placing
	// downFirst makes a bent line leave its start vertically instead of
	// horizontally.
	downFirst bool
	typing    typing

	msg  string // shown in the status line until the next key
	quit bool
}

// typing is the state of TypeText and TypeLabel. Typed characters go
// straight into the shape, so it is drawn as it will look; orig is what to
// put back if the typing is cancelled.
type typing struct {
	box  *diagram.Box
	text *diagram.Text
	// fresh means text is new and joins the document only when typing ends.
	fresh bool
	orig  string
	buf   []rune
}

// New returns an editor for doc on a screen of w columns by h rows.
func New(doc *diagram.Document, w, h int) *Editor {
	e := &Editor{doc: doc}
	e.Resize(w, h)
	return e
}

// Doc returns the document being edited.
func (e *Editor) Doc() *diagram.Document { return e.doc }

// Mode returns the current mode.
func (e *Editor) Mode() Mode { return e.mode }

// Cursor returns the canvas cell the cursor is on.
func (e *Editor) Cursor() diagram.Point { return e.cursor }

// View returns the canvas cell shown in the top left corner of the screen.
func (e *Editor) View() diagram.Point { return e.view }

// Done reports whether the user has quit.
func (e *Editor) Done() bool { return e.quit }

// Resize tells the editor the screen is now w columns by h rows.
func (e *Editor) Resize(w, h int) {
	e.w, e.h = max(w, 0), max(h, 0)
	e.view = e.follow(e.home)
}

// HandleKey acts on one key press.
func (e *Editor) HandleKey(k input.Key) {
	if e.quit || k.Code == input.Unknown {
		return
	}
	e.msg = ""
	switch e.mode {
	case Normal:
		e.normalKey(k)
	case PlaceBox, PlaceLine:
		e.placeKey(k)
	case TypeText, TypeLabel:
		e.typeKey(k)
	case ConfirmQuit:
		if k.Is('y', 0) || k.Is('Y', 0) || isInterrupt(k) {
			e.quit = true
		}
		e.mode = Normal
	}
	if view := e.follow(e.view); view != e.view {
		// The user scrolled, so this is where they now want to be.
		e.view, e.home = view, view
	}
}

// isInterrupt reports whether k is Ctrl-C or Ctrl-Q, which back out of
// whatever is going on and, from Normal mode, quit.
func isInterrupt(k input.Key) bool {
	return k.Is('c', input.Ctrl) || k.Is('q', input.Ctrl)
}

func isEnter(k input.Key) bool { return k.Code == input.Enter && k.Mod == 0 }

func (e *Editor) normalKey(k input.Key) {
	switch {
	case e.move(k):
	case k.Is('b', 0):
		e.anchor, e.mode = e.cursor, PlaceBox
	case k.Is('l', 0):
		e.anchor, e.downFirst, e.mode = e.cursor, false, PlaceLine
	case k.Is('t', 0):
		e.typing = typing{text: &diagram.Text{At: e.cursor}, fresh: true}
		e.mode = TypeText
	case k.Is('e', 0), isEnter(k):
		e.editUnderCursor()
	case k.Is('q', 0), isInterrupt(k):
		if len(e.doc.Shapes()) == 0 {
			e.quit = true
		} else {
			e.mode = ConfirmQuit
		}
	case k.Code == input.Paste:
		e.msg = "Press t to start a text, then paste"
	}
}

// move handles the arrow keys and reports whether k was one.
func (e *Editor) move(k input.Key) bool {
	var dx, dy int
	switch k.Code {
	case input.Left:
		dx = -1
	case input.Right:
		dx = 1
	case input.Up:
		dy = -1
	case input.Down:
		dy = 1
	default:
		return false
	}
	if k.Mod != 0 {
		dx, dy = dx*jumpX, dy*jumpY
	}
	b := e.doc.Bounds()
	e.cursor.X = min(max(e.cursor.X+dx, 0), b.W-1)
	e.cursor.Y = min(max(e.cursor.Y+dy, 0), b.H-1)
	return true
}

func (e *Editor) placeKey(k input.Key) {
	switch {
	case e.move(k):
	case k.Code == input.Esc, isInterrupt(k):
		e.mode = Normal
	case k.Code == input.Tab && e.mode == PlaceLine:
		e.downFirst = !e.downFirst
	// Pressing the key that started the shape a second time places it too.
	case e.mode == PlaceBox && (isEnter(k) || k.Is('b', 0)):
		e.placeBox()
	case e.mode == PlaceLine && (isEnter(k) || k.Is('l', 0)):
		e.placeLine()
	}
}

func (e *Editor) placeBox() {
	r := diagram.RectFromCorners(e.anchor, e.cursor)
	if r.W < 2 || r.H < 2 {
		e.msg = "Move first: the corners need different rows and columns"
		return
	}
	b, err := e.doc.AddBox(r)
	if err != nil {
		e.msg = sentence(err)
		return
	}
	// Lines that stop just short of the new box now reach it.
	e.doc.SnapLines()
	e.typing = typing{box: b}
	e.mode = TypeLabel
}

func (e *Editor) placeLine() {
	if e.anchor == e.cursor {
		e.msg = "Move first: the line needs somewhere to end"
		return
	}
	if _, err := e.doc.AddLine(e.linePath()...); err != nil {
		e.msg = sentence(err)
		return
	}
	e.mode = Normal
}

// linePath is the route of the line being placed: straight if the cursor is
// level with or directly above or below the start, otherwise with one bend,
// and with either end moved onto a box edge it stops just short of. It must
// not be called while the cursor is still on the start.
func (e *Editor) linePath() []diagram.Point {
	a, c := e.anchor, e.cursor
	pts := []diagram.Point{a, c}
	if a.X != c.X && a.Y != c.Y {
		bend := diagram.Point{X: c.X, Y: a.Y}
		if e.downFirst {
			bend = diagram.Point{X: a.X, Y: c.Y}
		}
		pts = []diagram.Point{a, bend, c}
	}
	return diagram.SnapEnds(pts, e.doc.Boxes())
}

// editUnderCursor starts typing into the text or box under the cursor. A
// text inside a box is picked ahead of the box, and of boxes that overlap,
// the one showing on top.
func (e *Editor) editUnderCursor() {
	isText := func(s diagram.Shape) bool { _, ok := s.(*diagram.Text); return ok }
	if t, ok := e.doc.TopAt(e.cursor, isText).(*diagram.Text); ok {
		e.typing = typing{text: t, orig: t.Content, buf: []rune(t.Content)}
		e.mode = TypeText
	} else if b := e.doc.BoxAt(e.cursor); b != nil {
		e.typing = typing{box: b, orig: b.Label, buf: []rune(b.Label)}
		e.mode = TypeLabel
	} else {
		e.msg = "Nothing to edit here: put the cursor on a box or a text"
	}
}

func (e *Editor) typeKey(k input.Key) {
	t := &e.typing
	switch {
	case k.Code == input.Esc, isInterrupt(k):
		t.buf = []rune(t.orig)
		e.showTyping()
		e.typing, e.mode = typing{}, Normal
	case isEnter(k):
		e.finishTyping()
	case k.Code == input.Enter && k.Mod == input.Alt, k.Is('j', input.Ctrl):
		e.typeString("\n")
	case k.Code == input.Backspace:
		if len(t.buf) > 0 {
			t.buf = t.buf[:len(t.buf)-1]
			e.showTyping()
		}
	case k.Code == input.Rune && k.Mod == 0:
		e.typeString(string(k.Rune))
	case k.Code == input.Paste:
		e.typeString(pasted(k.Text))
	}
}

// typeString adds s at the end of what is being typed, leaving out
// characters a cell cannot hold and stopping where a text would leave the
// canvas.
func (e *Editor) typeString(s string) {
	t := &e.typing
	skipped := 0
	for _, r := range s {
		if r != '\n' && !diagram.CellRune(r) {
			skipped++
			continue
		}
		if t.text != nil {
			next := string(t.buf) + string(r)
			if e.doc.CheckText(t.text.At, next) != nil {
				e.msg = "No room: the text would run off the canvas"
				break
			}
		}
		t.buf = append(t.buf, r)
	}
	if skipped > 0 && e.msg == "" {
		e.msg = fmt.Sprintf("Left out %d character(s) that cannot go in one cell", skipped)
	}
	e.showTyping()
}

// showTyping copies what has been typed into the shape so it is drawn.
func (e *Editor) showTyping() {
	if t := &e.typing; t.box != nil {
		t.box.Label = string(t.buf)
	} else {
		t.text.Content = string(t.buf)
	}
}

func (e *Editor) finishTyping() {
	t := e.typing
	content := strings.TrimRight(string(t.buf), "\n")
	if strings.TrimSpace(content) == "" {
		content = ""
	}
	switch {
	case t.box != nil:
		t.box.Label = content
	case content == "":
		// A text with nothing visible in it would be an object nobody can
		// find again, so it does not get to exist.
		if !t.fresh && e.doc.Remove(t.text.ID()) {
			e.msg = "Text removed"
		}
	case t.fresh:
		if _, err := e.doc.AddText(t.text.At, content); err != nil {
			e.msg = sentence(err)
		}
	default:
		t.text.Content = content
	}
	e.typing, e.mode = typing{}, Normal
}

// pasted prepares pasted text for typing: line ends become new lines and
// tabs become spaces.
func pasted(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(s)
	return strings.TrimRight(s, "\n")
}

// sentence turns an error into a status line message.
func sentence(err error) string {
	rs := []rune(err.Error())
	if len(rs) > 0 {
		rs[0] = unicode.ToUpper(rs[0])
	}
	return string(rs)
}

// caret is the canvas cell the terminal cursor is shown on: where typing
// continues, or else the cursor.
func (e *Editor) caret() diagram.Point {
	switch e.mode {
	case TypeText:
		c := e.typing.text.Caret()
		c.X = min(c.X, e.doc.Bounds().Right())
		return c
	case TypeLabel:
		return e.typing.box.LabelCaret(e.doc.IsContainer(e.typing.box))
	}
	return e.cursor
}

// viewSize is the part of the screen that shows the canvas: all of it but
// the status line. A screen of a single row has no status line, since
// seeing the cursor matters more.
func (e *Editor) viewSize() (w, h int) {
	if e.h >= 2 {
		return e.w, e.h - 1
	}
	return e.w, e.h
}

// follow returns the view nearest to from that keeps the caret on screen
// with a little of its surroundings, without showing more of the outside
// of the canvas than it has to.
func (e *Editor) follow(from diagram.Point) diagram.Point {
	vw, vh := e.viewSize()
	c, b := e.caret(), e.doc.Bounds()
	return diagram.Point{
		X: scrollAxis(from.X, c.X, vw, b.W, marginX),
		Y: scrollAxis(from.Y, c.Y, vh, b.H, marginY),
	}
}

func scrollAxis(origin, pos, size, limit, margin int) int {
	if size <= 0 {
		return origin
	}
	margin = min(margin, (size-1)/2)
	if pos < origin+margin {
		origin = pos - margin
	}
	if pos > origin+size-1-margin {
		origin = pos - (size - 1 - margin)
	}
	return max(min(origin, limit-size), 0)
}

// Frame returns what the screen should show now.
func (e *Editor) Frame() *term.Screen {
	s := term.NewScreen(e.w, e.h)
	vw, vh := e.viewSize()
	if vw > 0 && vh > 0 {
		e.drawCanvas(s, vw, vh)
		c := e.caret()
		s.CursorX, s.CursorY, s.CursorShown = c.X-e.view.X, c.Y-e.view.Y, true
	}
	if e.h >= 2 {
		for x, r := range []rune(e.status()) {
			s.Set(x, e.h-1, r, term.Reverse)
		}
	}
	return s
}

func (e *Editor) drawCanvas(s *term.Screen, vw, vh int) {
	shapes, active := e.shapesToDraw()
	r := diagram.NewRaster(diagram.Rect{X: e.view.X, Y: e.view.Y, W: vw, H: vh})
	r.Draw(shapes, func(sh diagram.Shape) diagram.Tag {
		if active != nil && sh == active {
			return tagActive
		}
		return 0
	})
	if (e.mode == PlaceBox || e.mode == PlaceLine) && e.anchor == e.cursor {
		// Nothing to preview yet, so show where the shape starts.
		r.Mark(e.anchor, '+', tagActive)
	}

	bounds := e.doc.Bounds()
	for y := 0; y < vh; y++ {
		for x := 0; x < vw; x++ {
			p := diagram.Point{X: e.view.X + x, Y: e.view.Y + y}
			if !bounds.Contains(p) {
				s.Set(x, y, outsideCanvas, term.Dim)
				continue
			}
			c := r.At(p)
			style := term.Style(0)
			if c.Tag == tagActive {
				style = term.Accent | term.Bold
			}
			s.Set(x, y, c.Rune(), style)
		}
	}
}

// shapesToDraw returns the drawing as it would be if the shape being placed
// were placed now, and the shape to highlight: the one being placed or
// typed into, if any. Drawing the preview as part of the whole is what makes
// it show exactly what placing will give, joins and hidden parts included.
func (e *Editor) shapesToDraw() (shapes []diagram.Shape, active diagram.Shape) {
	shapes = e.doc.Shapes()
	with := func(s diagram.Shape) ([]diagram.Shape, diagram.Shape) {
		return append(shapes[:len(shapes):len(shapes)], s), s
	}
	switch e.mode {
	case PlaceBox:
		rect := diagram.RectFromCorners(e.anchor, e.cursor)
		switch {
		case rect.W >= 2 && rect.H >= 2:
			return e.shapesWithBox(&diagram.Box{Rect: rect})
		case e.anchor != e.cursor:
			return with(&diagram.Line{Points: []diagram.Point{e.anchor, e.cursor}})
		}
	case PlaceLine:
		if e.anchor != e.cursor {
			return with(&diagram.Line{Points: e.linePath()})
		}
	case TypeText:
		if e.typing.fresh {
			return with(e.typing.text)
		}
		return shapes, e.typing.text
	case TypeLabel:
		return shapes, e.typing.box
	}
	return shapes, nil
}

// shapesWithBox returns the drawing with box added: the lines it would pull
// onto its edges are shown already pulled, without touching the document.
func (e *Editor) shapesWithBox(box *diagram.Box) ([]diagram.Shape, diagram.Shape) {
	boxes := append(e.doc.Boxes(), box)
	var shapes []diagram.Shape
	for _, s := range e.doc.Shapes() {
		if l, ok := s.(*diagram.Line); ok {
			s = &diagram.Line{Points: diagram.SnapEnds(l.Points, boxes)}
		}
		shapes = append(shapes, s)
	}
	return append(shapes, box), box
}

// status is the text of the status line, as wide as the screen: the mode,
// the position, then a message or a reminder of the keys. When it does not
// all fit, the reminder is shortened first, then dropped, then the position
// goes, and the mode stays to the last. A message or a question matters
// more than where the cursor is, so there the position and then the mode
// make way for it.
func (e *Editor) status() string {
	c := e.caret()
	mode := " " + e.mode.String()
	where := fmt.Sprintf("%s  %d,%d", mode, c.X, c.Y)
	if e.mode == PlaceBox {
		r := diagram.RectFromCorners(e.anchor, e.cursor)
		where += fmt.Sprintf("  %dx%d", r.W, r.H)
	}
	const bar = " │ "

	var tries []string
	switch {
	case e.msg != "":
		tries = []string{where + bar + e.msg, mode + bar + e.msg, " " + e.msg}
	case e.mode == ConfirmQuit:
		// The question gives way last: first the remark about other
		// keys, then the position, then the mode, then its wording.
		h := hints[e.mode]
		tries = []string{where + bar + h[0], where + bar + h[1]}
		for _, question := range h[1:] {
			tries = append(tries, mode+bar+question, " "+question)
		}
	default:
		for _, h := range hints[e.mode] {
			tries = append(tries, where+bar+h)
		}
		tight := strings.Join(strings.Fields(where), " ")
		tries = append(tries, where, tight, mode, e.mode.String())
	}

	var line []rune
	for _, t := range tries {
		if line = []rune(t); len(line) <= e.w {
			break
		}
	}
	if len(line) > e.w {
		// Not even the barest form fits: show its start.
		line = line[:e.w]
		if e.msg != "" && e.w > 0 {
			line[e.w-1] = '…'
		}
	}
	for len(line) < e.w {
		line = append(line, ' ')
	}
	return string(line)
}
