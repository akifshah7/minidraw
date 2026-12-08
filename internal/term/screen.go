// Package term draws to a terminal: a grid of styled character cells, the
// escape codes that bring a terminal in line with such a grid, and switching
// a real terminal in and out of raw mode.
package term

import "strings"

// Style is a set of display attributes for a cell.
type Style uint8

const (
	Bold Style = 1 << iota
	Dim
	Reverse
	// Accent is the colour that sets a shape being worked on apart from
	// the rest of the drawing.
	Accent
)

// Cell is one character position on the screen.
type Cell struct {
	Ch    rune
	Style Style
}

// Screen is everything shown at one moment: the cells and the cursor.
type Screen struct {
	W, H  int
	Cells []Cell // row by row, W*H of them

	CursorX, CursorY int
	CursorShown      bool
}

// NewScreen returns a screen of blanks with the cursor hidden.
func NewScreen(w, h int) *Screen {
	w, h = max(w, 0), max(h, 0)
	s := &Screen{W: w, H: h, Cells: make([]Cell, w*h)}
	for i := range s.Cells {
		s.Cells[i].Ch = ' '
	}
	return s
}

// Set changes the cell at column x of row y. Positions off the screen are
// ignored.
func (s *Screen) Set(x, y int, ch rune, style Style) {
	if x >= 0 && x < s.W && y >= 0 && y < s.H {
		s.Cells[y*s.W+x] = Cell{Ch: ch, Style: style}
	}
}

// At returns the cell at column x of row y, or a blank off the screen.
func (s *Screen) At(x, y int) Cell {
	if x >= 0 && x < s.W && y >= 0 && y < s.H {
		return s.Cells[y*s.W+x]
	}
	return Cell{Ch: ' '}
}

// Row returns row y as text, without trailing spaces.
func (s *Screen) Row(y int) string {
	if y < 0 || y >= s.H {
		return ""
	}
	row := make([]rune, s.W)
	for x := range row {
		row[x] = s.Cells[y*s.W+x].Ch
	}
	return strings.TrimRight(string(row), " ")
}

// Text returns the screen as plain text: one line per row, each ending in a
// newline, without trailing spaces. Styles and the cursor are left out.
func (s *Screen) Text() string {
	var sb strings.Builder
	for y := 0; y < s.H; y++ {
		sb.WriteString(s.Row(y))
		sb.WriteByte('\n')
	}
	return sb.String()
}
