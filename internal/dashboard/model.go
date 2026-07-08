package dashboard

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/emityoffwhite/devpulse/internal/config"
	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/registry"

	"github.com/emityoffwhite/devpulse/internal/widget"
)

type tickMsg time.Time

type Model struct {
	manager *widget.Manager

	widgets []widget.Widget

	lastUpdate map[string]time.Time

	lastTick time.Time

	width  int
	height int
}

func New(cfg *config.Config) Model {
	sys := system.New()

	reg := registry.New()

	registry.RegisterDefaults(reg)

	widgets := reg.Build(
		registry.Dependencies{
			System: sys,
		},
		cfg.Widgets,
	)

	return Model{
		widgets:    widgets,
		lastUpdate: make(map[string]time.Time),
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tick(),
	)
}
