package vt

import (
	"math/rand"
	"strings"
	"testing"

	"minidraw/internal/cells"
	"minidraw/internal/term"
)

func text(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func TestPrintingAndCursor(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		want   string
		cx, cy int
	}{
		{"plain text", "hi", text("hi", "", ""), 2, 0},
		{"carriage return and line feed", "ab\r\ncd", text("ab", "cd", ""), 2, 1},
		{"line feed keeps the column", "ab\ncd", text("ab", "  cd", ""), 4, 1},
		{"cursor position", "\x1b[2;3Hx\x1b[Hy", text("y", "  x", ""), 1, 0},
		{"cursor position is clamped", "\x1b[99;99Hx", text("", "", "    x"), 4, 2},
		{"relative moves", "\x1b[2;2H\x1b[A\x1b[2Cx\x1b[B\x1b[3Dy", text("   x", " y", ""), 2, 1},
		{"filling a row does not wrap yet", "abcde", text("abcde", "", ""), 4, 0},
		{"the next character wraps", "abcdef", text("abcde", "f", ""), 1, 1},
		{"moving cancels the wrap", "abcde\x1b[1;1HX", text("Xbcde", "", ""), 1, 0},
		{"wrapping on the last row scrolls", "\x1b[3;1Habcdefg", text("", "abcde", "fg"), 2, 2},
		{"line feed on the last row scrolls", "1\r\n2\r\n3\r\n4", text("2", "3", "4"), 1, 2},
		{"erase to end of line", "abcde\x1b[1;3H\x1b[K", text("ab", "", ""), 2, 0},
		{"erase whole line", "abcde\x1b[1;3H\x1b[2K", text("", "", ""), 2, 0},
		{"erase display", "abcde\r\nfgh\x1b[2J", text("", "", ""), 3, 1},
		{"erase below", "abcde\r\nfgh\x1b[1;2H\x1b[J", text("a", "", ""), 1, 0},
		{"multi-byte characters take one cell each", "─│é", text("─│é", "", ""), 3, 0},
		{"a wide character takes two cells", "a日b", text("a日b", "", ""), 4, 0},
		{"an accent goes on the letter before it", "e\u0301x", text("e\u0301x", "", ""), 2, 0},
		{"an accent with no letter is dropped", "\x1b[1;2H\u0301x", text(" x", "", ""), 2, 0},
		{"a wide character does not start in the last cell", "abcd日", text("abcd", "日", ""), 2, 1},
		{"a wide character fills the row", "abc日", text("abc日", "", ""), 4, 0},
		{"a symbol asked for as an emoji grows to two cells", "\u2764\ufe0fx", text("\u2764\ufe0fx", "", ""), 3, 0},
		{"emoji joined into one take two cells", "👩\u200d💻x", text("👩\u200d💻x", "", ""), 3, 0},
		{"a flag takes two cells", "🇯🇵🇫🇷", text("🇯🇵🇫🇷", "", ""), 4, 0},
		{"writing over the right half blanks the left", "日\x1b[1;2Hx", text(" x", "", ""), 2, 0},
		{"writing over the left half blanks the right", "日b\x1b[1;1Hx", text("x b", "", ""), 1, 0},
		{"erasing from the middle of a character", "a日b\x1b[1;3H\x1b[K", text("a", "", ""), 2, 0},
		{"erasing up to the middle of a character", "a日b\x1b[1;2H\x1b[1K", text("   b", "", ""), 1, 0},
		{"with wrapping off the row does not run on", "\x1b[?7labcdefg", text("abcdg", "", ""), 4, 0},
		{"with wrapping off a wide character stays in the row", "\x1b[?7labcd日", text("abc日", "", ""), 4, 0},
		{"wrapping can be put back on", "\x1b[?7l\x1b[?7habcdef", text("abcde", "f", ""), 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := func(vt *Terminal, how string) {
				t.Helper()
				if got := vt.Text(); got != tt.want {
					t.Errorf("%s: screen\n%q\nwant\n%q", how, got, tt.want)
				}
				if s := vt.Screen(); s.CursorX != tt.cx || s.CursorY != tt.cy {
					t.Errorf("%s: cursor at %d,%d, want %d,%d", how, s.CursorX, s.CursorY, tt.cx, tt.cy)
				}
				if len(vt.Unhandled) > 0 {
					t.Errorf("%s: unhandled %q", how, vt.Unhandled)
				}
			}
			vt := New(5, 3)
			vt.Write([]byte(tt.in))
			check(vt, "one write")

			// Output split anywhere, even inside a character or an escape
			// sequence, gives the same screen.
			vt = New(5, 3)
			for i := 0; i < len(tt.in); i++ {
				vt.Write([]byte{tt.in[i]})
			}
			check(vt, "byte by byte")
		})
	}
}

func TestStylesAndModes(t *testing.T) {
	vt := New(6, 2)
	vt.Write([]byte("a\x1b[0;1;7mb\x1b[0;2mc\x1b[0;36md\x1b[0me"))
	want := []term.Style{0, term.Bold | term.Reverse, term.Dim, term.Accent, 0}
	for x, st := range want {
		if got := vt.Screen().At(x, 0).Style; got != st {
			t.Errorf("style of cell %d = %d, want %d", x, got, st)
		}
	}

	if s := vt.Screen(); !s.CursorShown || vt.AltScreen() || vt.BracketedPaste {
		t.Fatalf("fresh terminal: cursor shown %v, alt screen %v, bracketed paste %v", s.CursorShown, vt.AltScreen(), vt.BracketedPaste)
	}
	vt.Write([]byte("\x1b[?25l\x1b[?1049h\x1b[?2004h"))
	if vt.Write([]byte("\x1b[?7l")); !vt.NoWrap {
		t.Error("rows still run on after ESC [ ? 7 l")
	}
	if vt.Write([]byte("\x1b[?7h")); vt.NoWrap {
		t.Error("rows do not run on after ESC [ ? 7 h")
	}
	if s := vt.Screen(); s.CursorShown || !vt.AltScreen() || !vt.BracketedPaste {
		t.Errorf("after setting modes: cursor shown %v, alt screen %v, bracketed paste %v", s.CursorShown, vt.AltScreen(), vt.BracketedPaste)
	}
	if vt.Mouse || vt.MouseDrag || vt.MouseSGR {
		t.Errorf("mouse reports %v, of dragging %v, in digits %v, before any was asked for", vt.Mouse, vt.MouseDrag, vt.MouseSGR)
	}
	if vt.Write([]byte("\x1b[?1000h\x1b[?1002h\x1b[?1006h")); !vt.Mouse || !vt.MouseDrag || !vt.MouseSGR {
		t.Errorf("after ESC [ ? 1000 h, 1002 h and 1006 h: mouse reports %v, of dragging %v, in digits %v", vt.Mouse, vt.MouseDrag, vt.MouseSGR)
	}
	if vt.Write([]byte("\x1b[?1002l")); !vt.Mouse || vt.MouseDrag || !vt.MouseSGR {
		t.Errorf("after ESC [ ? 1002 l: mouse reports %v, of dragging %v, in digits %v", vt.Mouse, vt.MouseDrag, vt.MouseSGR)
	}
	if vt.Write([]byte("\x1b[?1002h\x1b[?1006l\x1b[?1002l\x1b[?1000l")); vt.Mouse || vt.MouseDrag || vt.MouseSGR {
		t.Errorf("after ESC [ ? 1006 l, 1002 l and 1000 l: mouse reports %v, of dragging %v, in digits %v", vt.Mouse, vt.MouseDrag, vt.MouseSGR)
	}
	if got := vt.Text(); got != text("", "") {
		t.Errorf("alternate screen starts as %q, want blank", got)
	}
	vt.Write([]byte("\x1b[Hzzz\x1b[?1049l\x1b[?25h\x1b[?2004l"))
	if got := vt.Text(); got != text("abcde", "") {
		t.Errorf("main screen after leaving the alternate one = %q, want it untouched", got)
	}
	if s := vt.Screen(); !s.CursorShown || vt.AltScreen() || vt.BracketedPaste {
		t.Errorf("after resetting modes: cursor shown %v, alt screen %v, bracketed paste %v", s.CursorShown, vt.AltScreen(), vt.BracketedPaste)
	}
	if len(vt.Unhandled) > 0 {
		t.Errorf("unhandled %q", vt.Unhandled)
	}
}

func TestUnknownSequencesAreReported(t *testing.T) {
	vt := New(10, 2)
	vt.Write([]byte("a\x1b[5n\x1b[?1003h\x1b7\x1b[38;5;1mb"))
	if got := vt.Text(); got != text("ab", "") {
		t.Errorf("screen = %q, want the text around the unknown sequences", got)
	}
	if len(vt.Unhandled) != 5 {
		t.Errorf("Unhandled = %q, want 5 entries (5n, ?1003h, ESC 7, and SGR 38, 5)", vt.Unhandled)
	}
}

func TestResizeKeepsTopLeft(t *testing.T) {
	vt := New(5, 3)
	vt.Write([]byte("abcde\r\nfghij\r\nklmno"))
	vt.Resize(3, 2)
	if got := vt.Text(); got != text("abc", "fgh") {
		t.Errorf("after shrinking: %q", got)
	}
	if s := vt.Screen(); s.CursorX != 2 || s.CursorY != 1 {
		t.Errorf("cursor after shrinking at %d,%d, want it pulled inside to 2,1", s.CursorX, s.CursorY)
	}
	vt.Resize(6, 4)
	if got := vt.Text(); got != text("abc", "fgh", "", "") {
		t.Errorf("after growing: %q", got)
	}
}

// awkward are characters of two cells and of several code points: with an
// accent, wide, emoji in one part and in several, a flag, a keycap.
var awkward = []string{
	"e\u0301", "日", "한", "日本", "a日", "🚀", "\u2764\ufe0f", "👩\u200d💻", "👍\U0001F3FD", "🇯🇵", "1\ufe0f\u20e3",
}

// The painter and the emulator check each other: whatever sequence of
// screens is painted, at whatever sizes, the emulator ends up showing each
// one exactly.
func TestPainterKeepsTerminalInStep(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	runes := []rune(" ab─│┼é░")
	styles := []term.Style{0, 0, 0, term.Bold, term.Dim, term.Reverse, term.Accent | term.Bold}

	for round := 0; round < 300; round++ {
		w, h := 1+rng.Intn(12), 1+rng.Intn(6)
		vt := New(w, h)
		p := term.NewPainter(vt)
		screen := term.NewScreen(w, h)
		for frame := 0; frame < 30; frame++ {
			next := term.NewScreen(w, h)
			copy(next.Cells, screen.Cells)
			if rng.Intn(10) == 0 {
				w, h = 1+rng.Intn(12), 1+rng.Intn(6)
				vt.Resize(w, h)
				next = term.NewScreen(w, h)
			}
			// Mostly small changes, as an editor makes, sometimes none.
			for i := rng.Intn(4) * rng.Intn(4); i > 0; i-- {
				if rng.Intn(3) == 0 {
					next.Put(rng.Intn(w+2)-1, rng.Intn(h), awkward[rng.Intn(len(awkward))], styles[rng.Intn(len(styles))])
					continue
				}
				next.Set(rng.Intn(w), rng.Intn(h), runes[rng.Intn(len(runes))], styles[rng.Intn(len(styles))])
			}
			next.CursorShown = rng.Intn(5) > 0
			next.CursorX, next.CursorY = rng.Intn(w), rng.Intn(h)
			screen = next

			if err := p.Paint(screen); err != nil {
				t.Fatal(err)
			}
			got := vt.Screen()
			for i := range screen.Cells {
				if got.Cells[i] != screen.Cells[i] {
					t.Fatalf("round %d frame %d: cell %d,%d shows %+v, painted %+v", round, frame, i%w, i/w, got.Cells[i], screen.Cells[i])
				}
			}
			if got.CursorShown != screen.CursorShown {
				t.Fatalf("round %d frame %d: cursor shown %v, painted %v", round, frame, got.CursorShown, screen.CursorShown)
			}
			if screen.CursorShown && (got.CursorX != screen.CursorX || got.CursorY != screen.CursorY) {
				t.Fatalf("round %d frame %d: cursor at %d,%d, painted %d,%d", round, frame, got.CursorX, got.CursorY, screen.CursorX, screen.CursorY)
			}
			if len(vt.Unhandled) > 0 {
				t.Fatalf("round %d frame %d: painter wrote %q, which the emulator does not know", round, frame, vt.Unhandled)
			}
		}
	}
}

// A terminal that measures every code point by itself draws emoji made of
// several as several, and does not widen a symbol asked for as an emoji.
func TestPerCodePoint(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		cx   int
	}{
		{"an accent still goes on its letter", "e\u0301x", "e\u0301x", 2},
		{"a wide character is still two cells", "日x", "日x", 3},
		{"a symbol asked for as an emoji stays one cell", "\u2764\ufe0fx", "\u2764\ufe0fx", 2},
		{"emoji joined into one are drawn apart", "👩\u200d💻x", "👩\u200d💻x", 5},
		{"a flag is two characters", "🇯🇵x", "🇯🇵x", 5},
		{"a skin tone is a character", "👍\U0001F3FDx", "👍\U0001F3FDx", 5},
	}
	for _, tt := range tests {
		vt := New(8, 1)
		vt.PerCodePoint = true
		vt.Write([]byte(tt.in))
		if got := vt.Text(); got != tt.want+"\n" {
			t.Errorf("%s: screen %q, want %q", tt.name, got, tt.want)
		}
		if s := vt.Screen(); s.CursorX != tt.cx {
			t.Errorf("%s: cursor at column %d, want %d", tt.name, s.CursorX, tt.cx)
		}
	}
}

// On a terminal that measures emoji differently, an emoji may not look
// right, but nothing else is put out of place by it: every cell that is
// not part of such a character shows what was painted, whatever was
// painted before, and the cursor is where it was put. The cells of the
// emoji show some of it or nothing, never what was there before.
func TestPainterOnATerminalThatMeasuresDifferently(t *testing.T) {
	rng := rand.New(rand.NewSource(8))
	runes := []rune(" ab─│┼é░")
	uncertain, frames := 0, 0
	for round := 0; round < 300; round++ {
		w, h := 2+rng.Intn(12), 1+rng.Intn(5)
		vt := New(w, h)
		vt.PerCodePoint = true
		vt.Write([]byte(term.Enter))
		p := term.NewPainter(vt)
		screen := term.NewScreen(w, h)
		for frame := 0; frame < 30; frame++ {
			next := term.NewScreen(w, h)
			copy(next.Cells, screen.Cells)
			for i := rng.Intn(4) * rng.Intn(4); i > 0; i-- {
				if rng.Intn(3) == 0 {
					next.Put(rng.Intn(w+2)-1, rng.Intn(h), awkward[rng.Intn(len(awkward))], 0)
					continue
				}
				next.Set(rng.Intn(w), rng.Intn(h), runes[rng.Intn(len(runes))], 0)
			}
			next.CursorShown, next.CursorX, next.CursorY = true, rng.Intn(w), rng.Intn(h)
			screen = next
			if err := p.Paint(screen); err != nil {
				t.Fatal(err)
			}
			frames++
			got := vt.Screen()
			for i, want := range screen.Cells {
				c := want
				if c.Ch == 0 {
					c = screen.Cells[i-1] // the right half goes by its character
				}
				if !cells.Certain([]rune(c.Text())) {
					uncertain++
					for _, r := range got.Cells[i].Text() {
						if r != ' ' && !strings.ContainsRune(c.Text(), r) {
							t.Fatalf("round %d frame %d: cell %d,%d shows %+v, left over under %q\nscreen:\n%spainted:\n%s",
								round, frame, i%w, i/w, got.Cells[i], c.Text(), got.Text(), screen.Text())
						}
					}
					continue
				}
				if got.Cells[i] != want {
					t.Fatalf("round %d frame %d: cell %d,%d shows %+v, painted %+v\nscreen:\n%spainted:\n%s",
						round, frame, i%w, i/w, got.Cells[i], want, got.Text(), screen.Text())
				}
			}
			if got.CursorX != screen.CursorX || got.CursorY != screen.CursorY {
				t.Fatalf("round %d frame %d: cursor at %d,%d, painted %d,%d", round, frame, got.CursorX, got.CursorY, screen.CursorX, screen.CursorY)
			}
			if len(vt.Unhandled) > 0 {
				t.Fatalf("round %d frame %d: painter wrote %q, which the emulator does not know", round, frame, vt.Unhandled)
			}
		}
	}
	if uncertain < frames {
		t.Errorf("%d cells of emoji in %d frames, so those were hardly tried", uncertain, frames)
	}
}
