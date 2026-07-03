package cpu

import (
	"context"
	"fmt"

	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

type Widget struct {
	sys   system.CPUReader
	state State
}

func New(sys system.CPUReader) *Widget {
	return &Widget{
		sys: sys,
	}
}

func (w *Widget) ID() string {
	return "cpu"
}

func (w *Widget) Title() string {
	return "CPU"
}

func (w *Widget) Init(ctx context.Context) error {
	return nil
}

func (w *Widget) Update(ctx context.Context) error {
	usage, err := w.sys.CPUUsage()
	if err != nil {
		return err
	}

	w.state.Usage = usage
	return nil
}

func (w *Widget) View() string {
	text := fmt.Sprintf("CPU: %.1f%%", w.state.Usage)

	return ui.ColorizePercent(w.state.Usage, text)
}

func (w *Widget) Close() error {
	return nil
}
