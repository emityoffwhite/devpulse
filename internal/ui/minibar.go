package ui

import "strings"

const miniBarWidth = 5

func MiniBar(percent float64) string {
	filled := int(percent / 100 * miniBarWidth)

	if filled < 0 {
		filled = 0
	}
	if filled > miniBarWidth {
		filled = miniBarWidth
	}

	return strings.Repeat("█", filled) +
		strings.Repeat("░", miniBarWidth-filled)
}
