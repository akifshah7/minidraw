package diagram

import (
	"math/rand"
	"strings"
	"testing"
)

// Code points that cannot be told apart, or seen at all, in source.
const (
	acute = "\u0301"   // combining acute accent: "e" + acute is é
	coder = "👩\u200d💻" // two emoji joined into one by a zero width joiner
	heart = "\u2764\ufe0f"
)

func TestWrapByCells(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  string
	}{
		{"wide characters count for two cells", "日本語 かな", 5, "日本|語|かな"},
		{"a row never takes half a character", "日本語", 3, "日|本|語"},
		{"an accent stays with its letter", "cafe" + acute + " au lait", 4, "cafe" + acute + "|au|lait"},
		{"and takes no cell", "abce" + acute + "f", 4, "abce" + acute + "|f"},
		{"an emoji in parts is not broken", "a" + coder + "b", 2, "a|" + coder + "|b"},
		{"a flag is not broken", "🇯🇵🇫🇷🇯🇵", 4, "🇯🇵🇫🇷|🇯🇵"},
		{"a character wider than the row has a row to itself", "a日b", 1, "a|日|b"},
		{"a space with an accent on it is not a break", "ab " + acute + "cd", 4, "ab " + acute + "c|d"},
	}
	for _, tt := range tests {
		if got := rowTexts(tt.text, wrap([]rune(tt.text), tt.width)); got != tt.want {
			t.Errorf("%s: wrap(%q, %d) = %q, want %q", tt.name, tt.text, tt.width, got, tt.want)
		}
	}
}

// Labels with characters of two cells, or of several code points, are
// centred, broken and cut by the cells they take, and the border stays in
// line. The pictures look right in a terminal, where 日 is two cells.
func TestWideLabels(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		label string
		want  string
		cut   string
	}{
		{"centred by its cells", 10, 3, "日本語", `
┌────────┐
│ 日本語 │
└────────┘
`, ""},
		{"the spare cell is on the right", 9, 3, "日本語", `
┌───────┐
│日本語 │
└───────┘
`, ""},
		{"an accent takes no cell", 8, 3, "cafe" + acute, `
┌──────┐
│ cafe` + acute + ` │
└──────┘
`, ""},
		{"emoji and a line break", 10, 4, "🚀 go\n" + coder + heart, `
┌────────┐
│ 🚀 go  │
│  ` + coder + heart + `  │
└────────┘
`, ""},
		{"broken where the row is full", 8, 5, "日本語かな", `
┌──────┐
│日本語│
│ かな │
│      │
└──────┘
`, ""},
		{"the mark takes the place of a whole character", 8, 4, "日本語 かな書き", `
┌──────┐
│日本語│
│かな… │
└──────┘
`, "書き"},
		{"the mark has a cell to itself", 9, 3, "日本語 かな", `
┌───────┐
│日本語…│
└───────┘
`, "かな"},
		{"no room for a wide character at all", 3, 3, "日", `
┌─┐
│…│
└─┘
`, "日"},
		{"nothing shows after a character that has no room", 3, 5, "a日b", `
┌─┐
│a│
│…│
│ │
└─┘
`, "日b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cut string
			got := render(t, tt.w, tt.h, func(d *Document) {
				cut = d.LabelLayout(mustBox(t, d, 0, 0, tt.w, tt.h, tt.label)).Cut()
			})
			if want := picture(tt.want); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if cut != tt.cut {
				t.Errorf("Cut() = %q, want %q", cut, tt.cut)
			}
		})
	}
}

// A title gives up its margin cell to save a row, but not if that leaves
// a character with no room.
func TestWideTitle(t *testing.T) {
	got := render(t, 12, 7, func(d *Document) {
		mustBox(t, d, 0, 0, 12, 7, "日本語かな")
		mustBox(t, d, 2, 3, 6, 3, "")
	})
	want := picture(`
┌──────────┐
│日本語かな│
│          │
│ ┌────┐   │
│ │    │   │
│ └────┘   │
└──────────┘
`)
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	got = render(t, 4, 5, func(d *Document) {
		mustBox(t, d, 0, 0, 4, 5, "日")
		mustBox(t, d, 1, 2, 2, 2, "")
	})
	want = picture(`
┌──┐
│日│
│┌┐│
│└┘│
└──┘
`)
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWideLabelScrolled(t *testing.T) {
	b := &Box{Rect: Rect{X: 0, Y: 0, W: 6, H: 3}, Label: "日本\n語か\nなだ"}
	tests := []struct {
		top  int
		want PlacedText
	}{
		{0, PlacedText{Point{1, 1}, "日…"}},
		// The first mark is in the second cell of the character it stands
		// for, so the rest of the row has not moved.
		{1, PlacedText{Point{2, 1}, "……"}},
		{2, PlacedText{Point{2, 1}, "…だ"}},
	}
	for _, tt := range tests {
		got := b.LabelLayout(0, tt.top).Placed()
		if len(got) != 1 || got[0] != tt.want {
			t.Errorf("from row %d: placed %+v, want %+v", tt.top, got, tt.want)
		}
	}
	// A wider box has a cell either side for the marks.
	b.Rect.W = 8
	if got := b.LabelLayout(0, 1).Placed(); len(got) != 1 || got[0] != (PlacedText{Point{1, 1}, "…語か…"}) {
		t.Errorf("in the wider box: placed %+v", got)
	}
}

// The cell of each position in a label counts the cells of the characters
// before it, and a position after an accent is that of its letter's end.
func TestWideLabelCells(t *testing.T) {
	b := &Box{Rect: Rect{X: 0, Y: 0, W: 12, H: 3}, Label: "a日e" + acute + "🚀"}
	l := b.LabelLayout(0, 0) // six cells in an inside of ten: from column 3
	for pos, want := range []int{3, 4, 6, 7, 7, 9} {
		if got := l.Cell(pos); got != (Point{want, 1}) {
			t.Errorf("Cell(%d) = %v, want column %d", pos, got, want)
		}
	}
}

func TestWideText(t *testing.T) {
	d := New(20, 6)
	text := mustText(t, d, 2, 1, "a日\ncafe"+acute)
	if got, want := text.Bounds(), (Rect{2, 1, 4, 2}); got != want {
		t.Errorf("Bounds() = %v, want %v", got, want)
	}
	if got, want := text.Caret(), (Point{6, 2}); got != want {
		t.Errorf("Caret() = %v, want %v", got, want)
	}
	on := []Point{{2, 1}, {3, 1}, {4, 1}, {2, 2}, {5, 2}}
	off := []Point{{1, 1}, {5, 1}, {6, 2}, {2, 0}, {2, 3}}
	for _, p := range on {
		if !text.Contains(p) {
			t.Errorf("Contains(%v) = false, want true", p)
		}
	}
	for _, p := range off {
		if text.Contains(p) {
			t.Errorf("Contains(%v) = true, want false", p)
		}
	}
	// Both cells of the character pick the text.
	if got := d.TopAt(Point{4, 1}, func(Shape) bool { return true }); got != text {
		t.Errorf("the right half of 日 picks %v, want the text", got)
	}
	// Wide text has to stay on the canvas like any other.
	if _, err := d.AddText(Point{17, 0}, "日本"); err != ErrOutside {
		t.Errorf("AddText of four cells at column 17 of 20: %v, want %v", err, ErrOutside)
	}
	if _, err := d.AddText(Point{16, 0}, "日本"); err != nil {
		t.Errorf("AddText of four cells at column 16 of 20: %v", err)
	}
}

// A character two cells wide is in the left of its cells, and the right
// one shows nothing of its own.
func TestWideCells(t *testing.T) {
	d := New(12, 3)
	mustText(t, d, 1, 1, "a日e"+acute)
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	want := []struct {
		x    int
		text string
		half Half
	}{
		{0, " ", 0}, {1, "a", 0}, {2, "日", LeftHalf}, {3, "", RightHalf}, {4, "e" + acute, 0}, {5, " ", 0},
	}
	for _, w := range want {
		c := r.At(Point{w.x, 1})
		if c.Text() != w.text || c.Half != w.half {
			t.Errorf("cell %d shows %q, half %d; want %q, half %d", w.x, c.Text(), c.Half, w.text, w.half)
		}
	}
	if got := r.At(Point{3, 1}).Rune(); got != 0 {
		t.Errorf("the right half has rune %q, want none", got)
	}
}

// Half a character is never shown: what is written over one half takes
// the other away, and a box that hides one half hides both.
func TestHalfCharacters(t *testing.T) {
	tests := []struct {
		name  string
		build func(d *Document)
		want  string
	}{
		{"text over the right half", func(d *Document) {
			mustLine(t, d, Point{0, 1}, Point{9, 1})
			mustText(t, d, 2, 1, "日本")
			mustText(t, d, 3, 1, "x")
		}, `

───x本────

`},
		{"text over the left half", func(d *Document) {
			mustLine(t, d, Point{0, 1}, Point{9, 1})
			mustText(t, d, 2, 1, "日本")
			mustText(t, d, 4, 1, "x")
		}, `

──日x─────

`},
		{"a wide character over the halves of two", func(d *Document) {
			mustText(t, d, 2, 1, "日本")
			mustText(t, d, 3, 1, "語")
		}, `

   語

`},
		{"a box over half of a character in a label", func(d *Document) {
			mustBox(t, d, 0, 0, 10, 3, "日本語")
			mustBox(t, d, 5, 0, 5, 3, "")
		}, `
┌────┬───┐
│ 日 │   │
└────┴───┘
`},
		{"a mark put on one half", func(d *Document) {
			mustText(t, d, 2, 1, "日本")
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(10, 3)
			tt.build(d)
			r := NewRaster(d.Bounds())
			r.DrawAll(d)
			want := picture(tt.want)
			if tt.want == "" {
				r.Mark(Point{5, 1}, '*', 1)
				want = "\n  日 *\n\n"
			}
			if got := r.Text(); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// A raster that ends in the middle of a character shows a blank for the
// half it has.
func TestWideAtTheEdgeOfARaster(t *testing.T) {
	d := New(12, 2)
	mustText(t, d, 1, 0, "日本語")
	for _, tt := range []struct {
		area Rect
		want string
	}{
		{Rect{0, 0, 12, 1}, " 日本語\n"},
		{Rect{2, 0, 10, 1}, " 本語\n"},
		{Rect{0, 0, 4, 1}, " 日\n"},
		{Rect{2, 0, 4, 1}, " 本\n"},
		{Rect{2, 0, 1, 1}, "\n"},
	} {
		r := NewRaster(tt.area)
		r.DrawAll(d)
		if got := r.Text(); got != tt.want {
			t.Errorf("area %v shows %q, want %q", tt.area, got, tt.want)
		}
	}
}

// nasty is a drawing with what could trip a file up in its labels and
// text: quotes, backslashes, a backslash before an n, line breaks, words
// of the file's own, an accent kept apart from its letter, and characters
// two cells wide. Two of its boxes are joined by a connector.
func nasty(t *testing.T) *Document {
	t.Helper()
	d := New(70, 20)
	mustBox(t, d, 1, 1, 16, 4, `say "hi"`)
	mustBox(t, d, 24, 1, 16, 4, `C:\temp\new`).Style = Double
	mustBox(t, d, 46, 1, 12, 5, "two\nlines\\")
	mustBox(t, d, 1, 8, 16, 4, "cafe"+acute+" café").Style = Rounded
	mustBox(t, d, 24, 8, 16, 5, "日本語 かな\n한글 Ａ")
	mustBox(t, d, 46, 8, 16, 5, "🚀 "+coder+heart+"\n🇯🇵 👍🏽").Style = Heavy
	arrow := mustLine(t, d, Point{16, 2}, Point{24, 2})
	arrow.Ends[1].Arrow = true
	mustLine(t, d, Point{31, 4}, Point{31, 8})
	mustText(t, d, 2, 15, "\"\\\" end\nbox 9 at 1,1 label \"x\"\n  # 日本 \\n e"+acute)
	if n := d.AttachLines(); n != 4 {
		t.Fatalf("AttachLines attached %d ends, want 4:\n%s", n, draw(d))
	}
	return d
}

// nastyFile is the file of nasty, with the code points that do not show
// written out.
const nastyFile = "minidraw 1\n" +
	"canvas 70x20\n" +
	"\n" +
	`box 1 at 1,1 size 16x4 label "say \"hi\""` + "\n" +
	`box 2 at 24,1 size 16x4 style double label "C:\\temp\\new"` + "\n" +
	`box 3 at 46,1 size 12x5 label "two\nlines\\"` + "\n" +
	`box 4 at 1,8 size 16x4 style rounded label "cafe` + "\u0301" + ` café"` + "\n" +
	`box 5 at 24,8 size 16x5 label "日本語 かな\n한글 Ａ"` + "\n" +
	`box 6 at 46,8 size 16x5 style heavy label "🚀 👩` + "\u200d" + `💻❤` + "\ufe0f" + `\n🇯🇵 👍🏽"` + "\n" +
	`line 7 from 16,2 on box 1 to 24,2 on box 2 arrow` + "\n" +
	`line 8 from 31,4 on box 2 to 31,8 on box 5` + "\n" +
	`text 9 at 2,15 "\"\\\" end\nbox 9 at 1,1 label \"x\"\n  # 日本 \\n e` + "\u0301" + `"` + "\n" +
	"end\n"

func TestNastyContentIsKept(t *testing.T) {
	d := nasty(t)
	file := d.Encode()
	if string(file) != nastyFile {
		t.Fatalf("Encode:\n%s\nwant:\n%s", file, nastyFile)
	}
	back, err := Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := same(back, d); err != nil {
		t.Error(err)
	}
	if again := back.Encode(); string(again) != nastyFile {
		t.Errorf("saved again:\n%s\nwant:\n%s", again, nastyFile)
	}
	if got, want := draw(back), draw(d); got != want {
		t.Errorf("read back it is drawn:\n%s\nwant:\n%s", got, want)
	}
	// Nothing is made tidier on the way: the accent typed after its
	// letter and the letter that came with one are still two spellings.
	if label := back.Box(4).Label; label != "cafe\u0301 caf\u00e9" {
		t.Errorf("the label came back as %+q", label)
	}
	if label := back.Box(2).Label; label != `C:\temp\new` {
		t.Errorf("the label came back as %q", label)
	}
}

// Whatever is in a label or a text, the file gives it back code point for
// code point, and is the same file when saved again.
func TestRandomContentIsKept(t *testing.T) {
	rng := rand.New(rand.NewSource(21))
	parts := []string{
		"a", "b", " ", " ", "\n", `"`, `"`, `\`, `\`, "n", "#", "end", "label", "'",
		"é", "e" + acute, "日", "本", "한", "🚀", coder, heart, "🇯🇵", "👍🏽", "│", "…",
	}
	content := func() string {
		var sb strings.Builder
		for n := 1 + rng.Intn(12); n > 0; n-- {
			sb.WriteString(parts[rng.Intn(len(parts))])
		}
		return sb.String()
	}
	for round := 0; round < 5000; round++ {
		d := New(200, 40)
		label, text := content(), content()
		mustBox(t, d, 1, 1, 30, 10, label)
		if strings.TrimSpace(text) != "" {
			mustText(t, d, 40, 2, text)
		}
		if err := checkSaved(d); err != nil {
			t.Fatalf("label %+q, text %+q: %v", label, text, err)
		}
		back, err := Decode(d.Encode())
		if err != nil || back.Box(1).Label != label {
			t.Fatalf("label %+q came back as %+q (%v)", label, back.Box(1).Label, err)
		}
	}
}
