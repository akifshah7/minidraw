package diagram

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// checkGroups reports what is wrong with the groups of d, if anything: a
// group that is in two groups, one with fewer than two members, a number
// used for a group and for a shape, or one that was never given out.
func checkGroups(d *Document) error {
	shapes := map[ID]bool{}
	for _, s := range d.shapes {
		shapes[s.ID()] = true
	}
	outer := map[ID]ID{}
	for _, s := range d.shapes {
		in := s.member().groups
		if in != nil && len(in) == 0 {
			return fmt.Errorf("shape %d has an empty list of groups that is not nil", s.ID())
		}
		for i, g := range in {
			up := ID(0)
			if i+1 < len(in) {
				up = in[i+1]
			}
			switch was, seen := outer[g]; {
			case g < 1 || g > d.lastID:
				return fmt.Errorf("shape %d is in group %d, and the last ID given out is %d", s.ID(), g, d.lastID)
			case shapes[g]:
				return fmt.Errorf("shape %d is in group %d, which is the ID of a shape", s.ID(), g)
			case slices.Contains(in[:i], g):
				return fmt.Errorf("shape %d is in group %d twice: %v", s.ID(), g, in)
			case seen && was != up:
				return fmt.Errorf("group %d is in group %d by shape %d, and in group %d by another", g, up, s.ID(), was)
			}
			outer[g] = up
		}
		if got, want := s.Group(), ID(0); len(in) == 0 && got != want {
			return fmt.Errorf("shape %d in no group has the outermost group %d", s.ID(), got)
		}
	}
	for g, in := range members(d.shapes) {
		if len(in) < 2 {
			return fmt.Errorf("group %d has %d in it and nothing else", g, in[0])
		}
	}
	return nil
}

// groupsOf writes out the groups of d as a file has them.
func groupsOf(d *Document) string {
	var out []string
	for _, line := range strings.Split(string(d.Encode()), "\n") {
		if strings.HasPrefix(line, "group ") {
			out = append(out, line)
		}
	}
	return strings.Join(out, "; ")
}

func idsOf(shapes []Shape) string {
	var ids []string
	for _, s := range shapes {
		ids = append(ids, fmt.Sprint(s.ID()))
	}
	return strings.Join(ids, " ")
}

// Shapes are grouped, groups are grouped with shapes and with each other,
// and Ungroup takes away one level at a time, the outermost.
func TestGroupAndUngroup(t *testing.T) {
	d := New(70, 20)
	api, db, line := joined(t, d) // IDs 1, 2, 3
	cache := mustBox(t, d, 20, 9, 11, 3, "cache")
	note := mustText(t, d, 3, 13, "notes")
	lone := mustBox(t, d, 50, 2, 8, 3, "lone")

	if got := d.Together(api); len(got) != 1 || got[0] != Shape(api) {
		t.Errorf("a shape in no group goes together with %s, want itself", idsOf(got))
	}
	if _, err := d.Group([]Shape{api}); !errors.Is(err, ErrGroupSize) {
		t.Errorf("grouping one shape: %v, want ErrGroupSize", err)
	}
	if _, err := d.Group(nil); !errors.Is(err, ErrGroupSize) {
		t.Errorf("grouping nothing: %v, want ErrGroupSize", err)
	}
	if got := groupsOf(d); got != "" {
		t.Fatalf("the groups are %q before anything is grouped", got)
	}

	inner, err := d.Group([]Shape{api, db, line})
	if err != nil {
		t.Fatal(err)
	}
	if inner != 7 || api.Group() != inner || db.Group() != inner || line.Group() != inner || cache.Group() != 0 {
		t.Errorf("the group is %d, and the shapes are in %d, %d, %d; cache in %d", inner, api.Group(), db.Group(), line.Group(), cache.Group())
	}
	if got := idsOf(d.Together(line)); got != "1 2 3" {
		t.Errorf("the line goes together with %s, want 1 2 3", got)
	}
	// A group by itself is one thing, and cannot be grouped again.
	if _, err := d.Group([]Shape{api, db, line}); !errors.Is(err, ErrGroupSize) {
		t.Errorf("grouping a group by itself: %v, want ErrGroupSize", err)
	}
	if n := Units([]Shape{api, db, line, cache, note}); n != 3 {
		t.Errorf("a group and two shapes are %d units, want 3", n)
	}

	// One shape of a group stands for all of it.
	outer, err := d.Group([]Shape{db, cache})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := groupsOf(d), "group 7 of 1 2 3; group 8 of 4 7"; got != want {
		t.Errorf("the groups are %q, want %q", got, want)
	}
	if got := idsOf(d.Together(api)); got != "1 2 3 4" || api.Group() != outer {
		t.Errorf("api goes together with %s in group %d, want 1 2 3 4 in %d", got, api.Group(), outer)
	}
	if got := GroupsOf(api); !slices.Equal(got, []ID{inner, outer}) {
		t.Errorf("api is in the groups %v, want %v", got, []ID{inner, outer})
	}
	top, err := d.Group([]Shape{note, cache, lone})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := groupsOf(d), "group 7 of 1 2 3; group 8 of 4 7; group 9 of 5 6 8"; got != want {
		t.Errorf("the groups are %q, want %q", got, want)
	}
	if err := checkGroups(d); err != nil {
		t.Error(err)
	}
	if err := checkSaved(d); err != nil {
		t.Error(err)
	}

	// One level at a time, from the outside.
	if n := d.Ungroup([]Shape{line}); n != 1 {
		t.Errorf("Ungroup took away %d groups, want 1", n)
	}
	if got, want := groupsOf(d), "group 7 of 1 2 3; group 8 of 4 7"; got != want || note.Group() != 0 || lone.Group() != 0 || api.Group() != outer {
		t.Errorf("after ungrouping %d the groups are %q, want %q", top, got, want)
	}
	if n := d.Ungroup([]Shape{note}); n != 0 {
		t.Errorf("Ungroup of a shape in no group took away %d groups", n)
	}
	// Two groups at once, each by one level.
	other, err := d.Group([]Shape{note, lone})
	if err != nil {
		t.Fatal(err)
	}
	if n := d.Ungroup([]Shape{note, api}); n != 2 {
		t.Errorf("Ungroup took away %d groups, want 2", n)
	}
	if got, want := groupsOf(d), "group 7 of 1 2 3"; got != want || cache.Group() != 0 {
		t.Errorf("after ungrouping %d and %d the groups are %q, want %q", outer, other, got, want)
	}
	d.Ungroup([]Shape{api})
	if got := groupsOf(d); got != "" || api.member().groups != nil {
		t.Errorf("after ungrouping everything the groups are %q, and api is in %#v", got, api.member().groups)
	}
	if string(d.Encode()[:10]) != "minidraw 1" {
		t.Errorf("with no groups left the file is not format 1:\n%s", d.Encode())
	}
	if err := checkGroups(d); err != nil {
		t.Error(err)
	}
}

// A group that is left with one member when a shape is removed goes, and
// so on outwards.
func TestRemoveLeavesNoGroupOfOne(t *testing.T) {
	d := New(70, 20)
	api, db, line := joined(t, d)
	cache := mustBox(t, d, 20, 9, 11, 3, "cache")
	note := mustText(t, d, 3, 13, "notes")
	d.Group([]Shape{api, db})    // 6
	d.Group([]Shape{api, line})  // 7 of 3 6
	d.Group([]Shape{api, cache}) // 8 of 4 7
	d.Group([]Shape{api, note})  // 9 of 5 8
	if got, want := groupsOf(d), "group 6 of 1 2; group 7 of 3 6; group 8 of 4 7; group 9 of 5 8"; got != want {
		t.Fatalf("the groups are %q, want %q", got, want)
	}

	// The line goes: group 7 has only group 6 in it, and goes. What was
	// in it is in the group that it was in.
	d.Remove(line.ID())
	if got, want := groupsOf(d), "group 6 of 1 2; group 8 of 4 6; group 9 of 5 8"; got != want {
		t.Errorf("without the line the groups are %q, want %q", got, want)
	}
	// A box of the innermost group goes: that group goes, and the other
	// box is a member of the next one out.
	d.Remove(db.ID())
	if got, want := groupsOf(d), "group 8 of 1 4; group 9 of 5 8"; got != want {
		t.Errorf("without db the groups are %q, want %q", got, want)
	}
	d.Remove(note.ID())
	if got, want := groupsOf(d), "group 8 of 1 4"; got != want {
		t.Errorf("without the text the groups are %q, want %q", got, want)
	}
	d.Remove(cache.ID())
	if got := groupsOf(d); got != "" || api.Group() != 0 || api.member().groups != nil {
		t.Errorf("with one shape left the groups are %q", got)
	}
	if err := checkGroups(d); err != nil {
		t.Error(err)
	}
}

// What is locked is locked as a whole, and unlocked as a whole.
func TestLock(t *testing.T) {
	d := New(70, 20)
	api, db, line := joined(t, d)
	cache := mustBox(t, d, 20, 9, 11, 3, "cache")
	d.Group([]Shape{api, db, line})

	if n := d.Lock([]Shape{cache}, true); n != 1 || !cache.Locked() || !d.Locked(cache) || d.Locked(api) {
		t.Errorf("locking a box changed %d shapes; the box is locked: %v, api: %v", n, cache.Locked(), d.Locked(api))
	}
	if n := d.Lock([]Shape{cache}, true); n != 0 {
		t.Errorf("locking it again changed %d shapes", n)
	}
	// One shape of a group stands for all of it.
	if n := d.Lock([]Shape{db}, true); n != 3 || !api.Locked() || !line.Locked() {
		t.Errorf("locking a group of three by one of its shapes changed %d shapes", n)
	}
	if got := string(d.Encode()); !strings.HasPrefix(got, "minidraw 2\n") || strings.Count(got, " locked\n") != 4 {
		t.Errorf("the file is:\n%s", got)
	}
	if err := checkSaved(d); err != nil {
		t.Error(err)
	}
	if n := d.Lock([]Shape{line}, false); n != 3 || d.Locked(api) || !d.Locked(cache) {
		t.Errorf("unlocking the group changed %d shapes; api is locked: %v, cache: %v", n, d.Locked(api), d.Locked(cache))
	}

	// A group with one locked shape in it, as a file written by hand may
	// have, is locked: none of it is to be picked.
	line.member().locked = true
	if !d.Locked(api) || api.Locked() {
		t.Errorf("a group with a locked line in it: api counts as locked: %v, is locked itself: %v", d.Locked(api), api.Locked())
	}
	if n := d.Lock([]Shape{api}, false); n != 1 || d.Locked(db) {
		t.Errorf("unlocking it changed %d shapes, want 1", n)
	}

	// A copy is not locked, and a lock is no part of what is alike.
	d.Lock([]Shape{cache}, true)
	if Clone(cache).Locked() {
		t.Error("the copy of a locked box is locked")
	}
}

// Copies of grouped shapes are grouped the same way, in groups of their
// own, and a line among them is attached to the copies.
func TestPasteKeepsGroups(t *testing.T) {
	d := New(70, 30)
	api, db, line := joined(t, d)
	cache := mustBox(t, d, 20, 9, 11, 3, "cache")
	note := mustText(t, d, 3, 13, "notes")
	d.Group([]Shape{api, db, line}) // 6
	d.Group([]Shape{api, cache})    // 7 of 4 6
	before := groupsOf(d)

	copies, err := d.Paste(d.Together(api), Point{2, 16})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := idsOf(copies), "8 9 10 11"; got != want {
		t.Fatalf("the copies are %s, want %s", got, want)
	}
	if got, want := groupsOf(d), before+"; group 12 of 8 9 10; group 13 of 11 12"; got != want {
		t.Errorf("the groups are %q, want %q", got, want)
	}
	if got := idsOf(d.Together(copies[0])); got != "8 9 10 11" {
		t.Errorf("a copy goes together with %s, want the four copies", got)
	}
	if l := copies[2].(*Line); l.Ends[0].Attach.Box != 8 || l.Ends[1].Attach.Box != 9 {
		t.Errorf("the copy of the line is attached to %d and %d, want the copies 8 and 9", l.Ends[0].Attach.Box, l.Ends[1].Attach.Box)
	}
	if err := checkGroups(d); err != nil {
		t.Error(err)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// From a clipboard: clones made before the group was taken apart are
	// still a group when they are pasted.
	clip := []Shape{Clone(api), Clone(db), Clone(line), Clone(cache), Clone(note)}
	d.Ungroup([]Shape{api})
	d.Ungroup([]Shape{api})
	pasted, err := d.Paste(clip, Point{40, 16})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := idsOf(d.Together(pasted[0])), idsOf(pasted[:4]); got != want || pasted[4].Group() != 0 {
		t.Errorf("a shape pasted from the clipboard goes together with %s, want %s; the text is in group %d", got, want, pasted[4].Group())
	}
	if api.Group() != 0 || len(GroupsOf(pasted[0])) != 2 {
		t.Errorf("api is in group %d, its copy in the groups %v", api.Group(), GroupsOf(pasted[0]))
	}
	// And again, in other groups than the first time.
	again, err := d.Paste(clip, Point{40, 2})
	if err != nil {
		t.Fatal(err)
	}
	if again[0].Group() == pasted[0].Group() || again[0].Group() == 0 {
		t.Errorf("pasted twice, the copies are in the groups %d and %d", pasted[0].Group(), again[0].Group())
	}

	// Part of a group: what is left of a group with one member copied is
	// no group.
	d.Group([]Shape{api, db, line}) // a group of three again
	d.Group([]Shape{api, cache})
	part, err := d.Paste([]Shape{api, cache}, Point{50, 22})
	if err != nil {
		t.Fatal(err)
	}
	if got := GroupsOf(part[0]); len(got) != 1 || part[1].Group() != got[0] {
		t.Errorf("copies of api and cache alone are in the groups %v and %v, want one group of the two", got, GroupsOf(part[1]))
	}
	alone, err := d.Paste([]Shape{api}, Point{60, 26})
	if err != nil {
		t.Fatal(err)
	}
	if alone[0].Group() != 0 || alone[0].member().groups != nil {
		t.Errorf("a copy of api alone is in the groups %v", GroupsOf(alone[0]))
	}
	if err := checkGroups(d); err != nil {
		t.Error(err)
	}
	if err := checkSaved(d); err != nil {
		t.Error(err)
	}
}

// grouped is the sample drawing with groups in it, one inside another, and
// two locked shapes, one of them in a group with a shape that is not.
func grouped(t *testing.T) *Document {
	t.Helper()
	d := sample(t)
	sh := d.shapes
	if _, err := d.Group([]Shape{sh[0], sh[1], sh[2]}); err != nil { // api, db and the connector: 11
		t.Fatal(err)
	}
	if _, err := d.Group([]Shape{sh[4], sh[5]}); err != nil { // the free line and the text: 12
		t.Fatal(err)
	}
	if _, err := d.Group([]Shape{sh[0], sh[4], sh[8]}); err != nil { // both, and the heavy box: 13
		t.Fatal(err)
	}
	d.Lock([]Shape{sh[6]}, true) // the vpc box
	sh[7].member().locked = true // the connector back, by itself
	return d
}

const groupedFile = `minidraw 2
canvas 60x20

box 1 at 2,1 size 14x5 style double label "api\nserver"
box 2 at 30,2 size 12x5 style rounded label "the \"db\" \\ store"
line 4 from 15,3 on box 1 via 22,3 22,4 to 30,4 on box 2 arrow
line 5 from 30,5 on box 2 to 41,5 on box 2
line 6 from 4,12 arrow via 4,15 to 20,15 arrow
text 7 at 24,12 "notes:\n  é ► done"
box 8 at 1,0 size 45x9 style dashed label "vpc" locked
line 9 from 36,6 on box 2 arrow via 36,10 9,10 to 9,5 on box 1 locked
box 10 at 50,1 size 6x3 style heavy
group 11 of 1 2 4
group 12 of 6 7
group 13 of 10 11 12
end
`

func TestEncodeAndDecodeGroupsAndLocks(t *testing.T) {
	d := grouped(t)
	if got := string(d.Encode()); got != groupedFile {
		t.Fatalf("Encode:\n%s\nwant:\n%s", got, groupedFile)
	}
	back, err := Decode([]byte(groupedFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := same(back, d); err != nil {
		t.Error(err)
	}
	if err := checkGroups(back); err != nil {
		t.Error(err)
	}
	if err := checkSaved(d); err != nil {
		t.Error(err)
	}
	if got := idsOf(back.Together(back.shapes[5])); got != "1 2 4 6 7 10" {
		t.Errorf("read back, the text goes together with %s, want 1 2 4 6 7 10", got)
	}
	if !back.Locked(back.Box(8)) || !back.shapes[7].Locked() || back.Locked(back.Box(1)) {
		t.Error("read back, the locks are not the ones in the file")
	}
	// What is made next gets a number no shape and no group has.
	b, err := back.AddBox(Rect{50, 12, 4, 3})
	if err != nil || b.ID() != 14 {
		t.Errorf("a new box in the drawing read back has the number %d (%v), want 14", b.ID(), err)
	}

	// The lines for groups can be anywhere after the canvas, name what is
	// in a group in any order, and come before what they name.
	lines := strings.Split(groupedFile, "\n")
	moved := slices.Concat(lines[:3], []string{"group 13 of 12 11 10", "group 12 of 7 6"}, lines[3:12], []string{"group 11 of 4 2 1"}, lines[15:])
	other, err := Decode([]byte(strings.Join(moved, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(other.Encode()); got != groupedFile {
		t.Errorf("with its group lines elsewhere the file is read as:\n%s\nwant:\n%s", got, groupedFile)
	}

	// Format 1 is still what a drawing without either is written as, and a
	// file that says it is format 1 may have them all the same.
	if got := string(sample(t).Encode()); got != sampleFile {
		t.Errorf("the drawing without groups is written as:\n%s", got)
	}
	old, err := Decode([]byte(strings.Replace(groupedFile, "minidraw 2", "minidraw 1", 1)))
	if err != nil || string(old.Encode()) != groupedFile {
		t.Errorf("groups in a file of format 1: %v", err)
	}
}

func TestDecodeSaysWhatIsWrongWithGroups(t *testing.T) {
	const head = "minidraw 2\ncanvas 30x10\nbox 1 at 1,1 size 4x3\nbox 2 at 6,1 size 4x3\nbox 3 at 11,1 size 4x3\n"
	tests := []struct {
		name, lines string
		line        int
		mention     string
	}{
		{"no members", "group 4\n", 6, `expected "of", found the end of the line`},
		{"of nothing", "group 4 of\n", 6, "expected the number of a shape or group in the group, found the end of the line"},
		{"a word for a member", "group 4 of 1 two\n", 6, `expected the number of a shape or group in the group, found "two"`},
		{"one member", "group 4 of 1\n", 6, "group 4 has only 1 in it: a group is two or more shapes or groups"},
		{"a member that is not there", "group 4 of 1 9\n", 6, "group 4 has 9 in it, and the file has no shape or group with that number"},
		{"a member twice", "group 4 of 1 2 1\n", 6, "group 4 has 1 in it twice"},
		{"itself", "group 4 of 1 4\n", 6, "group 4 has itself in it"},
		{"a shape in two groups", "group 4 of 1 2\ngroup 5 of 2 3\n", 7, "group 5 has 2 in it, which is in group 4 already (line 6)"},
		{"a group in two groups", "group 4 of 1 2\ngroup 5 of 4 3\ngroup 6 of 4 5\n", 8, "group 6 has 4 in it, which is in group 5 already (line 7)"},
		{"the number of a shape", "group 3 of 1 2\n", 6, "group 3: the number 3 is already used on line 5"},
		{"the number of a group", "group 4 of 1 2\ngroup 4 of 3 4\n", 7, "group 4: the number 4 is already used on line 6"},
		{"a shape with the number of a group", "group 4 of 1 2\nbox 4 at 16,1 size 4x3\n", 7, "box 4: the number 4 is already used on line 6"},
		{"the number 0", "group 0 of 1 2\n", 6, "a group cannot have the number 0"},
		{"inside itself", "group 4 of 1 5\ngroup 5 of 2 4\n", 6, "group 4 is inside itself, by way of group 5"},
		{"inside itself, the long way", "group 4 of 1 6\ngroup 5 of 2 4\ngroup 6 of 3 5\n", 6, "group 4 is inside itself, by way of group 5"},
		{"locked in the wrong place", "box 4 at 16,1 locked size 4x3\n", 6, `expected "size", found "locked"`},
		{"locked twice", "box 4 at 16,1 size 4x3 locked locked\n", 6, `expected the end of the line, found "locked"`},
		{"a locked group", "group 4 of 1 2 locked\n", 6, `expected the number of a shape or group in the group, found "locked"`},
	}
	for _, tt := range tests {
		d, err := Decode([]byte(head + tt.lines + "end\n"))
		var fe *FormatError
		switch {
		case err == nil:
			t.Errorf("%s: read as a drawing with %d shapes, want an error", tt.name, len(d.shapes))
		case d != nil || !errors.As(err, &fe):
			t.Errorf("%s: %v (%T), with the drawing %v", tt.name, err, err, d)
		case fe.Line != tt.line || !strings.Contains(fe.Msg, tt.mention):
			t.Errorf("%s: %q on line %d; want line %d and a mention of %q", tt.name, fe.Msg, fe.Line, tt.line, tt.mention)
		}
	}
}
