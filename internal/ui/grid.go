package ui

import "github.com/charmbracelet/lipgloss"

func Columns(width int) int {
	switch {
	case width >= 120:
		return 3

	case width >= 80:
		return 2

	default:
		return 1
	}
}

func Grid(cards []string, columns int) string {
	if columns <= 1 {
		return lipgloss.JoinVertical(
			lipgloss.Left,
			cards...,
		)
	}

	var rows []string

	for i := 0; i < len(cards); i += columns {

		end := i + columns

		if end > len(cards) {
			end = len(cards)
		}

		row := lipgloss.JoinHorizontal(
			lipgloss.Top,
			cards[i:end]...,
		)

		rows = append(rows, row)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		rows...,
	)
}
