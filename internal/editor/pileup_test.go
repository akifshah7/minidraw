package editor_test

import (
	"fmt"
	"math/rand"
	"runtime"
	"strings"
	"testing"
	"time"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
)

// together gives the editor the keys of a script as they come in when it
// is behind: all of them at once, with one look at the screen after the
// last.
func (s *session) together(script string) *session {
	s.t.Helper()
	steps, err := input.ParseScript(script)
	if err != nil {
		s.t.Fatal(err)
	}
	var all []byte
	for _, st := range steps {
		all = append(all, input.Encode(st.Key)...)
	}
	s.Input(all)
	if s.InputPending() {
		s.InputIdle()
	}
	if err := s.Paint(); err != nil {
		s.t.Fatal(err)
	}
	s.check("after keys that came together")
	return s
}

// sameAs checks that two editors show the same and hold the same drawing.
func (s *session) sameAs(other *session, when string) {
	s.t.Helper()
	if a, b := s.Screen(), other.Screen(); a != b {
		s.t.Fatalf("%s: the screen is\n%s\nand, with the keys one by one,\n%s", when, a, b)
	}
	if a, b := string(s.Editor.Doc().Encode()), string(other.Editor.Doc().Encode()); a != b {
		s.t.Fatalf("%s: the drawing is\n%s\nand, with the keys one by one,\n%s", when, a, b)
	}
}

// Arrow keys that have piled up while a selection is being moved are
// taken as one step, and where nothing is in the way that step ends where
// the keys would have ended one by one. Anywhere else each key is a key.
func TestArrowKeysThatPileUpAreOneStep(t *testing.T) {
	piled, single := start(t, 80, 14).play(overlapping), start(t, 80, 14).play(overlapping)
	// Not while the cursor is moved.
	piled.together("<Right*5><Down*3><Left>")
	single.play("<Right*5><Down*3><Left>")
	piled.sameAs(single, "the cursor moved")

	piled.click(3, 1).play("m")
	single.click(3, 1).play("m")
	for _, keys := range []string{
		"<Right*5>", "<Down*2>", "<Left*3><Up><Right*2>", "<S-Right*2>", "<Right><S-Right><Right>",
	} {
		piled.together(keys)
		single.play(keys)
		piled.sameAs(single, keys)
	}
	// Forty presses are one step of forty, which goes as far as it can
	// that way, to the edge of the canvas, as a jump does. The box is
	// where forty steps leave it. Only the last of those was refused and
	// said so, where the one long step was not.
	for _, keys := range []string{"<Up*40>", "<Left*90>"} {
		piled.together(keys)
		single.play(keys)
		if a, b := string(piled.Editor.Doc().Encode()), string(single.Editor.Doc().Encode()); a != b || piled.Editor.Cursor() != single.Editor.Cursor() {
			t.Fatalf("%s: the drawing is\n%s\nand, with the keys one by one,\n%s", keys, piled.Screen(), single.Screen())
		}
		if strings.Contains(piled.Screen(), "No room") || !strings.Contains(single.Screen(), "No room") {
			t.Errorf("%s: the status line says\n%s\nand, with the keys one by one,\n%s", keys, statusOf(piled), statusOf(single))
		}
		// At the edge, the step goes nowhere, and says so.
		piled.together(keys)
		single.play(keys)
		piled.sameAs(single, keys+" again")
	}
	piled.together("<Right*4><Enter>").wantMode(editor.Normal)
	single.play("<Right*4><Enter>")
	piled.sameAs(single, "the box put down")
}

// statusOf returns the status line of the screen.
func statusOf(s *session) string {
	rows := strings.Split(strings.TrimRight(s.Screen(), "\n"), "\n")
	return rows[len(rows)-1]
}

// Of the cells that the mouse is dragged through while the editor is
// behind, the last is the one that counts: the drag ends as it does when
// every one of them is looked at, for a shape that is moved and for a
// corner that is pulled, on the grid and off it.
func TestDragsThatPileUpEndWhereTheMouseIs(t *testing.T) {
	rng := rand.New(rand.NewSource(17))
	moved := 0
	for round := 0; round < 20; round++ {
		piled, single := start(t, 60, 16).play(overlapping), start(t, 60, 16).play(overlapping)
		if round%4 == 3 {
			piled.play("#g")
			single.play("#g")
		}
		for i := 0; i < 4; i++ {
			x, y := rng.Intn(30), rng.Intn(10)
			piled.click(x, y)
			single.click(x, y)
			var drag strings.Builder
			fmt.Fprintf(&drag, "<Press %d,%d>", x, y)
			for n := 1 + rng.Intn(8); n > 0; n-- {
				x, y = min(max(x+rng.Intn(7)-3, 0), 59), min(max(y+rng.Intn(5)-2, 0), 14)
				fmt.Fprintf(&drag, "<Drag %d,%d>", x, y)
			}
			if rng.Intn(5) > 0 {
				fmt.Fprintf(&drag, "<Release %d,%d>", x, y)
			} else {
				drag.WriteString("<Esc>")
			}
			before := string(single.Editor.Doc().Encode())
			piled.together(drag.String())
			single.play(drag.String())
			piled.sameAs(single, fmt.Sprintf("round %d, %s", round, drag.String()))
			if string(single.Editor.Doc().Encode()) != before {
				moved++
			}
		}
	}
	// Out and back before the drag has begun to be looked at: it is a
	// drag all the same, and not a click.
	piled, single := start(t, 60, 16).play(overlapping), start(t, 60, 16).play(overlapping)
	for _, keys := range []string{
		"<Press 3,1><Drag 6,2><Drag 3,1><Release 3,1>",
		"<Press 20,3><Drag 21,3><Drag 20,3><Drag 20,3><Release 20,3>",
		"u", "u",
	} {
		piled.together(keys)
		single.play(keys)
		piled.sameAs(single, keys)
	}
	if moved < 12 {
		t.Errorf("only %d drags changed the drawing: the test is not trying much", moved)
	}
}

// hub returns a drawing of a box with a line to each of a dozen others,
// and that box.
func hub(t *testing.T) (*diagram.Document, *diagram.Box) {
	t.Helper()
	d := diagram.New(100, 36)
	bus, err := d.AddBox(diagram.Rect{X: 42, Y: 16, W: 14, H: 3})
	if err != nil {
		t.Fatal(err)
	}
	bus.Label = "bus"
	for i := 0; i < 12; i++ {
		b, err := d.AddBox(diagram.Rect{X: 3 + 16*(i%6), Y: 3 + 24*(i/6), W: 10, H: 3})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Connect(bus, b, true); err != nil {
			t.Fatal(err)
		}
	}
	return d, bus
}

// A box with many lines on it is moved by the arrow keys as any box is:
// the steps that are worked out before their keys come leave the drawing
// and the screen as they are with one processor to work them out on, and
// with four.
func TestMovingABoxWithManyLinesIsTheSameWorkedOutAhead(t *testing.T) {
	keys := []string{"m", "<Right>", "<Right>", "<Right>", "<Down>", "<Down>", "<Left>", "<Up>", "<S-Left>", "<Left>", "<Left>", "<Up>", "<Up>", "<Up>", "<Up>", "<Right>", "<Enter>", "<Right>", "m", "<Down>", "<Down>", "<Esc>"}
	run := func(procs int) (screens []string) {
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(procs))
		d, bus := hub(t)
		s := startOn(t, d, 104, 38).click(bus.Rect.X+1, bus.Rect.Y)
		for _, k := range keys {
			s.play(k)
			screens = append(screens, s.Screen()+string(d.Encode()))
		}
		return screens
	}
	one, four := run(1), run(4)
	for i := range keys {
		if one[i] != four[i] {
			t.Fatalf("after key %d, %s, on one processor:\n%s\non four:\n%s", i, keys[i], one[i], four[i])
		}
	}
}

// A key that is held down on a box with many lines comes faster than the
// steps can be worked out. The editor is then behind: it shows the box
// where it could take it at once, and takes it on as the places are
// worked out, without being asked again. It ends where the keys would
// have ended one by one, with the same drawing, and a key of another
// kind waits for that.
func TestAKeyHeldDownIsCaughtUpWith(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	d, bus := hub(t)
	e, busToo := hub(t)
	held := startOn(t, d, 104, 38).click(bus.Rect.X+1, bus.Rect.Y).play("m")
	single := startOn(t, e, 104, 38).click(busToo.Rect.X+1, busToo.Rect.Y).play("m")
	// send gives the editor keys as a keyboard does, with nothing waited
	// for, and catchUp is what the program does about an editor that is
	// behind.
	send := func(script string) {
		t.Helper()
		steps, err := input.ParseScript(script)
		if err != nil {
			t.Fatal(err)
		}
		var all []byte
		for _, st := range steps {
			all = append(all, input.Encode(st.Key)...)
		}
		held.Session.Input(all)
	}
	catchUp := func() {
		t.Helper()
		for late := time.After(time.Minute); held.Editor.Behind(); {
			select {
			case <-held.Session.Progress():
				held.Session.CatchUp()
				if err := held.Session.Paint(); err != nil {
					t.Fatal(err)
				}
				held.check("while catching up")
			case <-late:
				t.Fatal("the editor is behind and hears of nothing that it could catch up with")
			}
		}
	}
	behind := 0
	for _, keys := range []string{"<Right*20>", "<Left*26>", "<Down*7>", "<Right*3>", "<Up*30>", "<Down*3>"} {
		send(keys)
		if held.Editor.Behind() {
			behind++
			if held.Session.Progress() == nil {
				t.Fatalf("%s: the editor is behind and has no way to hear when to catch up", keys)
			}
		}
		catchUp()
		if err := held.Paint(); err != nil {
			t.Fatal(err)
		}
		single.play(keys)
		if a, b := string(d.Encode()), string(e.Encode()); a != b || held.Editor.Cursor() != single.Editor.Cursor() {
			t.Fatalf("%s: the screen is\n%s\nand, with the keys one by one,\n%s", keys, held.Screen(), single.Screen())
		}
	}
	if behind < 3 {
		t.Errorf("the editor was behind after %d of the keys held down: the test is not trying much", behind)
	}
	// A key of another kind comes after the presses that are owed.
	send("<Right*9><Down*2><Left*4><Enter>")
	if held.Editor.Behind() || held.Editor.Mode() != editor.Normal {
		t.Fatalf("after Enter the editor is behind: %v, in mode %v", held.Editor.Behind(), held.Editor.Mode())
	}
	if err := held.Paint(); err != nil {
		t.Fatal(err)
	}
	single.play("<Right*9><Down*2><Left*4><Enter>")
	held.sameAs(single, "the box put down")
	held.play("u")
	single.play("u")
	held.sameAs(single, "the move undone")
}

// A step that was worked out before its key came is taken when the key
// comes, and one that was not is taken when it has been worked out. Either
// way the editor ends up the same, to the last cell of the screen: the
// view follows the box as it does a box that is moved at once.
func TestTheViewFollowsAStepWhenItIsTaken(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	d, bus := hub(t)
	e, busToo := hub(t)
	// A screen that shows a part of the drawing, so that the box takes
	// the view along.
	ahead := startOn(t, d, 44, 14)
	asked := startOn(t, e, 44, 14)
	for _, s := range []*session{ahead, asked} {
		s.play(fmt.Sprintf("<Right*%d><Down*%d>sm", bus.Rect.X+1, bus.Rect.Y))
	}
	_ = busToo
	steps, err := input.ParseScript("<Right*14><Down*9><Left*5><Up*12><Left*22><Down*4><Right*3>")
	if err != nil {
		t.Fatal(err)
	}
	known, unknown := 0, 0
	for i, st := range steps {
		// In one editor the key waits until its step is known.
		for late := time.Now().Add(time.Minute); !ahead.Editor.StepKnown(st.Key); time.Sleep(time.Millisecond) {
			if time.Now().After(late) {
				t.Fatalf("key %d: its step is never worked out ahead", i)
			}
		}
		known++
		if !asked.Editor.StepKnown(st.Key) {
			unknown++
		}
		for _, s := range []*session{ahead, asked} {
			if err := s.Step(st); err != nil {
				t.Fatal(err)
			}
			s.check(fmt.Sprintf("after key %d", i))
		}
		ahead.sameAs(asked, fmt.Sprintf("key %d, with its step worked out ahead and without", i))
		if a, b := ahead.Editor.View(), asked.Editor.View(); a != b {
			t.Fatalf("key %d: the view is at %v with the step worked out ahead and at %v without", i, a, b)
		}
	}
	if unknown < 10 {
		t.Errorf("%d of %d keys came before their steps were known: the test is not trying much", unknown, known)
	}
}
