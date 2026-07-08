package dashboard

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tickMsg:

		now := time.Now()

		for _, w := range m.widgets {
			last := m.lastUpdate[w.ID()]

			if now.Sub(last) >= w.RefreshInterval() {
				_ = w.Update(context.Background())
				m.lastUpdate[w.ID()] = now
				m.lastTick = time.Time(msg)
			}
		}

		return m, tick()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:

		switch msg.String() {

		case "q", "ctrl+c":

			return m, tea.Quit
		case "r":

			for _, w := range m.widgets {
				_ = w.Update(context.Background())
			}

			m.lastTick = time.Now()

			return m, nil
		}
	}

	return m, nil
}
