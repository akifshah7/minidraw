package input

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Key
	}{
		{"letters", "ab", []Key{Char('a'), Char('b')}},
		{"utf-8", "é→漢", []Key{Char('é'), Char('→'), Char('漢')}},
		{"enter tab backspace", "\r\t\x7f\x08", []Key{{Code: Enter}, {Code: Tab}, {Code: Backspace}, {Code: Backspace}}},
		{"ctrl letters", "\x03\x11\x0a", []Key{{Code: Rune, Rune: 'c', Mod: Ctrl}, {Code: Rune, Rune: 'q', Mod: Ctrl}, {Code: Rune, Rune: 'j', Mod: Ctrl}}},
		{"arrows", "\x1b[A\x1b[B\x1b[C\x1b[D", []Key{{Code: Up}, {Code: Down}, {Code: Right}, {Code: Left}}},
		{"arrows in application mode", "\x1bOA\x1bOD", []Key{{Code: Up}, {Code: Left}}},
		{"shift arrow", "\x1b[1;2C", []Key{{Code: Right, Mod: Shift}}},
		{"alt arrow", "\x1b[1;3A", []Key{{Code: Up, Mod: Alt}}},
		{"ctrl arrow", "\x1b[1;5D", []Key{{Code: Left, Mod: Ctrl}}},
		{"ctrl shift arrow", "\x1b[1;6B", []Key{{Code: Down, Mod: Ctrl | Shift}}},
		{"delete", "\x1b[3~x\x1b[3;5~", []Key{{Code: Delete}, Char('x'), {Code: Delete}}},
		{"alt letter", "\x1bx", []Key{{Code: Rune, Rune: 'x', Mod: Alt}}},
		{"alt enter", "\x1b\r", []Key{{Code: Enter, Mod: Alt}}},
		{"esc then arrow", "\x1b\x1b[A", []Key{{Code: Esc}, {Code: Up}}},
		{"home and end", "\x1b[H\x1b[F\x1bOH\x1bOF\x1b[1~\x1b[4~\x1b[7~\x1b[8~", []Key{{Code: Home}, {Code: End}, {Code: Home}, {Code: End}, {Code: Home}, {Code: End}, {Code: Home}, {Code: End}}},
		{"ctrl home", "\x1b[1;5H", []Key{{Code: Home, Mod: Ctrl}}},
		{"keys the editor has no use for", "\x1b[5~\x1b[6~\x1b[Z\x1bOP\x00a", []Key{{}, {}, {}, {}, {}, Char('a')}},
		{"mouse button down", "\x1b[<0;13;6M", []Key{{Code: Press, X: 12, Y: 5}}},
		{"mouse button down in the top left corner", "a\x1b[<0;1;1Mb", []Key{Char('a'), {Code: Press}, Char('b')}},
		{"mouse button down far to the right", "\x1b[<0;400;200M", []Key{{Code: Press, X: 399, Y: 199}}},
		{"click", "\x1b[<0;13;6M\x1b[<0;13;6m", []Key{{Code: Press, X: 12, Y: 5}, {Code: Release, X: 12, Y: 5}}},
		// What a terminal sent for a short drag, one cell reported twice.
		{"drag", "\x1b[<0;31;9M\x1b[<32;32;9M\x1b[<32;32;9M\x1b[<32;33;9M\x1b[<32;34;9M\x1b[<0;34;9m", []Key{
			{Code: Press, X: 30, Y: 8}, {Code: Drag, X: 31, Y: 8}, {Code: Drag, X: 31, Y: 8}, {Code: Drag, X: 32, Y: 8}, {Code: Drag, X: 33, Y: 8}, {Code: Release, X: 33, Y: 8}}},
		{"mouse with ctrl, alt and shift", "\x1b[<16;2;3M\x1b[<8;2;3M\x1b[<28;2;3M\x1b[<48;2;3M\x1b[<4;2;3m", []Key{
			{Code: Press, X: 1, Y: 2, Mod: Ctrl}, {Code: Press, X: 1, Y: 2, Mod: Alt}, {Code: Press, X: 1, Y: 2, Mod: Shift | Alt | Ctrl},
			{Code: Drag, X: 1, Y: 2, Mod: Ctrl}, {Code: Release, X: 1, Y: 2, Mod: Shift}}},
		{"what else a mouse reports", "\x1b[<1;2;3M\x1b[<2;2;3M\x1b[<1;2;3m\x1b[<33;2;3M\x1b[<35;2;3M\x1b[<64;2;3M\x1b[<65;2;3M\x1b[<32;2;3mx", []Key{{}, {}, {}, {}, {}, {}, {}, {}, Char('x')}},
		{"mouse report that is not one", "\x1b[<0;2M\x1b[<0;0;3M\x1b[<;2;3M\x1b[<0;2;3;4M\x1b[0;2;3Mx", []Key{{}, {}, {}, {}, {}, Char('x')}},
		{"mouse as an older terminal reports it", "\x1b[M -&\x1b[M@.&\x1b[M#.&x", []Key{{Code: Press, X: 12, Y: 5}, {Code: Drag, X: 13, Y: 5}, {Code: Release, X: 13, Y: 5}, Char('x')}},
		{"older report of another button, of the wheel and of movement with no button", "\x1b[M!-&\x1b[M`-&\x1b[MC-&x", []Key{{}, {}, {}, Char('x')}},
		{"older report beyond column 95", "\x1b[M \xf0&x", []Key{{Code: Press, X: 207, Y: 5}, Char('x')}},
		{"paste", "a\x1b[200~two\r\nlines \x1b[A\x1b[201~b", []Key{Char('a'), {Code: Paste, Text: "two\r\nlines \x1b[A"}, Char('b')}},
		{"empty paste", "\x1b[200~\x1b[201~", []Key{{Code: Paste}}},
		{"invalid utf-8 is dropped", "a\xff\xfeb", []Key{Char('a'), Char('b')}},
		{"broken sequence is dropped", "\x1b[1;\x1b[Cx", []Key{{Code: Right}, Char('x')}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d Decoder
			got := d.Feed([]byte(tt.in))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Feed(%q)\n got %+v\nwant %+v", tt.in, got, tt.want)
			}
			if d.Pending() {
				t.Errorf("Feed(%q) left input pending", tt.in)
			}

			// However the bytes are split up on arrival, the keys are the same.
			for cut := 1; cut < len(tt.in); cut++ {
				var d Decoder
				got := d.Feed([]byte(tt.in[:cut]))
				got = append(got, d.Feed([]byte(tt.in[cut:]))...)
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("Feed(%q) then Feed(%q)\n got %+v\nwant %+v", tt.in[:cut], tt.in[cut:], got, tt.want)
				}
			}
		})
	}
}

func TestDecodeLoneEscNeedsFlush(t *testing.T) {
	var d Decoder
	if got := d.Feed([]byte("a\x1b")); !reflect.DeepEqual(got, []Key{Char('a')}) {
		t.Fatalf("Feed = %+v, want only the letter while Esc is ambiguous", got)
	}
	if !d.Pending() {
		t.Fatal("Pending() = false with a lone Esc held")
	}
	if got := d.Flush(); !reflect.DeepEqual(got, []Key{{Code: Esc}}) {
		t.Fatalf("Flush = %+v, want Esc", got)
	}
	if d.Pending() {
		t.Error("Pending() = true after Flush")
	}
	// The key after a flushed Esc is not mistaken for an Alt combination.
	if got := d.Feed([]byte("q")); !reflect.DeepEqual(got, []Key{Char('q')}) {
		t.Errorf("Feed after Flush = %+v, want q", got)
	}
}

func TestFlushDropsFragmentsButKeepsPaste(t *testing.T) {
	for _, frag := range []string{"\x1b[", "\x1b[1;", "\xe2\x86", "\x1b\xe2", "\x1b[<0;13", "\x1b[M", "\x1b[M -"} {
		var d Decoder
		if got := d.Feed([]byte(frag)); len(got) != 0 {
			t.Errorf("Feed(%q) = %+v, want nothing yet", frag, got)
		}
		if got := d.Flush(); len(got) != 0 {
			t.Errorf("Flush after %q = %+v, want the fragment dropped", frag, got)
		}
		if got := d.Feed([]byte("z")); !reflect.DeepEqual(got, []Key{Char('z')}) {
			t.Errorf("Feed after dropping %q = %+v, want z", frag, got)
		}
	}

	var d Decoder
	d.Feed([]byte("\x1b[200~half"))
	if d.Pending() {
		t.Error("Pending() = true in the middle of a paste; a timeout must not cut it short")
	}
	d.Flush()
	want := []Key{{Code: Paste, Text: "half and half"}}
	if got := d.Feed([]byte(" and half\x1b[201~")); !reflect.DeepEqual(got, want) {
		t.Errorf("paste across a Flush = %+v, want %+v", got, want)
	}
}

// Every key the editor acts on survives being encoded as a terminal would
// send it and decoded again.
func TestEncodeRoundTrip(t *testing.T) {
	var keys []Key
	for _, code := range []Code{Up, Down, Left, Right} {
		for mod := Mod(0); mod <= Shift|Alt|Ctrl; mod++ {
			keys = append(keys, Key{Code: code, Mod: mod})
		}
	}
	for _, code := range []Code{Enter, Tab, Backspace} {
		keys = append(keys, Key{Code: code}, Key{Code: code, Mod: Alt})
	}
	for _, r := range "aZ ~<é→漢" {
		keys = append(keys, Char(r), Key{Code: Rune, Rune: r, Mod: Alt})
	}
	for r := 'a'; r <= 'z'; r++ {
		if r != 'h' && r != 'i' && r != 'm' {
			keys = append(keys, Key{Code: Rune, Rune: r, Mod: Ctrl})
		}
	}
	keys = append(keys, Key{Code: Esc}, Key{Code: Delete}, Key{Code: Home}, Key{Code: End}, Key{Code: End, Mod: Shift},
		Key{Code: Paste, Text: "pasted\ntext"})
	for _, code := range []Code{Press, Drag, Release} {
		keys = append(keys, Key{Code: code}, Key{Code: code, X: 12, Y: 5}, Key{Code: code, X: 399, Y: 199},
			Key{Code: code, X: 3, Y: 4, Mod: Ctrl}, Key{Code: code, X: 3, Y: 4, Mod: Shift | Alt})
	}

	for _, k := range keys {
		b := Encode(k)
		if len(b) == 0 {
			t.Errorf("Encode(%+v) is empty", k)
			continue
		}
		var d Decoder
		got := append(d.Feed(b), d.Flush()...)
		if !reflect.DeepEqual(got, []Key{k}) {
			t.Errorf("Encode(%+v) = %q decodes to %+v", k, b, got)
		}
	}

	// Keys no terminal can send must not be encoded as some other key.
	for _, k := range []Key{
		{Code: Rune, Rune: 'a', Mod: Shift},
		{Code: Rune, Rune: 'm', Mod: Ctrl},
		{Code: Rune, Rune: '1', Mod: Ctrl},
		{Code: Enter, Mod: Ctrl},
		{Code: Esc, Mod: Alt},
		{Code: Delete, Mod: Shift},
		{Code: Rune, Rune: '\n'},
		{Code: Press, X: -1, Y: 2},
		{Code: Drag, X: 1, Y: -2},
		{Code: Release, X: -1, Y: -1},
		{Code: Unknown},
	} {
		if b := Encode(k); len(b) != 0 {
			t.Errorf("Encode(%+v) = %q, want nothing", k, b)
		}
	}
}

// Arbitrary bytes, arriving in arbitrary pieces, never crash the decoder or
// get it stuck holding input.
func TestDecodeGarbage(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	alphabet := []byte("\x1b\x1b\x1b[[O;~0125AaZ\r\x7f\xe2\x86\x92\xff\x00<<MMm")
	for round := 0; round < 2000; round++ {
		var d Decoder
		for i := 0; i < 20; i++ {
			chunk := make([]byte, rng.Intn(6))
			for j := range chunk {
				chunk[j] = alphabet[rng.Intn(len(alphabet))]
			}
			d.Feed(chunk)
			if rng.Intn(4) == 0 {
				d.Flush()
				if d.Pending() {
					t.Fatalf("round %d: still pending after Flush with %q held", round, d.buf)
				}
			}
		}
	}
}

func TestParseScript(t *testing.T) {
	key := func(k Key) Step { return Step{Key: k} }
	tests := []struct {
		in   string
		want []Step
	}{
		{"", nil},
		{"ab", []Step{key(Char('a')), key(Char('b'))}},
		{"a\nb\r\n", []Step{key(Char('a')), key(Char('b'))}},
		{"<Up><down><LEFT><Right>", []Step{key(Key{Code: Up}), key(Key{Code: Down}), key(Key{Code: Left}), key(Key{Code: Right})}},
		{"<Enter><Esc><BS><Tab><Del><Space>", []Step{key(Key{Code: Enter}), key(Key{Code: Esc}), key(Key{Code: Backspace}), key(Key{Code: Tab}), key(Key{Code: Delete}), key(Char(' '))}},
		{"<Home><End>", []Step{key(Key{Code: Home}), key(Key{Code: End})}},
		{"<lt>b<gt>", []Step{key(Char('<')), key(Char('b')), key(Char('>'))}},
		{"<S-Right><C-Up><A-Left><C-S-Down>", []Step{key(Key{Code: Right, Mod: Shift}), key(Key{Code: Up, Mod: Ctrl}), key(Key{Code: Left, Mod: Alt}), key(Key{Code: Down, Mod: Ctrl | Shift})}},
		{"<C-c><A-Enter><A-x>", []Step{key(Key{Code: Rune, Rune: 'c', Mod: Ctrl}), key(Key{Code: Enter, Mod: Alt}), key(Key{Code: Rune, Rune: 'x', Mod: Alt})}},
		{"<Right*3>", []Step{key(Key{Code: Right}), key(Key{Code: Right}), key(Key{Code: Right})}},
		{"<S-Down*2><x*2>", []Step{key(Key{Code: Down, Mod: Shift}), key(Key{Code: Down, Mod: Shift}), key(Char('x')), key(Char('x'))}},
		{"<Resize 100x30>q", []Step{{Resize: true, W: 100, H: 30}, key(Char('q'))}},
		{"<Click 12,5>s", []Step{key(Key{Code: Press, X: 12, Y: 5}), key(Key{Code: Release, X: 12, Y: 5}), key(Char('s'))}},
		{"<click 0, 0><C-Click 3,4>", []Step{key(Key{Code: Press}), key(Key{Code: Release}), key(Key{Code: Press, X: 3, Y: 4, Mod: Ctrl}), key(Key{Code: Release, X: 3, Y: 4, Mod: Ctrl})}},
		{"<Click 7,2*2>", []Step{key(Key{Code: Press, X: 7, Y: 2}), key(Key{Code: Release, X: 7, Y: 2}), key(Key{Code: Press, X: 7, Y: 2}), key(Key{Code: Release, X: 7, Y: 2})}},
		{"<Press 3,4><Drag 4,4><drag 5,4*2><A-Release 5,4>", []Step{key(Key{Code: Press, X: 3, Y: 4}), key(Key{Code: Drag, X: 4, Y: 4}), key(Key{Code: Drag, X: 5, Y: 4}), key(Key{Code: Drag, X: 5, Y: 4}), key(Key{Code: Release, X: 5, Y: 4, Mod: Alt})}},
		{"é→", []Step{key(Char('é')), key(Char('→'))}},
	}
	for _, tt := range tests {
		got, err := ParseScript(tt.in)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ParseScript(%q) = %+v, %v\nwant %+v", tt.in, got, err, tt.want)
		}
	}

	bad := []struct{ in, wantInErr string }{
		{"a<Up", "no closing >"},
		{"<Nope>", "<Nope>"},
		{"<>", "<>"},
		{"<Right*0>", "repeat count"},
		{"<Right*x>", "repeat count"},
		{"<X-Right>", "modifiers"},
		{"<S-a>", "cannot send"},
		{"<C-Enter>", "cannot send"},
		{"<Resize 0x10>", "WIDTHxHEIGHT"},
		{"<Resize big>", "WIDTHxHEIGHT"},
		{"<Click>", "<Click>"},
		{"<Click 3>", "COLUMN,ROW"},
		{"<Click 3,>", "COLUMN,ROW"},
		{"<Click -1,2>", "COLUMN,ROW"},
		{"<Click a,b>", "COLUMN,ROW"},
		{"<Click 3,4,5>", "COLUMN,ROW"},
		{"<Press>", "COLUMN,ROW"},
		{"<Drag 3>", "COLUMN,ROW"},
		{"<Release x,1>", "COLUMN,ROW"},
		{"<Presss 3,4>", "unknown key name"},
	}
	for _, tt := range bad {
		got, err := ParseScript(tt.in)
		if err == nil || !strings.Contains(err.Error(), tt.wantInErr) {
			t.Errorf("ParseScript(%q) = %+v, %v; want an error mentioning %q", tt.in, got, err, tt.wantInErr)
		}
	}
}
