package disk

import (
	"context"
	"fmt"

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
	text := fmt.Sprintf(
		"DISK: %.1f%%\nFree: %d GB",
		w.state.UsedPercent,
		w.state.Free/1024/1024/1024,
	)

	return ui.ColorizePercent(w.state.UsedPercent, text)
}

func (w *Widget) Close() error {
	return nil
}
