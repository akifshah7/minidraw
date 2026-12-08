package diagram

import (
	"fmt"
	"unicode"
)

// wide lists the code point ranges that terminals draw two cells wide. The
// standard library has no width table, so this follows the East Asian Wide and
// Fullwidth blocks and treats everything from U+1F000 up as wide, which covers
// emoji.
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

// CellRune reports whether r can be stored in a canvas cell: a printable
// character that takes exactly one terminal column. Control characters,
// combining marks and double-width characters do not qualify.
func CellRune(r rune) bool {
	if !unicode.IsPrint(r) || unicode.Is(unicode.M, r) {
		return false
	}
	for _, w := range wide {
		if r >= w[0] && r <= w[1] {
			return false
		}
	}
	return true
}

// CheckContent reports whether s can be the content of a text or a label:
// single-cell characters, with newlines between lines.
func CheckContent(s string) error {
	for _, r := range s {
		if r != '\n' && !CellRune(r) {
			return fmt.Errorf("character %q does not fit in one cell", r)
		}
	}
	return nil
}
