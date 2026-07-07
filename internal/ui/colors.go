package ui

func ColorizePercent(text string, percent float64) string {
	switch {
	case percent >= 80:
		return redStyle.Render(text)

	case percent >= 50:
		return yellowStyle.Render(text)

	default:
		return greenStyle.Render(text)
	}
}
