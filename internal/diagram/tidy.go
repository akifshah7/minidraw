package diagram

import (
	"slices"
)

// Tidying is putting several shapes in line with each other, spacing them
// evenly, or giving them one size.
//
// What is tidied is a unit: a shape that is in no group, or a group, which
// counts as one shape, the area that its shapes take up together. A unit
// is moved whole, and a group is resized as it is by hand (Drag.Scale).
//
// Lines that are attached to boxes are not tidied. They are connectors,
// and follow their boxes as they do when a box is moved or resized. So a
// line with an end on a box is no unit, and in a group it does not count
// for where the group is or how large: that is a matter of its boxes, its
// texts and its lines that are on no box, which do not change when a line
// is routed again. Nor is anything tidied that is locked, or grouped with
// a shape that is: it stays where it is, and the others are tidied as if
// it were not there.

// Tidy is a way to tidy shapes.
type Tidy int

const (
	// AlignLeft puts the left edges in one column: that of the edge
	// furthest left. AlignRight, AlignTop and AlignBottom do the same with
	// the other edges.
	AlignLeft Tidy = iota
	AlignRight
	AlignTop
	AlignBottom
	// AlignCentre puts the centres in one column, the one in the middle of
	// the area that the units take up together, and AlignMiddle in one
	// row. The widest unit has its centre there, or half a cell to the
	// left if it has to, and the tallest half a cell above; a unit that
	// cannot have the same centre as that one, because one has a cell in
	// the middle and the other has not, is half a cell to the left of it,
	// or above.
	AlignCentre
	AlignMiddle
	// SpreadAcross leaves the first and the last unit where they are,
	// going by their centres from left to right, and puts the others
	// between them with the same gap from each to the next, or gaps that
	// differ by a cell where they cannot be the same. SpreadDown does so
	// from top to bottom.
	SpreadAcross
	SpreadDown
	// SameWidth makes the boxes and groups as wide as the widest of them,
	// SameHeight as tall as the tallest, and SameSize both. The top left
	// corner of each stays where it is. A text or a line that is in no
	// group has no size to set, and is left as it is.
	SameWidth
	SameHeight
	SameSize
)

// Needs returns how many units there have to be for this way of tidying
// to have anything to do.
func (t Tidy) Needs() int {
	if t == SpreadAcross || t == SpreadDown {
		return 3
	}
	return 2
}

// sizes reports whether this way of tidying sets sizes.
func (t Tidy) sizes() bool { return t >= SameWidth }

// Tidied is what Document.Tidy did.
type Tidied struct {
	// Units is how many units there were to tidy: for the sizes, the
	// boxes and groups.
	Units int
	// Changed is how many of them were moved or resized.
	Changed int
	// Short is how many could not be put where they belong, or made the
	// size they should be: there was no room on the canvas, or for a line
	// attached to a box to leave it.
	Short int
	// Behind is how many lines were left passing behind a box, because
	// they have no way round.
	Behind int
}

// unit is something that is tidied as one: a shape or a group.
type unit struct {
	shapes []Shape // all of it, bottom first
	// body is what counts for where it is and how large, which is area:
	// its shapes without the lines that are attached to boxes.
	body []Shape
	area Rect
	// sized says that it has a size to set: it is a box, or a group with
	// a box in it.
	sized bool
}

// units returns what there is to tidy among the shapes and everything
// grouped with them, in drawing order.
func (d *Document) units(shapes []Shape) []unit {
	locked := map[ID]bool{}
	for _, s := range d.shapes {
		if s.Locked() {
			locked[s.Group()] = true
		}
	}
	var out []unit
	at := map[ID]int{}
	for _, s := range d.whole(shapes) {
		g := s.Group()
		if s.Locked() || (g != 0 && locked[g]) {
			continue
		}
		i, ok := at[g]
		if !ok || g == 0 {
			i = len(out)
			out = append(out, unit{})
			at[g] = i
		}
		u := &out[i]
		u.shapes = append(u.shapes, s)
		if l, isLine := s.(*Line); isLine {
			attached := false
			for _, end := range l.Ends {
				attached = attached || d.Box(end.Attach.Box) != nil
			}
			if attached {
				continue
			}
		}
		u.body = append(u.body, s)
		if _, isBox := s.(*Box); isBox {
			u.sized = true
		}
	}
	out = slices.DeleteFunc(out, func(u unit) bool { return len(u.body) == 0 })
	for i := range out {
		out[i].area = Extent(out[i].body)
	}
	return out
}

// TidyUnits returns how many units there are to tidy among the shapes and
// everything grouped with them, and how many of them have a size to set.
func (d *Document) TidyUnits(shapes []Shape) (units, sized int) {
	all := d.units(shapes)
	for _, u := range all {
		if u.sized {
			sized++
		}
	}
	return len(all), sized
}

// Tidy tidies the shapes, and everything grouped with them, in the given
// way, and says what it did. With fewer units than the way needs it does
// nothing. Lines attached to the boxes that it moves or resizes follow
// them (see Drag.Arrange, Drag.Resize and Drag.Scale).
func (d *Document) Tidy(shapes []Shape, how Tidy) Tidied {
	units := d.units(shapes)
	if how.sizes() {
		units = slices.DeleteFunc(units, func(u unit) bool { return !u.sized })
	}
	done := Tidied{Units: len(units)}
	if len(units) < how.Needs() {
		return done
	}
	if how.sizes() {
		d.resizeUnits(units, how, &done)
	} else {
		d.placeUnits(units, how, &done)
	}
	return done
}

// placeUnits is Tidy for the ways that move the units.
func (d *Document) placeUnits(units []unit, how Tidy, done *Tidied) {
	all := units[0].area
	for _, u := range units[1:] {
		all = union(all, u.area)
	}
	// The middle of all of them, counted in half cells, and nudged by
	// one if need be to where the largest of them can have its own: then
	// the others are inside it, and the middle is still the same middle
	// when they are tidied again.
	w, h := 0, 0
	for _, u := range units {
		w, h = max(w, u.area.W), max(h, u.area.H)
	}
	midX, midY := 2*all.X+all.W-1, 2*all.Y+all.H-1
	midX, midY = midX-(midX-w+1)%2, midY-(midY-h+1)%2

	to := make([]Point, len(units)) // where the top left corner of each goes
	for i, u := range units {
		to[i] = Point{u.area.X, u.area.Y}
		switch how {
		case AlignLeft:
			to[i].X = all.X
		case AlignRight:
			to[i].X = all.Right() - u.area.W + 1
		case AlignTop:
			to[i].Y = all.Y
		case AlignBottom:
			to[i].Y = all.Bottom() - u.area.H + 1
		case AlignCentre:
			to[i].X = (midX - u.area.W + 1) / 2
		case AlignMiddle:
			to[i].Y = (midY - u.area.H + 1) / 2
		}
	}
	if how == SpreadAcross || how == SpreadDown {
		// Along the way they are spread, where each starts and how long
		// it is.
		start := func(i int) int { return units[i].area.X }
		length := func(i int) int { return units[i].area.W }
		if how == SpreadDown {
			start = func(i int) int { return units[i].area.Y }
			length = func(i int) int { return units[i].area.H }
		}
		order := make([]int, len(units))
		for i := range order {
			order[i] = i
		}
		slices.SortStableFunc(order, func(a, b int) int {
			return (2*start(a) + length(a)) - (2*start(b) + length(b))
		})
		// What is left over between the first and the last is shared out
		// as gaps, the same between each and the next. It is less than
		// nothing where they overlap, and then they overlap evenly.
		n := len(order) - 1
		first, last := order[0], order[n]
		spare := start(last) - start(first)
		for _, i := range order[:n] {
			spare -= length(i)
		}
		at := start(first)
		for k, i := range order {
			if p := at + floorDiv(2*k*spare+n, 2*n); how == SpreadAcross {
				to[i].X = p
			} else {
				to[i].Y = p
			}
			at += length(i)
		}
	}

	var shapes []Shape
	parts := make([]Part, len(units))
	for i, u := range units {
		shapes = append(shapes, u.shapes...)
		parts[i] = Part{Shapes: u.shapes, DX: to[i].X - u.area.X, DY: to[i].Y - u.area.Y}
	}
	g := d.Drag(shapes)
	went, _ := g.Arrange(parts)
	for i, p := range parts {
		if went[i] != (Point{}) {
			done.Changed++
		}
		if went[i] != (Point{p.DX, p.DY}) {
			done.Short++
		}
	}
	if done.Changed > 0 {
		done.Behind = g.Behind
	}
}

// floorDiv returns a divided by b, a positive number, rounded down.
func floorDiv(a, b int) int {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

// resizeUnits is Tidy for the ways that set sizes. The units are resized
// one after the other, each by its bottom right corner: a box as Resize
// does it, and a group as Scale does, by the area of its body. The lines
// between the boxes of a group follow them like the lines to other boxes,
// and the ones that were straight stay straight where they can, as they
// do when shapes are moved into line (see Drag.straighten).
func (d *Document) resizeUnits(units []unit, how Tidy, done *Tidied) {
	w, h := 0, 0
	for _, u := range units {
		w, h = max(w, u.area.W), max(h, u.area.H)
	}
	for _, u := range units {
		dx, dy := w-u.area.W, h-u.area.H
		switch how {
		case SameWidth:
			dy = 0
		case SameHeight:
			dx = 0
		}
		if dx == 0 && dy == 0 {
			continue
		}
		g := d.Drag(u.body)
		g.neat = true
		if b, alone := u.body[0].(*Box); alone && len(u.body) == 1 {
			g.Resize([]*Box{b}, BottomRight, dx, dy)
		} else {
			g.Scale(BottomRight, dx, dy)
		}
		now := Extent(u.body)
		if now != u.area {
			done.Changed++
			done.Behind += g.Behind
		}
		if now.W != u.area.W+dx || now.H != u.area.H+dy {
			done.Short++
		}
	}
}
