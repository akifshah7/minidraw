package editor

import "minidraw/internal/input"

// SetMaxHistory makes undo keep n changes for the length of a test and
// returns the function that puts back how many it keeps.
func SetMaxHistory(n int) (restore func()) {
	was := maxHistory
	maxHistory = n
	return func() { maxHistory = was }
}

// HistoryLimit is how many changes undo keeps in a drawing of so many
// shapes.
func HistoryLimit(shapes int) int { return historyLimit(shapes) }

// StepKnown reports whether the step that the arrow key k asks of the move
// that is going on was worked out ahead, so that the key is acted on at
// once.
func (e *Editor) StepKnown(k input.Key) bool {
	dx, dy, ok := arrow(k)
	return ok && e.mode == Move && e.grab.drag.Ready(dx, dy)
}
