package input

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	esc        = 0x1b
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
)

// Decoder turns the bytes a terminal sends into keys. Bytes may arrive split
// at any point; an unfinished sequence is held until the rest arrives.
//
// A lone Esc byte is ambiguous, since every arrow key also starts with it.
// The decoder holds it back, and the caller calls Flush once nothing more has
// arrived for a moment to say that it really was the Esc key.
type Decoder struct {
	buf     []byte
	pasting bool
}

// Feed adds bytes and returns the keys completed so far.
func (d *Decoder) Feed(b []byte) []Key {
	d.buf = append(d.buf, b...)
	return d.drain(false)
}

// Pending reports whether an unfinished sequence is being held that Flush
// would resolve.
func (d *Decoder) Pending() bool { return len(d.buf) > 0 && !d.pasting }

// Flush resolves whatever is held as if no more bytes will follow: a lone Esc
// byte becomes the Esc key and other fragments are dropped. An unfinished
// paste is kept, since its end marker is still on the way.
func (d *Decoder) Flush() []Key { return d.drain(true) }

func (d *Decoder) drain(final bool) []Key {
	var keys []Key
	for len(d.buf) > 0 {
		if d.pasting {
			end := bytes.Index(d.buf, []byte(pasteEnd))
			if end < 0 {
				break
			}
			keys = append(keys, Key{Code: Paste, Text: string(d.buf[:end])})
			d.buf = d.buf[end+len(pasteEnd):]
			d.pasting = false
			continue
		}
		k, n, emit := d.next(final)
		if n == 0 {
			break
		}
		d.buf = d.buf[n:]
		if emit {
			keys = append(keys, k)
		}
	}
	if len(d.buf) == 0 {
		d.buf = nil
	}
	return keys
}

// next reads one key from the front of the buffer. It returns the number of
// bytes used, which is zero when more bytes are needed, and whether those
// bytes amount to a key.
func (d *Decoder) next(final bool) (k Key, n int, emit bool) {
	b := d.buf
	if b[0] != esc {
		return plain(b, final)
	}
	if len(b) == 1 {
		if final {
			return Key{Code: Esc}, 1, true
		}
		return Key{}, 0, false
	}
	switch b[1] {
	case esc:
		return Key{Code: Esc}, 1, true
	case '[':
		return d.csi(final)
	case 'O':
		if len(b) < 3 {
			if final {
				return Key{Code: Rune, Rune: 'O', Mod: Alt}, 2, true
			}
			return Key{}, 0, false
		}
		return arrow(b[2], 0), 3, true
	}
	// Esc followed by an ordinary key is that key with Alt held.
	k, n, emit = plain(b[1:], final)
	if n == 0 {
		return Key{}, 0, false
	}
	k.Mod |= Alt
	return k, n + 1, emit
}

// csi reads a control sequence: Esc [, parameter bytes, one final byte.
func (d *Decoder) csi(final bool) (Key, int, bool) {
	b := d.buf
	i := 2
	for i < len(b) && b[i] >= 0x20 && b[i] <= 0x3f {
		i++
	}
	if i == len(b) {
		if final {
			return Key{}, i, false
		}
		return Key{}, 0, false
	}
	if b[i] < 0x40 || b[i] > 0x7e {
		// Not a valid sequence; drop what was read and carry on from the
		// byte that broke it.
		return Key{}, i, false
	}
	params := strings.Split(string(b[2:i]), ";")
	switch b[i] {
	case 'A', 'B', 'C', 'D', 'H', 'F':
		var mod Mod
		if len(params) == 2 {
			// The second parameter is one more than a bit set of
			// shift (1), alt (2) and ctrl (4).
			if v, err := strconv.Atoi(params[1]); err == nil && v >= 1 {
				mod = Mod(v-1) & (Shift | Alt | Ctrl)
			}
		}
		return arrow(b[i], mod), i + 1, true
	case '~':
		switch params[0] {
		case "200":
			d.pasting = true
			return Key{}, i + 1, false
		case "3":
			return Key{Code: Delete}, i + 1, true
		case "1", "7":
			return Key{Code: Home}, i + 1, true
		case "4", "8":
			return Key{Code: End}, i + 1, true
		}
	case 'M', 'm':
		if i == 2 && b[i] == 'M' {
			// The report of a terminal that does not know the form asked
			// for: three bytes follow, each 32 more than its number. They
			// are taken with it, or they would be read as three keys.
			if len(b) < i+4 {
				if final {
					return Key{}, len(b), false
				}
				return Key{}, 0, false
			}
			// This form has no number for a button let go, only 3 in
			// place of the button, whichever it was.
			button, press := int(b[i+1])-32, true
			if button&(3|mouseMoved|mouseWheel) == 3 {
				button, press = button&^3, false
			}
			return mouse(button, int(b[i+2])-32, int(b[i+3])-32, press), i + 4, true
		}
		if rest, ok := strings.CutPrefix(params[0], "<"); ok && len(params) == 3 {
			button, err := strconv.Atoi(rest)
			x, errX := strconv.Atoi(params[1])
			y, errY := strconv.Atoi(params[2])
			if err == nil && errX == nil && errY == nil {
				return mouse(button, x, y, b[i] == 'M'), i + 1, true
			}
		}
	}
	return Key{Code: Unknown}, i + 1, true
}

// The bits a mouse report adds to the number of its button: for the
// modifier keys held, for a report that the mouse has moved, and for the
// wheel.
const (
	mouseShift = 4
	mouseAlt   = 8
	mouseCtrl  = 16
	mouseMoved = 32
	mouseWheel = 64
)

// mouse reads one report of the mouse: button is the number of the button
// with the bits for modifiers, movement and the wheel, x and y are the
// column and row counted from 1, and press is false for a button let go.
// The left button, number 0, going down is a Press, the mouse moving with
// it held is a Drag, and the button let go is a Release. Everything else
// a mouse reports is a key the editor has no use for: the other buttons,
// the wheel, movement with no button held.
func mouse(button, x, y int, press bool) Key {
	k := Key{X: x - 1, Y: y - 1}
	switch what := button &^ (mouseShift | mouseAlt | mouseCtrl); {
	case x < 1 || y < 1:
		return Key{Code: Unknown}
	case press && what == 0:
		k.Code = Press
	case press && what == mouseMoved:
		k.Code = Drag
	case !press && what == 0:
		k.Code = Release
	default:
		return Key{Code: Unknown}
	}
	if button&mouseShift != 0 {
		k.Mod |= Shift
	}
	if button&mouseAlt != 0 {
		k.Mod |= Alt
	}
	if button&mouseCtrl != 0 {
		k.Mod |= Ctrl
	}
	return k
}

func arrow(final byte, mod Mod) Key {
	switch final {
	case 'A':
		return Key{Code: Up, Mod: mod}
	case 'B':
		return Key{Code: Down, Mod: mod}
	case 'C':
		return Key{Code: Right, Mod: mod}
	case 'D':
		return Key{Code: Left, Mod: mod}
	case 'H':
		return Key{Code: Home, Mod: mod}
	case 'F':
		return Key{Code: End, Mod: mod}
	}
	return Key{Code: Unknown}
}

// plain reads a key that is not an escape sequence: a control byte or one
// UTF-8 character.
func plain(b []byte, final bool) (Key, int, bool) {
	c := b[0]
	switch {
	case c == '\r':
		return Key{Code: Enter}, 1, true
	case c == '\t':
		return Key{Code: Tab}, 1, true
	case c == 0x7f || c == 0x08:
		return Key{Code: Backspace}, 1, true
	case c >= 0x01 && c <= 0x1a:
		return Key{Code: Rune, Rune: rune(c) + 'a' - 1, Mod: Ctrl}, 1, true
	case c < 0x20:
		return Key{Code: Unknown}, 1, true
	}
	if !utf8.FullRune(b) {
		if final {
			return Key{}, len(b), false
		}
		return Key{}, 0, false
	}
	r, size := utf8.DecodeRune(b)
	if r == utf8.RuneError && size == 1 {
		return Key{}, 1, false
	}
	return Key{Code: Rune, Rune: r}, size, true
}
