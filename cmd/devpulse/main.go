package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/emityoffwhite/devpulse/internal/config"
	"github.com/emityoffwhite/devpulse/internal/dashboard"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	p := tea.NewProgram(
		dashboard.New(cfg),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
