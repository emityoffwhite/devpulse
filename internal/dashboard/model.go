package dashboard

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/cpu"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/disk"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/ram"

	"github.com/emityoffwhite/devpulse/internal/widget"
	"github.com/emityoffwhite/devpulse/internal/widget/widgets/clock"
)

type tickMsg time.Time

type Model struct {
	widgets []widget.Widget
}

func New() Model {
	sys := system.New()

	return Model{
		widgets: []widget.Widget{
			clock.New(),
			cpu.New(sys),
			ram.New(sys),
			disk.New(sys),
		},
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tick()
}
