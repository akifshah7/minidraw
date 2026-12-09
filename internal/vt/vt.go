// Package vt is a small terminal emulator: it reads the bytes a program
// writes to a terminal and keeps track of what the screen would show. It
// stands in for a real terminal when the editor runs headless, so the screen
// can be read back as text.
//
// It understands the escape codes the editor writes and a little more.
// Anything else is recorded in Unhandled instead of being guessed at.
//
// It measures characters as package cells does, the way current terminals
// do: a letter and its accents share a cell, and an emoji takes two cells
// however many code points it is made of. PerCodePoint makes it measure as
// older terminals do instead.
package vt

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"minidraw/internal/cells"
	"minidraw/internal/term"
)

// Terminal is the state of an emulated terminal. Write feeds it output.
type Terminal struct {
	w, h int

	main, alt *term.Screen
	cur       *term.Screen // the one being shown: main or alt

	x, y        int
	wrapPending bool // the last column was written; the next character wraps
	style       term.Style
	shown       bool

	// PerCodePoint makes the terminal measure every code point by itself,
	// as terminals did before they knew about emoji made of several: each
	// part of such an emoji is drawn as a character of its own, and a
	// request to draw a symbol as an emoji does not make it any wider.
	PerCodePoint bool

	// NoWrap is whether the program asked for a row that is full not to
	// run on into the next one.
	NoWrap bool
	// joinX and joinY are the cell of the last character written, which
	// the next code point may belong to; joining says whether they are
	// set, which they are until anything but a character arrives.
	joining      bool
	joinX, joinY int

	// BracketedPaste is whether the program asked for pasted text to be
	// marked.
	BracketedPaste bool
	// Mouse is whether the program asked for mouse buttons to be reported,
	// MouseDrag whether it asked for the mouse moving with a button held
	// to be, and MouseSGR whether it asked for the reports with the cell
	// written out in digits (ESC [ < button ; column ; row M).
	Mouse, MouseDrag, MouseSGR bool
	// Unhandled lists the escape sequences that were not understood.
	Unhandled []string

	pending []byte // an escape sequence or character split across writes
}

// New returns a blank terminal of w columns by h rows with the cursor shown
// in the top left corner.
func New(w, h int) *Terminal {
	t := &Terminal{w: max(w, 1), h: max(h, 1), shown: true}
	t.main = term.NewScreen(t.w, t.h)
	t.alt = term.NewScreen(t.w, t.h)
	t.cur = t.main
	return t
}

// Resize changes the size, keeping what fits from the top left corner, as a
// terminal window does when it is resized.
func (t *Terminal) Resize(w, h int) {
	w, h = max(w, 1), max(h, 1)
	resize := func(old *term.Screen) *term.Screen {
		s := term.NewScreen(w, h)
		for y := 0; y < min(h, old.H); y++ {
			copy(s.Cells[y*w:(y+1)*w], old.Cells[y*old.W:(y+1)*old.W])
			if w < old.W && old.At(w, y).Ch == 0 {
				// Half a character is left: it goes.
				s.Set(w-1, y, ' ', old.At(w-1, y).Style)
			}
		}
		return s
	}
	onAlt := t.cur == t.alt
	t.main, t.alt = resize(t.main), resize(t.alt)
	t.cur = t.main
	if onAlt {
		t.cur = t.alt
	}
	t.w, t.h = w, h
	t.x, t.y = min(t.x, w-1), min(t.y, h-1)
	t.wrapPending, t.joining = false, false
}

// Screen returns a copy of what is shown, cursor included.
func (t *Terminal) Screen() *term.Screen {
	s := term.NewScreen(t.w, t.h)
	copy(s.Cells, t.cur.Cells)
	s.CursorX, s.CursorY, s.CursorShown = t.x, t.y, t.shown
	return s
}

// Text returns what is shown as plain text, one line per row.
func (t *Terminal) Text() string { return t.cur.Text() }

// AltScreen reports whether the alternate screen is being shown.
func (t *Terminal) AltScreen() bool { return t.cur == t.alt }

// Write feeds program output to the terminal. It never fails.
func (t *Terminal) Write(p []byte) (int, error) {
	b := p
	if len(t.pending) > 0 {
		b = append(t.pending, p...)
		t.pending = nil
	}
	for len(b) > 0 {
		n := t.step(b)
		if n == 0 {
			t.pending = append([]byte(nil), b...)
			break
		}
		b = b[n:]
	}
	return len(p), nil
}

// step handles one character or escape sequence at the front of b and
// returns its length, or zero if b ends before it is complete.
func (t *Terminal) step(b []byte) int {
	if b[0] < 0x20 || b[0] == 0x7f {
		t.joining = false
	}
	switch c := b[0]; {
	case c == 0x1b:
		return t.escape(b)
	case c == '\r':
		t.x, t.wrapPending = 0, false
		return 1
	case c == '\n':
		t.lineFeed()
		return 1
	case c == '\b':
		t.x, t.wrapPending = max(t.x-1, 0), false
		return 1
	case c < 0x20 || c == 0x7f:
		return 1
	}
	if !utf8.FullRune(b) {
		return 0
	}
	r, size := utf8.DecodeRune(b)
	t.put(r)
	return size
}

func (t *Terminal) put(r rune) {
	if t.join(r) || unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		// Part of the last character, or a mark with no character to go
		// on, which has no cell of its own.
		return
	}
	_, w := cells.Next([]rune{r})
	if t.wrapPending {
		t.x, t.wrapPending = 0, false
		t.lineFeed()
	}
	if t.x+w > t.w {
		// A character two cells wide with one cell left in the row.
		switch {
		case t.w < w:
			return
		case t.NoWrap:
			t.x = t.w - w
		default:
			t.x = 0
			t.lineFeed()
		}
	}
	t.cur.Put(t.x, t.y, string(r), t.style)
	t.joining, t.joinX, t.joinY = true, t.x, t.y
	t.advance(w)
}

// advance moves the cursor past a character of w cells just written.
func (t *Terminal) advance(w int) {
	t.x += w
	if t.x >= t.w {
		t.x = t.w - 1
		t.wrapPending = !t.NoWrap
	}
}

// join adds r to the character written last, if it belongs to it, and
// reports whether it did.
func (t *Terminal) join(r rune) bool {
	if !t.joining {
		return false
	}
	if t.PerCodePoint {
		// Only what takes no room is drawn on the last character.
		if !unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
			return false
		}
		t.cur.Cells[t.joinY*t.w+t.joinX].Rest += string(r)
		return true
	}
	c := &t.cur.Cells[t.joinY*t.w+t.joinX]
	rs := append([]rune(c.Text()), r)
	n, w := cells.Next(rs)
	if n < len(rs) {
		return false
	}
	wasWide := t.joinX+1 < t.w && t.cur.Cells[t.joinY*t.w+t.joinX+1].Ch == 0
	if w == 2 && !wasWide && t.joinX+1 < t.w {
		// A symbol asked to be drawn as an emoji grows to two cells.
		t.cur.Put(t.joinX, t.joinY, string(rs), c.Style)
		if !t.wrapPending && t.y == t.joinY && t.x == t.joinX+1 {
			t.advance(1)
		}
		return true
	}
	c.Rest += string(r)
	return true
}

// lineFeed moves down a row, scrolling everything up when already on the
// last one.
func (t *Terminal) lineFeed() {
	if t.y < t.h-1 {
		t.y++
		return
	}
	cells := t.cur.Cells
	copy(cells, cells[t.w:])
	for i := len(cells) - t.w; i < len(cells); i++ {
		cells[i] = term.Cell{Ch: ' '}
	}
}

func (t *Terminal) escape(b []byte) int {
	t.joining = false
	if len(b) < 2 {
		return 0
	}
	if b[1] != '[' {
		t.Unhandled = append(t.Unhandled, fmt.Sprintf("ESC %q", b[1]))
		return 2
	}
	i := 2
	for i < len(b) && b[i] >= 0x20 && b[i] <= 0x3f {
		i++
	}
	if i == len(b) {
		return 0
	}
	t.control(string(b[2:i]), b[i])
	return i + 1
}

// control carries out one control sequence, given its parameter text and
// final byte.
func (t *Terminal) control(params string, final byte) {
	private := strings.HasPrefix(params, "?")
	var args []int
	for _, f := range strings.Split(strings.TrimPrefix(params, "?"), ";") {
		n, _ := strconv.Atoi(f) // a missing parameter counts as 0
		args = append(args, n)
	}
	arg := func(i, def int) int {
		if i < len(args) && args[i] > 0 {
			return args[i]
		}
		return def
	}
	unhandled := func() {
		t.Unhandled = append(t.Unhandled, fmt.Sprintf("CSI %s%c", params, final))
	}

	if private {
		if final != 'h' && final != 'l' {
			unhandled()
			return
		}
		on := final == 'h'
		for _, mode := range args {
			switch mode {
			case 7:
				t.NoWrap = !on
			case 25:
				t.shown = on
			case 1000:
				t.Mouse = on
			case 1002:
				t.MouseDrag = on
			case 1006:
				t.MouseSGR = on
			case 1049:
				t.switchScreen(on)
			case 2004:
				t.BracketedPaste = on
			default:
				unhandled()
			}
		}
		return
	}

	switch final {
	case 'H', 'f':
		t.y = min(arg(0, 1), t.h) - 1
		t.x = min(arg(1, 1), t.w) - 1
	case 'A':
		t.y = max(t.y-arg(0, 1), 0)
	case 'B':
		t.y = min(t.y+arg(0, 1), t.h-1)
	case 'C':
		t.x = min(t.x+arg(0, 1), t.w-1)
	case 'D':
		t.x = max(t.x-arg(0, 1), 0)
	case 'J':
		at := t.y*t.w + t.x
		switch args[0] {
		case 0:
			t.erase(at, t.w*t.h)
		case 1:
			t.erase(0, at+1)
		case 2:
			t.erase(0, t.w*t.h)
		default:
			unhandled()
		}
		return
	case 'K':
		row := t.y * t.w
		switch args[0] {
		case 0:
			t.erase(row+t.x, row+t.w)
		case 1:
			t.erase(row, row+t.x+1)
		case 2:
			t.erase(row, row+t.w)
		default:
			unhandled()
		}
		return
	case 'm':
		for _, a := range args {
			switch a {
			case 0:
				t.style = 0
			case 1:
				t.style |= term.Bold
			case 2:
				t.style |= term.Dim
			case 7:
				t.style |= term.Reverse
			case 22:
				t.style &^= term.Bold | term.Dim
			case 27:
				t.style &^= term.Reverse
			case 36:
				t.style |= term.Accent
			case 39:
				t.style &^= term.Accent
			default:
				unhandled()
			}
		}
		return
	default:
		unhandled()
		return
	}
	// Only the cursor movements reach here.
	t.wrapPending = false
}

// erase blanks the cells from index from up to, not including, index to,
// and the other half of a character that has one half among them.
func (t *Terminal) erase(from, to int) {
	all := t.cur.Cells
	if from < to && from%t.w > 0 && all[from].Ch == 0 {
		from--
	}
	if from < to && to%t.w > 0 && all[to].Ch == 0 {
		to++
	}
	for i := from; i < to; i++ {
		all[i] = term.Cell{Ch: ' '}
	}
}

// switchScreen enters or leaves the alternate screen. Entering starts from a
// blank screen; leaving brings the main screen back as it was.
func (t *Terminal) switchScreen(alt bool) {
	if alt == (t.cur == t.alt) {
		return
	}
	if alt {
		t.alt = term.NewScreen(t.w, t.h)
		t.cur = t.alt
	} else {
		t.cur = t.main
	}
	t.wrapPending = false
}
