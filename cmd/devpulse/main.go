package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/emityoffwhite/devpulse/internal/dashboard"
)

func main() {
	p := tea.NewProgram(
		dashboard.New(),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
