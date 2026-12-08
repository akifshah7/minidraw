// Package diagram holds a drawing as a list of shape objects and turns those
// objects into character cells. Nothing in it knows about keys or terminals.
package diagram

// Point is a canvas cell. X grows to the right and Y grows downwards, both
// from zero.
type Point struct{ X, Y int }

// Rect is a block of canvas cells: W columns and H rows starting at X, Y.
type Rect struct{ X, Y, W, H int }

// RectFromCorners returns the rectangle with a and b as opposite corners.
func RectFromCorners(a, b Point) Rect {
	x0, x1 := min(a.X, b.X), max(a.X, b.X)
	y0, y1 := min(a.Y, b.Y), max(a.Y, b.Y)
	return Rect{X: x0, Y: y0, W: x1 - x0 + 1, H: y1 - y0 + 1}
}

// Right is the last column inside r.
func (r Rect) Right() int { return r.X + r.W - 1 }

// Bottom is the last row inside r.
func (r Rect) Bottom() int { return r.Y + r.H - 1 }

// Empty reports whether r holds no cells.
func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

// Contains reports whether p is one of r's cells.
func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// Overlaps reports whether r and o have a cell in common.
func (r Rect) Overlaps(o Rect) bool {
	return !r.Empty() && !o.Empty() &&
		r.X <= o.Right() && o.X <= r.Right() && r.Y <= o.Bottom() && o.Y <= r.Bottom()
}

// ContainsRect reports whether every cell of o is inside r. An empty o is
// never contained.
func (r Rect) ContainsRect(o Rect) bool {
	if o.Empty() {
		return false
	}
	return o.X >= r.X && o.Y >= r.Y && o.Right() <= r.Right() && o.Bottom() <= r.Bottom()
}
