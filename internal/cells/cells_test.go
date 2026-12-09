package cells

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// The code points that the tests name, since most cannot be told apart, or
// seen at all, in source.
const (
	acute  = "\u0301" // combining acute accent
	zwj    = "\u200d" // zero width joiner
	vs16   = "\ufe0f" // draw as an emoji
	tone   = "\U0001F3FD"
	woman  = "\U0001F469"
	laptop = "\U0001F4BB"
	rocket = "\U0001F680"
	jp     = "\U0001F1EF\U0001F1F5" // the two halves of a flag
	fr     = "\U0001F1EB\U0001F1F7"
)

// split returns the characters of s with | between them.
func split(s string) string {
	var out []string
	for rs := []rune(s); len(rs) > 0; {
		n, _ := Next(rs)
		out = append(out, string(rs[:n]))
		rs = rs[n:]
	}
	return strings.Join(out, "|")
}

func TestCharacters(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		want  string
		width int
	}{
		{"letters", "abc", "a|b|c", 3},
		{"a letter with its accent typed after it", "cafe" + acute + "s", "c|a|f|e" + acute + "|s", 5},
		{"the same letter as one code point", "café", "c|a|f|é", 4},
		{"several marks on one letter", "o" + acute + "\u0308x", "o" + acute + "\u0308|x", 2},
		{"Chinese, Japanese, Korean", "日本語かな한", "日|本|語|か|な|한", 12},
		{"full-width letters", "Ａ1", "Ａ|1", 3},
		{"an accent on a wide character", "日" + acute + "本", "日" + acute + "|本", 4},
		{"Korean in parts", "\u1112\u1161\u11ab\u1100", "\u1112\u1161\u11ab|\u1100", 4},
		{"a syllable with its final consonant apart", "\ud55c\u11ab", "\ud55c\u11ab", 2},
		{"emoji", rocket + "a", rocket + "|a", 3},
		{"a symbol drawn as an emoji", "\u2764" + vs16 + "x", "\u2764" + vs16 + "|x", 3},
		{"the same symbol as plain text", "\u2764x", "\u2764|x", 2},
		{"a skin tone", "\U0001F44D" + tone + "!", "\U0001F44D" + tone + "|!", 3},
		{"emoji joined into one", woman + zwj + laptop + "x", woman + zwj + laptop + "|x", 3},
		{"joined, with a skin tone", woman + tone + zwj + laptop, woman + tone + zwj + laptop, 2},
		{"a family of three", "\U0001F468" + zwj + woman + zwj + "\U0001F467", "\U0001F468" + zwj + woman + zwj + "\U0001F467", 2},
		{"a joiner with nothing after it", woman + zwj + "x", woman + zwj + "|x", 3},
		{"flags", jp + fr, jp + "|" + fr, 4},
		{"half a flag left over", jp + "\U0001F1EB", jp + "|\U0001F1EB", 4},
		{"a flag spelled out", "\U0001F3F4\U000E0067\U000E0062\U000E007F.", "\U0001F3F4\U000E0067\U000E0062\U000E007F|.", 3},
		{"a keycap", "1" + vs16 + "\u20e3" + "2", "1" + vs16 + "\u20e3|2", 3},
		{"new lines take no cell", "a\n\nb", "a|\n|\n|b", 2},
		{"a space with an accent is not a space", " " + acute, " " + acute, 1},
		{"nothing", "", "", 0},
	}
	for _, tt := range tests {
		if got := split(tt.text); got != tt.want {
			t.Errorf("%s: %q splits as %q, want %q", tt.name, tt.text, got, tt.want)
		}
		if got := StringWidth(tt.text); got != tt.width {
			t.Errorf("%s: %q is %d cells wide, want %d", tt.name, tt.text, got, tt.width)
		}
		if err := Check(tt.text); err != nil {
			t.Errorf("%s: Check(%q) = %v", tt.name, tt.text, err)
		}
	}
}

func TestNarrow(t *testing.T) {
	for _, r := range "aZ0 ~éßλЖ→─│┼…·░€" {
		if !Narrow(r) {
			t.Errorf("Narrow(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{'\n', '\t', 0, 0x1b, 0x7f, '漢', 'か', '한', 'Ａ', '😀', '⚡', 0x0301, 0x200b, 0xfffe} {
		if Narrow(r) {
			t.Errorf("Narrow(%q) = true, want false", r)
		}
	}
}

func TestCheck(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"a tab", "a\tb", `character '\t' cannot be shown`},
		{"an escape", "a\x1bb", `character '\x1b' cannot be shown`},
		{"a carriage return", "a\r\nb", `character '\r' cannot be shown`},
		{"an accent first", acute + "a", `character U+0301 has nothing before it to go on`},
		{"an accent after a new line", "a\n" + acute, "has nothing before it to go on"},
		{"a joiner after a letter", "a" + zwj + "b", `character U+200D has nothing before it to go on`},
		{"a zero width space", "a\u200bb", `character '\u200b' cannot be shown`},
		{"a mark that changes the direction of text", "a\u202eb", `character '\u202e' cannot be shown`},
		{"a byte order mark", "\ufeffa", `character '\ufeff' cannot be shown`},
		{"a line separator", "a\u2028b", `character '\u2028' cannot be shown`},
		{"a vowel sign with a cell of its own", "\u0915\u093e", `character 'ा' cannot be shown`},
		{"a Korean vowel with no consonant", "a\u1161", `character U+1161 has nothing before it to go on`},
		{"a code point that is not a character", "a\U0001FFFEb", `cannot be shown`},
		{"private use", "\ue000", `cannot be shown`},
	}
	for _, tt := range tests {
		err := Check(tt.text)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: Check(%q) = %v, want an error with %q", tt.name, tt.text, err, tt.want)
		}
	}
}

func TestMovingByCharacter(t *testing.T) {
	text := []rune("a" + "e" + acute + "日" + woman + zwj + laptop + jp + fr + "\nz")
	// Where the characters start, and the end.
	want := []int{0, 1, 3, 4, 7, 9, 11, 12, 13}
	var starts []int
	for i := 0; i < len(text); i = After(text, i) {
		starts = append(starts, i)
	}
	starts = append(starts, len(text))
	if len(starts) != len(want) {
		t.Fatalf("characters start at %v, want %v", starts, want)
	}
	for i := range want {
		if starts[i] != want[i] {
			t.Fatalf("characters start at %v, want %v", starts, want)
		}
	}
	for i := 0; i <= len(text); i++ {
		// The start of the character before i, and where i snaps to.
		before, snap := 0, len(text)
		for _, s := range want {
			if s < i {
				before = s
			}
		}
		for j := len(want) - 1; j >= 0 && want[j] >= i; j-- {
			snap = want[j]
		}
		if got := Before(text, i); got != before {
			t.Errorf("Before(%d) = %d, want %d", i, got, before)
		}
		if got := Snap(text, i); got != snap {
			t.Errorf("Snap(%d) = %d, want %d", i, got, snap)
		}
	}
	if got := After(text, len(text)); got != len(text) {
		t.Errorf("After the end = %d, want %d", got, len(text))
	}
}

func TestIndexAndClip(t *testing.T) {
	row := []rune("a日e" + acute + "b") // cells: a, 日日, é, b
	for cell, want := range []int{0, 1, 1, 2, 4, 5, 5} {
		if got := Index(row, cell); got != want {
			t.Errorf("Index(%d) = %d, want %d", cell, got, want)
		}
	}
	if got := Index(row, -3); got != 0 {
		t.Errorf("Index(-3) = %d, want 0", got)
	}
	for width, want := range []string{"", "a", "a", "a日", "a日e" + acute, "a日e" + acute + "b", "a日e" + acute + "b"} {
		if got := string(Clip(row, width)); got != want {
			t.Errorf("Clip(%d) = %q, want %q", width, got, want)
		}
	}
}

func TestFitsAndJoins(t *testing.T) {
	tests := []struct {
		name   string
		before string
		r      rune
		fits   bool
		joins  bool
	}{
		{"a letter", "ab", 'c', true, false},
		{"a letter first", "", 'c', true, false},
		{"an accent on a letter", "e", 0x301, true, true},
		{"an accent on an accent", "e" + acute, 0x308, true, true},
		{"an accent with nothing before it", "", 0x301, false, false},
		{"an accent after a new line", "a\n", 0x301, false, false},
		{"a new line", "a", '\n', true, false},
		{"a wide character", "a", '日', true, false},
		{"a joiner after an emoji", woman, 0x200d, true, true},
		{"an emoji after a joiner", woman + zwj, 0x1F4BB, true, true},
		{"a joiner after a letter", "a", 0x200d, false, false},
		{"the second half of a flag", "\U0001F1EF", 0x1F1F5, true, true},
		{"a third half", jp, 0x1F1EB, true, false},
		{"a tab", "a", '\t', false, false},
		{"a zero width space", "a", 0x200b, false, false},
	}
	for _, tt := range tests {
		before := []rune(tt.before)
		if got := Fits(before, tt.r); got != tt.fits {
			t.Errorf("%s: Fits = %v, want %v", tt.name, got, tt.fits)
		}
		if got := Joins(before, tt.r); got != tt.joins {
			t.Errorf("%s: Joins = %v, want %v", tt.name, got, tt.joins)
		}
		if string(before) != tt.before {
			t.Errorf("%s: the text before was changed to %q", tt.name, string(before))
		}
	}
}

func TestCertain(t *testing.T) {
	for _, s := range []string{"a", "é", "e" + acute, "日", "한", "\u1112\u1161\u11ab", "Ａ", "─", "\u2764"} {
		if !Certain([]rune(s)) {
			t.Errorf("Certain(%q) = false, want true", s)
		}
	}
	for _, s := range []string{rocket, "\u2764" + vs16, "⚡", jp, woman + zwj + laptop, "1" + vs16 + "\u20e3", "1\u20e3"} {
		if Certain([]rune(s)) {
			t.Errorf("Certain(%q) = true, want false", s)
		}
	}
}

// awkward are the code points that make characters out of several, mixed
// with ordinary ones.
var awkward = []rune{
	'a', 'b', ' ', '\n', 'é', 0x301, 0x308, '日', '한', 0x1100, 0x1161, 0x11ab,
	0x200d, 0xfe0f, 0x2764, 0x1F469, 0x1F4BB, 0x1F3FD, 0x1F1EF, 0x1F1F5, 0x1F3F4,
	0xE0067, 0x20e3, '1',
}

// checkText reports what is wrong with the way rs is split into
// characters: they cover it without overlapping, every position is in
// exactly one, each is one or two cells or a new line, and Before, After
// and Snap agree with them.
func checkText(rs []rune) error {
	var starts []int
	width := 0
	for i := 0; i < len(rs); {
		n, w := Next(rs[i:])
		if n < 1 || i+n > len(rs) || w < 0 || w > 2 || (w == 0) != (rs[i] == '\n') {
			return fmt.Errorf("Next at %d = %d runes, %d cells", i, n, w)
		}
		starts = append(starts, i)
		width += w
		i += n
	}
	if got := Width(rs); got != width {
		return fmt.Errorf("Width = %d, want %d", got, width)
	}
	if got := StringWidth(string(rs)); got != width && utf8.ValidString(string(rs)) {
		return fmt.Errorf("StringWidth = %d, want %d", got, width)
	}
	for k, s := range starts {
		end := len(rs)
		if k+1 < len(starts) {
			end = starts[k+1]
		}
		if got := After(rs, s); got != end {
			return fmt.Errorf("After(%d) = %d, want %d", s, got, end)
		}
		for i := s + 1; i <= end; i++ {
			if got := Before(rs, i); got != s {
				return fmt.Errorf("Before(%d) = %d, want %d", i, got, s)
			}
		}
		for i := s + 1; i < end; i++ {
			if got := Snap(rs, i); got != end {
				return fmt.Errorf("Snap(%d) = %d, want %d", i, got, end)
			}
		}
		if got := Snap(rs, s); got != s {
			return fmt.Errorf("Snap(%d) = %d, want %d", s, got, s)
		}
	}
	for cell := -1; cell <= width+1; cell++ {
		i := Index(rs, cell)
		if i < len(rs) && Snap(rs, i) != i {
			return fmt.Errorf("Index(%d) = %d, inside a character", cell, i)
		}
		if got := Width(Clip(rs, cell)); got > max(cell, 0) {
			return fmt.Errorf("Clip(%d) is %d cells", cell, got)
		}
	}
	return nil
}

func TestRandomText(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for round := 0; round < 20000; round++ {
		rs := make([]rune, rng.Intn(12))
		for i := range rs {
			rs[i] = awkward[rng.Intn(len(awkward))]
		}
		if err := checkText(rs); err != nil {
			t.Fatalf("%+q: %v", string(rs), err)
		}
	}
}

// FuzzText looks for text that is split into characters wrongly, or that
// Check accepts though it has something in it that takes no cell.
func FuzzText(f *testing.F) {
	f.Add("cafe\u0301 日本語 🚀")
	f.Add(woman + zwj + laptop + jp + fr + "1" + vs16 + "\u20e3")
	f.Add("a\n\u0301\t\u200b\u1112\u1161\u11ab")
	f.Fuzz(func(t *testing.T, s string) {
		rs := []rune(s)
		if len(rs) > 300 {
			return // checkText looks at every position from every other
		}
		if err := checkText(rs); err != nil {
			t.Fatalf("%+q: %v", s, err)
		}
		if Check(s) != nil {
			return
		}
		// Text that is accepted has no character without a cell but the
		// new line, and can be built by typing it.
		var typed []rune
		for i := 0; i < len(rs); {
			n, w := Next(rs[i:])
			if w == 0 && rs[i] != '\n' {
				t.Fatalf("%+q is accepted, with a character of no cells at %d", s, i)
			}
			i += n
		}
		for _, r := range rs {
			if !Fits(typed, r) {
				t.Fatalf("%+q is accepted, but %q does not fit after %+q", s, r, string(typed))
			}
			typed = append(typed, r)
		}
	})
}

// Text built one code point at a time, taking only what Fits, is text that
// Check accepts, as typing relies on.
func TestWhatFitsIsAccepted(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	all := append([]rune{'\t', 0x200b, 0x93e}, awkward...)
	for round := 0; round < 20000; round++ {
		var rs []rune
		for i := rng.Intn(12); i > 0; i-- {
			r := all[rng.Intn(len(all))]
			if !Fits(rs, r) {
				if err := Check(string(append(rs[:len(rs):len(rs)], r))); err == nil {
					t.Fatalf("%q does not fit after %q, but Check accepts them together", r, string(rs))
				}
				continue
			}
			rs = append(rs, r)
		}
		if err := Check(string(rs)); err != nil {
			t.Fatalf("%q was built of what fits, but Check says %v", string(rs), err)
		}
	}
}
