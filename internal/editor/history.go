package editor

import (
	"slices"

	"minidraw/internal/diagram"
)

// Undo and redo.
//
// The history is the drawing as it was after each change, in a row, and
// undo and redo walk along it. No command says what it changed. When a key
// has been handled and the editor is back in Normal mode, the drawing is
// compared with the one the history has for now, and if it differs it is
// the next step. So every command that changes the drawing can be undone
// without knowing about this, a change made in several keys (a move, the
// typing of a label) is one step, and one that was taken back before it was
// finished, with Esc, is none.

// maxHistory is how many changes can be taken back. Older ones are
// forgotten, which keeps a long session from growing without end.
var maxHistory = 1000

// A step shares the shapes that did not change with the step before, so it
// takes room for the ones that did and for a list of all of them, 16 bytes
// a shape. In a drawing of more than bigDrawing shapes those lists are
// what counts, and fewer steps are kept, in proportion, but never fewer
// than minHistory. That holds the lists of a full history to some 64 MB.
const (
	bigDrawing = 4000
	minHistory = 20
)

// historyLimit is how many changes are kept in a drawing of so many shapes.
func historyLimit(shapes int) int {
	if shapes <= bigDrawing {
		return maxHistory
	}
	return min(max(maxHistory*bigDrawing/shapes, minHistory), maxHistory)
}

// history is the row of steps and where in it the drawing is now.
type history struct {
	// steps[at] is the drawing as it is now, between keys in Normal mode;
	// the steps before it are what undo goes back to and the ones after
	// it what redo goes on to. There are none until the first key.
	steps []step
	at    int
	// lost says that steps have been forgotten at the far end.
	lost bool
	// before is where the editor was when the change being made began.
	before place
	// doing names the change being made, for the status line.
	doing string
}

// step is the drawing after one change.
type step struct {
	drawing *diagram.Snapshot
	// filing is the file this drawing belongs to, which is another one
	// from the step where a drawing was opened.
	filing *filing
	// what names the change that led here from the step before.
	what string
	// before is where the editor was just before that change and after
	// where it was just after it. Undo goes to the one and redo to the
	// other, so both show the place where the change was made.
	before, after place
}

// place is where the editor is in a drawing: the cursor, the view, and
// what is selected.
type place struct {
	cursor, view, home diagram.Point
	// keep is what the view kept in sight beyond the cursor, which is
	// less than the margins where a click had put the cursor. Without it
	// the view would not be the same again.
	keep margins
	sel  []diagram.ID
}

func (e *Editor) place() place {
	p := place{cursor: e.cursor, view: e.view, home: e.home, keep: e.keep}
	for id := range e.sel {
		p.sel = append(p.sel, id)
	}
	slices.Sort(p.sel)
	return p
}

// goTo puts the editor where it was at p, as far as the drawing and the
// screen it has now allow.
func (e *Editor) goTo(p place) {
	e.deselect()
	for _, s := range e.doc.Shapes() {
		if _, ok := slices.BinarySearch(p.sel, s.ID()); ok {
			e.sel[s.ID()] = true
		}
	}
	e.cursor = e.onCanvas(p.cursor)
	e.home, e.keep = p.home, p.keep
	e.view = e.follow(p.view)
}

// History returns how many changes undo can take back and how many redo
// can make again.
func (e *Editor) History() (undo, redo int) {
	if len(e.hist.steps) == 0 {
		return 0, 0
	}
	return e.hist.at, len(e.hist.steps) - 1 - e.hist.at
}

// did names the change that the key being handled has made, for the
// status line when it is undone.
func (e *Editor) did(what string) { e.hist.doing = what }

// record makes the drawing as it is now the next step of the history, if
// it is not the drawing the history has already, or whatever it is if
// always is set. What redo could have gone on to is gone then: the
// drawing has gone another way.
func (e *Editor) record(what string, always bool) {
	h := &e.hist
	if len(h.steps) == 0 {
		// The drawing the editor was started with is where undo stops.
		h.steps, h.at = []step{{drawing: e.doc.Snapshot(nil), filing: e.filing}}, 0
		return
	}
	now := e.doc.Snapshot(h.steps[h.at].drawing)
	if now == h.steps[h.at].drawing && !always {
		return
	}
	if what == "" {
		what = "change"
	}
	clear(h.steps[h.at+1:])
	after := e.place()
	h.steps = append(h.steps[:h.at+1], step{drawing: now, filing: e.filing, what: what, before: h.before, after: after})
	h.at++
	if extra := len(h.steps) - 1 - historyLimit(len(e.doc.Shapes())); extra > 0 {
		h.steps = slices.Delete(h.steps, 0, extra)
		h.at, h.lost = h.at-extra, true
	}
	// A change that follows in the same keys begins here.
	h.before = after
}

// undo takes back the last change: the drawing is as it was before it, and
// so are the cursor, the view and the selection.
func (e *Editor) undo() {
	h := &e.hist
	if h.at == 0 {
		e.msg = "Nothing to undo"
		if h.lost {
			e.msg = "Nothing more to undo: older changes are not kept"
		}
		return
	}
	undone := h.steps[h.at]
	h.at--
	e.show(h.steps[h.at], undone.before)
	e.msg = "Undid " + undone.what + ": U redoes it"
}

// redo makes the change again that undo took back last.
func (e *Editor) redo() {
	h := &e.hist
	if h.at+1 >= len(h.steps) {
		e.msg = "Nothing to redo"
		return
	}
	h.at++
	e.show(h.steps[h.at], h.steps[h.at].after)
	e.msg = "Redid " + h.steps[h.at].what + ": u undoes it"
}

// show makes the drawing of a step the one being edited, in the file it
// belongs to, with the editor at p.
func (e *Editor) show(s step, p place) {
	e.doc.Restore(s.drawing)
	e.filing = s.filing
	e.goTo(p)
}

// wrote is for when a file has been written, a drawing or an export. The
// history may hold other drawings, from before one was opened, that were
// kept in that file or exported to it. What they know about it is no
// longer so: they are not what it holds, and writing them over it again is
// to be asked about like writing over any other file.
func (e *Editor) wrote(name string) {
	var last *filing
	for _, s := range e.hist.steps {
		f := s.filing
		if f == last || f == e.filing {
			continue
		}
		last = f
		if f.file != "" && e.files.Same(f.file, name) {
			f.onDisk, f.saved = false, nil
		}
		for to := range f.exported {
			if e.files.Same(to, name) {
				delete(f.exported, to)
			}
		}
	}
}
