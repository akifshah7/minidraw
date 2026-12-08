package diagram

// SnapEnds returns the points of a line with its ends joined to the boxes
// they almost reach. An end that stops in the cell next to a box edge, with
// the line heading straight at that edge, is moved onto it, where the raster
// draws a tee. An end already on a box edge stays where it is, as does one
// that runs alongside an edge rather than towards it.
//
// pts is not modified.
func SnapEnds(pts []Point, boxes []*Box) []Point {
	out := append([]Point(nil), pts...)
	if n := len(out); n >= 2 {
		out[0] = snapEnd(out[0], out[1], boxes)
		out[n-1] = snapEnd(out[n-1], out[n-2], boxes)
	}
	return out
}

// snapEnd returns where the end of a line belongs, given the point before it
// on the line: one cell further on if that cell is on a box edge, otherwise
// where it is.
func snapEnd(end, before Point, boxes []*Box) Point {
	onEdge := func(p Point) bool {
		for _, b := range boxes {
			if b.OnEdge(p) {
				return true
			}
		}
		return false
	}
	next := Point{X: end.X + sign(end.X-before.X), Y: end.Y + sign(end.Y-before.Y)}
	if next == end || onEdge(end) || !onEdge(next) {
		return end
	}
	return next
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}
