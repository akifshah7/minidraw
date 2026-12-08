// Package input describes key presses and converts them to and from the
// bytes a terminal sends, and from a written notation used to script the
// editor.
package input

// Code says which key was pressed.
type Code int

const (
	// Unknown is a key or escape sequence the editor has no use for.
	Unknown Code = iota
	// Rune is a character key; Key.Rune holds the character.
	Rune
	Up
	Down
	Left
	Right
	Enter
	Esc
	Backspace
	Tab
	// Paste is text pasted into the terminal in one go; Key.Text holds it.
	Paste
	// Delete is the Delete key, not Backspace.
	Delete
	Home
	End
)

// Mod is a set of modifier keys held with a key.
type Mod uint8

const (
	Shift Mod = 1 << iota
	Alt
	Ctrl
)

// Key is one key press.
type Key struct {
	Code Code
	Rune rune
	Mod  Mod
	Text string
}

// Char returns the key for typing r.
func Char(r rune) Key { return Key{Code: Rune, Rune: r} }

// Is reports whether k is the character r typed with exactly the modifiers
// mod.
func (k Key) Is(r rune, mod Mod) bool {
	return k.Code == Rune && k.Rune == r && k.Mod == mod
}
