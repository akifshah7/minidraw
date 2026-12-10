// Package editor is the editor itself, with no terminal attached: it takes
// key presses, changes the drawing, and says what the screen should show.
package editor

import (
	"fmt"
	"strings"
	"unicode"

	"minidraw/internal/cells"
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
	// ConfirmQuit is asking whether to quit and lose the changes that have
	// not been saved.
	ConfirmQuit
	// MarkArea has one corner of an area marked and waits for the other;
	// the shapes inside it join the selection.
	MarkArea
	// Move is moving the selection with the arrow keys.
	Move
	// Resize is moving a corner of the selected boxes, or an end or corner
	// of the selected line, with the arrow keys.
	Resize
	// SaveAs is typing the name of the file to save the drawing in.
	SaveAs
	// OpenFile is typing the name of the file to open.
	OpenFile
	// ConfirmOpen is asking whether to open another drawing and lose the
	// changes to this one that have not been saved.
	ConfirmOpen
	// ConfirmOverwrite is asking whether to save over a file that is there
	// already and is not the one the drawing came from, or to export over
	// one that this drawing was not exported to before.
	ConfirmOverwrite
	// ExportAs is asking which kind of text to export the drawing as.
	ExportAs
	// ExportTo is typing the name of the file to export to.
	ExportTo
	// Tidy is waiting for the key that says how to tidy the selection: to
	// align it, spread it evenly or make it one size.
	Tidy
	// Grid is waiting for the key that says what to do about the grid: to
	// turn it on or off, set its spacing, put a guide on the column or the
	// row of the cursor or take it away, or show or hide the rulers.
	Grid
	// Spacing is typing the spacing of the grid.
	Spacing
	// Command is typing a command after a colon, as in vim.
	Command
)

func (m Mode) String() string {
	return [...]string{"NORMAL", "BOX", "LINE", "TEXT", "LABEL", "QUIT", "AREA", "MOVE", "RESIZE", "SAVE", "OPEN", "OPEN", "SAVE", "EXPORT", "EXPORT", "TIDY", "GRID", "GRID", "COMMAND"}[m]
}

// hints are the reminders shown in the status line for each mode, from the
// fullest wording to the barest. The status line uses the first that fits,
// so on a narrow screen the least needed reminders go first and the way out
// of the mode stays to the end.
var hints = [...][]string{
	Normal: {
		"b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  K unlock  # grid  w save  o open  E export  q quit  Shift+arrows jump",
		"b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  K unlock  w save  o open  E export  q quit  Shift+arrows jump",
		"b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  w save  o open  E export  q quit  Shift+arrows jump",
		"b box  l line  t text  e edit  s select  v area  p paste  w save  o open  E export  q quit  Shift+arrows jump",
		"b box  l line  t text  e edit  s select  v area  w save  o open  E export  q quit",
		"b box  l line  t text  e edit  s select  v area  w save  o open  q quit",
		"b box  l line  t text  e edit  s select  v area  w save  q quit",
		"b box  l line  t text  e edit  s select  w save  q quit",
		"b box  l line  t text  e edit  w save  q quit",
		"b box  l line  t text  w save  q quit",
		"b l t e s v w o  q quit",
		"b l t e  q quit",
		"q quit",
	},
	PlaceBox: {
		"Enter place  Esc cancel  arrows move the other corner",
		"Enter place  Esc cancel",
		"Enter  Esc",
	},
	PlaceLine: {
		"Enter place  Esc cancel  Tab other bend  > < arrow heads  arrows move the end",
		"Enter place  Esc cancel  Tab other bend  > < arrow heads",
		"Enter place  Esc cancel  Tab other bend",
		"Enter place  Esc cancel",
		"Enter  Esc",
	},
	TypeText:  typingHints,
	TypeLabel: typingHints,
	ConfirmQuit: {
		"Unsaved changes. Quit anyway?  y quit  w save first  other keys stay",
		"Unsaved changes. Quit anyway?  y quit  w save first",
		"Not saved. Quit?  y quit  w save first",
		"Quit? y",
	},
	ConfirmOpen: {
		"Unsaved changes. Open another drawing?  y open  w save first  other keys stay",
		"Unsaved changes. Open another drawing?  y open  w save first",
		"Not saved. Open another?  y open  w save first",
		"Open? y",
	},
	MarkArea: {
		"Enter select what is inside  Esc cancel  arrows move the other corner",
		"Enter select what is inside  Esc cancel",
		"Enter select  Esc cancel",
		"Enter  Esc",
	},
	Move: {
		"Enter done  Esc put back  arrows move the selection",
		"Enter done  Esc put back",
		"Enter  Esc",
	},
	Resize: {
		"Enter done  Esc put back  Tab next corner  arrows move the corner",
		"Enter done  Esc put back  Tab next corner",
		"Enter done  Esc put back",
		"Enter  Esc",
	},
	Tidy: {
		"align: l left  r right  t top  b bottom  c centres  m middles   spread: a across  d down   same: w width  h height  s size   Esc cancel",
		"l left  r right  t top  b bottom  c centre  m middle  a across  d down  w width  h height  s size  Esc cancel",
		"l r t b c m align  a d spread  w h s size  Esc cancel",
		"l r t b c m align  a d spread  w h s size",
		"l r t b c m  a d  w h s  Esc cancel",
		"l r t b c m a d w h s",
		"Esc cancel",
	},
	Grid: {
		"g grid on/off  s spacing  c guide on this column  r guide on this row  u ruler on/off  Esc cancel",
		"g grid on/off  s spacing  c column guide  r row guide  u ruler  Esc cancel",
		"g grid  s spacing  c r guide  u ruler  Esc cancel",
		"g grid  s spacing  c r guide  u ruler",
		"g s c r u  Esc cancel",
		"Esc cancel",
	},
}

var typingHints = []string{
	"Esc done  Enter new line  Ctrl+C cancel  arrows move in the text",
	"Esc done  Enter new line  Ctrl+C cancel",
	"Esc done  Enter new line",
	"Esc done",
}

// selectionHints replace the Normal reminders while something is selected.
var selectionHints = []string{
	"m move  r resize  d delete  c copy  x cut  + duplicate  g group  G ungroup  k lock  T tidy  1-5 style  > < arrow heads  a add/remove  v add area  E export  Esc deselect",
	"m move  r resize  d delete  c copy  x cut  + duplicate  g group  G ungroup  k lock  1-5 style  > < arrow heads  a add/remove  v add area  E export  Esc deselect",
	"m move  r resize  d delete  c copy  x cut  + duplicate  1-5 style  > < arrow heads  a add/remove  v add area  E export  Esc deselect",
	"m move  r resize  d delete  c copy  x cut  + duplicate  1-5 style  > < arrow heads  a add/remove  v add area  Esc deselect",
	"m move  r resize  d delete  c copy  x cut  + duplicate  1-5 style  a add/remove  v add area  Esc deselect",
	"m move  r resize  d delete  c copy  x cut  + dup  1-5 style  a add  v area  Esc deselect",
	"m move  r resize  d delete  c copy  x cut  + dup  1-5 style  a add",
	"m move  r resize  d del  c copy  x cut  + dup  1-5 style",
	"m move  r resize  d del  c copy  + dup  1-5 style",
	"m move  r resize  d delete",
	"m r d c x + 1-5 a v  Esc",
	"Esc deselect",
}

// lineSelectionHints are the selection reminders when only lines are
// selected: those have arrow heads to set where boxes have a style.
var lineSelectionHints = func() []string {
	var out []string
	for _, h := range selectionHints[3:] {
		h = strings.Replace(h, "1-5 style", "> < arrows", 1)
		out = append(out, strings.Replace(h, "+ 1-5 a", "+ > < a", 1))
	}
	return out
}()

// lineResizeHints replace the Resize reminders when it is a line that is
// being changed.
var lineResizeHints = []string{
	"Enter done  Esc put back  Tab next point  arrows move the end or corner",
	"Enter done  Esc put back  Tab next point",
	"Enter done  Esc put back",
	"Enter  Esc",
}

const (
	// A jump covers about the same distance on screen either way, since
	// cells are roughly twice as tall as they are wide.
	jumpX = 8
	jumpY = 4

	// Rows and columns kept visible beyond the cursor when scrolling.
	marginX = 4
	marginY = 2

	// tagActive marks the shapes being worked on: the one being placed or
	// typed into, and the selection.
	tagActive diagram.Tag = 1

	// areaFrame outlines the area being marked, where the canvas is blank.
	areaFrame = '·'
	// selectionMark is put on selected shapes, so that the selection can be
	// seen without colour and in a screen read back as text.
	selectionMark = '◆'

	outsideCanvas = '░'
)

// margins is how many columns and rows of the canvas are kept in sight
// beyond the cursor as the view follows it: to its left and its right,
// above it and below it.
type margins struct{ left, right, top, bottom int }

var fullMargins = margins{left: marginX, right: marginX, top: marginY, bottom: marginY}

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
	// keep is what the view keeps in sight beyond the cursor. It is the
	// full margins unless a click has put the cursor nearer to an edge of
	// the view than that: the view stays where it is then, and the margin
	// on that side is what the click left of it, until the cursor is the
	// full margin away from that edge again (see regain).
	keep margins

	mode Mode
	// times is how many presses of the same arrow key the key in hand
	// stands for (see HandleKeys), if it is more than one.
	times  int
	anchor diagram.Point // first corner or start point while placing
	// downFirst makes a bent line leave its start vertically instead of
	// horizontally.
	downFirst bool
	// arrows says which ends of the line being placed get an arrow head:
	// its start and its end.
	arrows [2]bool
	typing typing

	// sel holds the IDs of the selected shapes.
	sel map[diagram.ID]bool
	// pickedAt is the cell where s made the selection what it is now;
	// pressing s there again steps to the next shape under the cursor.
	pickedAt diagram.Point
	grab     grab
	// held is what the mouse is in the middle of, between its button
	// going down and being let go.
	held held
	// clip is the clipboard: copies of the shapes last copied or cut, which
	// are in no document.
	clip []diagram.Shape

	// hist is what undo and redo go back and forth in.
	hist history

	files Files
	// filing is what is known about the file of the drawing being edited.
	// Opening a drawing starts another, and undoing that goes back to the
	// one before.
	*filing
	prompt prompt
	// target is the file that ConfirmOverwrite is asking about.
	target string
	// after is what happens once the drawing has been saved.
	after after
	// exp is the export that a name is being asked for, if one is.
	exp export

	msg string // shown in the status line until the next key
	// refused says that the message is that a command of the command
	// line was not carried out, which a script of commands stops at.
	refused bool
	quit    bool
}

// New returns an editor for doc on a screen of w columns by h rows.
func New(doc *diagram.Document, w, h int) *Editor {
	e := &Editor{doc: doc, keep: fullMargins, sel: map[diagram.ID]bool{}, pickedAt: nowhere, files: disk}
	// The drawing is in no file yet, so all that is in it is unsaved.
	e.filing = &filing{saved: diagram.New(doc.Bounds().W, doc.Bounds().H).Encode()}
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

// Size returns the size of the screen the editor draws for.
func (e *Editor) Size() (w, h int) { return e.w, e.h }

// Resize tells the editor the screen is now w columns by h rows.
func (e *Editor) Resize(w, h int) {
	e.w, e.h = max(w, 0), max(h, 0)
	e.view = e.follow(e.home)
	e.regain()
}

// HandleKeys acts on the keys that came in together, in their order, as
// HandleKey acts on each. They come one at a time unless the editor is
// behind, which it is when every step of a move takes longer than the
// keyboard takes to repeat: a box with dozens of lines on it, all of which
// are routed again at every step. Then the keys that have piled up are
// not worked off one by one, which would go on long after the key was let
// go:
//
//   - The same arrow key several times over, while a selection is being
//     moved, is a step for each press as long as those steps are known
//     already (see diagram.Drag.Ahead), which takes no time. Then the
//     selection goes to the furthest place that is known, in one step,
//     and the presses that would take it further are owed until the
//     place they ask for has been worked out (see stepBy and Behind).
//     Where nothing is worked out ahead, all the presses are one step
//     that many times as long, taken like a jump: as far that way as the
//     selection can go.
//   - Of the places the mouse was dragged through, the last is the one
//     that counts. The selection goes where the mouse is from where it
//     was picked up, not from where the last report left it, so the
//     reports in between change nothing.
func (e *Editor) HandleKeys(keys []input.Key) {
	for i := 0; i < len(keys); i++ {
		k := keys[i]
		dragging := (e.mode == Move || e.mode == Resize) && e.held.on
		if dragging && k.Code == input.Drag && i+1 < len(keys) && keys[i+1].Code == input.Drag {
			continue
		}
		e.times = 1
		if _, _, ok := arrow(k); ok && e.mode == Move && !e.snapping() {
			for i+1 < len(keys) && keys[i+1] == k {
				e.times++
				i++
			}
		}
		e.HandleKey(k)
	}
	e.times = 1
}

// HandleKey acts on one key press, or on one thing the mouse did.
func (e *Editor) HandleKey(k input.Key) {
	if e.quit || k.Code == input.Unknown {
		return
	}
	// The presses still owed to a move come before any key but another
	// press of theirs, which joins them, and a key that takes the move
	// back, which leaves nothing owed.
	switch dx, dy, ok := arrow(k); {
	case e.mode == Move && (k.Code == input.Esc || isInterrupt(k)):
		e.grab.owed = 0
	case !ok || [2]int{dx, dy} != e.grab.way || e.snapping():
		e.Settle()
	}
	var mouse func()
	switch k.Code {
	case input.Press, input.Drag, input.Release:
		// What the mouse does that means nothing is passed over like a
		// key that has no meaning, and the message that is up stays.
		if mouse = e.mouseDoes(k); mouse == nil {
			return
		}
	default:
		// A key takes over from the mouse: what the mouse does next is
		// not the rest of a click or a drag that began before the key.
		e.held = held{}
	}
	e.msg, e.refused = "", false
	if e.mode == Normal {
		// A change that this key makes or begins is made to the drawing
		// the history has for now, from where the editor is now.
		e.record("", false)
		e.hist.before, e.hist.doing = e.place(), ""
	}
	if mouse != nil {
		mouse()
	} else {
		e.modeKey(k)
	}
	if e.mode == Normal {
		// Whatever the keys since the last time have changed is one step
		// for undo.
		e.record(e.hist.doing, false)
	}
	e.scroll()
}

// scroll takes the view along with the cursor, after whatever has moved
// the cursor.
func (e *Editor) scroll() {
	if view := e.follow(e.view); view != e.view {
		// The user scrolled, so this is where they now want to be.
		e.view, e.home = view, view
	}
	e.regain()
}

// modeKey acts on a key as the mode the editor is in takes it.
func (e *Editor) modeKey(k input.Key) {
	switch e.mode {
	case Normal:
		e.normalKey(k)
	case PlaceBox, PlaceLine:
		e.placeKey(k)
	case TypeText, TypeLabel:
		e.typeKey(k)
	case MarkArea:
		e.areaKey(k)
	case Move:
		e.moveKey(k)
	case Resize:
		e.resizeKey(k)
	case Tidy:
		e.tidyKey(k)
	case Grid:
		e.gridKey(k)
	case ConfirmQuit, ConfirmOpen, ConfirmOverwrite:
		e.questionKey(k)
	case ExportAs:
		e.exportKey(k)
	case SaveAs, OpenFile, ExportTo, Spacing, Command:
		e.promptKey(k)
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
		e.deselect()
		e.startOnGrid()
		e.anchor, e.mode = e.cursor, PlaceBox
	case k.Is('l', 0):
		e.deselect()
		// A line that starts on a box or right beside one is there to be
		// attached to it, which matters more than the grid.
		if !e.byBox(e.cursor) {
			e.startOnGrid()
		}
		e.anchor, e.downFirst, e.arrows, e.mode = e.cursor, false, [2]bool{}, PlaceLine
	case k.Is('t', 0):
		e.deselect()
		e.startTyping(typing{text: &diagram.Text{At: e.cursor}, fresh: true}, TypeText)
	case k.Is('e', 0), isEnter(k):
		e.editUnderCursor()
	case k.Is('s', 0):
		e.selectUnderCursor()
	case k.Is('a', 0):
		e.addUnderCursor()
	case k.Is('v', 0):
		e.anchor, e.mode = e.cursor, MarkArea
	case k.Is('m', 0):
		e.startMove()
	case k.Is('r', 0):
		e.startResize()
	case k.Is('d', 0), k.Code == input.Delete:
		e.deleteSelection()
	case k.Is('c', 0):
		e.copySelection()
	case k.Is('x', 0):
		e.cutSelection()
	case k.Is('p', 0):
		e.paste()
	case k.Is('+', 0):
		e.duplicate()
	case k.Code == input.Rune && k.Mod == 0 && k.Rune >= '1' && int(k.Rune-'1') < len(styleKeys):
		e.setStyle(styleKeys[k.Rune-'1'])
	case k.Is('<', 0):
		e.toggleArrows(0)
	case k.Is('>', 0):
		e.toggleArrows(1)
	case k.Is('g', 0):
		e.group()
	case k.Is('G', 0):
		e.ungroup()
	case k.Is('k', 0):
		e.lock()
	case k.Is('K', 0):
		e.unlock()
	case k.Is('T', 0):
		e.startTidy()
	case k.Is('#', 0):
		e.mode = Grid
	case k.Is('u', 0), k.Is('z', input.Ctrl):
		e.undo()
	case k.Is('U', 0), k.Is('y', input.Ctrl), k.Is('r', input.Ctrl):
		e.redo()
	case k.Code == input.Esc:
		e.deselect()
	case k.Is('w', 0), k.Is('s', input.Ctrl):
		e.save()
	case k.Is('W', 0):
		e.askName(SaveAs, e.file)
	case k.Is(':', 0):
		e.askName(Command, "")
	case k.Is('o', 0), k.Is('o', input.Ctrl):
		e.open()
	case k.Is('E', 0):
		e.export()
	case k.Is('q', 0), isInterrupt(k):
		e.askToQuit()
	case k.Code == input.Paste:
		e.msg = "Press t to start a text, then paste"
	}
}

// arrow reports whether k is an arrow key and how far it moves things: one
// cell, or a jump with a modifier held.
func arrow(k input.Key) (dx, dy int, ok bool) {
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
		return 0, 0, false
	}
	if k.Mod != 0 {
		dx, dy = dx*jumpX, dy*jumpY
	}
	return dx, dy, true
}

// move handles the arrow keys and reports whether k was one.
func (e *Editor) move(k input.Key) bool {
	dx, dy, ok := arrow(k)
	if ok {
		e.cursor = e.onCanvas(diagram.Point{X: e.cursor.X + dx, Y: e.cursor.Y + dy})
	}
	return ok
}

// onCanvas returns the canvas cell nearest to p.
func (e *Editor) onCanvas(p diagram.Point) diagram.Point {
	b := e.doc.Bounds()
	return diagram.Point{X: min(max(p.X, 0), b.W-1), Y: min(max(p.Y, 0), b.H-1)}
}

func (e *Editor) placeKey(k input.Key) {
	switch {
	case e.step(k):
	case k.Code == input.Esc, isInterrupt(k):
		e.mode = Normal
	case k.Code == input.Tab && e.mode == PlaceLine:
		e.downFirst = !e.downFirst
	case k.Is('<', 0) && e.mode == PlaceLine:
		e.arrows[0] = !e.arrows[0]
	case k.Is('>', 0) && e.mode == PlaceLine:
		e.arrows[1] = !e.arrows[1]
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
	// Lines that stop just short of the new box now reach it, and the ones
	// that end on it are attached to it. One between other boxes that it
	// was put on goes round it.
	e.join()
	e.doc.GoRound([]*diagram.Box{b})
	// The box is one step for undo and the label typed into it the next,
	// so that taking back a label does not take the box with it.
	e.record("new box", false)
	e.startTyping(typing{box: b}, TypeLabel)
}

func (e *Editor) placeLine() {
	if e.anchor == e.cursor {
		e.msg = "Move first: the line needs somewhere to end"
		return
	}
	l, err := e.doc.AddLine(e.linePath()...)
	if err != nil {
		e.msg = sentence(err)
		return
	}
	l.Ends[0].Arrow, l.Ends[1].Arrow = e.arrows[0], e.arrows[1]
	e.join()
	e.did("new line")
	e.msg = e.attachedNote(l)
	e.mode = Normal
}

// placing is the line that placing would add now, for the preview.
func (e *Editor) placing() *diagram.Line {
	l := &diagram.Line{Points: e.linePath()}
	l.Ends[0].Arrow, l.Ends[1].Arrow = e.arrows[0], e.arrows[1]
	return l
}

// linePath is the route of the line being placed: straight if the cursor is
// level with or directly above or below the start, otherwise with one bend.
// Either end is moved onto a box edge it stops just short of, and an end
// inside a box that hides the line there is cut back to the edge the line
// crosses. It must not be called while the cursor is still on the start.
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
	return diagram.JoinEnds(pts, e.doc.Boxes())
}

// sentence turns an error into a status line message.
func sentence(err error) string {
	rs := []rune(err.Error())
	if len(rs) > 0 {
		rs[0] = unicode.ToUpper(rs[0])
	}
	return string(rs)
}

// caret is the canvas cell the terminal cursor is shown on: where the next
// character typed will go, or else the cursor.
func (e *Editor) caret() diagram.Point {
	switch e.mode {
	case TypeText:
		return e.textCaret()
	case TypeLabel:
		lay := e.labelLayout()
		return lay.CellOnRow(e.caretRow(lay.Rows), e.typing.pos)
	}
	return e.cursor
}

// viewSize is the part of the screen that shows the canvas: all of it but
// the status line and the rulers.
func (e *Editor) viewSize() (w, h int) {
	left, top := e.rulers()
	w, h = e.w-left, e.h-top
	if e.hasStatus() {
		h--
	}
	return w, h
}

// hasStatus reports whether the last row of the screen is the status line.
// A screen of a single row has none, since seeing the cursor matters more,
// except while a file name or a command is typed, which happens in the
// status line.
func (e *Editor) hasStatus() bool {
	return e.h >= 2 || (e.h == 1 && e.asking())
}

// follow returns the view nearest to from that keeps the caret on screen
// with a little of its surroundings, without showing more of the outside
// of the canvas than it has to.
func (e *Editor) follow(from diagram.Point) diagram.Point {
	vw, vh := e.viewSize()
	c, b := e.caret(), e.doc.Bounds()
	return diagram.Point{
		X: scrollAxis(from.X, c.X, vw, b.W, e.keep.left, e.keep.right),
		Y: scrollAxis(from.Y, c.Y, vh, b.H, e.keep.top, e.keep.bottom),
	}
}

// scrollAxis moves origin, the first of the size cells in view, just far
// enough to have pos in view with before cells in sight ahead of it on the
// one side and after on the other, and not past either end of limit cells.
func scrollAxis(origin, pos, size, limit, before, after int) int {
	if size <= 0 {
		return origin
	}
	before, after = min(before, (size-1)/2), min(after, (size-1)/2)
	if pos < origin+before {
		origin = pos - before
	}
	if pos > origin+size-1-after {
		origin = pos - (size - 1 - after)
	}
	return max(min(origin, limit-size), 0)
}

// room is how much of the full margins is in sight beyond the caret on
// each side, in the view as it is.
func (e *Editor) room() margins {
	vw, vh := e.viewSize()
	c := e.caret()
	of := func(full, cells int) int { return max(min(full, cells), 0) }
	return margins{
		left:   of(marginX, c.X-e.view.X),
		right:  of(marginX, e.view.X+vw-1-c.X),
		top:    of(marginY, c.Y-e.view.Y),
		bottom: of(marginY, e.view.Y+vh-1-c.Y),
	}
}

// regain puts a margin that a click has cut down back to what it always
// is, once that much is in sight beyond the caret again, or as much as a
// small screen ever has. Until then the view keeps still while the cursor
// stays in it, and goes a cell at a time when the cursor leaves it.
func (e *Editor) regain() {
	vw, vh := e.viewSize()
	now := e.room()
	back := func(kept, inSight, full, size int) int {
		if inSight >= min(full, (size-1)/2) {
			return full
		}
		return kept
	}
	e.keep = margins{
		left:   back(e.keep.left, now.left, marginX, vw),
		right:  back(e.keep.right, now.right, marginX, vw),
		top:    back(e.keep.top, now.top, marginY, vh),
		bottom: back(e.keep.bottom, now.bottom, marginY, vh),
	}
}

// Frame returns what the screen should show now.
func (e *Editor) Frame() *term.Screen {
	s := term.NewScreen(e.w, e.h)
	vw, vh := e.viewSize()
	if vw > 0 && vh > 0 {
		left, top := e.rulers()
		e.drawCanvas(s, left, top, vw, vh)
		e.drawRulers(s, left, top, vw, vh)
		c := e.caret()
		s.CursorX, s.CursorY, s.CursorShown = left+c.X-e.view.X, top+c.Y-e.view.Y, true
	}
	if e.hasStatus() {
		var line string
		if e.asking() {
			// The name is typed in the status line, so the caret is there.
			var name []rune
			name, s.CursorX = e.promptLine()
			line, s.CursorY, s.CursorShown = string(name), e.h-1, e.w > 0
		} else {
			line = e.status()
		}
		for x := s.Put(0, e.h-1, line, term.Reverse); x < e.w; x++ {
			s.Set(x, e.h-1, ' ', term.Reverse)
		}
	}
	return s
}

// drawCanvas draws the vw by vh cells of the canvas that are in view, with
// the first of them on column left and row top of the screen.
func (e *Editor) drawCanvas(s *term.Screen, left, top, vw, vh int) {
	shapes, active := e.shapesToDraw()
	selected := e.shownSelected()
	r := diagram.NewRaster(diagram.Rect{X: e.view.X, Y: e.view.Y, W: vw, H: vh})
	if e.mode == TypeLabel {
		r.ScrollLabel(e.typing.box, e.typing.top)
	}
	r.Draw(shapes, func(sh diagram.Shape) diagram.Tag {
		if selected[sh.ID()] || (active != nil && sh == active) {
			return tagActive
		}
		return 0
	})
	for _, sh := range shapes {
		if selected[sh.ID()] {
			for _, p := range e.selectionMarks(sh) {
				r.Mark(p, selectionMark, tagActive)
			}
		}
	}
	if (e.mode == PlaceBox || e.mode == PlaceLine) && e.anchor == e.cursor {
		// Nothing to preview yet, so show where the shape starts.
		r.Mark(e.anchor, '+', tagActive)
	}
	if e.mode == MarkArea {
		e.drawAreaFrame(r, diagram.RectFromCorners(e.anchor, e.cursor))
	}
	if e.mode == Resize && e.grab.frame {
		e.drawAreaFrame(r, e.grab.drag.Frame())
	}

	bounds := e.doc.Bounds()
	behind := e.backdrop(shapes, vw, vh)
	for y := 0; y < vh; y++ {
		for x := 0; x < vw; x++ {
			p := diagram.Point{X: e.view.X + x, Y: e.view.Y + y}
			if !bounds.Contains(p) {
				s.Set(left+x, top+y, outsideCanvas, term.Dim)
				continue
			}
			c := r.At(p)
			style := term.Style(0)
			if c.Tag == tagActive {
				style = term.Accent | term.Bold
			}
			switch {
			case c.Half == diagram.RightHalf:
				// Shown by the cell before, unless that is off the screen.
				if x == 0 {
					s.Set(left+x, top+y, ' ', style)
				}
			case c.Half == diagram.LeftHalf || c.Rest != "":
				// Put leaves a blank for a character whose right half
				// is off the screen.
				s.Put(left+x, top+y, c.Text(), style)
			case behind != nil && behind[y*vw+x] != 0 && c.Ch == 0 && c.Rune() == ' ':
				// Nothing is drawn here, so the grid or a guide shows.
				s.Set(left+x, top+y, behind[y*vw+x], term.Dim)
			default:
				s.Set(left+x, top+y, c.Rune(), style)
			}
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
			return with(e.placing())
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
// onto its edges are shown already pulled, and the ones that would end
// inside it already cut back to its edge, without touching the document.
func (e *Editor) shapesWithBox(box *diagram.Box) ([]diagram.Shape, diagram.Shape) {
	boxes := append(e.doc.Boxes(), box)
	var shapes []diagram.Shape
	for _, s := range e.doc.Shapes() {
		if l, ok := s.(*diagram.Line); ok {
			s = &diagram.Line{Points: l.Joined(boxes), Ends: l.Ends}
		}
		shapes = append(shapes, s)
	}
	return append(shapes, box), box
}

// statusDetail is what the status line shows after the position: the size
// of what is being placed, marked or resized, how far the selection has
// moved, or how many shapes are selected.
func (e *Editor) statusDetail() string {
	switch e.mode {
	case PlaceBox, MarkArea:
		r := diagram.RectFromCorners(e.anchor, e.cursor)
		return fmt.Sprintf("  %dx%d", r.W, r.H)
	case Move:
		return fmt.Sprintf("  %+d,%+d", e.grab.dx, e.grab.dy)
	case Resize:
		if e.grab.frame {
			f := e.grab.drag.Frame()
			return fmt.Sprintf("  %dx%d", f.W, f.H)
		}
		if b := e.grab.lead; b != nil {
			return fmt.Sprintf("  %dx%d", b.Rect.W, b.Rect.H)
		}
	case Normal, Tidy:
		if n := len(e.sel); n > 0 {
			return fmt.Sprintf("  %d selected", n)
		}
	case Grid:
		g := e.doc.Grid()
		if g.On {
			return fmt.Sprintf("  grid %dx%d on", g.X, g.Y)
		}
		return fmt.Sprintf("  grid %dx%d off", g.X, g.Y)
	}
	return ""
}

// hints returns the reminders for the status line, fullest wording first.
func (e *Editor) hints() []string {
	switch {
	case e.mode == Normal && len(e.sel) > 0:
		if e.onlyLinesSelected() {
			return lineSelectionHints
		}
		return selectionHints
	case e.mode == Resize && e.grab.line != nil:
		return lineResizeHints
	}
	return hints[e.mode]
}

// status is the text of the status line, as wide as the screen: the mode,
// the position, the file if the drawing has one, then a message or a
// reminder of the keys. When it does not all fit, the reminder is shortened
// first, then the file goes, then the reminder, then the position, and the
// mode stays to the last. A message or a question matters more than where
// the cursor is, so there the position and then the mode make way for it.
// While a file name or a command is typed the line is promptLine instead.
func (e *Editor) status() string {
	c := e.caret()
	name := e.mode.String()
	if e.mode == ConfirmOverwrite && e.exp.active {
		name = ExportTo.String() // the question is part of an export
	}
	mode := " " + name
	where := fmt.Sprintf("%s  %d,%d", mode, c.X, c.Y)
	where += e.statusDetail()
	// The file's name comes after the position and gives way before it.
	named := where + e.fileNote()
	const bar = " │ "

	var tries []string
	switch {
	case e.msg != "":
		tries = []string{named + bar + e.msg, where + bar + e.msg, mode + bar + e.msg, " " + e.msg}
	case e.mode == ConfirmQuit, e.mode == ConfirmOpen, e.mode == ConfirmOverwrite, e.mode == ExportAs:
		// The question gives way last: first the file's name, then the
		// remark about other keys, then the position, then the mode, then
		// its wording.
		h := e.question()
		tries = []string{named + bar + h[0], named + bar + h[1], where + bar + h[0], where + bar + h[1]}
		for _, question := range h[1:] {
			tries = append(tries, mode+bar+question, " "+question)
		}
	default:
		reminders := e.hints()
		for _, h := range reminders {
			tries = append(tries, named+bar+h)
		}
		// The name is worth more than a longer reminder, and less than
		// the last one, which is the way out.
		tries = append(tries, where+bar+reminders[len(reminders)-1])
		tight := strings.Join(strings.Fields(where), " ")
		tries = append(tries, where, tight, mode, name)
	}

	// What a message quotes from a label may be two cells to a character,
	// so the line is measured in cells.
	var line []rune
	for _, t := range tries {
		if line = []rune(t); cells.Width(line) <= e.w {
			break
		}
	}
	if cells.Width(line) > e.w {
		// Not even the barest form fits: show its start.
		if e.msg != "" && e.w > 0 {
			line = append(cells.Clip(line, e.w-1), '…')
		} else {
			line = cells.Clip(line, e.w)
		}
	}
	for n := cells.Width(line); n < e.w; n++ {
		line = append(line, ' ')
	}
	return string(line)
}
