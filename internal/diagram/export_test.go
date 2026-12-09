package diagram

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"minidraw/internal/cells"
)

// nastyPicture is nasty as PlainText gives it, and nastyASCII the same in
// ASCII. In a terminal, where 日 is two cells, the borders are in line.
const nastyPicture = `┌──────────────┐       ╔══════════════╗      ┌──────────┐
│   say "hi"   ├──────►║ C:\temp\new  ║      │   two    │
│              │       ║              ║      │  lines\  │
└──────────────┘       ╚══════╤═══════╝      │          │
                              │              └──────────┘
                              │
                              │
╭──────────────╮       ┌──────┴───────┐      ┏━━━━━━━━━━━━━━┓
│  cafe` + acute + ` café   │       │ 日本語 かな  │      ┃   🚀 ` + coder + heart + `    ┃
│              │       │   한글 Ａ    │      ┃    🇯🇵 👍🏽     ┃
╰──────────────╯       │              │      ┃              ┃
                       └──────────────┘      ┗━━━━━━━━━━━━━━┛


 "\" end
 box 9 at 1,1 label "x"
   # 日本 \n e` + acute + `
`

const nastyASCII = `+--------------+       +--------------+      +----------+
|   say "hi"   +------>| C:\temp\new  |      |   two    |
|              |       |              |      |  lines\  |
+--------------+       +------+-------+      |          |
                              |              +----------+
                              |
                              |
+--------------+       +------+-------+      +--------------+
|  cafe` + acute + ` café   |       | 日本語 かな  |      |   🚀 ` + coder + heart + `    |
|              |       |   한글 Ａ    |      |    🇯🇵 👍🏽     |
+--------------+       |              |      |              |
                       +--------------+      +--------------+


 "\" end
 box 9 at 1,1 label "x"
   # 日本 \n e` + acute + `
`

func TestPlainText(t *testing.T) {
	d := nasty(t)
	if got := PlainText(d.Shapes(), false); got != nastyPicture {
		t.Errorf("as on screen:\n%s\nwant:\n%s", got, nastyPicture)
	}
	if got := PlainText(d.Shapes(), true); got != nastyASCII {
		t.Errorf("in ASCII:\n%s\nwant:\n%s", got, nastyASCII)
	}
	if got := PlainText(nil, false); got != "" {
		t.Errorf("no shapes give %q, want nothing", got)
	}
	// The picture starts where the drawing does, not where the canvas
	// does: it is the same wherever on the canvas the drawing is.
	all := d.Shapes()
	if dx, dy := d.MoveShapes(all, 3, 2); dx != 3 || dy != 2 {
		t.Fatalf("moved %d,%d, want 3,2", dx, dy)
	}
	if got := PlainText(d.Shapes(), false); got != nastyPicture {
		t.Errorf("moved 3,2 it is:\n%s\nwant:\n%s", got, nastyPicture)
	}
}

// What the drawing is made of comes out in + - | and > < ^ v, whatever the
// style, and what was typed stays as it was typed.
func TestPlainTextASCII(t *testing.T) {
	tests := []struct {
		name  string
		build func(d *Document)
		want  string
		ascii string
	}{
		{"every style of box", func(d *Document) {
			for i, b := range styled(t, d) {
				b.Rect = Rect{X: 8 * i, Y: 0, W: 7, H: 3}
				b.Label = "abc"
			}
		}, `
┌─────┐ ╔═════╗ ╭─────╮ ┏━━━━━┓ ┌┄┄┄┄┄┐
│ abc │ ║ abc ║ │ abc │ ┃ abc ┃ ┆ abc ┆
└─────┘ ╚═════╝ ╰─────╯ ┗━━━━━┛ └┄┄┄┄┄┘
`, `
+-----+ +-----+ +-----+ +-----+ +-----+
| abc | | abc | | abc | | abc | | abc |
+-----+ +-----+ +-----+ +-----+ +-----+
`},
		{"arrow heads all four ways", func(d *Document) {
			for _, pts := range [][2]Point{{{0, 0}, {5, 0}}, {{12, 0}, {7, 0}}, {{14, 0}, {14, 3}}, {{16, 3}, {16, 0}}} {
				mustLine(t, d, pts[0], pts[1]).Ends[1].Arrow = true
			}
		}, `
─────► ◄───── │ ▲
              │ │
              │ │
              ▼ │
`, `
-----> <----- | ^
              | |
              | |
              v |
`},
		{"corners, a join, a crossing and a line that ends on another", func(d *Document) {
			mustLine(t, d, Point{0, 0}, Point{6, 0}, Point{6, 4}, Point{0, 4}, Point{0, 0})
			mustLine(t, d, Point{3, 0}, Point{3, 2})
			mustLine(t, d, Point{1, 2}, Point{10, 2})
			mustLine(t, d, Point{8, 0}, Point{8, 4})
		}, `
┌──┬──┐ │
│  │  │ │
│──┴──│─│──
│     │ │
└─────┘ │
`, `
+--+--+ |
|  |  | |
|--+--|-|--
|     | |
+-----+ |
`},
		{"a line into a box, and one behind it", func(d *Document) {
			mustBox(t, d, 4, 0, 7, 3, "api")
			mustLine(t, d, Point{0, 1}, Point{4, 1}).Ends[1].Arrow = true
			mustLine(t, d, Point{7, 2}, Point{7, 5}, Point{14, 5})
			mustLine(t, d, Point{2, 4}, Point{12, 4})
		}, `
    ┌─────┐
───►│ api │
    └──┬──┘
       │
  ─────│─────
       └───────
`, `
    +-----+
--->| api |
    +--+--+
       |
  -----|-----
       +-------
`},
		{"a label that is cut", func(d *Document) {
			mustBox(t, d, 0, 0, 12, 3, "one two three four")
			mustBox(t, d, 13, 0, 9, 3, "日本語 かな")
		}, `
┌──────────┐ ┌───────┐
│ one two… │ │日本語…│
└──────────┘ └───────┘
`, `
+----------+ +-------+
| one two~ | |日本語~|
+----------+ +-------+
`},
		{"what was typed is kept", func(d *Document) {
			mustBox(t, d, 0, 0, 14, 3, "wait… ─► é")
			mustText(t, d, 16, 1, "+-|>v ► ┼")
		}, `
┌────────────┐
│ wait… ─► é │  +-|>v ► ┼
└────────────┘
`, `
+------------+
| wait… ─► é |  +-|>v ► ┼
+------------+
`},
		{"a container with its title", func(d *Document) {
			mustBox(t, d, 0, 0, 14, 6, "vpc")
			mustBox(t, d, 2, 2, 8, 3, "db").Style = Rounded
		}, `
┌────────────┐
│ vpc        │
│ ╭──────╮   │
│ │  db  │   │
│ ╰──────╯   │
└────────────┘
`, `
+------------+
| vpc        |
| +------+   |
| |  db  |   |
| +------+   |
+------------+
`},
		{"text that starts and ends with blank cells", func(d *Document) {
			mustText(t, d, 5, 3, "   a\n  b c  \n")
		}, `
 a
b c
`, `
 a
b c
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(60, 12)
			tt.build(d)
			if got, want := PlainText(d.Shapes(), false), picture(tt.want); got != want {
				t.Errorf("as on screen:\n%s\nwant:\n%s", got, want)
			}
			if got, want := PlainText(d.Shapes(), true), picture(tt.ascii); got != want {
				t.Errorf("in ASCII:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// Some of the shapes are drawn as if they were the whole drawing: nothing
// of the others shows, not even where they joined, and the picture is as
// large as those shapes.
func TestPlainTextOfSomeShapes(t *testing.T) {
	d := nasty(t)
	say, path := d.Box(1), d.Box(2)
	if got, want := PlainText([]Shape{path}, true), picture(`
+--------------+
| C:\temp\new  |
|              |
+--------------+
`); got != want {
		t.Errorf("one box:\n%s\nwant:\n%s", got, want)
	}
	// With the line between them: it is still on both.
	some := []Shape{say, path, d.shapes[6]}
	if got, want := PlainText(some, false), picture(`
┌──────────────┐       ╔══════════════╗
│   say "hi"   ├──────►║ C:\temp\new  ║
│              │       ║              ║
└──────────────┘       ╚══════════════╝
`); got != want {
		t.Errorf("two boxes and their line:\n%s\nwant:\n%s", got, want)
	}
	if err := same(d, nasty(t)); err != nil {
		t.Errorf("making a picture changed the drawing: %v", err)
	}
}

// randomDrawing returns a drawing of boxes of all styles, lines with arrow
// heads and texts, anywhere on a canvas of 60 by 24. With plain set, what
// is typed in it is ASCII.
func randomDrawing(t *testing.T, rng *rand.Rand, plain bool) *Document {
	t.Helper()
	const w, h = 60, 24
	d := New(w, h)
	label := func() string {
		if plain {
			return randomLabel(rng)
		}
		return awkwardLabel(rng)
	}
	for i := 2 + rng.Intn(8); i > 0; i-- {
		a := Point{rng.Intn(w), rng.Intn(h)}
		b := Point{rng.Intn(w), rng.Intn(h)}
		switch rng.Intn(4) {
		case 0, 1:
			if box, err := d.AddBox(RectFromCorners(a, b)); err == nil {
				box.Label, box.Style = label(), Style(rng.Intn(5))
			}
		case 2:
			if l, err := d.AddLine(a, Point{b.X, a.Y}, b); err == nil {
				l.Ends[0].Arrow, l.Ends[1].Arrow = rng.Intn(2) == 0, rng.Intn(2) == 0
			}
		case 3:
			d.AddText(a, strings.TrimSpace(label()))
		}
	}
	d.AttachLines()
	return d
}

// asciiFor is what each character a drawing is made of becomes in ASCII.
func asciiFor(r rune) rune {
	switch {
	case strings.ContainsRune("─━═┄╼╾", r):
		return '-'
	case strings.ContainsRune("│┃║┆╽╿", r):
		return '|'
	case r >= 0x2500 && r <= 0x257F:
		return '+'
	}
	for i, from := range []rune("►◄▲▼…") {
		if r == from {
			return rune("><^v~"[i])
		}
	}
	return r
}

// Whatever the drawing: the picture in ASCII is the picture as on screen
// with every character of the drawing changed for its ASCII one, in the
// same place, and nothing but ASCII if nothing else was typed.
func TestPlainTextASCIIMatches(t *testing.T) {
	rng := rand.New(rand.NewSource(31))
	for round := 0; round < 2000; round++ {
		d := randomDrawing(t, rng, true)
		screen, ascii := PlainText(d.Shapes(), false), PlainText(d.Shapes(), true)
		if want := strings.Map(asciiFor, screen); ascii != want {
			t.Fatalf("round %d: in ASCII:\n%s\nwant:\n%s\nfrom:\n%s", round, ascii, want, screen)
		}
		for i := 0; i < len(ascii); i++ {
			if ascii[i] >= 0x80 || (ascii[i] < ' ' && ascii[i] != '\n') {
				t.Fatalf("round %d: byte %#x in the ASCII picture:\n%s", round, ascii[i], ascii)
			}
		}
	}
}

// With characters two cells wide and of several code points typed into
// it, the two pictures still have the same rows, each as many cells wide
// in one as in the other, with the same characters wherever one was typed.
func TestPlainTextKeepsWideCharactersInLine(t *testing.T) {
	rng := rand.New(rand.NewSource(32))
	// The characters of a row with the cell each starts in.
	type placed struct {
		at   int
		text string
	}
	typed := func(line string) (out []placed, width int) {
		for rs := []rune(line); len(rs) > 0; {
			n, w := cells.Next(rs)
			if rs[0] >= 0x80 && asciiFor(rs[0]) == rs[0] {
				out = append(out, placed{width, string(rs[:n])})
			}
			width += w
			rs = rs[n:]
		}
		return out, width
	}
	wide := 0
	for round := 0; round < 2000; round++ {
		d := randomDrawing(t, rng, false)
		screen := strings.Split(PlainText(d.Shapes(), false), "\n")
		ascii := strings.Split(PlainText(d.Shapes(), true), "\n")
		if len(screen) != len(ascii) {
			t.Fatalf("round %d: %d rows as on screen, %d in ASCII", round, len(screen), len(ascii))
		}
		for y := range screen {
			a, aw := typed(screen[y])
			b, bw := typed(ascii[y])
			if aw != bw || len(a) != len(b) {
				t.Fatalf("round %d: row %d is %q, %d cells, and in ASCII %q, %d cells", round, y, screen[y], aw, ascii[y], bw)
			}
			for i := range a {
				if a[i] != b[i] {
					t.Fatalf("round %d: row %d has %q at %d, and in ASCII %q at %d", round, y, a[i].text, a[i].at, b[i].text, b[i].at)
				}
				if cells.StringWidth(a[i].text) == 2 {
					wide++
				}
			}
		}
	}
	if wide < 1000 {
		t.Errorf("%d characters two cells wide in all the pictures, so those were hardly tried", wide)
	}
}

// The picture is made a band of rows at a time and only as wide as each
// band needs. It is the same picture as the whole drawing made at once,
// however narrow the bands.
func TestPlainTextInBands(t *testing.T) {
	defer func(n int) { bandCells = n }(bandCells)
	rng := rand.New(rand.NewSource(33))
	for round := 0; round < 600; round++ {
		d := randomDrawing(t, rng, round%2 == 0)
		for _, ascii := range []bool{false, true} {
			r := NewRaster(Extent(d.Shapes()))
			r.ascii = ascii
			r.Draw(d.Shapes(), nil)
			want := crop(r.Text())
			for _, n := range []int{1, 61, 250, 1 << 18} {
				bandCells = n
				if got := PlainText(d.Shapes(), ascii); got != want {
					t.Fatalf("round %d: %d cells at a time (ASCII %v):\n%s\nwant:\n%s", round, n, ascii, got, want)
				}
			}
		}
	}
}

// A few shapes far apart on the largest canvas there is are written out
// without drawing the hundred million cells between them.
func TestPlainTextOfAHugeCanvas(t *testing.T) {
	d := New(MaxSide, MaxSide)
	mustBox(t, d, 0, 0, 6, 3, "a")
	mustBox(t, d, MaxSide-6, MaxSide-3, 6, 3, "b")
	began := time.Now()
	got := PlainText(d.Shapes(), true)
	lines := strings.Split(got, "\n")
	if len(lines) != MaxSide+1 || lines[0] != "+----+" || lines[1] != "| a  |" ||
		lines[MaxSide-2] != strings.Repeat(" ", MaxSide-6)+"| b  |" || strings.Trim(lines[5000], " ") != "" {
		t.Errorf("%d lines, the first %q and %q, the one before last %q", len(lines), lines[0], lines[1], strings.TrimLeft(lines[MaxSide-2], " "))
	}
	if took := time.Since(began); took > 5*time.Second {
		t.Errorf("it took %v", took)
	}
}

func TestCrop(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"nothing", "", ""},
		{"blank lines only", "\n\n\n", ""},
		{"as it is", "ab\n c\n", "ab\n c\n"},
		{"blank lines around", "\n\nab\n\n c\n\n\n", "ab\n\n c\n"},
		{"blank columns in front", "   ab\n  c\n\n    d\n", " ab\nc\n\n  d\n"},
	}
	for _, tt := range tests {
		if got := crop(tt.in); got != tt.want {
			t.Errorf("%s: crop(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}
