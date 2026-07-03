package ui

func ColorizePercent(value float64, text string) string {
	switch {
	case value >= 80:
		return redStyle.Render(text)

	case value >= 50:
		return yellowStyle.Render(text)

	default:
		return greenStyle.Render(text)
	}
}
