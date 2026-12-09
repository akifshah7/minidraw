package diagram

import (
	"errors"
	"slices"
)

// Groups and locks.
//
// A group is a set of shapes that are picked, moved, resized, copied and
// deleted as one. A group can be a member of another group, and so on.
//
// Nothing in the document is a group. Each shape has the IDs of the groups
// it is in, from the innermost out, and a group is there for as long as
// shapes name it. A group's ID comes from the same count as the IDs of
// shapes. So a group has no place in the drawing order, and cannot be
// empty; the shapes of a group need not be next to each other in the
// order, and grouping does not change what covers what.
//
// What holds for the lists of all the shapes of a document:
//
//   - Two shapes that are in the same group are in the same groups from
//     that one outwards: a group is in one group at most.
//   - A group has two members or more, a member being a shape whose
//     innermost group it is, or a group that is in it directly. A group
//     left with one member, because the other was removed, goes, and the
//     member is in the group that the group was in.
//
// What is picked as a whole is the outermost group (Shape.Group), and
// Ungroup takes away just that one, so the groups inside it are picked
// next. Everything here takes whole outermost groups: given one shape of
// a group, it acts on all of them.
//
// A locked shape is one that the editor will not pick, and so will not
// move, change or delete. The document does not refuse anything on account
// of a lock; it keeps the lock, and says what is locked. A shape counts as
// locked if it or any shape grouped with it is (Locked).

// ErrGroupSize is returned by Group when there are not two things to group.
var ErrGroupSize = errors.New("a group needs two or more shapes or groups")

// Together returns the shapes that go together with s, bottom first: all
// the shapes of the outermost group it is in, or s alone if it is in none.
func (d *Document) Together(s Shape) []Shape {
	g := s.Group()
	if g == 0 {
		return []Shape{s}
	}
	var out []Shape
	for _, o := range d.shapes {
		if o.Group() == g {
			out = append(out, o)
		}
	}
	return out
}

// whole returns the shapes of the document that are among shapes or are
// grouped with one of them, bottom first.
func (d *Document) whole(shapes []Shape) []Shape {
	ids, groups := map[ID]bool{}, map[ID]bool{}
	for _, s := range shapes {
		ids[s.ID()] = true
		if g := s.Group(); g != 0 {
			groups[g] = true
		}
	}
	var out []Shape
	for _, s := range d.shapes {
		if ids[s.ID()] || groups[s.Group()] {
			out = append(out, s)
		}
	}
	return out
}

// Units returns how many things the shapes are for picking: the number of
// outermost groups among them plus the number of shapes in no group.
func Units(shapes []Shape) int {
	seen := map[ID]bool{}
	for _, s := range shapes {
		if g := s.Group(); g != 0 {
			seen[g] = true
		} else {
			seen[s.ID()] = true
		}
	}
	return len(seen)
}

// Group makes one group of the shapes and everything grouped with them,
// and returns its ID. Groups among them stay as they are, inside the new
// one. It returns ErrGroupSize, and changes nothing, if the shapes are a
// single shape or a single group.
func (d *Document) Group(shapes []Shape) (ID, error) {
	all := d.whole(shapes)
	if Units(all) < 2 {
		return 0, ErrGroupSize
	}
	id := d.newID()
	for _, s := range all {
		m := s.member()
		m.groups = append(slices.Clone(m.groups), id)
	}
	return id, nil
}

// Ungroup takes away the outermost group of each of the shapes, and
// returns how many groups that was. The members of such a group are on
// their own again: shapes, and the groups that were inside it, which are
// now the outermost ones.
func (d *Document) Ungroup(shapes []Shape) int {
	groups := map[ID]bool{}
	for _, s := range shapes {
		if g := s.Group(); g != 0 {
			groups[g] = true
		}
	}
	for _, s := range d.shapes {
		if m := s.member(); groups[m.Group()] {
			m.groups = trimmed(m.groups[:len(m.groups)-1])
		}
	}
	return len(groups)
}

// trimmed returns groups with room for nothing more, or nil if it is empty,
// so that a shape in no group is the same whichever way it got there.
func trimmed(groups []ID) []ID {
	if len(groups) == 0 {
		return nil
	}
	return slices.Clip(groups)
}

// GroupsOf returns the IDs of the groups that s is in, from the innermost
// out. The slice must not be modified.
func GroupsOf(s Shape) []ID { return s.member().groups }

// Lock locks the shapes and everything grouped with them, or unlocks
// them, and returns how many shapes that changed.
func (d *Document) Lock(shapes []Shape, locked bool) int {
	n := 0
	for _, s := range d.whole(shapes) {
		if m := s.member(); m.locked != locked {
			m.locked = locked
			n++
		}
	}
	return n
}

// Locked reports whether s is locked: itself, or through a shape that it
// is grouped with.
func (d *Document) Locked(s Shape) bool {
	if s.Locked() || s.Group() == 0 {
		return s.Locked()
	}
	for _, o := range d.shapes {
		if o.Locked() && o.Group() == s.Group() {
			return true
		}
	}
	return false
}

// members returns, for each group of the shapes, what is in it directly:
// the IDs of its shapes and of the groups inside it.
func members(shapes []Shape) map[ID][]ID {
	in := map[ID][]ID{}
	for _, s := range shapes {
		inner := s.ID()
		for _, g := range s.member().groups {
			if !slices.Contains(in[g], inner) {
				in[g] = append(in[g], inner)
			}
			inner = g
		}
	}
	return in
}

// tidyGroups takes away the groups among the shapes that have fewer than
// two members, until every group that is left has two. It is for after
// shapes have gone.
func tidyGroups(shapes []Shape) {
	for {
		gone := map[ID]bool{}
		for g, in := range members(shapes) {
			if len(in) < 2 {
				gone[g] = true
			}
		}
		if len(gone) == 0 {
			return
		}
		for _, s := range shapes {
			m := s.member()
			if slices.ContainsFunc(m.groups, func(g ID) bool { return gone[g] }) {
				m.groups = trimmed(slices.DeleteFunc(slices.Clone(m.groups), func(g ID) bool { return gone[g] }))
			}
		}
	}
}
