package diagram

import (
	"errors"
	"slices"
)

// Grid is the grid of a drawing: how far apart its lines are, whether it
// is on, and whether the rulers show. It is part of the drawing, kept in
// its file and in every snapshot, as the guides are.
//
// The grid has a line on every X-th column and every Y-th row, counted
// from the top left corner of the canvas, which is on both. A guide is one
// more line, on a column or a row of its own. The document only says where
// the lines are (see Beyond, BeyondSpan and Nearest); it is the editor
// that makes what is drawn, moved and resized land on them, while On is
// set.
type Grid struct {
	// On says whether shapes land on the grid and on the guides.
	On bool
	// X and Y are the spacing: columns from one line to the next, and rows.
	X, Y int
	// Ruler says whether the rulers are shown along the top and the left
	// of the canvas.
	Ruler bool
}

const (
	// DefaultGridX and DefaultGridY are the spacing of the grid of a new
	// drawing. A cell is about twice as tall as it is wide, so the lines
	// are about as far apart on screen either way.
	DefaultGridX = 4
	DefaultGridY = 2
	// MaxSpacing is the widest a grid can be.
	MaxSpacing = 1000
)

// ErrSpacing is returned for a grid spacing that cannot be.
var ErrSpacing = errors.New("the lines of a grid are from 1 to 1000 cells apart")

// Axis is one of the two directions of the canvas.
type Axis int

const (
	// Across is along a row: positions on it are columns.
	Across Axis = iota
	// Down is along a column: positions on it are rows.
	Down
)

// Grid returns the grid of the drawing.
func (d *Document) Grid() Grid { return d.grid }

// SetGrid makes g the grid of the drawing. No shape moves: the grid is
// where shapes go from now on.
func (d *Document) SetGrid(g Grid) error {
	if g.X < 1 || g.X > MaxSpacing || g.Y < 1 || g.Y > MaxSpacing {
		return ErrSpacing
	}
	d.grid = g
	return nil
}

// Guides returns the columns that have a guide, for Across, or the rows,
// for Down, lowest first. The slice must not be modified.
func (d *Document) Guides(a Axis) []int { return d.guides[a] }

// HasGuide reports whether there is a guide on the column or row.
func (d *Document) HasGuide(a Axis, at int) bool {
	_, found := slices.BinarySearch(d.guides[a], at)
	return found
}

// AddGuide puts a guide on a column, for Across, or on a row, for Down. It
// reports whether there was none there: a column or a row has one guide.
func (d *Document) AddGuide(a Axis, at int) (bool, error) {
	if at < 0 || at >= d.size(a) {
		return false, ErrOutside
	}
	i, found := slices.BinarySearch(d.guides[a], at)
	if found {
		return false, nil
	}
	// A new slice, so that a snapshot can go on holding the old one.
	d.guides[a] = slices.Insert(slices.Clone(d.guides[a]), i, at)
	return true, nil
}

// RemoveGuide takes away the guide on a column or row and reports whether
// there was one.
func (d *Document) RemoveGuide(a Axis, at int) bool {
	i, found := slices.BinarySearch(d.guides[a], at)
	if found {
		d.guides[a] = slices.Delete(slices.Clone(d.guides[a]), i, i+1)
	}
	return found
}

// size is how many columns the canvas has, or rows.
func (d *Document) size(a Axis) int {
	if a == Across {
		return d.w
	}
	return d.h
}

func (d *Document) spacing(a Axis) int {
	if a == Across {
		return d.grid.X
	}
	return d.grid.Y
}

// OnLine reports whether column or row v of the canvas is on a line of the
// grid or has a guide, whether or not the grid is on.
func (d *Document) OnLine(a Axis, v int) bool {
	return v >= 0 && v < d.size(a) && (v%d.spacing(a) == 0 || d.HasGuide(a, v))
}

// lineFrom returns the first grid line or guide at v or after it, going
// up the axis if dir is positive and down it otherwise, or the first guide
// if grid is false. There is none where the canvas ends first.
func (d *Document) lineFrom(a Axis, v, dir int, grid bool) (at int, ok bool) {
	size, sp, guides := d.size(a), d.spacing(a), d.guides[a]
	if dir > 0 {
		v = max(v, 0)
		if at = (v + sp - 1) / sp * sp; grid && at < size {
			ok = true
		}
		if i, _ := slices.BinarySearch(guides, v); i < len(guides) && (!ok || guides[i] < at) {
			at, ok = guides[i], true
		}
		return at, ok
	}
	v = min(v, size-1)
	if v < 0 {
		return 0, false
	}
	if grid {
		at, ok = v/sp*sp, true
	}
	i, found := slices.BinarySearch(guides, v)
	if !found {
		i--
	}
	if i >= 0 && (!ok || guides[i] > at) {
		at, ok = guides[i], true
	}
	return at, ok
}

// Nearest returns the grid line or guide nearest to column or row v, the
// lower one if two are as near.
func (d *Document) Nearest(a Axis, v int) int {
	v = min(max(v, 0), d.size(a)-1)
	low, _ := d.lineFrom(a, v, -1, true) // column 0 and row 0 are always lines
	if high, ok := d.lineFrom(a, v, 1, true); ok && high-v < v-low {
		return high
	}
	return low
}

// Beyond is where an arrow key takes a point that lands on the grid: the
// first grid line or guide at or past the place by cells on from v, by
// being how far the key goes when nothing is in the way and which way. So
// a step of one cell goes to the next line, and a jump goes to the first
// line that is as far as a jump or further. ok is false if the canvas ends
// before there is one.
func (d *Document) Beyond(a Axis, v, by int) (to int, ok bool) {
	if by == 0 {
		return v, false
	}
	return d.lineFrom(a, v+by, by, true)
}

// BeyondSpan is Beyond for something with two edges, at lo and hi: the
// columns of the left and right edge of what is moved, or the rows of its
// top and bottom. The grid is for the first edge, so that what is moved
// has its top left corner on the grid however large it is, and a guide is
// for either, so that shapes can be brought up to it from both sides. It
// returns the shortest step, of by cells or more the way by goes, that
// puts lo on a grid line or either edge on a guide, and leaves both on
// the canvas. ok is false if there is none.
func (d *Document) BeyondSpan(a Axis, lo, hi, by int) (step int, ok bool) {
	if by == 0 {
		return 0, false
	}
	for i, edge := range [2]int{lo, hi} {
		to, found := d.lineFrom(a, edge+by, by, i == 0)
		if !found {
			continue
		}
		s := to - edge
		if lo+s < 0 || hi+s >= d.size(a) {
			continue
		}
		if !ok || abs(s) < abs(step) {
			step, ok = s, true
		}
	}
	return step, ok
}

// Body is the area that counts for where the shapes are when they are
// moved together: that of the boxes and the texts among them, and of the
// lines that are moved for their own sake, which are the ones on no box
// and the ones that come off the boxes they are on (see Drag.Move).
//
// A line on a box that is among the shapes is left out. It goes where its
// box goes, and by a route that may take it round other boxes on the way,
// so how far it reaches is not the same from one step to the next. A line
// of a group that stays on a box outside the group is left out as well.
//
// If that leaves nothing, the shapes are lines of a group that boxes
// outside it hold, and what moves of those is their free ends: it is the
// area that those are in. If there is none of them either, nothing moves,
// and it is the area of all the shapes.
func (d *Document) Body(shapes []Shape) Rect {
	among := map[ID]bool{}
	for _, s := range shapes {
		among[s.ID()] = true
	}
	var body []Shape
	var ends Rect
	for _, s := range shapes {
		if l, ok := s.(*Line); ok {
			moves, stays := 0, 0
			for _, end := range l.Ends {
				switch {
				case d.Box(end.Attach.Box) == nil:
				case among[end.Attach.Box]:
					moves++
				default:
					stays++
				}
			}
			if moves == 0 && stays == 1 && l.Group() != 0 {
				p := d.freeEnd(l, l.Points)
				if cell := (Rect{X: p.X, Y: p.Y, W: 1, H: 1}); ends.Empty() {
					ends = cell
				} else {
					ends = union(ends, cell)
				}
			}
			if moves > 0 || (stays > 0 && l.Group() != 0) {
				continue
			}
		}
		body = append(body, s)
	}
	switch {
	case len(body) > 0:
		return Extent(body)
	case !ends.Empty():
		return ends
	}
	return Extent(shapes)
}
