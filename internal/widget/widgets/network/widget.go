package network

import (
	"context"
	"fmt"
	"time"

	"github.com/emityoffwhite/devpulse/internal/system"
	"github.com/emityoffwhite/devpulse/internal/ui"
)

type Widget struct {
	sys   system.NetworkReader
	state State
}

func New(sys system.NetworkReader) *Widget {
	return &Widget{
		sys: sys,
	}
}

func (w *Widget) ID() string {
	return "network"
}

func (w *Widget) Title() string {
	return "Network"
}

func (w *Widget) Init(context.Context) error {
	return nil
}

func (w *Widget) Update(ctx context.Context) error {
	down, up, err := w.sys.NetworkUsage()
	if err != nil {
		return err
	}

	w.state.Download = down
	w.state.Upload = up

	return nil
}

func (w *Widget) View() string {
	return fmt.Sprintf(
		"↓ %s\n↑ %s",
		ui.FormatBytesPerSecond(w.state.Download),
		ui.FormatBytesPerSecond(w.state.Upload),
	)
}

func (w *Widget) Close() error {
	return nil
}

func (w *Widget) RefreshInterval() time.Duration {
	return 2 * time.Second
}
