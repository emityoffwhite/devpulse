package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/emityoffwhite/devpulse/internal/dashboard"
)

func main() {
	p := tea.NewProgram(dashboard.New())

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
