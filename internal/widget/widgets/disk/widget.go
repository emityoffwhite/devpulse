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
	used, total, free, err := w.sys.DiskUsage()
	if err != nil {
		return err
	}

	w.state.UsedPercent = used
	w.state.Total = total
	w.state.Free = free

	return nil
}

func (w *Widget) View() string {
	return fmt.Sprintf(
		"%s\nFree: %.1f GB",
		ui.ProgressBar(w.state.UsedPercent),
		float64(w.state.Free)/1024/1024/1024,
	)
}

func (w *Widget) Close() error {
	return nil
}

func (w *Widget) RefreshInterval() time.Duration {
	return 5 * time.Second
}
