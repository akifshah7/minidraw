package editor_test

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/seeds"
)

// yard is the scene with one more box to the right of it and a connector
// from db to that box, which the tests leave out of their groups to see
// what becomes of a line to the outside:
//
//	┌─────────┐       ┌─────────┐
//	│         │       │         │             ┌───────┐
//	│   api   ├───────┤   db    ├─────────────┤  out  │
//	│         │       │         │             └───────┘
//	└─────────┘       └─────────┘
//
//	  notes
//
// The shapes are, in drawing order and by number: the api box (1), the
// line from api to db (2), the db box (3), the text (4), the out box (5)
// and the line from db to out (6). The cursor is left at 44,3.
func startYard(t *testing.T, files *shelf) (s *session, shapes []diagram.Shape) {
	t.Helper()
	if files == nil {
		files = newShelf()
	}
	s = startOnShelf(t, files, 80, 20).play(scene)
	s.goTo(44, 2).play("b<Right*8><Down*2><Enter>out<Esc>")
	s.goTo(30, 3).play("l<Right*14><Enter>").wantStatus(" NORMAL  44,3 │ Attached to box \"db\" and box \"out\"")
	shapes = s.Editor.Doc().Shapes()
	if len(shapes) != 6 {
		t.Fatalf("the yard has %d shapes, want 6", len(shapes))
	}
	return s, shapes
}

// groups returns the lines of the drawing's file that are groups.
func (s *session) groups() string {
	var out []string
	for _, line := range strings.Split(string(s.Editor.Doc().Encode()), "\n") {
		if strings.HasPrefix(line, "group ") {
			out = append(out, line)
		}
	}
	return strings.Join(out, "; ")
}

func (s *session) wantGroups(want string) {
	s.t.Helper()
	if got := s.groups(); got != want {
		s.t.Errorf("the groups are %q, want %q", got, want)
	}
}

// Shapes that are grouped are picked as one, by s on any of them, by a,
// and by an area, which takes all of a group or none of it.
func TestGroupIsPickedAsOne(t *testing.T) {
	s, sh := startYard(t, nil)
	api, line, db, notes := sh[0], sh[1], sh[2], sh[3]
	steps, _ := s.Editor.History()

	// g needs two things to group.
	s.play("g").wantStatus(" NORMAL ", "Nothing selected: select the shapes to group with s and a, or with v")
	s.goTo(2, 1).play("sg").wantStatus(" ", "A group needs two or more shapes: a adds the shape under the cursor")
	s.play("G").wantStatus(" NORMAL ", "No group here to ungroup: g groups what is selected")
	s.wantHistory(steps, 0)
	s.wantGroups("")

	s.goTo(20, 1).play("a").goTo(16, 3).play("ag")
	s.wantStatus(" NORMAL  16,3  3 selected │ Grouped 3 shapes: s picks them as one, G ungroups")
	s.wantGroups("group 7 of 1 2 3")
	s.wantSelected(api, line, db)
	s.wantHistory(steps+1, 0)
	// Grouping changes nothing that shows.
	s.play("<Esc>").wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │             ┌───────┐
  │   api   ├───────┤   db    ├─────────────┤  out  │
  │         │       │         │             └───────┘
  └─────────┘       └─────────┘

    notes`)

	// s on any of the three picks all three.
	for _, at := range [][2]int{{16, 3}, {2, 1}, {25, 3}, {30, 5}} {
		s.play("<Esc>").goTo(at[0], at[1]).play("s")
		s.wantSelected(api, line, db)
		s.wantStatus(" NORMAL ", "3 selected │ Group of 3 shapes: G ungroups it")
	}
	s.wantCanvas(`

  ┌────◆────┐       ┌────◆────┐
  │         │       │         │             ┌───────┐
  ◆   api   ◆───◆───◆   db    ◆─────────────┤  out  │
  │         │       │         │             └───────┘
  └────◆────┘       └────◆────┘

    notes`)
	// A group by itself is one thing and is not grouped again.
	s.play("g").wantStatus(" ", "That is one group already: a adds more to group it with, G ungroups it")
	s.wantGroups("group 7 of 1 2 3")

	// a adds a group whole and takes it out whole.
	s.play("<Esc>").goTo(4, 7).play("s").goTo(7, 5).play("a")
	s.wantSelected(api, line, db, notes)
	s.play("a").wantSelected(notes)

	// An area that holds part of a group takes none of it, and says why
	// if that leaves it with nothing.
	s.play("<Esc>").goTo(0, 0).play("v").goTo(18, 9)
	s.wantCanvas(`
···················
· ┌─────────┐     · ┌─────────┐
· │         │     · │         │             ┌───────┐
· │   api   ├───────┤   db    ├─────────────┤  out  │
· │         │     · │         │             └───────┘
· └─────────┘     · └─────────┘
·                 ·
·  ◆notes◆        ·
·                 ·
···················`)
	s.play("<Enter>").wantSelected(notes)
	s.play("<Esc>").goTo(0, 0).play("v").goTo(18, 6).play("<Enter>")
	s.wantMode(editor.MarkArea)
	s.wantStatus(" AREA  18,6  19x7 │ Only locked shapes or parts of groups lie inside this area")
	// One that holds all of it takes it.
	s.goTo(31, 6).play("<Enter>").wantSelected(api, line, db)

	// Where a group and another shape are under the cursor, s goes from
	// the one to the other, and the group counts once.
	s.play("<Esc>").goTo(4, 2).play("tx<Esc>")
	x := s.Editor.Doc().Shapes()[6]
	s.goTo(4, 2).play("s").wantSelected(x)
	s.wantStatus(" NORMAL ", `Text "x": 1 of 2 here, s again for the next`)
	s.play("s").wantSelected(api, line, db)
	s.wantStatus(" NORMAL ", "Group of 3 shapes: 2 of 2 here, s again for the next")
	s.play("s").wantSelected(x)

	// The commands that take the shape under the cursor take its group.
	s.play("<Esc>").goTo(25, 2).play("c").wantSelected(api, line, db)
	s.wantStatus(" NORMAL ", "Copied 3 shapes: p pastes at the cursor")
}

// A group is moved, deleted, copied, duplicated and styled as one, and a
// line from one of its boxes to a box outside it stays attached.
func TestGroupIsChangedAsOne(t *testing.T) {
	s, sh := startYard(t, nil)
	api, line, db, out, toOut := sh[0], sh[1], sh[2], sh[4], sh[5].(*diagram.Line)
	s.goTo(2, 1).play("s").goTo(20, 1).play("a").goTo(16, 3).play("ag<Esc>")
	whole := s.drawing()

	// Moved by one of its shapes, all of it goes, and the line to the box
	// outside follows.
	s.goTo(16, 3).play("m<Down*3><Right*2><Enter>")
	s.wantSelected(api, line, db)
	s.wantCanvas(`


                                            ┌───────┐
                                      ┌─────┤  out  │
    ┌────◆────┐       ┌────◆────┐     │     └───────┘
    │         │       │         │     │
    ◆   api   ◆───◆───◆   db    ◆─────┘
    notes     │       │         │
    └────◆────┘       └────◆────┘`)
	if toOut.Ends[0].Attach.Box != db.ID() || toOut.Ends[1].Attach.Box != out.ID() {
		t.Errorf("the line to the box outside is attached to %d and %d", toOut.Ends[0].Attach.Box, toOut.Ends[1].Attach.Box)
	}
	s.play("u").wantStatus(" NORMAL ", "Undid move: U redoes it")
	if got := s.drawing(); got != whole {
		t.Errorf("after undoing the move the drawing is:\n%s\nwant:\n%s", got, whole)
	}

	// Border styles and arrow heads go to every box and line of it.
	s.play("<Esc>").goTo(25, 3).play("2<gt>").wantSelected(api, line, db)
	s.play("<Esc>").wantCanvas(`

  ╔═════════╗       ╔═════════╗
  ║         ║       ║         ║             ┌───────┐
  ║   api   ╟──────►║   db    ╟─────────────┤  out  │
  ║         ║       ║         ║             └───────┘
  ╚═════════╝       ╚═════════╝

    notes`)
	s.play("uu")

	// Copied and pasted, the copies are a group of their own, with the
	// line between them attached to them.
	s.goTo(2, 1).play("c").goTo(2, 10).play("p")
	s.wantStatus(" NORMAL  2,10  3 selected │ ")
	s.wantGroups("group 7 of 1 2 3; group 11 of 8 9 10")
	copies := s.Editor.Selected()
	if l := copies[1].(*diagram.Line); l.Ends[0].Attach.Box != copies[0].ID() || l.Ends[1].Attach.Box != copies[2].ID() {
		t.Errorf("the copy of the line is attached to %d and %d, want the copies of the boxes", l.Ends[0].Attach.Box, l.Ends[1].Attach.Box)
	}
	s.play("<Esc>").goTo(25, 12).play("s").wantSelected(copies...)
	// Duplicated, another.
	s.play("+").wantGroups("group 7 of 1 2 3; group 11 of 8 9 10; group 15 of 12 13 14")
	s.wantStatus(" NORMAL  27,13  3 selected │ ")
	s.play("uu").wantGroups("group 7 of 1 2 3")

	// Deleted, all of it goes, and the line to the box outside is left
	// with a free end. Undo brings the group back as it was.
	s.play("<Esc>").goTo(30, 5).play("sd")
	s.wantStatus(" NORMAL  30,5 │ Deleted 3 shapes: u undoes it")
	s.wantShapes(3)
	s.wantGroups("")
	if toOut.Ends[0].Attach.Box != 0 {
		t.Errorf("the line to the box outside is still attached to %d", toOut.Ends[0].Attach.Box)
	}
	s.play("u").wantGroups("group 7 of 1 2 3")
	if got := s.drawing(); got != whole {
		t.Errorf("after undoing the delete the drawing is:\n%s\nwant:\n%s", got, whole)
	}
	if got := ids(s.Editor.Selected()); got != "shapes #1 #2 #3" {
		t.Errorf("after undoing the delete, selected: %s, want the group again", got)
	}
	// Cut and pasted somewhere else, it is a group there.
	s.play("x").wantStatus(" NORMAL ", "Cut 3 shapes: p pastes at the cursor")
	s.goTo(40, 10).play("p")
	s.wantGroups("group 11 of 8 9 10")
	s.wantShapes(6)
}

// Resizing a group changes the size of the area it takes up, and
// everything in it keeps its place in that area in proportion.
func TestGroupIsResizedAsOne(t *testing.T) {
	s, sh := startYard(t, nil)
	api, line, db, notes, toOut := sh[0], sh[1], sh[2], sh[3], sh[5].(*diagram.Line)
	s.goTo(2, 1).play("s").goTo(20, 1).play("a").goTo(16, 3).play("a").goTo(4, 7).play("ag<Esc>")
	whole := s.drawing()

	// r takes the corner of the area nearest the cursor, and shows the
	// area and its size.
	s.goTo(25, 5).play("s").goTo(27, 6).play("r")
	s.wantMode(editor.Resize)
	s.wantStatus(" RESIZE  30,7  29x7 │ Enter done  Esc put back  Tab next corner")
	s.wantCanvas(`

  ┌────◆────┐·······┌────◆────┐
  │         │       │         │             ┌───────┐
  ◆   api   ◆───◆───◆   db    ◆─────────────┤  out  │
  │         │       │         │             └───────┘
  └────◆────┘       └────◆────┘
  ·                           ·
  ·◆notes◆·····················`)
	s.play("<Right*8><Down*3>")
	s.wantStatus(" RESIZE  38,10  37x10 │ ")
	s.wantCanvas(`

  ┌─────◆──────┐·········┌─────◆──────┐
  │            │         │            │     ┌───────┐
  │            │         │            │  ┌──┤  out  │
  ◆    api     ◆────◆────◆     db     ◆──┘  └───────┘
  │            │         │            │
  │            │         │            │
  └─────◆──────┘         └─────◆──────┘
  ·                                   ·
  ·                                   ·
  ··◆notes◆····························`)
	// Tab goes to the next corner, clockwise.
	s.play("<Tab>").wantStatus(" RESIZE  2,10  37x10 │ ")
	s.play("<Right*15><Tab><Down*2>").wantStatus(" RESIZE  17,3  22x8 │ ")
	// As small as it gets, and no smaller.
	s.play("<Tab><Tab><Tab><Up*9><Left*30>")
	s.wantStatus(" RESIZE ", "No room: this is as small or as far as the shapes go")
	for _, shape := range s.Editor.Doc().Shapes() {
		if why := malformed(shape); why != "" {
			t.Errorf("as small as it gets, shape %#v %s", shape, why)
		}
		if l, ok := shape.(*diagram.Line); ok {
			if why := misattached(s.Editor.Doc(), l); why != "" {
				t.Errorf("as small as it gets, line %v %s", l.Points, why)
			}
		}
	}
	// Esc puts everything back.
	s.play("<Esc>").wantMode(editor.Normal)
	if got := s.drawing(); got != whole {
		t.Errorf("after Esc the drawing is:\n%s\nwant:\n%s", got, whole)
	}

	// Finished with Enter it is one step for undo.
	steps, _ := s.Editor.History()
	s.goTo(25, 5).play("s").goTo(27, 6).play("r<Left*9><Up><Enter>")
	s.wantSelected(api, line, db, notes)
	s.play("<Esc>").wantCanvas(`

  ┌──────┐    ┌──────┐
  │ api  │    │  db  │                      ┌───────┐
  │      ├────┤      ├──────────────────────┤  out  │
  └──────┘    └──────┘                      └───────┘

   notes`)
	s.wantHistory(steps+1, 0)
	if toOut.Ends[0].Attach.Box != db.ID() {
		t.Errorf("the line to the box outside came off db: %+v", toOut.Ends)
	}
	s.play("u").wantStatus(" NORMAL ", "Undid resize: U redoes it")
	if got := s.drawing(); got != whole {
		t.Errorf("after undo the drawing is:\n%s\nwant:\n%s", got, whole)
	}

	// Boxes that are selected together but are in no group still change
	// each by the same amount, as they always did.
	s.play("<Esc>").goTo(25, 5).play("sG<Esc>").goTo(12, 5).play("s").goTo(30, 5).play("ar<Right*2><Enter><Esc>")
	s.wantCanvas(`

  ┌───────────┐     ┌───────────┐
  │           │     │           │           ┌───────┐
  │    api    ├─────┤    db     ├───────────┤  out  │
  │           │     │           │           └───────┘
  └───────────┘     └───────────┘

    notes`)
}

// Groups go inside groups, and G takes away one level at a time, from the
// outside in.
func TestGroupsInsideGroups(t *testing.T) {
	s, sh := startYard(t, nil)
	api, line, db, notes, out, toOut := sh[0], sh[1], sh[2], sh[3], sh[4], sh[5]
	steps, _ := s.Editor.History()

	s.goTo(2, 1).play("s").goTo(20, 1).play("a").goTo(16, 3).play("ag")
	// The group and a shape make a group, with the first one inside it.
	s.goTo(4, 7).play("ag").wantStatus(" NORMAL  4,7  4 selected │ Grouped 4 shapes: s picks them as one, G ungroups")
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7")
	// And that one with two more shapes, picked up by an area.
	s.play("<Esc>").goTo(0, 0).play("v").goTo(54, 8).play("<Enter>g")
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7; group 9 of 5 6 8")
	s.wantHistory(steps+3, 0)
	all := []diagram.Shape{api, line, db, notes, out, toOut}
	for _, at := range [][2]int{{2, 1}, {4, 7}, {40, 3}} {
		s.play("<Esc>").goTo(at[0], at[1]).play("s").wantSelected(all...)
	}
	s.wantStatus(" NORMAL  40,3  6 selected │ Group of 6 shapes: G ungroups it")

	// One level: the two shapes and the group that the outermost group
	// was made of are on their own, and all of it is still selected.
	s.play("G").wantStatus(" NORMAL  40,3  6 selected │ Ungrouped: 2 shapes and 1 group, each on its own now")
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7")
	s.wantSelected(all...)
	s.play("<Esc>s").wantSelected(toOut)
	s.goTo(46, 2).play("s").wantSelected(out)
	s.goTo(4, 7).play("s").wantSelected(api, line, db, notes)
	// The next level.
	s.play("G").wantStatus(" NORMAL  4,7  4 selected │ Ungrouped: 1 shape and 1 group, each on its own now")
	s.wantGroups("group 7 of 1 2 3")
	s.play("<Esc>s").wantSelected(notes)
	s.goTo(2, 1).play("s").wantSelected(api, line, db)
	// And the last.
	s.play("G").wantStatus(" NORMAL  2,1  3 selected │ Ungrouped: 3 shapes, each on its own now")
	s.wantGroups("")
	s.play("<Esc>s").wantSelected(api)
	s.play("G").wantStatus(" NORMAL ", "No group here to ungroup: g groups what is selected")
	s.wantHistory(steps+6, 0)

	// With all of it selected, G takes a level off every group at once.
	s.play("uuu").wantGroups("group 7 of 1 2 3; group 8 of 4 7; group 9 of 5 6 8")
	s.play("G<Esc>").goTo(46, 2).play("s").goTo(40, 3).play("a").play("g").wantGroups("group 7 of 1 2 3; group 8 of 4 7; group 10 of 5 6")
	s.goTo(4, 7).play("aG").wantStatus(" NORMAL  4,7  6 selected │ Ungrouped: 3 shapes and 1 group, each on its own now")
	s.wantGroups("group 7 of 1 2 3")

	// Undo puts the groups back a step at a time, and redo takes them
	// apart again.
	s.play("u").wantStatus(" NORMAL ", "Undid ungroup: U redoes it")
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7; group 10 of 5 6")
	s.play("u").wantStatus(" NORMAL ", "Undid group: U redoes it")
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7")
	s.play("UU").wantGroups("group 7 of 1 2 3")
}

// A locked shape is not picked by anything, so it is not moved, changed,
// copied or deleted, until K with the cursor on it unlocks it.
func TestLockedShapesAreLeftAlone(t *testing.T) {
	s, sh := startYard(t, nil)
	api, line, db, notes, out, toOut := sh[0], sh[1], sh[2], sh[3], sh[4], sh[5]
	steps, _ := s.Editor.History()

	s.goTo(20, 1).play("sk")
	s.wantStatus(" NORMAL  20,1 │ Locked box \"db\": K with the cursor on it unlocks it")
	s.wantSelected()
	s.wantHistory(steps+1, 0)
	if !db.Locked() || api.Locked() {
		t.Fatalf("db is locked: %v, api: %v", db.Locked(), api.Locked())
	}
	locked := s.drawing()
	// Locking shows nowhere on the canvas.
	s.wantCanvas(`

  ┌─────────┐       ┌─────────┐
  │         │       │         │             ┌───────┐
  │   api   ├───────┤   db    ├─────────────┤  out  │
  │         │       │         │             └───────┘
  └─────────┘       └─────────┘

    notes`)

	// Nothing picks it, and each key says why.
	for _, key := range []string{"s", "a", "m", "r", "c", "+", "2", "k", "G", "e", "<Enter>"} {
		s.play("<Esc>").goTo(25, 3).play(key)
		s.wantMode(editor.Normal)
		s.wantSelected()
		s.wantStatus(" NORMAL  25,3 │ Box \"db\" is locked: K unlocks it")
	}
	// d and x only ever take what is selected.
	s.play("d").wantStatus(" NORMAL ", "Nothing selected")
	s.play("x").wantStatus(" NORMAL ", "Nothing selected")
	if got := s.drawing(); got != locked {
		t.Fatalf("the drawing is:\n%s\nwant:\n%s", got, locked)
	}
	s.wantHistory(steps+1, 0)

	// On its border, where a line joins it, s takes the line: what is
	// locked is passed over.
	s.goTo(30, 3).play("s").wantSelected(toOut)
	s.wantStatus(" NORMAL  30,3  1 selected │ m move")
	// An area takes everything but it.
	s.play("<Esc>").goTo(0, 0).play("v").goTo(54, 8).play("<Enter>").wantSelected(api, line, notes, out, toOut)

	// The lines on it still follow the other boxes, and it stays.
	s.play("<Esc>").goTo(2, 1).play("sm<Down*4><Enter><Esc>")
	s.goTo(44, 2).play("sm<Down*6><Enter><Esc>")
	s.wantCanvas(`

                    ┌─────────┐
                    │         │
                ┌───┤   db    ├──────┐
                │   │         │      │
  ┌─────────┐   │   └─────────┘      │
  │         │   │                    │
  │ notes   ├───┘                    │
  │         │                        │      ┌───────┐
  └─────────┘                        └──────┤  out  │
                                            └───────┘`)
	if got := db.(*diagram.Box).Rect; got != (diagram.Rect{X: 20, Y: 1, W: 11, H: 5}) {
		t.Errorf("the locked box is at %+v", got)
	}
	s.play("uu")

	// K unlocks what is locked under the cursor, and selects it.
	s.goTo(2, 1).play("K").wantStatus(" NORMAL ", "Nothing locked here: put the cursor on the locked shape")
	s.goTo(25, 3).play("K").wantStatus(" NORMAL  25,3  1 selected │ Unlocked box \"db\"")
	s.wantSelected(db)
	s.wantHistory(steps+2, 0)
	s.play("K").wantStatus(" NORMAL ", "Nothing is locked: k locks what is selected")
	s.play("m<Down><Enter>").wantHistory(steps+3, 0)
	s.play("u")

	// A group is locked and unlocked as one.
	s.goTo(2, 1).play("a").goTo(16, 3).play("agk")
	s.wantStatus(" NORMAL  16,3 │ Locked 3 shapes: K with the cursor on it unlocks it")
	s.goTo(2, 1).play("s").wantStatus(" NORMAL  2,1 │ Box \"api\" is in a group that is locked: K unlocks it")
	s.goTo(16, 3).play("m").wantStatus(" NORMAL  16,3 │ Line is in a group that is locked: K unlocks it")
	// With nothing selected k takes the shape under the cursor.
	s.goTo(4, 7).play("k").wantStatus(" NORMAL  4,7 │ Locked text \"notes\": K with the cursor on it unlocks it")
	s.goTo(60, 10).play("K").wantStatus(" NORMAL ", "Nothing locked here: put the cursor on one of the 4 locked shapes")
	s.goTo(0, 0).play("v").goTo(40, 8).play("<Enter>")
	s.wantStatus(" AREA  40,8  41x9 │ Only locked shapes or parts of groups lie inside this area")
	s.play("<Esc>").goTo(25, 3).play("K").wantStatus(" NORMAL  25,3  3 selected │ Unlocked 3 shapes")
	s.wantSelected(api, line, db)
	if !notes.Locked() {
		t.Error("unlocking the group unlocked the text as well")
	}

	// Locking and unlocking are steps for undo like any other.
	s.play("u").wantStatus(" NORMAL ", "Undid unlock: U redoes it")
	s.goTo(2, 1).play("s").wantSelected()
	s.play("u").wantStatus(" NORMAL ", "Undid lock: U redoes it")
	s.play("u").wantStatus(" NORMAL ", "Undid lock: U redoes it")
	s.play("<Esc>").goTo(2, 1).play("s").wantSelected(api, line, db)
	s.play("UU").goTo(2, 1).play("<Esc>s").wantSelected()
}

// Groups and locks are in the file, and a drawing that is opened has them.
func TestGroupsAndLocksAreSavedAndOpened(t *testing.T) {
	files := newShelf()
	s, _ := startYard(t, files)
	s.goTo(2, 1).play("s").goTo(20, 1).play("a").goTo(16, 3).play("ag")
	s.goTo(4, 7).play("ag<Esc>")
	s.goTo(44, 2).play("k").goTo(40, 3).play("k")
	s.play("wyard.mdr<Enter>").wantStatus(" NORMAL ", "Saved yard.mdr: 6 shapes")
	const want = `minidraw 2
canvas 400x200

box 1 at 2,1 size 11x5 label "api"
line 2 from 12,3 on box 1 to 20,3 on box 3
box 3 at 20,1 size 11x5 label "db"
text 4 at 4,7 "notes"
box 5 at 44,2 size 9x3 label "out" locked
line 6 from 30,3 on box 3 to 44,3 on box 5 locked
group 7 of 1 2 3
group 8 of 4 7
end
`
	if got := files.files["yard.mdr"]; got != want {
		t.Fatalf("the file holds:\n%s\nwant:\n%s", got, want)
	}
	drawing := s.drawing()

	o := startOnShelf(t, files, 80, 20).play("oyard.mdr<Enter>")
	if got := o.drawing(); got != drawing {
		t.Fatalf("opened, the drawing is:\n%s\nwant:\n%s", got, drawing)
	}
	sh := o.Editor.Doc().Shapes()
	o.goTo(25, 3).play("s").wantSelected(sh[0], sh[1], sh[2], sh[3])
	o.wantStatus(" NORMAL  25,3  4 selected  yard.mdr │ Group of 4 shapes: G ungroups it")
	o.play("<Esc>").goTo(46, 3).play("s").wantStatus(" NORMAL ", `Box "out" is locked: K unlocks it`)
	o.wantFile("yard.mdr", false)
	// Saved again as it is, the file is the same.
	o.play("w")
	if got := files.files["yard.mdr"]; got != want {
		t.Errorf("saved again, the file holds:\n%s\nwant:\n%s", got, want)
	}
	// Each is a change to save, and taking it back leaves none.
	o.goTo(46, 3).play("K").wantFile("yard.mdr", true)
	o.play("u").wantFile("yard.mdr", false)
	o.goTo(25, 3).play("sG").wantFile("yard.mdr", true)
	o.play("G")
	o.goTo(40, 3).play("K").goTo(46, 3).play("K")
	// With no group and no lock left it is a file of the first format
	// again, which an older minidraw reads.
	o.play("w")
	if got := files.files["yard.mdr"]; !strings.HasPrefix(got, "minidraw 1\n") || strings.Contains(got, "group") || strings.Contains(got, "locked") {
		t.Errorf("without groups and locks the file holds:\n%s", got)
	}
}

// A line that is in a group stays on a box that is not when the group is
// moved or resized, like any other connector: the group here is the api
// box, the text, the line from db to out, which neither box of is in it,
// and a line from out with a free end.
func TestLineOfAGroupStaysOnTheBoxOutsideIt(t *testing.T) {
	s, sh := startYard(t, nil)
	api, db, notes, out, toOut := sh[0], sh[2], sh[3], sh[4], sh[5].(*diagram.Line)
	s.goTo(52, 3).play("l<Right*8><Enter>").wantStatus(" NORMAL  60,3 │ Attached to box \"out\"")
	tail := s.Editor.Doc().Shapes()[6].(*diagram.Line)
	s.goTo(2, 1).play("s").goTo(4, 7).play("a").goTo(36, 3).play("a").goTo(56, 3).play("ag")
	s.wantGroups("group 8 of 1 4 6 7")
	s.wantSelected(api, notes, toOut, tail)
	whole, lines := s.drawing(), s.attachments()
	steps, _ := s.Editor.History()

	// Moved, the box and the text go, the free end of the one line goes
	// with them, and both lines are still on the boxes they were on.
	s.play("m<Down*4><Right*3><Enter>").wantStatus(" NORMAL  59,7  4 selected │ ")
	s.play("<Esc>").wantCanvas(`

                    ┌─────────┐
                    │         │             ┌───────┐
                 ┌──┤   db    ├─────────────┤  out  ├─────┐
                 │  │         │             └───────┘     │
     ┌─────────┐ │  └─────────┘                           │
     │         │ │                                        │
     │   api   ├─┘                                        └─────
     │         │
     └─────────┘

       notes`)
	if toOut.Ends[0].Attach.Box != db.ID() || toOut.Ends[1].Attach.Box != out.ID() || tail.Ends[0].Attach.Box != out.ID() {
		t.Errorf("the lines of the group came off: %+v and %+v", toOut.Ends, tail.Ends)
	}
	if tail.Ends[1].Attach.Box != 0 || tail.Points[len(tail.Points)-1] != (diagram.Point{X: 63, Y: 7}) {
		t.Errorf("the line with a free end is %v, %+v: want its free end taken along to 63,7", tail.Points, tail.Ends)
	}
	s.attachments()
	s.wantHistory(steps+1, 0)
	s.play("u").wantStatus(" NORMAL ", "Undid move: U redoes it")
	if got := s.drawing(); got != whole {
		t.Errorf("after undoing the move the drawing is:\n%s\nwant:\n%s", got, whole)
	}
	if got := s.attachments(); got != lines {
		t.Errorf("after undoing the move the lines are:\n%s\nwant:\n%s", got, lines)
	}

	// Esc in the middle of a move puts the free end back too.
	s.play("m<Down*6><Left*2><Esc>")
	if got := s.drawing(); got != whole {
		t.Errorf("after Esc the drawing is:\n%s\nwant:\n%s", got, whole)
	}

	// Resized, the same.
	s.goTo(2, 1).play("r<Tab*2>").wantMode(editor.Resize)
	s.play("<Right*10><Enter><Esc>")
	if toOut.Ends[0].Attach.Box != db.ID() || toOut.Ends[1].Attach.Box != out.ID() || tail.Ends[0].Attach.Box != out.ID() {
		t.Errorf("resized, the lines of the group came off: %+v and %+v", toOut.Ends, tail.Ends)
	}
	s.wantCanvas(`

  ┌───────────┐     ┌─────────┐
  │           │     │         │             ┌───────┐
  │    api    ├─────┤   db    ├─────────────┤  out  ├──────────────────
  │           │     │         │             └───────┘
  └───────────┘     └─────────┘

    notes`)
	s.attachments()
	s.play("u")
	if got := s.drawing(); got != whole {
		t.Errorf("after undoing the resize the drawing is:\n%s\nwant:\n%s", got, whole)
	}

	// A group that is nothing but lines between boxes outside it has
	// nothing that could move.
	s.play("<Esc>").goTo(36, 3).play("sG<Esc>").goTo(36, 3).play("s").goTo(16, 3).play("ag")
	s.wantGroups("group 9 of 2 6")
	s.play("m<Down>").wantStatus(" MOVE ", "Nothing to move: these lines are attached to boxes at both ends")
	s.play("<Enter>").wantMode(editor.Normal)
	s.wantHistory(steps+2, 0)
}

// attachments writes out what every line of the drawing is attached to
// and where, with its route.
func (s *session) attachments() string {
	s.t.Helper()
	out := ""
	doc := s.Editor.Doc()
	for _, sh := range doc.Shapes() {
		if l, ok := sh.(*diagram.Line); ok {
			out += fmt.Sprintf("line %d %v %+v\n", l.ID(), l.Points, l.Ends)
			if why := misattached(doc, l); why != "" {
				s.t.Errorf("line %d %v %s", l.ID(), l.Points, why)
			}
		}
	}
	return out
}

// The run: a group inside a group is moved, with a connector inside it
// and one to a box outside it, then ungrouped a level at a time, and then
// all of that is undone and redone. After each undo the screen and the
// drawing are what they were before that change, and after each redo
// what they were after it. The connectors are attached all the way.
//
// Run it with -v to see the screens.
func TestNestedGroupMovedUngroupedAndUndone(t *testing.T) {
	s, _ := startYard(t, nil)
	// api, the line to db and db are a group; that group and the text are
	// a group. The out box and the line to it are in neither.
	s.goTo(2, 1).play("s").goTo(20, 1).play("a").goTo(16, 3).play("ag")
	s.goTo(4, 7).play("ag<Esc>")
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7")
	const lines = "line 2 [{12 3} {20 3}] [{Arrow:false Attach:{Box:1 Side:2 Inside:false Offset:2}} {Arrow:false Attach:{Box:3 Side:8 Inside:false Offset:2}}]\n" +
		"line 6 [{30 3} {44 3}] [{Arrow:false Attach:{Box:3 Side:2 Inside:false Offset:2}} {Arrow:false Attach:{Box:5 Side:8 Inside:false Offset:1}}]\n"
	if got := s.attachments(); got != lines {
		t.Fatalf("at the start the lines are:\n%s\nwant:\n%s", got, lines)
	}

	type moment struct {
		shot                         shot
		drawing, groups, attachments string
	}
	now := func() moment { return moment{s.shot(), s.drawing(), s.groups(), s.attachments()} }
	same := func(when string, want moment) {
		t.Helper()
		got := now()
		if got.shot != want.shot {
			t.Fatalf("%s, the screen is:\n%v\nwant:\n%v", when, got.shot, want.shot)
		}
		if got.drawing != want.drawing {
			t.Fatalf("%s, the drawing is:\n%s\nwant:\n%s", when, got.drawing, want.drawing)
		}
	}
	changes := []struct {
		name string
		// x, y and prepare put the cursor somewhere and select, which
		// changes nothing in the drawing; keys make the change.
		x, y                        int
		prepare, keys, what, groups string
	}{
		{"move the group that has a group in it", 16, 3, "", "m<Right*6><Down*5><Enter>", "move", "group 7 of 1 2 3; group 8 of 4 7"},
		{"ungroup it: the text and the inner group are on their own", 22, 8, "", "G", "ungroup", "group 7 of 1 2 3"},
		{"ungroup the inner group, which s on api now picks without the text", 8, 8, "<Esc>s", "G", "ungroup", ""},
	}
	// One s on any shape of it picks the whole nested group.
	s.goTo(16, 3).play("s")
	s.wantStatus(" NORMAL  16,3  4 selected │ Group of 4 shapes: G ungroups it")
	t.Logf("the nested group, picked by one s on the line inside it (%s):\n%v", s.groups(), s.shot())

	var before, after []moment
	for i, c := range changes {
		s.goTo(c.x, c.y).play(c.prepare)
		before = append(before, now())
		s.play(c.keys)
		after = append(after, now())
		s.wantGroups(c.groups)
		groups := s.groups()
		if groups == "" {
			groups = "no groups left"
		}
		t.Logf("change %d, %s (%s):\n%v", i+1, c.name, groups, after[i].shot)
	}
	if got := len(s.Editor.Selected()); got != 3 || before[2].shot == before[1].shot {
		t.Errorf("before the second ungroup %d shapes were selected, want the three of the inner group", got)
	}
	// The move took all four shapes, the line inside went along as it
	// was, and the line to the box outside followed and is still on both
	// its boxes.
	const moved = "line 2 [{18 8} {26 8}] [{Arrow:false Attach:{Box:1 Side:2 Inside:false Offset:2}} {Arrow:false Attach:{Box:3 Side:8 Inside:false Offset:2}}]\n" +
		"line 6 [{36 8} {40 8} {40 3} {44 3}] [{Arrow:false Attach:{Box:3 Side:2 Inside:false Offset:2}} {Arrow:false Attach:{Box:5 Side:8 Inside:false Offset:1}}]\n"
	for i := range changes {
		if after[i].attachments != moved {
			t.Errorf("after change %d the lines are:\n%s\nwant:\n%s", i+1, after[i].attachments, moved)
		}
	}
	// Ungrouped twice, s takes one shape.
	s.play("<Esc>s").wantStatus(" NORMAL  8,8  1 selected │ ")
	s.play("<Esc>").goTo(22, 8).play("s")

	// Back.
	for i := len(changes) - 1; i >= 0; i-- {
		s.play("u").wantStatus(" NORMAL ", "Undid "+changes[i].what+": U redoes it")
		same(fmt.Sprintf("with change %d undone, %s", i+1, changes[i].name), before[i])
		if got := s.attachments(); got != before[i].attachments {
			t.Errorf("with change %d undone the lines are:\n%s\nwant:\n%s", i+1, got, before[i].attachments)
		}
		if got := s.groups(); got != before[i].groups {
			t.Errorf("with change %d undone the groups are %q, want %q", i+1, got, before[i].groups)
		}
		t.Logf("undo of change %d: the screen and the drawing are as they were before it (%s):\n%v", i+1, s.groups(), s.shot())
	}
	s.wantGroups("group 7 of 1 2 3; group 8 of 4 7")
	if got := s.attachments(); got != lines {
		t.Errorf("with everything undone the lines are:\n%s\nwant:\n%s", got, lines)
	}
	// It is the nested group again: one s on the text picks the four of
	// them.
	s.play("<Esc>").goTo(4, 7).play("s").wantStatus(" NORMAL  4,7  4 selected │ Group of 4 shapes: G ungroups it")
	s.play("<Esc>").goTo(16, 3).play("s")

	// And forward.
	for i, c := range changes {
		s.play("U").wantStatus(" NORMAL ", "Redid "+c.what+": u undoes it")
		same(fmt.Sprintf("with change %d redone, %s", i+1, c.name), after[i])
		s.wantGroups(c.groups)
		t.Logf("redo of change %d: the screen and the drawing are as they were after it", i+1)
	}
	if got := s.attachments(); got != moved {
		t.Errorf("with everything redone the lines are:\n%s\nwant:\n%s", got, moved)
	}
}

// Every change that has to do with groups and locks is undone and redone,
// in a drawing with connectors inside the group and out of it, and at
// every step in both directions the screen and the drawing are what they
// were, with every line on its boxes.
func TestUndoGroupsAndLocks(t *testing.T) {
	s, _ := startYard(t, nil)
	changes := []struct {
		name string
		x, y int
		// prepare are keys that change nothing in the drawing, and keys
		// the ones that make the change, which the status line calls what
		// when it is undone.
		prepare, keys, what string
	}{
		{"group api, db and the line between them", 16, 3, "s<Left*14><Up*2>a<Right*18>a", "g", "group"},
		{"group that group and the text", 4, 7, "a", "g", "group"},
		{"lock the out box", 44, 2, "<Esc>s", "k", "lock"},
		{"move the nested group", 16, 3, "<Esc>s", "m<Down*6><Right*3><Enter>", "move"},
		{"resize the nested group, larger", 33, 13, "", "r<Right*9><Down*4><Enter>", "resize"},
		{"resize it smaller, by its top left corner", 5, 7, "", "r<Right*12><Down*3><Enter>", "resize"},
		{"give its boxes a rounded border", 20, 12, "<Esc>", "3", "style change"},
		{"copy the nested group and paste it", 20, 12, "<Esc>c<Esc><Left*18><Down*8>", "p", "paste"},
		{"duplicate the copy", 2, 20, "", "+", "duplicate"},
		{"lock the duplicate", 4, 21, "", "k", "lock"},
		{"ungroup the copy by one level", 2, 20, "s", "G", "ungroup"},
		{"ungroup what was inside it", 2, 20, "", "G", "ungroup"},
		{"unlock the out box", 46, 3, "<Esc>", "K", "unlock"},
		{"cut the nested group", 20, 12, "<Esc>s", "x", "cut"},
		{"paste it back in another place", 40, 20, "", "p", "paste"},
		{"delete it", 40, 20, "", "d", "delete"},
		{"unlock the duplicate", 6, 22, "", "K", "unlock"},
	}
	type moment struct {
		shot    shot
		drawing string
	}
	now := func() moment {
		s.attachments() // every line is on its boxes
		return moment{s.shot(), s.drawing()}
	}
	same := func(when string, want moment) {
		t.Helper()
		got := now()
		if got.shot != want.shot {
			t.Fatalf("%s, the screen is:\n%v\nwant:\n%v", when, got.shot, want.shot)
		}
		if got.drawing != want.drawing {
			t.Fatalf("%s, the drawing is:\n%s\nwant:\n%s", when, got.drawing, want.drawing)
		}
	}
	var before, after []moment
	steps, _ := s.Editor.History()
	for i, c := range changes {
		s.goTo(c.x, c.y).play(c.prepare)
		before = append(before, now())
		s.play(c.keys)
		s.wantMode(editor.Normal)
		after = append(after, now())
		if after[i].drawing == before[i].drawing {
			t.Fatalf("change %d, %s, changed nothing: %s", i+1, c.name, s.Term.Screen().Row(19))
		}
		s.wantHistory(steps+i+1, 0)
		t.Logf("change %2d: %s", i+1, c.name)
	}
	for i := len(changes) - 1; i >= 0; i-- {
		s.play("u").wantStatus(" NORMAL ", "Undid "+changes[i].what+": U redoes it")
		same(fmt.Sprintf("with change %d undone, %s", i+1, changes[i].name), before[i])
		t.Logf("undo of change %2d: the screen and the drawing are as they were before it", i+1)
	}
	s.wantGroups("")
	for i, c := range changes {
		s.play("U").wantStatus(" NORMAL ", "Redid "+c.what+": u undoes it")
		same(fmt.Sprintf("with change %d redone, %s", i+1, c.name), after[i])
		t.Logf("redo of change %2d: the screen and the drawing are as they were after it", i+1)
	}
	s.wantHistory(steps+len(changes), 0)
}

// anyNested reports whether a shape of the drawing is in a group that is
// inside another.
func anyNested(doc *diagram.Document) bool {
	for _, sh := range doc.Shapes() {
		if len(diagram.GroupsOf(sh)) > 1 {
			return true
		}
	}
	return false
}

// anyGrouped reports whether a shape of the drawing is in a group.
func anyGrouped(doc *diagram.Document) bool {
	for _, sh := range doc.Shapes() {
		if sh.Group() != 0 {
			return true
		}
	}
	return false
}

// groupKeys returns the keys that make a group out of things that can be
// picked in the drawing, chosen by rng, with the cursor where it is: the
// keys that group two of them, and then, for each level more than one,
// the keys that group what was made with one thing more, so that two
// levels make a group inside a group. Each of the strings is one change.
// The group is left selected. It returns nil if there are not that many
// things to pick. What is picked as one counts as one thing, so a group
// that is there already ends up a level further in.
func groupKeys(doc *diagram.Document, cursor diagram.Point, rng *rand.Rand, levels int) []string {
	// For each thing, the first cell at which a takes it: one where it is
	// the first thing there that is not locked.
	var cells []diagram.Point
	seen := map[diagram.ID]bool{}
	for y := 0; y < doc.Bounds().H; y++ {
		for x := 0; x < doc.Bounds().W; x++ {
			p := diagram.Point{X: x, Y: y}
			for _, sh := range doc.Pick(p) {
				if doc.Locked(sh) {
					continue
				}
				thing := sh.Group()
				if thing == 0 {
					thing = sh.ID()
				}
				if !seen[thing] {
					seen[thing] = true
					cells = append(cells, p)
				}
				break
			}
		}
	}
	if len(cells) < levels+1 {
		return nil
	}
	add := func(to diagram.Point) string {
		keys := ""
		for _, m := range []struct {
			key string
			n   int
		}{{"Right", to.X - cursor.X}, {"Left", cursor.X - to.X}, {"Down", to.Y - cursor.Y}, {"Up", cursor.Y - to.Y}} {
			if m.n > 0 {
				keys += fmt.Sprintf("<%s*%d>", m.key, m.n)
			}
		}
		cursor = to
		return keys + "a"
	}
	order := rng.Perm(len(cells))
	out := []string{"<Esc>" + add(cells[order[0]]) + add(cells[order[1]]) + "g"}
	for _, nth := range order[2 : levels+1] {
		out = append(out, add(cells[nth])+"g")
	}
	return out
}

// Random keys in a drawing with connectors, most of them the keys that
// select, group, lock and change what is selected, with undo and redo
// among them. At every step the groups are groups, the selection is whole
// groups with nothing locked in it, what is locked is as it was, every
// line is on its boxes, and the drawing is the one that the history has
// for the place it is at.
//
// Random keys seldom have two things selected when g comes, so the test
// makes the groups itself: every round begins with a group inside a
// group, of three things chosen at random, and another is made now and
// then when there is none left. It is left selected, so the keys that
// follow move, resize, copy, lock, delete and ungroup it.
func TestRandomKeysWithGroups(t *testing.T) { seeds.Each(t, 23, randomKeysWithGroups) }

func randomKeysWithGroups(t *testing.T, rng *rand.Rand) {
	keys := []string{
		"<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>",
		"<S-Up>", "<S-Down>", "<S-Left>", "<S-Right>",
		"s", "s", "s", "a", "a", "a", "a", "v", "v", "<Enter>", "<Enter>", "<Enter>", "<Esc>", "<Tab>",
		"g", "g", "g", "G", "G", "k", "K", "K", "K",
		"m", "m", "r", "r", "r", "c", "x", "p", "p", "+", "d", "1", "3", "<lt>", "<gt>",
		"u", "u", "u", "U", "U", "l", "z",
	}
	const rounds = 40
	built, grouped, nested, locked, scaled, undone := 0, 0, 0, 0, 0, 0
	for round := 0; round < rounds; round++ {
		doc, err := diagram.Decode([]byte(strings.Replace(flowFile, "canvas 400x200", "canvas 44x18", 1)))
		if err != nil {
			t.Fatal(err)
		}
		s := startEditor(t, editor.New(doc, 50, 20))
		var script strings.Builder
		history := []string{s.drawing()}
		var nesting []string // the keys still to play of those that make a group inside a group
		for i := 0; i < 600; i++ {
			k := keys[rng.Intn(len(keys))]
			mode := s.Editor.Mode()
			if len(nesting) == 0 && mode == editor.Normal && !anyNested(doc) && (i == 0 || rng.Intn(20) == 0) {
				nesting = groupKeys(doc, s.Editor.Cursor(), rng, 2)
				if i == 0 && nesting == nil {
					t.Fatalf("round %d: there are not three things to pick in the drawing it begins with\n%s", round, doc.Encode())
				}
			}
			making, finishes := len(nesting) > 0, len(nesting) == 1
			switch sel := s.Editor.Selected(); {
			case making:
				k, nesting = nesting[0], nesting[1:]
			case mode == editor.Normal && diagram.Units(sel) > 1 && rng.Intn(4) == 0:
				k = "g" // or the keys would hardly group anything themselves
			case mode == editor.Normal && len(sel) > 0 && sel[0].Group() != 0 && rng.Intn(8) == 0:
				k = "r" // or hardly a group would be resized
			case mode == editor.Resize && len(sel) > 1 && sel[0].Group() != 0 && rng.Intn(2) == 0:
				k = keys[rng.Intn(16)] // an arrow key
			case mode == editor.MarkArea && rng.Intn(6) == 0:
				k = "<Enter>"
			}
			undo, redo := s.Editor.History()
			kept := map[diagram.ID]string{}
			for _, sh := range doc.Shapes() {
				if _, isLine := sh.(*diagram.Line); !isLine && doc.Locked(sh) {
					kept[sh.ID()] = fmt.Sprintf("%+v", sh)
				}
			}
			if sel := s.Editor.Selected(); mode == editor.Resize && len(sel) > 1 && sel[0].Group() != 0 && slices.Contains(keys[:16], k) {
				scaled++
			}
			script.WriteString(k)
			s.play(k)
			fail := func(format string, a ...any) {
				t.Helper()
				t.Fatalf("round %d: %s\n%s\nscript: %s", round, fmt.Sprintf(format, a...), doc.Encode(), script.String())
			}

			if why := misgrouped(doc); why != "" {
				fail("%s", why)
			}
			if finishes {
				sel := s.Editor.Selected()
				if diagram.Units(sel) != 1 || len(sel) < 3 || !anyNested(doc) {
					fail("the keys that make a group inside a group left %s selected", ids(sel))
				}
				built++
			}
			selected := map[diagram.ID]bool{}
			for _, sh := range s.Editor.Selected() {
				selected[sh.ID()] = true
			}
			undoing := mode == editor.Normal && (k == "u" || k == "U")
			for _, sh := range doc.Shapes() {
				in := diagram.GroupsOf(sh)
				if len(in) > 0 {
					grouped++
				}
				if len(in) > 1 {
					nested++
				}
				if doc.Locked(sh) {
					locked++
				}
				if selected[sh.ID()] && doc.Locked(sh) {
					fail("shape %d is locked and selected", sh.ID())
				}
				for _, o := range doc.Together(sh) {
					if selected[sh.ID()] != selected[o.ID()] {
						fail("of shapes %d and %d, which are in one group, one is selected", sh.ID(), o.ID())
					}
				}
				if before, ok := kept[sh.ID()]; ok && !undoing && doc.Locked(sh) && fmt.Sprintf("%+v", sh) != before {
					fail("%s changed a locked shape from %s to %+v", k, before, sh)
				}
				if !doc.Bounds().ContainsRect(sh.Bounds()) {
					fail("shape %+v is not on the canvas", sh)
				}
				if l, ok := sh.(*diagram.Line); ok {
					if why := misattached(doc, l); why != "" {
						fail("line %v %s", l.Points, why)
					}
				}
			}

			nowUndo, nowRedo := s.Editor.History()
			switch {
			case mode == editor.Normal && k == "u":
				if nowUndo != max(undo-1, 0) || nowUndo+nowRedo != undo+redo {
					fail("undo left %d changes to undo and %d to redo, of %d and %d", nowUndo, nowRedo, undo, redo)
				}
				undone += undo - nowUndo
			case mode == editor.Normal && k == "U":
				if nowRedo != max(redo-1, 0) || nowUndo+nowRedo != undo+redo {
					fail("redo left %d changes to undo and %d to redo, of %d and %d", nowUndo, nowRedo, undo, redo)
				}
			case nowUndo == undo+1 && nowRedo == 0:
				history = append(history[:nowUndo], s.drawing())
			case nowUndo != undo || nowRedo != redo:
				fail("%s left %d changes to undo and %d to redo, of %d and %d", k, nowUndo, nowRedo, undo, redo)
			}
			if s.Editor.Mode() != editor.Normal {
				continue
			}
			if got := s.drawing(); got != history[nowUndo] {
				fail("with %d changes to undo and %d to redo the drawing is\n%s\nand was, at that point\n%s", nowUndo, nowRedo, got, history[nowUndo])
			}
			for _, sh := range doc.Shapes() {
				if why := malformed(sh); why != "" {
					fail("shape %#v %s", sh, why)
				}
			}
			file := doc.Encode()
			if back, err := diagram.Decode(file); err != nil {
				fail("the drawing would not open again: %v", err)
			} else if !sameShapes(back.Shapes(), doc.Shapes()) {
				fail("the drawing would open again as\n%s", back.Encode())
			}
		}
	}
	tried := fmt.Sprintf("%d groups inside groups were made; shapes were seen in a group %d times, in a group inside a group %d times and locked %d times, a group was resized by %d keys and %d changes were undone",
		built, grouped, nested, locked, scaled, undone)
	if built < rounds || grouped < 50000 || nested < 30000 || locked < 2000 || scaled < 1000 || undone < 100 {
		t.Errorf("%s, so those were hardly tried", tried)
	}
	t.Log(tried)
}
