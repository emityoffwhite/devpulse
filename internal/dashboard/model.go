package dashboard

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/cpu"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/disk"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/network"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/processes"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/ram"

	"github.com/emityoffwhite/devpulse/internal/widget"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/clock"
)

type tickMsg time.Time

type Model struct {
	manager *widget.Manager

	widgets []widget.Widget

	width  int
	height int
}

func New() Model {
	sys := system.New()

	return Model{
		widgets: []widget.Widget{
			clock.New(),
			cpu.New(sys),
			ram.New(sys),
			disk.New(sys),
			network.New(sys),
			processes.New(sys),
		},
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
