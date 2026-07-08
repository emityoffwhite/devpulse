package dashboard

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

func (m Model) View() string {

	columns := 2

	if m.width >= 120 {
		columns = 3
	} else if m.width > 0 && m.width < 80 {
		columns = 1
	}

	cardWidth := 30

	if m.width > 0 {
		cardWidth = (m.width / columns) - 6

		if cardWidth < 24 {
			cardWidth = 24
		}

		if cardWidth > 34 {
			cardWidth = 34
		}
	}

	var cards []string

	for _, w := range m.widgets {
		content := ui.Title(w.Title()) + "\n\n" + w.View()
		cards = append(cards, ui.Card(content, cardWidth))
	}

	if len(cards) == 0 {
		return "No widgets"
	}

	var rows []string

	for i := 0; i < len(cards); i += columns {
		end := i + columns
		if end > len(cards) {
			end = len(cards)
		}

		rows = append(rows,
			lipgloss.JoinHorizontal(
				lipgloss.Top,
				cards[i:end]...,
			),
		)
	}

	return strings.Join([]string{
		ui.Title("DevPulse"),
		"",
		lipgloss.JoinVertical(lipgloss.Left, rows...),
		"",
		ui.StatusBar(
			m.width,
			"v0.2",
			len(m.widgets),
			m.lastTick.Format("15:04:05"),
		),
	}, "\n")
}
