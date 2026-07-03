package ram

import (
	"context"
	"fmt"

	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

type Widget struct {
	sys   system.MemoryReader
	state State
}

func New(sys system.MemoryReader) *Widget {
	return &Widget{
		sys: sys,
	}
}

func (w *Widget) ID() string {
	return "ram"
}

func (w *Widget) Title() string {
	return "Memory"
}

func (w *Widget) Init(ctx context.Context) error {
	return nil
}

func (w *Widget) Update(ctx context.Context) error {
	used, total, err := w.sys.MemoryUsage()
	if err != nil {
		return err
	}

	w.state.UsedPercent = used
	w.state.Total = total

	return nil
}

func (w *Widget) View() string {
	text := fmt.Sprintf("RAM: %.1f%%", w.state.UsedPercent)

	return ui.ColorizePercent(w.state.UsedPercent, text)
}

func (w *Widget) Close() error {
	return nil
}
