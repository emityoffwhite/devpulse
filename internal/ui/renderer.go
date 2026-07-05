package ui

func Title(text string) string {
	return titleStyle.Render(text)
}

func Card(content string, width int) string {
	return cardStyle.
		Width(width).
		Render(content)
}
