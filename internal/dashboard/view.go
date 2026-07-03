package dashboard

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

func (m Model) View() string {
	var cpu, ram, disk, clock string

	for _, w := range m.widgets {
		content := ui.Title(w.Title()) + "\n\n" + w.View()
		card := ui.Card(content)

		switch w.ID() {
		case "cpu":
			cpu = card
		case "ram":
			ram = card
		case "disk":
			disk = card
		case "clock":
			clock = card
		}
	}

	row1 := lipgloss.JoinHorizontal(lipgloss.Top, cpu, ram)
	row2 := lipgloss.JoinHorizontal(lipgloss.Top, disk, clock)

	return strings.Join([]string{
		"DevPulse\n",
		row1,
		"\n\n",
		row2,
		"\n\nPress q to quit",
	}, "")
}
