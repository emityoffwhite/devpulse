package ui

func Title(text string) string {
	return titleStyle.Render(text)
}

func Card(content string) string {
	return cardStyle.Render(content)
}
