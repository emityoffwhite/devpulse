package ui

import (
	"fmt"
	"strings"
)

const progressWidth = 16

func ProgressBar(percent float64) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	filled := int((percent / 100) * progressWidth)

	bar := strings.Repeat("█", filled) +
		strings.Repeat("░", progressWidth-filled)

	return fmt.Sprintf("%s %.1f%%", bar, percent)
}
