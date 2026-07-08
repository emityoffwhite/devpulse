package disk

import (
	"context"
	"fmt"
	"time"

	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

type Widget struct {
	sys   system.DiskReader
	state State
}

func New(sys system.DiskReader) *Widget {
	return &Widget{
		sys: sys,
	}
}

func (w *Widget) ID() string {
	return "disk"
}

func (w *Widget) Title() string {
	return "Disk"
}

func (w *Widget) Init(ctx context.Context) error {
	return nil
}

func (w *Widget) Update(ctx context.Context) error {
	usage, total, free, err := w.sys.DiskUsage()
	if err != nil {
		return err
	}

	w.state.Usage = usage
	w.state.Total = total
	w.state.Used = total - free

	return nil
}

func (w *Widget) View() string {
	usedGB := float64(w.state.Used) / 1024 / 1024 / 1024
	totalGB := float64(w.state.Total) / 1024 / 1024 / 1024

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
	return 5 * time.Second
}
