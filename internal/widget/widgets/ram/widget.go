package ram

import (
	"context"
	"fmt"
	"time"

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
	usage, used, total, err := w.sys.MemoryUsage()
	if err != nil {
		return err
	}

	w.state.Usage = usage
	w.state.Used = float64(used)
	w.state.Total = float64(total)
	
	return nil
}

func (w *Widget) View() string {
	usedGB := w.state.Used / 1024 / 1024 / 1024
	totalGB := w.state.Total / 1024 / 1024 / 1024

	return fmt.Sprintf(
		"%s\nUsed: %.1f / %.1f GB",
		ui.ProgressBar(w.state.Usage),
		usedGB,
		totalGB,
	)
}

func (w *Widget) Close() error {
	return nil
}

func (w *Widget) RefreshInterval() time.Duration {
	return time.Second
}
