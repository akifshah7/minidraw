// Package input describes key presses and what the mouse does and converts them
// to and from the bytes a terminal sends, and from a written notation used
// to script the editor.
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
	// Press is the left mouse button going down on a cell of the screen;
	// Key.X and Key.Y say which.
	Press
	// Drag is the mouse moved to another cell with the left button held
	// down. A terminal may report the same cell more than once.
	Drag
	// Release is the left mouse button let go.
	Release
)

// Mod is a set of modifier keys held with a key.
type Mod uint8

const (
	Shift Mod = 1 << iota
	Alt
	Ctrl
)

// Key is one key press, or one thing the mouse did: its left button
// pressed, moved while held, or let go.
type Key struct {
	Code Code
	Rune rune
	Mod  Mod
	Text string
	// X and Y are the column and row of the screen that the mouse was on
	// at a Press, a Drag or a Release, counted from 0,0 in the top left
	// corner.
	X, Y int
}

// Char returns the key for typing r.
func Char(r rune) Key { return Key{Code: Rune, Rune: r} }

// Is reports whether k is the character r typed with exactly the modifiers
// mod.
func (k Key) Is(r rune, mod Mod) bool {
	return k.Code == Rune && k.Rune == r && k.Mod == mod
}
