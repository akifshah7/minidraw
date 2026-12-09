package editor

import (
	"fmt"
	"strings"

	"minidraw/internal/cells"
	"minidraw/internal/diagram"
	"minidraw/internal/input"
)

// typing is the state of TypeText and TypeLabel. What is typed goes straight
// into the shape, so it is drawn as it will look; orig is what to put back
// if the typing is cancelled.
type typing struct {
	box  *diagram.Box
	text *diagram.Text
	// fresh means text is new and joins the document only when typing ends.
	fresh bool
	orig  string
	buf   []rune
	// pos is where the next character goes: in front of buf[pos], or at the
	// end. It is never in the middle of a character that is several runes
	// (see package cells); the caret and the keys that delete go by whole
	// characters.
	pos int
	// top is the first row of a label that shows while it has more rows
	// than its box has room for.
	top int
	// eol says that the caret was put at the end of a row, by End or by
	// Up or Down to a shorter row. Where the row was broken with no space,
	// that is also the start of the next row, and this is what keeps the
	// caret on the row it was put on.
	eol bool
}

// editUnderCursor starts typing into the text or box under the cursor, at
// the end of what is there. A text inside a box is picked ahead of the box,
// and of boxes that overlap, the one showing on top.
func (e *Editor) editUnderCursor() {
	isText := func(s diagram.Shape) bool { _, ok := s.(*diagram.Text); return ok }
	t, isT := e.doc.TopAt(e.cursor, isText).(*diagram.Text)
	b := e.doc.BoxAt(e.cursor)
	switch {
	case isT && e.doc.Locked(t):
		e.msg = e.lockedNote(t)
	case isT:
		e.startTyping(typing{text: t, orig: t.Content}, TypeText)
	case b != nil && e.doc.Locked(b):
		e.msg = e.lockedNote(b)
	case b != nil:
		e.startTyping(typing{box: b, orig: b.Label}, TypeLabel)
	default:
		e.msg = "Nothing to edit here: put the cursor on a box or a text"
	}
}

func (e *Editor) startTyping(t typing, mode Mode) {
	t.buf = []rune(t.orig)
	t.pos = len(t.buf)
	e.typing, e.mode = t, mode
	e.typed()
}

func (e *Editor) typeKey(k input.Key) {
	t := &e.typing
	eol := false
	switch {
	case isInterrupt(k):
		t.buf = []rune(t.orig)
		e.showTyping()
		e.typing, e.mode = typing{}, Normal
		return
	case k.Code == input.Esc:
		e.finishTyping()
		return
	case k.Code == input.Enter && k.Mod&^input.Alt == 0, k.Is('j', input.Ctrl):
		e.typeString("\n")
	case k.Code == input.Backspace:
		if t.pos > 0 {
			e.deleteTyped(cells.Before(t.buf, t.pos))
		}
	case k.Code == input.Delete:
		e.deleteTyped(t.pos)
	case k.Code == input.Left:
		t.pos = cells.Before(t.buf, t.pos)
	case k.Code == input.Right:
		t.pos = cells.After(t.buf, t.pos)
	case k.Code == input.Up:
		eol = e.caretToRow(-1)
	case k.Code == input.Down:
		eol = e.caretToRow(1)
	case k.Code == input.Home, k.Is('a', input.Ctrl):
		rows := e.typedRows()
		t.pos = rows[e.caretRow(rows)].Start
	case k.Code == input.End, k.Is('e', input.Ctrl):
		rows := e.typedRows()
		t.pos, eol = rows[e.caretRow(rows)].End, true
	case k.Code == input.Rune && k.Mod == 0:
		e.typeString(string(k.Rune))
	case k.Code == input.Paste:
		e.typeString(pasted(k.Text))
	default:
		return
	}
	t.eol = eol
	e.typed()
}

// typeString puts s in where the caret is, leaving out what cannot be
// shown and stopping where a text would leave the canvas. An accent or
// other mark goes onto the character before the caret, and is left out if
// there is none.
func (e *Editor) typeString(s string) {
	t := &e.typing
	// Where what is put in joins what is there into other characters, the
	// caret ends up after the last one it had a part in.
	defer func() { t.pos = cells.Snap(t.buf, t.pos) }()
	skipped := 0
	for _, r := range s {
		if !cells.Fits(t.buf[:t.pos], r) {
			skipped++
			continue
		}
		next := make([]rune, 0, len(t.buf)+1)
		next = append(append(append(next, t.buf[:t.pos]...), r), t.buf[t.pos:]...)
		if t.text != nil && e.doc.CheckText(t.text.At, string(next)) != nil {
			e.msg = "No room: the text would run off the canvas"
			break
		}
		t.buf = next
		t.pos++
	}
	if skipped > 0 && e.msg == "" {
		e.msg = fmt.Sprintf("Left out %d character(s) that cannot be shown", skipped)
	}
}

// deleteTyped takes out the character that starts at i, if there is one,
// accents and all, and leaves the caret where it was.
func (e *Editor) deleteTyped(i int) {
	t := &e.typing
	if i < 0 || i >= len(t.buf) {
		return
	}
	next := append(t.buf[:i:i], t.buf[cells.After(t.buf, i):]...)
	// Taking out a new line joins two lines into a longer one.
	if t.text != nil && e.doc.CheckText(t.text.At, string(next)) != nil {
		e.msg = "No room: the two lines as one would run off the canvas"
		return
	}
	t.buf, t.pos = next, cells.Snap(next, i)
}

// caretToRow moves the caret a row up or down, as nearly straight as the
// rows allow, and reports whether that is the end of the row it went to.
// From the first row it goes up to the start and from the last down to the
// end.
func (e *Editor) caretToRow(d int) (eol bool) {
	t := &e.typing
	rows := e.typedRows()
	to := e.caretRow(rows) + d
	switch {
	case to < 0:
		t.pos = 0
	case to >= len(rows):
		t.pos = len(t.buf)
	default:
		row := rows[to]
		t.pos = row.Start + cells.Index(t.buf[row.Start:row.End], e.caret().X-row.X)
		return t.pos == row.End
	}
	return false
}

// typedRows returns the rows that what is being typed takes on the canvas:
// the lines of a text, or the rows a label is broken into to fit its box.
func (e *Editor) typedRows() []diagram.LabelRow {
	t := &e.typing
	if t.box != nil {
		if rows := e.labelLayout().Rows; len(rows) > 0 {
			return rows
		}
		// A box with no inside shows nothing; its label is one row.
		return []diagram.LabelRow{{End: len(t.buf)}}
	}
	var rows []diagram.LabelRow
	start := 0
	for i, r := range t.buf {
		if r == '\n' {
			rows = append(rows, diagram.LabelRow{Start: start, End: i, X: t.text.At.X})
			start = i + 1
		}
	}
	return append(rows, diagram.LabelRow{Start: start, End: len(t.buf), X: t.text.At.X})
}

// rowOf returns which of the rows the character at pos is on.
func rowOf(rows []diagram.LabelRow, pos int) int {
	at := 0
	for i, r := range rows {
		if r.Start <= pos {
			at = i
		}
	}
	return at
}

// caretRow returns which of the rows the caret is on: the one that pos is
// on or, after End, the one that ends at pos.
func (e *Editor) caretRow(rows []diagram.LabelRow) int {
	t := &e.typing
	i := rowOf(rows, t.pos)
	if t.eol && i > 0 && rows[i-1].End == t.pos {
		return i - 1
	}
	return i
}

// textCaret is the cell of the caret in the text being typed.
func (e *Editor) textCaret() diagram.Point {
	t := &e.typing
	rows := e.typedRows()
	i := rowOf(rows, t.pos)
	return diagram.Point{
		X: min(rows[i].X+cells.Width(t.buf[rows[i].Start:t.pos]), e.doc.Bounds().Right()),
		Y: t.text.At.Y + i,
	}
}

// labelLayout lays out the label being typed as it is shown.
func (e *Editor) labelLayout() diagram.LabelLayout {
	b := e.typing.box
	return b.LabelLayout(diagram.TitleRows(b, e.doc.Boxes()), e.typing.top)
}

// typed brings the drawing up to date with what has been typed: the shape
// gets the new content, a label with more rows than its box shows scrolls
// to the row the caret is on, and the status line says if the label does
// not fit.
func (e *Editor) typed() {
	e.showTyping()
	t := &e.typing
	if t.box == nil {
		return
	}
	lay := e.labelLayout()
	row := e.caretRow(lay.Rows)
	t.top = max(min(t.top, row), row-lay.Height+1)
	t.top = e.labelLayout().Top
	if e.msg == "" {
		e.msg = e.cutNote(t.box, true)
	}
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
	e.did("text edit")
	switch {
	case t.box != nil:
		// Spaces at the end of a label show nowhere.
		t.box.Label = strings.TrimRight(content, "\n ")
		e.did("label edit")
		e.msg = e.cutNote(t.box, false)
	case content == "":
		// A text with nothing visible in it would be an object nobody can
		// find again, so it does not get to exist.
		if !t.fresh && e.doc.Remove(t.text.ID()) {
			delete(e.sel, t.text.ID())
			e.msg = "Text removed"
		}
	case t.fresh:
		e.did("new text")
		if _, err := e.doc.AddText(t.text.At, content); err != nil {
			e.msg = sentence(err)
		}
	default:
		t.text.Content = content
	}
	e.typing, e.mode = typing{}, Normal
}

// cutNote says which part of the label of b its box has no room for, or
// nothing if the label shows to its end. typing words it for a label still
// being typed.
func (e *Editor) cutNote(b *diagram.Box, typing bool) string {
	cut := strings.TrimRight(e.doc.LabelLayout(b).Cut(), "\n ")
	if cut == "" {
		return ""
	}
	cut = strings.ReplaceAll(cut, "\n", "↵")
	if typing {
		return fmt.Sprintf(`Does not fit the box. Will be cut: "%s"`, cut)
	}
	return fmt.Sprintf(`Label does not fit the box. Cut: "%s"`, cut)
}

// cutNotes is cutNote for several boxes at once. One label that is cut is
// shown; more are counted.
func (e *Editor) cutNotes(boxes []*diagram.Box) string {
	var notes []string
	for _, b := range boxes {
		if note := e.cutNote(b, false); note != "" {
			notes = append(notes, note)
		}
	}
	switch len(notes) {
	case 0:
		return ""
	case 1:
		return notes[0]
	}
	return fmt.Sprintf("%d labels do not fit their boxes and are cut", len(notes))
}

// pasted prepares pasted text for typing: line ends become new lines and
// tabs become spaces.
func pasted(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(s)
	return strings.TrimRight(s, "\n")
}
