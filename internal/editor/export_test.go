package editor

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
