package lang

import (
	"fmt"

	"minidraw/internal/diagram"
)

// layers gives each box of the description its layer, by its place in
// d.Boxes: 0 for a box that no arrow points at, and for any other one
// more than the lowest of the boxes that point at it. So every arrow
// goes from a layer to one further down, and no box is further down than
// its arrows make it.
//
// That cannot be so for every arrow of a circle, a -> b, b -> c, c -> a:
// one of them has to point up. The arrows are taken in the order they are
// written in, and one counts unless the arrows that counted before it
// lead from the box it goes to back to the box it comes from. Such an
// arrow closes a circle: it points up, and puts no box under another. So
// which arrow of a circle points up is chosen by writing it last.
func (d *Description) layers() []int {
	index := make(map[string]int, len(d.Boxes))
	for i, b := range d.Boxes {
		index[b.Name] = i
	}
	// down has, for each box, the boxes its arrows that count point at.
	down := make([][]int, len(d.Boxes))
	into := make([]int, len(d.Boxes))
	seen := make([]int, len(d.Boxes))
	var stack []int
	for n, a := range d.Arrows {
		from, to := index[a.From], index[a.To]
		// Does a way of arrows lead from to back to from? seen holds the
		// last arrow a box was looked at for, counted from 1, so it need
		// not be cleared between two arrows.
		closes := false
		stack = append(stack[:0], to)
		seen[to] = n + 1
		for len(stack) > 0 && !closes {
			at := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, next := range down[at] {
				if next == from {
					closes = true
					break
				}
				if seen[next] != n+1 {
					seen[next] = n + 1
					stack = append(stack, next)
				}
			}
		}
		if !closes {
			down[from] = append(down[from], to)
			into[to]++
		}
	}
	// The longest way down to each box: a box is done, and passes its
	// layer on, when every box that points at it has.
	layer := make([]int, len(d.Boxes))
	stack = stack[:0]
	for i := range d.Boxes {
		if into[i] == 0 {
			stack = append(stack, i)
		}
	}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, next := range down[at] {
			layer[next] = max(layer[next], layer[at]+1)
			if into[next]--; into[next] == 0 {
				stack = append(stack, next)
			}
		}
	}
	return layer
}

// place gives every box its place, by its place in d.Boxes, and the row
// after the lowest of them.
//
// The boxes of a layer are a row, from left to right in the order they
// are written in, and the layers follow each other down, each gapY rows
// under the tallest box of the one before. A row is as long as the canvas
// is wide, less the margins: a layer with more boxes than that goes on in
// a second row under its first, as far from it as the next layer is from
// that, and begins there where its first row does. The widest layer begins at marginX and every other has
// its middle where the widest has, so that a box with one box under it
// is above it, and one with three is above the second of them.
//
// The error is a *diagram.FormatError on the line of a box that there
// was no room for.
func (d *Description) place() (rects []diagram.Rect, end int, err error) {
	layer := d.layers()
	deep := 0
	for _, l := range layer {
		deep = max(deep, l+1)
	}
	in := make([][]int, deep)
	for i, l := range layer {
		in[l] = append(in[l], i)
	}
	rects = make([]diagram.Rect, len(d.Boxes))
	width := make([]int, deep)
	widest, y := 0, marginY
	for l, boxes := range in {
		x, rowH := marginX, 0
		for _, i := range boxes {
			b := d.Boxes[i]
			w, h := size(b.Label)
			if x > marginX && x+w > rowEnd {
				x, y, rowH = marginX, y+rowH+gapY, 0
			}
			if y+h > diagram.MaxSide {
				return nil, 0, &diagram.FormatError{Line: b.Line, Msg: fmt.Sprintf(
					"there is no room for box %q: it would end on row %d, and the highest canvas has %d rows",
					clip(b.Name), y+h-1, diagram.MaxSide)}
			}
			rects[i] = diagram.Rect{X: x, Y: y, W: w, H: h}
			width[l], end = max(width[l], x+w-marginX), max(end, y+h)
			x, rowH = x+w+gapX, max(rowH, h)
		}
		widest = max(widest, width[l])
		y += rowH + gapY
	}
	for i, l := range layer {
		rects[i].X += (widest - width[l]) / 2
	}
	return rects, end, nil
}
