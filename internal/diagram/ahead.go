package diagram

import (
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

// A step of a move routes again every line that follows the shapes, and a
// box with dozens of lines on it takes a good part of a tenth of a second
// for that: too long for a key that is held down, which asks for thirty
// steps a second. What takes the time cannot be left out, since each line
// is routed after the ones before it. But it need not be done when the key
// comes, nor twice.
//
// What a step leaves depends on where it ends and on nothing else (see
// Drag.try): not on where it began, nor on the steps before it. So what a
// step to a place came to is kept for as long as the drag lasts, and the
// shapes are back in a place they have been in at once. And the places
// they are likely to be taken to next are worked out before they are
// asked for (Drag.Ahead), on copies of the drawing, by as many hands as
// the machine has processors. Each hand has a copy to itself, which it
// takes from place to place, and gives way to whatever else there is to
// do: the keys and the screen are not kept waiting by it.
//
// A step taken from what was kept is the very step that Move would have
// made: it was made by the same code, on a copy that has everything Move
// goes by. Should anything else change the drawing while the drag lasts,
// all that was kept is dropped.

// aheadFrom is how many lines have to follow the shapes of a drag before
// its steps are kept and worked out ahead: with fewer, a step is made
// sooner than it could be fetched.
const aheadFrom = 8

// aheadKept is how many places a drag keeps the outcome of at the most,
// and aheadNear how far from the shapes a place may be to be kept when
// there are more.
const (
	aheadKept = 2048
	aheadNear = 48
)

// ahead is what a drag knows of the places its shapes may be taken to.
type ahead struct {
	mu sync.Mutex
	// found holds what a step to a place comes to, by how far the place is
	// from where the shapes were when the drag began. A place that is
	// being worked out is in it too.
	found map[[2]int]*outcome
	// wanted are the places to work out, the likeliest first, and under
	// way the ones that a hand is working out.
	wanted   [][2]int
	underWay map[[2]int]*outcome
	// busy is how many hands are at work, and idle holds the copies of the
	// drag that none of them is using.
	busy int
	idle []*Drag
	// progress is sent to when a hand has done with a place, or with all
	// there was to do (see Drag.Progress).
	progress chan struct{}
	// taken counts the steps that Move did not have to work out, and
	// handed the ones that a hand worked out.
	taken, handed int
	// What has to stay as it is for what was found to hold: the size of
	// the canvas, the shapes of the drawing, and the ones among them that
	// no step changes, others, as they were.
	w, h   int
	shapes []Shape
	others []int
	as     []Shape
}

// outcome is what is known of a step to one place.
type outcome struct {
	// done is closed when a hand has worked the step out or given it up,
	// and stop is set when it is no longer wanted. Neither is used for a
	// step that Move works out itself.
	done chan struct{}
	stop atomic.Bool
	// known is set once the step has been worked out, and what it came to
	// is there.
	known bool
	result
}

// result is what a step to one place comes to.
type result struct {
	// off is set for a place that the shapes cannot be in without leaving
	// the canvas, which Move never asks for, and ok if every line that
	// follows has a route there.
	off, ok bool
	// lines are the lines that the step leaves otherwise than they are
	// left by the shapes going along: the ones that are routed again. Each
	// is named by where it comes among the shapes of the drawing.
	lines []routed
	// behind is how many of them pass behind a box, and stuck the line
	// that had no route, if the step cannot be made, or -1.
	behind, stuck int
}

// routed is a line as a step leaves it.
type routed struct {
	at   int
	pts  []Point
	ends [2]End
}

// Ahead says where Move may be asked to take the shapes next: each of the
// steps is a number of columns and of rows from where they are now, and
// the likeliest comes first. They are worked out in that order, on every
// processor the machine has, so that Move need not start from nothing;
// what was being worked out for an earlier call and is not
// among them is given up. Ahead with no steps gives up everything, which
// is what to call when the drag is over. It reports whether anything is
// being worked out now: if so, Progress will say when it is.
//
// From the first call on, the drag also keeps what every step came to, so
// that the shapes are back where they have been at once.
//
// It changes nothing that can be seen: Move returns what it would have
// returned and leaves the drawing as it would have left it. And it does
// nothing for a drag that few lines follow, which has no need of it.
func (g *Drag) Ahead(steps ...[2]int) bool {
	a := g.ahead
	if len(steps) == 0 {
		if a != nil {
			a.want(g, nil)
		}
		return false
	}
	if a != nil && !a.holds(g) {
		g.unforeseen()
		a = nil
	}
	if a == nil {
		if g.halt != nil || g.scaled != nil || g.following() < aheadFrom {
			return false
		}
		a = g.lookAhead()
		g.ahead = a
	}
	places := make([][2]int, len(steps))
	for i, step := range steps {
		places[i] = [2]int{g.dx + step[0], g.dy + step[1]}
	}
	a.want(g, places)

	a.mu.Lock()
	defer a.mu.Unlock()
	for hands := runtime.GOMAXPROCS(0); a.busy < hands && a.next() != nil; a.busy++ {
		var on *Drag
		if n := len(a.idle); n > 0 {
			on, a.idle = a.idle[n-1], a.idle[:n-1]
		} else if on = g.copy(); on == nil {
			break
		}
		go a.work(on)
	}
	return a.busy > 0
}

// Progress returns a channel that is sent to whenever something that was
// being worked out ahead no longer is: it is known now, or was given up.
// It is nil for a drag that works nothing out ahead.
func (g *Drag) Progress() <-chan struct{} {
	if g.ahead == nil {
		return nil
	}
	return g.ahead.progress
}

// Ready reports whether a step by dx columns and dy rows from where the
// shapes are now is known already, so that Move makes it at once, or
// refuses it at once.
func (g *Drag) Ready(dx, dy int) bool {
	a := g.ahead
	if a == nil || g.scaled != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	o := a.found[[2]int{g.dx + dx, g.dy + dy}]
	return o != nil && o.known
}

// Known returns the most steps by dx columns and dy rows, of the given
// number at the most, that lead from where the shapes are now to a place
// which is known already and which they can go to, so that Move takes
// them there at once. It returns 0 if no such place is known.
func (g *Drag) Known(dx, dy, steps int) int {
	a := g.ahead
	if a == nil || g.scaled != nil {
		return 0
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for n := steps; n > 0; n-- {
		if o := a.found[[2]int{g.dx + n*dx, g.dy + n*dy}]; o != nil && o.known && o.ok {
			return n
		}
	}
	return 0
}

// lookAhead returns what g knows of the places its shapes may be taken
// to, which is nothing yet.
func (g *Drag) lookAhead() *ahead {
	d := g.d
	a := &ahead{
		found: map[[2]int]*outcome{}, underWay: map[[2]int]*outcome{}, progress: make(chan struct{}, 1),
		w: d.w, h: d.h, shapes: slices.Clone(d.shapes),
	}
	m := g.sort()
	changes := make(map[Shape]bool, len(m.rigid)+len(m.changed))
	for _, s := range slices.Concat(m.rigid, m.changed) {
		changes[s] = true
	}
	for i, s := range d.shapes {
		if !changes[s] {
			a.others, a.as = append(a.others, i), append(a.as, copyShape(s))
		}
	}
	return a
}

// holds reports whether what was found still holds: nothing but the drag
// has changed the drawing.
func (a *ahead) holds(g *Drag) bool {
	d := g.d
	if d.w != a.w || d.h != a.h || !slices.Equal(d.shapes, a.shapes) {
		return false
	}
	for i, at := range a.others {
		if !sameShape(d.shapes[at], a.as[i]) {
			return false
		}
	}
	return true
}

// unforeseen drops everything that was found and gives up what is being
// worked out, for a drag that has changed, or is about to change, what
// that went by.
func (g *Drag) unforeseen() {
	if a := g.ahead; a != nil {
		a.want(g, nil)
		g.ahead = nil
	}
}

// want sets the places to work out, gives up the ones under way that are
// not among them, and forgets places far from the shapes if a great many
// are kept.
func (a *ahead) want(g *Drag, places [][2]int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.wanted = places
	for at, o := range a.underWay {
		if !slices.Contains(places, at) {
			o.stop.Store(true)
		}
	}
	if len(a.found) > aheadKept {
		for at, o := range a.found {
			if o.known && abs(at[0]-g.dx)+abs(at[1]-g.dy) > aheadNear {
				delete(a.found, at)
			}
		}
	}
}

// next returns the first place that is wanted and neither known nor being
// worked out, or nil.
func (a *ahead) next() *[2]int {
	for i, at := range a.wanted {
		if a.found[at] == nil {
			return &a.wanted[i]
		}
	}
	return nil
}

// work is one hand: it works out the places that are wanted, one after the
// other, on the copy of the drag it is given, until there are none left.
func (a *ahead) work(on *Drag) {
	for {
		a.mu.Lock()
		next := a.next()
		if next == nil {
			a.idle = append(a.idle, on)
			a.busy--
			a.mu.Unlock()
			a.tell()
			return
		}
		at := *next
		o := &outcome{done: make(chan struct{})}
		a.found[at], a.underWay[at] = o, o
		a.mu.Unlock()

		on.halt = &o.stop
		m := on.sort()
		sx, sy := at[0]-on.dx, at[1]-on.dy
		area := on.extent(m)
		fx, fy := on.d.fit(area, sx, sy)
		found := result{off: true, stuck: -1}
		if !area.Empty() && fx == sx && fy == sy {
			found = on.result(m, on.try(m, sx, sy))
		}

		a.mu.Lock()
		delete(a.underWay, at)
		if !found.off && !found.ok && o.stop.Load() {
			// Given up, or as good as: nothing is known of the place.
			if a.found[at] == o {
				delete(a.found, at)
			}
		} else {
			o.known, o.result = true, found
			a.handed++
		}
		a.mu.Unlock()
		close(o.done)
		a.tell()
	}
}

// tell says that there is progress, to whoever is waiting to hear of it.
func (a *ahead) tell() {
	select {
	case a.progress <- struct{}{}:
	default:
	}
}

// result returns what the step that g has just tried came to, ok being
// whether it could be made.
func (g *Drag) result(m *roles, ok bool) result {
	o := result{ok: ok, stuck: -1}
	if !ok {
		if at, is := m.at[g.stuck]; is {
			o.stuck = at
		}
		return o
	}
	o.behind = g.Behind
	o.lines = make([]routed, 0, len(m.follow)+len(g.rerouted))
	for _, l := range slices.Concat(m.follow, g.rerouted) {
		o.lines = append(o.lines, routed{m.at[l], slices.Clone(l.Points), l.Ends})
	}
	return o
}

// foreseen returns what the step to the place to comes to, if that is
// known or being worked out, which it waits for. If it returns nil, Move
// has to work the step out itself, and no hand will begin to.
func (g *Drag) foreseen(to [2]int) *outcome {
	a := g.ahead
	if a == nil {
		return nil
	}
	if g.scaled != nil || !a.holds(g) {
		g.unforeseen()
		return nil
	}
	for {
		a.mu.Lock()
		o := a.found[to]
		if o == nil || (o.known && o.off) || (!o.known && o.done == nil) {
			a.found[to] = &outcome{}
			if a.busy >= runtime.GOMAXPROCS(0) {
				// The hands have every processor, and what they are
				// working out is not what is asked for.
				a.wanted = nil
				for _, o := range a.underWay {
					o.stop.Store(true)
				}
			}
			a.mu.Unlock()
			return nil
		}
		if o.known {
			a.taken++
			a.mu.Unlock()
			return o
		}
		a.mu.Unlock()
		<-o.done
	}
}

// learned keeps what the step to the place to came to, which Move has
// worked out itself.
func (g *Drag) learned(to [2]int, m *roles, ok bool) {
	a := g.ahead
	if a == nil {
		return
	}
	o := &outcome{known: true, result: g.result(m, ok)}
	a.mu.Lock()
	a.found[to] = o
	a.mu.Unlock()
}

// take makes the step that o is the outcome of, which is sx columns and sy
// rows from where the shapes are, and reports whether it could be made.
// It leaves the shapes and g as try would have left them.
func (g *Drag) take(m *roles, o *outcome, sx, sy int) bool {
	g.tether(m, g.dx+sx, g.dy+sy)
	if !o.ok {
		g.stuck = nil
		if o.stuck >= 0 {
			g.stuck = g.d.shapes[o.stuck].(*Line)
		}
		return false
	}
	shift(m.rigid, sx, sy)
	g.letGo(m)
	g.plain(m.along, g.dx+sx, g.dy+sy)
	g.plain(m.still, 0, 0)
	for _, r := range o.lines {
		l := g.d.shapes[r.at].(*Line)
		l.Points, l.Ends = slices.Clone(r.pts), r.ends
	}
	g.dx, g.dy, g.Behind, g.behindNow = g.dx+sx, g.dy+sy, o.behind, o.behind
	return true
}

// following counts the lines that a move of the shapes would route again
// at every step, or nearly: the ones with an end on a box that is one of
// the shapes.
func (g *Drag) following() int {
	moving := map[ID]bool{}
	for _, s := range g.shapes {
		if b, ok := s.(*Box); ok {
			moving[b.id] = true
		}
	}
	n := 0
	for _, l := range g.lines {
		if moving[l.Ends[0].Attach.Box] || moving[l.Ends[1].Attach.Box] {
			n++
		}
	}
	return n
}

// copy returns a drag like g on a copy of its document, with nothing in
// common with g that a step changes, or nil if the shapes of g are not all
// shapes of its document.
func (g *Drag) copy() *Drag {
	d := &Document{w: g.d.w, h: g.d.h, lastID: g.d.lastID, grid: g.d.grid, guides: g.d.guides}
	twin := make(map[Shape]Shape, len(g.d.shapes))
	for _, s := range g.d.shapes {
		c := copyShape(s)
		d.shapes = append(d.shapes, c)
		twin[s] = c
	}
	c := &Drag{
		d: d, dx: g.dx, dy: g.dy, Behind: g.Behind, neat: g.neat,
		routes:   make(map[*Line][]Point, len(g.routes)),
		held:     make(map[*Line][2]heldEnd, len(g.held)),
		together: make(map[*Line]map[*Line]bool, len(g.together)),
	}
	for _, s := range g.shapes {
		if twin[s] == nil {
			return nil
		}
		c.shapes = append(c.shapes, twin[s])
	}
	for _, l := range g.lines {
		if twin[l] == nil {
			return nil
		}
		m := twin[l].(*Line)
		c.lines = append(c.lines, m)
		c.routes[m], c.held[m] = slices.Clone(g.routes[l]), g.held[l]
		with := make(map[*Line]bool, len(g.together[l]))
		for other := range g.together[l] {
			if twin[other] == nil {
				return nil
			}
			with[twin[other].(*Line)] = true
		}
		c.together[m] = with
	}
	return c
}
