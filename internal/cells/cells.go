// Package cells says how text takes up the cells of a terminal: which code
// points make up one character as it is seen (a letter with its accents, an
// emoji made of several parts) and whether that character is one cell wide
// or two.
//
// The standard library has neither a width table nor a way to split text
// into such characters, so both are here, and cover what terminals draw in
// a predictable way. Text is handled as runes, and a position in it is a
// count of runes.
package cells

import (
	"fmt"
	"unicode"
)

// wide lists the code point ranges that terminals draw two cells wide. It
// follows the East Asian Wide and Fullwidth blocks and treats everything
// from U+1F000 up as wide, which covers emoji.
var wide = [][2]rune{
	{0x1100, 0x115F},
	{0x231A, 0x231B},
	{0x2329, 0x232A},
	{0x23E9, 0x23F3},
	{0x25FD, 0x25FE},
	{0x2614, 0x2615},
	{0x2648, 0x2653},
	{0x267F, 0x267F},
	{0x2693, 0x2693},
	{0x26A1, 0x26A1},
	{0x26AA, 0x26AB},
	{0x26BD, 0x26BE},
	{0x26C4, 0x26C5},
	{0x26CE, 0x26CE},
	{0x26D4, 0x26D4},
	{0x26EA, 0x26EA},
	{0x26F2, 0x26F5},
	{0x26FA, 0x26FA},
	{0x26FD, 0x26FD},
	{0x2705, 0x2705},
	{0x270A, 0x270B},
	{0x2728, 0x2728},
	{0x274C, 0x274C},
	{0x274E, 0x274E},
	{0x2753, 0x2755},
	{0x2757, 0x2757},
	{0x2795, 0x2797},
	{0x27B0, 0x27B0},
	{0x27BF, 0x27BF},
	{0x2B1B, 0x2B1C},
	{0x2B50, 0x2B50},
	{0x2B55, 0x2B55},
	{0x2E80, 0x303E},
	{0x3041, 0x33FF},
	{0x3400, 0x4DBF},
	{0x4E00, 0xA4CF},
	{0xA960, 0xA97F},
	{0xAC00, 0xD7A3},
	{0xF900, 0xFAFF},
	{0xFE10, 0xFE19},
	{0xFE30, 0xFE6F},
	{0xFF00, 0xFF60},
	{0xFFE0, 0xFFE6},
	{0x1F000, unicode.MaxRune},
}

const (
	joiner     = 0x200D // zero width joiner: glues emoji into one
	emojiStyle = 0xFE0F // variation selector 16: draw as an emoji
	keycap     = 0x20E3
)

func isWide(r rune) bool {
	if r < wide[0][0] {
		return false
	}
	for _, w := range wide {
		if r >= w[0] && r <= w[1] {
			return true
		}
	}
	return false
}

// pictograph reports whether r is a symbol that can be drawn as an emoji,
// and so can take a skin tone or be joined to another into one picture.
func pictograph(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1FFFF, r >= 0x2190 && r <= 0x2BFF:
		return true
	case r == 0xA9, r == 0xAE, r == 0x203C, r == 0x2049, r == 0x2122, r == 0x2139,
		r == 0x3030, r == 0x303D, r == 0x3297, r == 0x3299:
		return true
	}
	return false
}

// The parts of a flag, a skin tone, and the letters that spell out the
// region of a flag that has no pair of its own.
func regional(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }
func skinTone(r rune) bool { return r >= 0x1F3FB && r <= 0x1F3FF }
func tag(r rune) bool      { return r >= 0xE0020 && r <= 0xE007F }

// Korean written in parts: a leading consonant or a whole syllable, and
// the vowels and final consonants that are drawn into its cells.
func hangulLead(r rune) bool {
	return r >= 0x1100 && r <= 0x115F || r >= 0xA960 && r <= 0xA97F || r >= 0xAC00 && r <= 0xD7A3
}
func hangulTail(r rune) bool {
	return r >= 0x1160 && r <= 0x11FF || r >= 0xD7B0 && r <= 0xD7FF
}

// mark reports whether r is an accent or other mark that is drawn on the
// character before it and takes no cell of its own.
func mark(r rune) bool { return unicode.In(r, unicode.Mn, unicode.Me) }

// base reports whether a character can start with r: something that
// prints and has a cell of its own. Marks that take a cell of their own,
// as the vowel signs of Indian scripts do, are not handled.
func base(r rune) bool {
	return unicode.IsPrint(r) && !unicode.Is(unicode.M, r) && !hangulTail(r)
}

// Next returns how many runes make up the character that rs starts with,
// and how many cells it takes: 1 or 2. A new line is a character of no
// cells. For no runes it returns 0, 0.
//
// A character is one code point and what is drawn in the same place:
// accents and other marks, the second half of a flag, a skin tone, and the
// emoji joined to it by zero width joiners.
func Next(rs []rune) (n, w int) {
	if len(rs) == 0 {
		return 0, 0
	}
	first := rs[0]
	if first == '\n' {
		return 1, 0
	}
	n, w = 1, 1
	if isWide(first) {
		w = 2
	}
	pict, hangul := pictograph(first), hangulLead(first)
	if regional(first) && len(rs) > 1 && regional(rs[1]) {
		n = 2
	}
	for n < len(rs) {
		r := rs[n]
		switch {
		case r == emojiStyle:
			if pict || keycapBase(first) {
				w = 2
			}
		case mark(r):
		case hangul && hangulTail(r):
		case pict && (skinTone(r) || tag(r)):
		case pict && r == joiner:
			if n+1 < len(rs) && pictograph(rs[n+1]) {
				n++
			}
		default:
			return n, w
		}
		n++
	}
	return n, w
}

func keycapBase(r rune) bool { return r >= '0' && r <= '9' || r == '#' || r == '*' }

// Width returns how many cells the characters of rs take in a row.
func Width(rs []rune) int {
	total := 0
	for len(rs) > 0 {
		n, w := Next(rs)
		total += w
		rs = rs[n:]
	}
	return total
}

// StringWidth is Width for a string.
func StringWidth(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] > '~' {
			return Width([]rune(s))
		}
	}
	return len(s)
}

// Narrow reports whether r by itself is a character one cell wide.
func Narrow(r rune) bool { return base(r) && !isWide(r) }

// Check reports whether s is text that can be shown: characters of one or
// two cells, with new lines between its lines. Control characters, marks
// with nothing before them to go on, and characters that are invisible or
// change the direction of the text are not.
func Check(s string) error {
	plain := true
	for i := 0; i < len(s) && plain; i++ {
		plain = s[i] == '\n' || s[i] >= ' ' && s[i] <= '~'
	}
	if plain {
		return nil
	}
	for rs := []rune(s); len(rs) > 0; {
		n, _ := Next(rs)
		for i, r := range rs[:n] {
			joined := mark(r) || hangulTail(r) || r == joiner || tag(r)
			switch {
			case r == '\n' || base(r), joined && i > 0:
			case joined:
				// Named by its number: by itself it would not show.
				return fmt.Errorf("character %U has nothing before it to go on", r)
			default:
				return fmt.Errorf("character %q cannot be shown", r)
			}
		}
		rs = rs[n:]
	}
	return nil
}

// Joins reports whether r, put after the characters of before, becomes
// part of the last of them instead of a character of its own.
func Joins(before []rune, r rune) bool {
	if len(before) == 0 {
		return false
	}
	start := Before(before, len(before))
	last := append(before[start:len(before):len(before)], r)
	n, _ := Next(last)
	return n == len(last)
}

// Fits reports whether r can be put in after the characters of before:
// as a character of its own, or as part of the last of them.
func Fits(before []rune, r rune) bool {
	return r == '\n' || base(r) || Joins(before, r)
}

// After returns the position after the character that starts at position
// i of rs.
func After(rs []rune, i int) int {
	if i >= len(rs) {
		return len(rs)
	}
	n, _ := Next(rs[max(i, 0):])
	return max(i, 0) + n
}

// Before returns the position where the character before position i of rs
// starts: the one that ends at i, or that i is in the middle of.
func Before(rs []rune, i int) int {
	i = min(i, len(rs))
	if i <= 0 {
		return 0
	}
	// Go back to a rune that is sure to start a character, then forward.
	at := i - 1
	for at > 0 && !startsHere(rs, at) {
		at--
	}
	for {
		n, _ := Next(rs[at:])
		if at+n >= i {
			return at
		}
		at += n
	}
}

// startsHere reports whether a character is sure to start at position i,
// whatever comes before it. Emoji are not: whether one starts a character
// depends on how many came before.
func startsHere(rs []rune, i int) bool {
	r := rs[i]
	return r == '\n' || rs[i-1] == '\n' || base(r) && !pictograph(r)
}

// Snap returns i if a character starts there, and otherwise the position
// after the character that i is in the middle of.
func Snap(rs []rune, i int) int {
	if i <= 0 {
		return 0
	}
	if i >= len(rs) {
		return len(rs)
	}
	start := Before(rs, i+1)
	if start == i {
		return i
	}
	return After(rs, start)
}

// Index returns the position in rs of the character that covers the cell
// that many cells from the start of the row, or the length of rs if the
// row is shorter.
func Index(rs []rune, cell int) int {
	at := 0
	for at < len(rs) {
		n, w := Next(rs[at:])
		if cell < w {
			break
		}
		cell -= w
		at += n
	}
	return at
}

// Clip returns the characters at the start of rs that fit in width cells.
func Clip(rs []rune, width int) []rune {
	at := 0
	for at < len(rs) {
		n, w := Next(rs[at:])
		if w > width {
			break
		}
		width -= w
		at += n
	}
	return rs[:at]
}

// Certain reports whether every terminal gives the character ch the width
// that Next does. They agree about letters with accents and about the
// writing of China, Japan and Korea. They do not about emoji: an older
// terminal draws one built of several code points as several, or one cell
// wide where a newer one draws it two wide.
func Certain(ch []rune) bool {
	for i, r := range ch {
		switch {
		case r >= 0x1F000 && r <= 0x1FFFF, r >= 0x2000 && r <= 0x2BFF && isWide(r):
			return false
		case i > 0 && (r == joiner || r == keycap || tag(r) || r >= 0xFE00 && r <= 0xFE0F):
			return false
		}
	}
	return true
}
