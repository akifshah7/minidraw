package diagram

import (
	"math/rand"
	"runtime"
	"testing"
	"time"
)

// busy returns a drawing with a box in the middle that has a line to each
// of the boxes round it, a dozen and more, and that box.
func busy(t *testing.T) (*Document, *Box) {
	t.Helper()
	d := New(110, 44)
	bus := mustBox(t, d, 46, 20, 16, 3, "bus")
	rng := rand.New(rand.NewSource(3))
	var others []*Box
	for y := 2; y+3 < d.h; y += 9 {
		for x := 3 + rng.Intn(4); x+10 < d.w; x += 13 + rng.Intn(5) {
			if r := (Rect{x, y, 8 + rng.Intn(3), 3}); !grown(grown(r)).Overlaps(bus.Rect) {
				others = append(others, mustBox(t, d, r.X, r.Y, r.W, r.H, ""))
			}
		}
	}
	for i, b := range others {
		if i%2 == 0 {
			if _, err := d.Connect(bus, b, true); err != nil {
				t.Fatal(err)
			}
		} else if i%7 == 1 {
			d.Connect(b, others[i-1], true)
		}
	}
	return d, bus
}

// hands returns how many hands are working places out ahead for g.
func hands(g *Drag) int {
	g.ahead.mu.Lock()
	defer g.ahead.mu.Unlock()
	return g.ahead.busy
}

// settled waits until nothing is being worked out ahead for g any more.
func settled(t *testing.T, g *Drag) {
	t.Helper()
	a := g.ahead
	if a == nil {
		return
	}
	for late := time.After(time.Minute); ; {
		if hands(g) == 0 {
			return
		}
		select {
		case <-g.Progress():
		case <-late:
			t.Fatal("what is worked out ahead is never done")
		}
	}
}

// A step that was worked out ahead, or is taken from what an earlier step
// to the same place came to, is the step that Move makes when nothing is
// kept: the same drawing, the same way gone, the same to say about it.
// Two drawings that are alike are moved alike, one with the places that
// may come next worked out early, rightly guessed and wrongly, some of
// them waited for and some not, and now and then with the drawing put
// back to where it was a few steps before.
func TestAStepWorkedOutAheadIsTheStepMoveMakes(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	plain, bus := busy(t)
	early, busToo := busy(t)
	g, h := plain.Drag([]Shape{bus}), early.Drag([]Shape{busToo})
	if n := h.following(); n < aheadFrom {
		t.Fatalf("%d lines follow the box: too few for steps to be worked out ahead", n)
	}
	rng := rand.New(rand.NewSource(5))
	steps := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {8, 0}, {-8, 0}, {0, 4}, {0, -4}, {60, 0}, {0, -30}, {2, 0}, {3, 0}, {0, 0}}
	var back, backToo func()
	for i := 0; i < 120; i++ {
		step := steps[rng.Intn(4)]
		if rng.Intn(5) == 0 {
			step = steps[rng.Intn(len(steps)-1)]
		}
		// What is begun early: the step to come among others, or others
		// only, or nothing.
		switch rng.Intn(5) {
		case 0:
			h.Ahead(step, steps[rng.Intn(len(steps))])
		case 1:
			h.Ahead(steps[rng.Intn(len(steps))], step, steps[rng.Intn(4)], steps[rng.Intn(len(steps))])
		case 2:
			h.Ahead(steps[rng.Intn(len(steps))])
		case 3:
			h.Ahead()
		}
		if rng.Intn(3) == 0 {
			settled(t, h)
		}
		switch {
		case back == nil && rng.Intn(6) == 0:
			back, backToo = g.Mark(), h.Mark()
		case back != nil && rng.Intn(3) == 0:
			back()
			backToo()
			back, backToo = nil, nil
		}
		if ready, far := h.Ready(step[0], step[1]), h.Known(step[0], step[1], 3); far > 0 && !ready && max(abs(step[0]), abs(step[1])) == 1 {
			// A place further on that is known already is gone to in
			// one step.
			step = [2]int{far * step[0], far * step[1]}
		}
		mx, my := g.Move(step[0], step[1])
		nx, ny := h.Move(step[0], step[1])
		if mx != nx || my != ny || g.Behind != h.Behind || g.Squeezed != h.Squeezed || g.Tied != h.Tied || g.dx != h.dx || g.dy != h.dy {
			t.Fatalf("step %d by %v: went %d,%d and %d,%d with it worked out ahead; behind %d and %d, squeezed %v and %v", i, step, mx, my, nx, ny, g.Behind, h.Behind, g.Squeezed, h.Squeezed)
		}
		if a, b := string(plain.Encode()), string(early.Encode()); a != b {
			t.Fatalf("step %d by %v: the drawing is\n%s\nand with the step worked out ahead\n%s", i, step, draw(plain), draw(early))
		}
	}
	h.Ahead()
	settled(t, h)
	if a := h.ahead; a.taken < 40 || a.handed < 40 {
		t.Errorf("%d steps were there when they were asked for, and %d places were worked out ahead: the test is not trying much", a.taken, a.handed)
	}
	g.Cancel()
	h.Cancel()
	if a, b := string(plain.Encode()), string(early.Encode()); a != b {
		t.Errorf("put back, the drawing is\n%s\nand with steps worked out ahead\n%s", draw(plain), draw(early))
	}
}

// Where the shapes are is all that a step leaves depends on, which is
// what lets a drag keep what a step came to: a place is the same however
// it was come to, by whatever steps and from whichever side.
func TestAPlaceIsTheSameHoweverItIsComeTo(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	seen := map[[2]int]string{}
	again := 0
	for round := 0; round < 10; round++ {
		d, bus := busy(t)
		g := d.Drag([]Shape{bus})
		for i := 0; i < 40; i++ {
			step := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {3, 0}, {-2, 0}, {0, 2}, {0, -3}, {5, 2}, {-4, -1}}[rng.Intn(10)]
			if mx, my := g.Move(step[0], step[1]); mx == 0 && my == 0 {
				continue
			}
			at, now := [2]int{g.dx, g.dy}, string(d.Encode())
			if was, ok := seen[at]; !ok {
				seen[at] = now
			} else if again++; was != now {
				t.Fatalf("round %d, step %d: %+d,%+d from where it was, the drawing is\n%s\nand it was not when the box was last there", round, i, g.dx, g.dy, draw(d))
			}
		}
	}
	if again < 60 {
		t.Errorf("the box was in a place it had been in %d times: the test is not trying much", again)
	}
}

// A hand works out what is wanted for each processor the machine has,
// and what a step came to is kept whoever worked it out. For a box that
// few lines follow nothing is kept at all, and nothing is once the drag
// has changed the size of a box.
func TestWhatIsWorkedOutAheadAndWhatIsNot(t *testing.T) {
	d, bus := busy(t)
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	g := d.Drag([]Shape{bus})
	if g.Ready(1, 0) || g.Known(1, 0, 4) != 0 || g.Progress() != nil {
		t.Errorf("a step is known that was never made")
	}
	if begun := g.Ahead([2]int{0, 1}, [2]int{0, 2}); !begun || g.Progress() == nil {
		t.Fatalf("two steps to work out: Ahead reports %v", begun)
	}
	if n := hands(g); n > 1 {
		t.Errorf("%d hands at work on one processor", n)
	}
	settled(t, g)
	if !g.Ready(0, 1) || g.Known(0, 1, 4) != 2 || g.ahead.handed != 2 {
		t.Errorf("of two steps down, %d were worked out ahead; the first is known: %v, and the furthest known is %d", g.ahead.handed, g.Ready(0, 1), g.Known(0, 1, 4))
	}
	g.Move(1, 0)
	g.Move(1, 0)
	g.Move(-1, 0)
	if !g.Ready(1, 0) || g.Known(1, 0, 4) != 1 || g.Ready(-1, 0) || g.ahead.taken != 1 {
		t.Errorf("after two steps and one back, %d steps were not worked out again, want 1; the step back to where the box was is known: %v, and so is the step on: %v", g.ahead.taken, g.Ready(1, 0), g.Ready(-1, 0))
	}
	// Off the canvas there is nothing to work out, and the step is known
	// for one that is not made.
	g.Ahead([2]int{0, -d.h})
	settled(t, g)
	if !g.Ready(0, -d.h) || g.Known(0, -d.h, 1) != 0 {
		t.Errorf("a step off the canvas is known: %v, and can be made: %v", g.Ready(0, -d.h), g.Known(0, -d.h, 1) != 0)
	}
	runtime.GOMAXPROCS(4)
	if !g.Ahead([2]int{1, 0}, [2]int{0, 1}, [2]int{-1, 0}, [2]int{0, -1}, [2]int{0, 3}, [2]int{0, 4}) {
		t.Errorf("nothing begun on four processors")
	}
	if n := hands(g); n > 4 {
		t.Errorf("%d hands at work on four processors", n)
	}
	settled(t, g)
	for _, step := range [][2]int{{0, 1}, {-1, 0}, {0, -1}, {0, 3}, {0, 4}} {
		if !g.Ready(step[0], step[1]) {
			t.Errorf("the step by %v was not worked out", step)
		}
	}
	// What is given up is given up at once.
	g.Ahead([2]int{5, 5}, [2]int{6, 5}, [2]int{7, 5}, [2]int{8, 5})
	g.Ahead()
	settled(t, g)
	if n := len(g.ahead.underWay); n != 0 {
		t.Errorf("%d places still being worked out after all were given up", n)
	}
	g.Resize([]*Box{bus}, BottomRight, 1, 0)
	if g.ahead != nil || g.Ready(1, 0) {
		t.Errorf("what the steps came to is kept though the box has another size")
	}
	g.Cancel()
	few := d.Drag([]Shape{d.Boxes()[1]})
	if few.Ahead([2]int{1, 0}) || few.ahead != nil {
		t.Errorf("steps are kept for a box that %d lines follow", few.following())
	}
}
