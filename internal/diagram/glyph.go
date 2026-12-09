package diagram

// Style is how the border of a box is drawn.
type Style uint8

const (
	// Single is the plain border, and what a new box has.
	Single Style = iota
	// Double has two thin lines.
	Double
	// Rounded is Single with arcs for corners.
	Rounded
	// Heavy has one thick line.
	Heavy
	// Dashed is Single with broken lines along the sides.
	Dashed
)

func (s Style) String() string {
	if int(s) < len(styleNames) {
		return styleNames[s]
	}
	return "unknown"
}

var styleNames = [...]string{"single", "double", "rounded", "heavy", "dashed"}

// The characters for the styles come from the same idea as the plain ones:
// a cell knows which way its lines go and, for each direction, how the line
// going that way is drawn. The tables below turn that into a character.
//
// Not every mix has a character. Light and heavy lines can meet in any way.
// Double lines only meet single ones a whole row or column at a time, there
// is no dashed corner or tee, and an arc has no branches. So where styles
// meet, the join is drawn in the nearest character there is: a dashed side
// has solid corners and solid tees, a rounded corner that a line runs into
// is an ordinary tee, and a row or column with a double line in it is double
// all the way through the cell.

// joins lists the character for every way lines of the two weights can meet
// in a cell: the directions that are light, then the ones that are heavy.
var joins = [...]struct {
	ch           rune
	light, heavy Dir
}{
	{'─', East | West, 0}, {'━', 0, East | West},
	{'│', North | South, 0}, {'┃', 0, North | South},
	{'╼', West, East}, {'╾', East, West}, {'╽', North, South}, {'╿', South, North},

	{'┌', East | South, 0}, {'┍', South, East}, {'┎', East, South}, {'┏', 0, East | South},
	{'┐', South | West, 0}, {'┑', South, West}, {'┒', West, South}, {'┓', 0, South | West},
	{'└', North | East, 0}, {'┕', North, East}, {'┖', East, North}, {'┗', 0, North | East},
	{'┘', North | West, 0}, {'┙', North, West}, {'┚', West, North}, {'┛', 0, North | West},

	{'├', North | East | South, 0}, {'┝', North | South, East}, {'┞', East | South, North}, {'┟', North | East, South},
	{'┠', East, North | South}, {'┡', South, North | East}, {'┢', North, East | South}, {'┣', 0, North | East | South},
	{'┤', North | South | West, 0}, {'┥', North | South, West}, {'┦', South | West, North}, {'┧', North | West, South},
	{'┨', West, North | South}, {'┩', South, North | West}, {'┪', North, South | West}, {'┫', 0, North | South | West},
	{'┬', East | South | West, 0}, {'┭', East | South, West}, {'┮', South | West, East}, {'┯', South, East | West},
	{'┰', East | West, South}, {'┱', East, South | West}, {'┲', West, East | South}, {'┳', 0, East | South | West},
	{'┴', North | East | West, 0}, {'┵', North | East, West}, {'┶', North | West, East}, {'┷', North, East | West},
	{'┸', East | West, North}, {'┹', East, North | West}, {'┺', West, North | East}, {'┻', 0, North | East | West},

	{'┼', North | East | South | West, 0}, {'┽', North | East | South, West}, {'┾', North | South | West, East},
	{'┿', North | South, East | West}, {'╀', East | South | West, North}, {'╁', North | East | West, South},
	{'╂', East | West, North | South}, {'╃', East | South, North | West}, {'╄', South | West, North | East},
	{'╅', North | East, South | West}, {'╆', North | West, East | South}, {'╇', South, North | East | West},
	{'╈', North, East | South | West}, {'╉', East, North | South | West}, {'╊', West, North | East | South},
	{'╋', 0, North | East | South | West},
}

// glyphs maps the directions a cell's lines go in, and which of those are
// heavy, to the character that joins them. A cell reached from one side only
// is a line end and is drawn as a plain stroke.
var glyphs = func() (t [16][16]rune) {
	t[0][0] = ' '
	for _, d := range []Dir{North, South} {
		t[d][0], t[d][d] = '│', '┃'
	}
	for _, d := range []Dir{East, West} {
		t[d][0], t[d][d] = '─', '━'
	}
	for _, j := range joins {
		t[j.light|j.heavy][j.heavy] = j.ch
	}
	return t
}()

// doubles is glyphs for cells with double lines in them: by the directions
// the lines go in, then whether the upright ones are double, then whether
// the level ones are.
var doubles = func() (t [16][2][2]rune) {
	for m := Dir(1); m < 16; m++ {
		// Without both kinds of line in the cell, one of the two answers
		// does not matter, so start from the plain character everywhere.
		for _, v := range []int{0, 1} {
			for _, h := range []int{0, 1} {
				t[m][v][h] = glyphs[m][0]
			}
		}
	}
	for _, d := range []Dir{North, South, North | South} {
		t[d][1][0], t[d][1][1] = '║', '║'
	}
	for _, d := range []Dir{East, West, East | West} {
		t[d][0][1], t[d][1][1] = '═', '═'
	}
	for _, j := range [...]struct {
		dirs    Dir
		v, h, b rune // upright double, level double, both
	}{
		{East | South, '╓', '╒', '╔'},
		{South | West, '╖', '╕', '╗'},
		{North | East, '╙', '╘', '╚'},
		{North | West, '╜', '╛', '╝'},
		{North | East | South, '╟', '╞', '╠'},
		{North | South | West, '╢', '╡', '╣'},
		{East | South | West, '╥', '╤', '╦'},
		{North | East | West, '╨', '╧', '╩'},
		{North | East | South | West, '╫', '╪', '╬'},
	} {
		t[j.dirs][1][0], t[j.dirs][0][1], t[j.dirs][1][1] = j.v, j.h, j.b
	}
	return t
}()

// arcs are the corners of a rounded box.
var arcs = [16]rune{
	East | South: '╭',
	South | West: '╮',
	North | West: '╯',
	North | East: '╰',
}

// glyph is the character for the lines in the cell.
func (c Cell) glyph() rune {
	if c.Crossing() {
		return '│'
	}
	m := c.Mask
	heavy := c.Heavy & m
	if double := c.Double & m &^ heavy; double != 0 {
		// A heavy line meeting a double one counts as single here.
		v, h := 0, 0
		if double&(North|South) != 0 {
			v = 1
		}
		if double&(East|West) != 0 {
			h = 1
		}
		return doubles[m][v][h]
	}
	if heavy != 0 {
		return glyphs[m][heavy]
	}
	if dashed := c.Dashed & m &^ c.Solid; dashed == m {
		switch m {
		case East | West:
			return '┄'
		case North | South:
			return '┆'
		}
	}
	if c.Round && arcs[m] != 0 {
		return arcs[m]
	}
	return glyphs[m][0]
}
