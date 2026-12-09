package diagram

import "strings"

// cutMarkASCII stands in for the "…" that marks a cut label where a
// picture is to be made of ASCII characters.
const cutMarkASCII = '~'

// bandCells is how many cells PlainText draws at a time. A drawing may be
// spread over a canvas of a hundred million cells, which is more than is
// worth holding at once to write out a few boxes.
var bandCells = 1 << 18

// PlainText returns a picture of the shapes as text, as they look when they
// are drawn together and nothing else is: one line for each row, from the
// first row that has something in it to the last, starting at the first
// column that has. Lines have no spaces at the end and each ends in a new
// line. Without shapes the picture is empty. The shapes are given bottom
// first, as Raster.Draw takes them.
//
// With ascii set, what the drawing itself is made of comes out in ASCII:
// - and | for lines and the sides of boxes of every style, + where they
// turn or meet, > < ^ v for arrow heads, and ~ where a label is cut. What
// was typed, in labels and texts, is the same in both, and a character two
// cells wide takes two columns in both, so the pictures line up the same
// way.
func PlainText(shapes []Shape, ascii bool) string {
	if len(shapes) == 0 {
		return ""
	}
	all := Extent(shapes)
	extents := make([]Rect, len(shapes))
	for i, s := range shapes {
		extents[i] = extent(s)
	}
	var out strings.Builder
	rows := max(bandCells/all.W, 1)
	for y := all.Y; y <= all.Bottom(); y += rows {
		band := Rect{X: all.X, Y: y, W: all.W, H: min(rows, all.Bottom()-y+1)}
		// Only as wide as what is in these rows. A shape reaches into
		// them or it does not, so no character is cut in two by this.
		left, right := band.Right()+1, band.X-1
		for _, e := range extents {
			if e.Y <= band.Bottom() && e.Bottom() >= band.Y {
				left, right = min(left, e.X), max(right, e.Right())
			}
		}
		if left > right {
			out.WriteString(strings.Repeat("\n", band.H))
			continue
		}
		r := NewRaster(Rect{X: left, Y: band.Y, W: right - left + 1, H: band.H})
		r.ascii = ascii
		r.Draw(shapes, nil)
		r.text(&out, left-all.X)
	}
	return crop(out.String())
}

// crop takes away the blank lines before and after a picture and the
// columns that are blank in every line before it starts. The area a text
// takes up can begin or end with spaces, which are not worth keeping.
func crop(picture string) string {
	lines := strings.Split(strings.TrimRight(picture, "\n"), "\n")
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	if len(lines) == 0 {
		return ""
	}
	indent := -1
	for _, line := range lines {
		if n := len(line) - len(strings.TrimLeft(line, " ")); line != "" && (indent < 0 || n < indent) {
			indent = n
		}
	}
	var out strings.Builder
	for _, line := range lines {
		if line != "" {
			out.WriteString(line[indent:])
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// ASCII is Text in ASCII characters, for what the drawing itself is made
// of: a line, the side of a box, a corner or a join, an arrow head. A
// character that was typed is as it was typed.
func (c Cell) ASCII() string {
	switch {
	case c.Half == RightHalf:
		return ""
	case c.Ch != 0:
		return string(c.Ch) + c.Rest
	case c.Head != 0:
		return asciiHeads[c.Head]
	case c.Crossing():
		return "|"
	case c.Mask == 0:
		return " "
	case c.Mask&(North|South) == 0:
		return "-"
	case c.Mask&(East|West) == 0:
		return "|"
	}
	return "+"
}

var asciiHeads = [16]string{North: "^", East: ">", South: "v", West: "<"}
