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

	filledBar := strings.Repeat("█", filled)
	emptyBar := strings.Repeat("░", progressWidth-filled)

	var coloredFilled string

	switch {
	case percent >= 80:
		coloredFilled = redStyle.Render(filledBar)

	case percent >= 50:
		coloredFilled = yellowStyle.Render(filledBar)

	default:
		coloredFilled = greenStyle.Render(filledBar)
	}

	return fmt.Sprintf(
		"%s%s %.1f%%",
		coloredFilled,
		emptyBar,
		percent,
	)
}
