// Package term draws to a terminal: a grid of styled character cells, the
// escape codes that bring a terminal in line with such a grid, and switching
// a real terminal in and out of raw mode.
package term

import (
	"strings"

	"minidraw/internal/cells"
)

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

// Cell is one character position on the screen. A character that is more
// than one code point, a letter with an accent or an emoji in several
// parts, has the first in Ch and the others in Rest. One that is two cells
// wide is in the left of its two cells, and the right one has a Ch of 0.
type Cell struct {
	Ch    rune
	Rest  string
	Style Style
}

// Text is the character in the cell, or nothing in the right half of a
// character two cells wide.
func (c Cell) Text() string {
	if c.Ch == 0 {
		return ""
	}
	return string(c.Ch) + c.Rest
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

// Set changes the cell at column x of row y to a character one cell wide.
// Positions off the screen are ignored.
func (s *Screen) Set(x, y int, ch rune, style Style) {
	if x >= 0 && x < s.W && y >= 0 && y < s.H {
		s.clear(x, y)
		s.Cells[y*s.W+x] = Cell{Ch: ch, Style: style}
	}
}

// clear blanks the other half of a character two cells wide that has one
// half at column x of row y, so that no half is left on its own when that
// cell gets something else.
func (s *Screen) clear(x, y int) {
	row := s.Cells[y*s.W : (y+1)*s.W]
	if row[x].Ch == 0 && x > 0 {
		row[x-1] = Cell{Ch: ' ', Style: row[x-1].Style}
	}
	if row[x].Ch != 0 && x+1 < s.W && row[x+1].Ch == 0 {
		row[x+1] = Cell{Ch: ' ', Style: row[x+1].Style}
	}
}

// Put writes text in row y from column x on, each character in the one
// cell or two it takes, and returns the column after the last. A character
// that would be partly or wholly off the screen is left out, and where
// half of one would show there is a blank.
func (s *Screen) Put(x, y int, text string, style Style) int {
	for rs := []rune(text); len(rs) > 0; {
		n, w := cells.Next(rs)
		switch {
		case y < 0 || y >= s.H || w == 0:
		case w == 1:
			s.Set(x, y, rs[0], style)
			if x >= 0 && x < s.W {
				s.Cells[y*s.W+x].Rest = string(rs[1:n])
			}
		case x >= 0 && x+1 < s.W:
			s.clear(x, y)
			s.clear(x+1, y)
			s.Cells[y*s.W+x] = Cell{Ch: rs[0], Rest: string(rs[1:n]), Style: style}
			s.Cells[y*s.W+x+1] = Cell{Style: style}
		default:
			s.Set(x, y, ' ', style)
			s.Set(x+1, y, ' ', style)
		}
		x += w
		rs = rs[n:]
	}
	return x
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
	var row strings.Builder
	for _, c := range s.Cells[y*s.W : (y+1)*s.W] {
		row.WriteString(c.Text())
	}
	return strings.TrimRight(row.String(), " ")
}

// Text returns the screen as plain text: one line per row, each ending in a
// newline, without trailing spaces. Styles and the cursor are left out. A
// character two cells wide is there once, so such a row has fewer
// characters than the screen has columns.
func (s *Screen) Text() string {
	var sb strings.Builder
	for y := 0; y < s.H; y++ {
		sb.WriteString(s.Row(y))
		sb.WriteByte('\n')
	}
	return sb.String()
}
