package editor

import (
	"fmt"
	"slices"
	"strings"

	"minidraw/internal/diagram"
)

// maxFindShown is how much of what was looked for the status line quotes.
const maxFindShown = 30

// find puts the cursor on the first shape that has what in what was typed
// into it: the label of a box, or a text, which on the canvas is easily
// taken for a label. The first is the one highest up and, of those in one
// row, the one furthest left, which is the order they are read in on
// screen; the order they were drawn in is nothing the canvas shows.
//
// Capitals and small letters are the same, and a line break in a label is
// a space, since nothing on screen tells a row begun with Enter from one
// the label was broken into to fit its box.
//
// The cursor goes to the top left corner of the shape, where s selects it
// and e types into it, and the shape is brought into view.
func (e *Editor) find(what string) {
	if what == "" {
		e.refuse("Find what? Type part of a label after it, as in :find gateway")
		return
	}
	shown := what
	if rs := []rune(shown); len(rs) > maxFindShown {
		shown = string(rs[:maxFindShown-1]) + "…"
	}
	fold := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "\n", " ")) }
	var found []diagram.Shape
	for _, s := range e.doc.Shapes() {
		var typed string
		switch s := s.(type) {
		case *diagram.Box:
			typed = s.Label
		case *diagram.Text:
			typed = s.Content
		}
		if strings.Contains(fold(typed), fold(what)) {
			found = append(found, s)
		}
	}
	if len(found) == 0 {
		e.refuse("Not found: no label or text has \"%s\" in it", shown)
		return
	}
	slices.SortStableFunc(found, func(a, b diagram.Shape) int {
		ra, rb := a.Bounds(), b.Bounds()
		if ra.Y != rb.Y {
			return ra.Y - rb.Y
		}
		return ra.X - rb.X
	})
	r := found[0].Bounds()
	e.cursor = diagram.Point{X: r.X, Y: r.Y}
	e.bringIntoView(r)
	e.msg = fmt.Sprintf("Found \"%s\"", shown)
	if n := len(found); n > 1 {
		e.msg += fmt.Sprintf(": the first of %d, from the top", n)
	}
}

// bringIntoView moves the view just far enough to show r, with the usual
// room beyond it. If r is larger than the screen it shows the part the
// cursor is in.
func (e *Editor) bringIntoView(r diagram.Rect) {
	vw, vh := e.viewSize()
	b := e.doc.Bounds()
	far := diagram.Point{
		X: scrollAxis(e.view.X, r.Right(), vw, b.W, e.keep.left, e.keep.right),
		Y: scrollAxis(e.view.Y, r.Bottom(), vh, b.H, e.keep.top, e.keep.bottom),
	}
	e.view = e.follow(far)
	e.home = e.view
}
