package diagram

import "minidraw/internal/cells"

// CheckContent reports whether s can be the content of a text or a label:
// characters that can be shown, each in one cell or two, with newlines
// between lines. See package cells for what a character is.
func CheckContent(s string) error { return cells.Check(s) }
