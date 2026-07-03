package dashboard

import "strings"

func (m Model) View() string {
	var b strings.Builder

	b.WriteString("DevPulse\n")
	b.WriteString("====================\n\n")

	for _, w := range m.widgets {
		b.WriteString(w.View())
		b.WriteString("\n")
	}

	b.WriteString("\nPress q to quit")

	return b.String()
}
