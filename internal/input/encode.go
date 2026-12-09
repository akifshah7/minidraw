package input

import "fmt"

// Encode returns the bytes an xterm-style terminal sends for k, so that a
// scripted key can go through the same decoding as a real one. Keys a
// terminal cannot send encode to nothing. What the mouse does is encoded
// as a terminal reports it with mouse reporting on (term.Enter).
func Encode(k Key) []byte {
	alt := func(b ...byte) []byte {
		if k.Mod&Alt != 0 {
			return append([]byte{esc}, b...)
		}
		return b
	}
	switch k.Code {
	case Up, Down, Left, Right, Home, End:
		final := map[Code]byte{Up: 'A', Down: 'B', Right: 'C', Left: 'D', Home: 'H', End: 'F'}[k.Code]
		if k.Mod == 0 {
			return []byte{esc, '[', final}
		}
		return fmt.Appendf(nil, "\x1b[1;%d%c", 1+int(k.Mod), final)
	case Paste:
		if k.Mod != 0 {
			return nil
		}
		return []byte(pasteStart + k.Text + pasteEnd)
	case Esc:
		if k.Mod != 0 {
			return nil
		}
		return []byte{esc}
	case Delete:
		if k.Mod != 0 {
			return nil
		}
		return []byte("\x1b[3~")
	case Press, Drag, Release:
		if k.X < 0 || k.Y < 0 {
			return nil
		}
		button, final := 0, 'M'
		switch k.Code {
		case Drag:
			button = mouseMoved
		case Release:
			final = 'm'
		}
		if k.Mod&Shift != 0 {
			button |= mouseShift
		}
		if k.Mod&Alt != 0 {
			button |= mouseAlt
		}
		if k.Mod&Ctrl != 0 {
			button |= mouseCtrl
		}
		return fmt.Appendf(nil, "\x1b[<%d;%d;%d%c", button, k.X+1, k.Y+1, final)
	}

	// The remaining keys are single bytes or characters. Shift is already
	// part of the character, and Ctrl only exists for letters.
	if k.Mod&Shift != 0 {
		return nil
	}
	if k.Mod&Ctrl != 0 {
		// Ctrl with h, i and m are the bytes of Backspace, Tab and Enter.
		if k.Code != Rune || k.Rune < 'a' || k.Rune > 'z' || k.Rune == 'h' || k.Rune == 'i' || k.Rune == 'm' {
			return nil
		}
		return alt(byte(k.Rune - 'a' + 1))
	}
	switch k.Code {
	case Rune:
		if k.Rune < 0x20 || k.Rune == 0x7f {
			return nil
		}
		return alt([]byte(string(k.Rune))...)
	case Enter:
		return alt('\r')
	case Tab:
		return alt('\t')
	case Backspace:
		return alt(0x7f)
	}
	return nil
}
